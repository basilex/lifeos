package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/basilex/lifeos/internal/application/habit"
	"github.com/basilex/lifeos/internal/interfaces/telegram/utils"
	telebot "gopkg.in/telebot.v3"
)

type HabitHandler struct {
	service habit.HabitService
	logger  *slog.Logger
}

func NewHabitHandler(service habit.HabitService, logger *slog.Logger) *HabitHandler {
	return &HabitHandler{service: service, logger: logger}
}

func (h *HabitHandler) HandleCreateHabit(ctx telebot.Context) error {
	args := ctx.Args()
	if len(args) < 1 {
		return ctx.Send("❌ *Помилка:* Введіть назву звички\\.\n\n_Приклад: /habit Ранкова зарядка_", telebot.ModeMarkdownV2)
	}

	title := strings.Join(args, " ")
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)

	cmd := habit.CreateHabitCommand{
		UserID: userID,
		Title:  title,
	}

	result, err := h.service.CreateHabit(context.Background(), cmd)
	if err != nil {
		h.logger.Error("failed to create habit", slog.String("error", err.Error()))
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	msg := fmt.Sprintf("✨ *Звичку створено\\!*\n\n🚀 *Назва:* %s\n🏷️ *ID:* `%s`",
		utils.EscapeMarkdownV2(result.Title),
		utils.EscapeMarkdownV2(result.ID))

	menu := &telebot.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("👁️ Керувати звичкою", "habit_view", result.ID)),
		menu.Row(telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}),
	)

	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

func (h *HabitHandler) HandleListHabits(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		defer func() { _ = ctx.Respond() }()
	}

	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	habits, err := h.service.ListHabits(context.Background(), userID)
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	if len(habits) == 0 {
		msg := "📭 *У вас немає активних звичок\\.*"
		if ctx.Callback() != nil {
			return ctx.Edit(msg, telebot.ModeMarkdownV2)
		}
		return ctx.Send(msg, telebot.ModeMarkdownV2)
	}

	menu := &telebot.ReplyMarkup{}
	var rows []telebot.Row
	var msgBuilder strings.Builder
	msgBuilder.WriteString("🚀 *Ваші активні звички:* \n\n")

	for _, hb := range habits {
		lastMark := "ніколи"
		if hb.LastCheckIn != nil {
			lastMark = hb.LastCheckIn.Format("02\\.01")
		}

		streakIcon := "🔥"
		if hb.CurrentStreak == 0 {
			streakIcon = "🧊"
		}

		doneToday := "⚪"
		if hb.LastCheckIn != nil {
			now := time.Now()
			if hb.LastCheckIn.Year() == now.Year() && hb.LastCheckIn.Month() == now.Month() && hb.LastCheckIn.Day() == now.Day() {
				doneToday = "✅"
			}
		}

		fmt.Fprintf(&msgBuilder, "%s *%s* — серія `%d` \\(востаннє: %s\\)\n",
			doneToday, utils.EscapeMarkdownV2(hb.Title), hb.CurrentStreak, lastMark)

		label := fmt.Sprintf("%s %s %s", doneToday, streakIcon, hb.Title)
		btnHabit := menu.Data(label, "habit_view", hb.ID)
		rows = append(rows, menu.Row(btnHabit))
	}

	btnMain := telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}
	rows = append(rows, menu.Row(btnMain))

	menu.Inline(rows...)

	if ctx.Callback() != nil {
		return ctx.Edit(msgBuilder.String(), telebot.ModeMarkdownV2, menu)
	}
	return ctx.Send(msgBuilder.String(), telebot.ModeMarkdownV2, menu)
}

func (h *HabitHandler) HandleMarkHabit(ctx telebot.Context) error {
	var habitID string
	if ctx.Callback() != nil {
		habitID = ctx.Callback().Data
	} else if len(ctx.Args()) >= 1 {
		habitID = ctx.Args()[0]
	} else {
		return ctx.Send("❌ *Введіть ID звички\\.*", telebot.ModeMarkdownV2)
	}

	err := h.service.MarkHabit(context.Background(), habitID)
	if err != nil {
		if ctx.Callback() != nil {
			return ctx.Respond(&telebot.CallbackResponse{Text: "Помилка: " + err.Error()})
		}
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	if ctx.Callback() != nil {
		menu := &telebot.ReplyMarkup{}
		menu.Inline(menu.Row(menu.Data("⬅️ Назад до списку", "habit_list"), telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}))
		return ctx.Edit("✅ *Звичку відмічено\\! Так тримати\\!* 🔥", telebot.ModeMarkdownV2, menu)
	}

	return ctx.Send("✅ *Звичку відмічено\\! Так тримати\\!* 🔥", telebot.ModeMarkdownV2)
}

func (h *HabitHandler) HandleViewHabit(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		_ = ctx.Respond(&telebot.CallbackResponse{Text: "Завантаження звички..."})
	}
	habitID := ctx.Data()

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	hb, err := h.service.GetHabitByID(ctxTimeout, habitID)
	if err != nil {
		h.logger.Error("failed to get habit", slog.String("id", habitID), slog.String("error", err.Error()))
		return ctx.Send("❌ Помилка: " + utils.EscapeMarkdownV2(err.Error()))
	}

	if hb == nil {
		return ctx.Send("❌ Звичку не знайдено\\.")
	}

	lastMark := "ніколи"
	if hb.LastCheckIn != nil {
		lastMark = hb.LastCheckIn.Format("02.01.2006 15:04")
	}

	title := utils.EscapeMarkdownV2(hb.Title)
	lastMarkStr := utils.EscapeMarkdownV2(lastMark)
	idStr := utils.EscapeMarkdownV2(hb.ID)

	msg := fmt.Sprintf("🚀 *%s*\n\n🔥 *Поточна серія:* `%d` \n🏆 *Рекорд:* `%d` \n📅 *Востаннє:* %s",
		title, hb.CurrentStreak, hb.MaxStreak, lastMarkStr)

	msg += "\n\n_ID: `" + idStr + "`_"
	msg += "\n\n💡 _Щоб змінити назву, натисніть кнопку «Редагувати» та надішліть новий текст у відповідь\\._"

	menu := &telebot.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("✅ Відмітити сьогодні", "habit_mark", hb.ID)),
		menu.Row(menu.Data("✏️ Редагувати назву", "habit_edit", hb.ID)),
		menu.Row(menu.Data("🗑️ Видалити", "habit_delete", hb.ID)),
		menu.Row(menu.Data("⬅️ Назад", "habit_list"), telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}),
	)

	err = ctx.Edit(msg, telebot.ModeMarkdownV2, menu)
	if err != nil {
		h.logger.Error("Edit failed in HandleViewHabit, falling back to Send", slog.String("error", err.Error()))
		return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
	}
	return nil
}

func (h *HabitHandler) HandleDeleteHabitCallback(ctx telebot.Context) error {
	defer func() { _ = ctx.Respond() }()
	habitID := ctx.Data()

	err := h.service.DeleteHabit(context.Background(), habitID)
	if err != nil {
		return ctx.Respond(&telebot.CallbackResponse{Text: "Помилка: " + err.Error()})
	}

	menu := &telebot.ReplyMarkup{}
	menu.Inline(menu.Row(menu.Data("⬅️ Назад до списку", "habit_list"), telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}))

	return ctx.Edit("🗑️ *Звичку видалено\\.*", telebot.ModeMarkdownV2, menu)
}

func (h *HabitHandler) HandleEditHabitCallback(ctx telebot.Context) error {
	defer func() { _ = ctx.Respond() }()
	habitID := ctx.Data()

	msg := fmt.Sprintf("✏️ *Редагування назви звички*\n\nНадішліть нову назву у відповідь \\(Reply\\) на це повідомлення\\.\n\n_ID: %s_",
		utils.EscapeMarkdownV2(habitID))

	return ctx.Send(msg, telebot.ModeMarkdownV2, telebot.ForceReply)
}
