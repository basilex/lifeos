package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/basilex/lifeos/internal/application/reminder"
	"github.com/basilex/lifeos/internal/interfaces/telegram/utils"
	telebot "gopkg.in/telebot.v3"
)

type ReminderHandler struct {
	service reminder.ReminderService
	logger  *slog.Logger
}

func NewReminderHandler(service reminder.ReminderService, logger *slog.Logger) *ReminderHandler {
	return &ReminderHandler{service: service, logger: logger}
}

func (h *ReminderHandler) HandleRemind(ctx telebot.Context) error {
	args := ctx.Args()
	if len(args) < 2 {
		return ctx.Send("❌ *Помилка:* Недостатньо аргументів\\.\n\n_Приклад: /remind 15:30 Купити хліб_", telebot.ModeMarkdownV2)
	}

	timeStr := args[0]
	message := strings.Join(args[1:], " ")
	var remindAt time.Time
	var err error

	// Спроба парсингу HH:mm (на сьогодні)
	if len(timeStr) == 5 && strings.Contains(timeStr, ":") {
		now := time.Now()
		parsed, err := time.Parse("15:04", timeStr)
		if err == nil {
			remindAt = time.Date(now.Year(), now.Month(), now.Day(), parsed.Hour(), parsed.Minute(), 0, 0, now.Location())
			if remindAt.Before(now) {
				remindAt = remindAt.AddDate(0, 0, 1) // Якщо час вже пройшов, ставимо на завтра
			}
		}
	} else {
		// Спроба парсингу DD.MM.YYYY HH:mm
		remindAt, err = time.Parse("02.01.2006 15:04", timeStr)
	}

	if err != nil || remindAt.IsZero() {
		return ctx.Send("❌ *Помилка:* Невірний формат часу\\.\n\n_Використовуйте HH:mm або DD\\.MM\\.YYYY HH:mm_", telebot.ModeMarkdownV2)
	}

	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	cmd := reminder.CreateReminderCommand{
		UserID:    userID,
		Message:   message,
		RemindAt:  remindAt,
		Frequency: "once",
	}

	result, err := h.service.CreateReminder(context.Background(), cmd)
	if err != nil {
		h.logger.Error("failed to create reminder", slog.String("error", err.Error()))
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	msg := fmt.Sprintf("🔔 *Нагадування встановлено\\!*\n\n📅 *Час:* `%s`\n📝 *Повідомлення:* %s",
		result.RemindAt.Format("02\\.01\\.2006 15:04"),
		utils.EscapeMarkdownV2(result.Message))

	menu := &telebot.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("👁️ Керувати нагадуванням", "reminder_view", result.ID)),
		menu.Row(telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}),
	)

	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

func (h *ReminderHandler) HandleListReminders(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		defer func() { _ = ctx.Respond() }()
	}

	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	reminders, err := h.service.ListReminders(context.Background(), userID)
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	if len(reminders) == 0 {
		msg := "📭 *У вас немає активних нагадувань\\.*"
		if ctx.Callback() != nil {
			return ctx.Edit(msg, telebot.ModeMarkdownV2)
		}
		return ctx.Send(msg, telebot.ModeMarkdownV2)
	}

	menu := &telebot.ReplyMarkup{}
	var rows []telebot.Row

	for _, r := range reminders {
		label := fmt.Sprintf("🔔 %s: %s", r.RemindAt.Format("02\\.01 15:04"), r.Message)
		btnView := menu.Data(label, "reminder_view", r.ID)
		rows = append(rows, menu.Row(btnView))
	}

	btnMain := telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}
	rows = append(rows, menu.Row(btnMain))

	menu.Inline(rows...)

	msg := "🔔 *Ваші нагадування:*"
	if ctx.Callback() != nil {
		return ctx.Edit(msg, telebot.ModeMarkdownV2, menu)
	}
	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

func (h *ReminderHandler) HandleDeleteReminder(ctx telebot.Context) error {
	var reminderID string
	if ctx.Callback() != nil {
		reminderID = ctx.Data()
	} else if len(ctx.Args()) >= 1 {
		reminderID = ctx.Args()[0]
	} else {
		return ctx.Send("❌ *Введіть ID нагадування\\.*", telebot.ModeMarkdownV2)
	}

	err := h.service.DeleteReminder(context.Background(), reminderID)
	if err != nil {
		if ctx.Callback() != nil {
			return ctx.Respond(&telebot.CallbackResponse{Text: "Помилка: " + err.Error()})
		}
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	if ctx.Callback() != nil {
		menu := &telebot.ReplyMarkup{}
		menu.Inline(menu.Row(menu.Data("⬅️ Назад до списку", "reminder_list"), telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}))
		return ctx.Edit("✅ *Нагадування видалено\\!*", telebot.ModeMarkdownV2, menu)
	}

	return ctx.Send("✅ *Нагадування видалено\\!*", telebot.ModeMarkdownV2)
}

func (h *ReminderHandler) HandleViewReminder(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		_ = ctx.Respond(&telebot.CallbackResponse{Text: "Завантаження нагадування..."})
	}
	reminderID := ctx.Data()

	r, err := h.service.GetReminderByID(context.Background(), reminderID)
	if err != nil {
		h.logger.Error("failed to get reminder", slog.String("id", reminderID), slog.String("error", err.Error()))
		return ctx.Send("❌ Помилка: " + utils.EscapeMarkdownV2(err.Error()))
	}

	if r == nil {
		return ctx.Send("❌ Нагадування не знайдено\\.")
	}

	msg := fmt.Sprintf("🔔 *Нагадування*\n\n📝 *Повідомлення:* %s\n📅 *Час:* `%s`\n🔄 *Частота:* %s",
		utils.EscapeMarkdownV2(r.Message),
		utils.EscapeMarkdownV2(r.RemindAt.Format("02.01.2006 15:04")),
		utils.EscapeMarkdownV2(r.Frequency))

	msg += "\n\n_ID: `" + utils.EscapeMarkdownV2(r.ID) + "`_"

	menu := &telebot.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("🗑️ Видалити", "reminder_delete", r.ID)),
		menu.Row(menu.Data("⬅️ Назад", "reminder_list"), telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}),
	)

	err = ctx.Edit(msg, telebot.ModeMarkdownV2, menu)
	if err != nil {
		h.logger.Error("Edit failed in HandleViewReminder, falling back to Send", slog.String("error", err.Error()))
		return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
	}
	return nil
}
