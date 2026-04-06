package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/basilex/lifeos/internal/application/habit"
	"github.com/basilex/lifeos/internal/application/note"
	"github.com/basilex/lifeos/internal/application/task"
	domainNote "github.com/basilex/lifeos/internal/domain/note"
	"github.com/basilex/lifeos/internal/interfaces/telegram/utils"
	telebot "gopkg.in/telebot.v3"
)

// NoteHandler обробляє запити для роботи з нотатками
type NoteHandler struct {
	noteService  note.NoteService
	noteQuery    note.NoteServiceQuery
	noteStats    note.NoteStatsService
	tagStats     note.TagStatsService
	taskService  task.TaskService
	habitService habit.HabitService
	bot          *telebot.Bot
	logger       *slog.Logger

	BtnMainMenu *telebot.Btn
}

// NewNoteHandler створює новий NoteHandler
func NewNoteHandler(
	noteService note.NoteService,
	noteQuery note.NoteServiceQuery,
	noteStats note.NoteStatsService,
	tagStats note.TagStatsService,
	taskService task.TaskService,
	habitService habit.HabitService,
	bot *telebot.Bot,
	logger *slog.Logger,
) *NoteHandler {
	return &NoteHandler{
		noteService:  noteService,
		noteQuery:    noteQuery,
		noteStats:    noteStats,
		tagStats:     tagStats,
		taskService:  taskService,
		habitService: habitService,
		bot:          bot,
		logger:       logger,
		BtnMainMenu:  &telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"},
	}
}

// HandleStart створює головне меню
func (h *NoteHandler) HandleStart(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		defer func() { _ = ctx.Respond() }()
		// Видаляємо старе повідомлення з інлайн-меню, бо не можемо його "замінити" на нижнє меню
		_ = ctx.Delete()
	}

	msg := "👋 *Вітаю у LifeOS\\!* 🚀\n\nЯ твій персональний асистент для управління життям\\.\n\n" +
		"🔹 *Нотатки:* /notes, /note\n" +
		"🔹 *Задачі:* /tasks, /task\n" +
		"🔹 *Звички:* /habits, /habit\n" +
		"🔹 *Фінанси:* /finance\\_stats, /expense, /income\n" +
		"🔹 *Нагадування:* /reminders, /remind\n\n" +
		"Оберіть дію нижче:"

	return ctx.Send(msg, telebot.ModeMarkdownV2, h.buildMainMenu())
}

// HandleCreateNote створює нову нотатку
func (h *NoteHandler) HandleCreateNote(ctx telebot.Context) error {
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	args := ctx.Args()

	if len(args) < 1 {
		return ctx.Send("❌ *Помилка:* Введіть назву та вміст нотатки\\.\n\n_Формат: /note Назва [Вміст]_", telebot.ModeMarkdownV2)
	}

	title := args[0]
	content := ""
	if len(args) > 1 {
		content = strings.Join(args[1:], " ")
	}

	cmd := note.CreateNoteCommand{
		UserID:  userID,
		Title:   title,
		Content: content,
	}

	result, err := h.noteService.CreateNote(context.Background(), cmd)
	if err != nil {
		h.logger.Error("failed to create note", slog.String("error", err.Error()))
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	msg := fmt.Sprintf("📝 *Нотатку створено\\!*\n🆔 ID: `%s`", utils.EscapeMarkdownV2(string(result.NoteID)))

	menu := &telebot.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("👁️ Керувати нотаткою", "note_view", string(result.NoteID))),
		menu.Row(*h.BtnMainMenu),
	)

	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

// HandleListNotes повертає список нотаток у вигляді кнопок
func (h *NoteHandler) HandleListNotes(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		defer func() { _ = ctx.Respond() }()
	}

	userID := fmt.Sprintf("u%d", ctx.Sender().ID)

	notes, err := h.noteQuery.ListNotes(context.Background(), note.ListNotesQuery{UserID: userID})
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	if len(notes) == 0 {
		msg := "📭 *У вас немає активних нотаток\\.*"
		if ctx.Callback() != nil {
			return ctx.Edit(msg, telebot.ModeMarkdownV2)
		}
		return ctx.Send(msg, telebot.ModeMarkdownV2)
	}

	menu := &telebot.ReplyMarkup{}
	var rows []telebot.Row
	for _, n := range notes {
		btn := menu.Data("📝 "+n.Title+" | ⚙️", "note_view", string(n.ID))
		rows = append(rows, menu.Row(btn))
	}

	btnMain := *h.BtnMainMenu
	rows = append(rows, menu.Row(btnMain))

	menu.Inline(rows...)

	msg := "📝 *Ваші нотатки:*"
	if ctx.Callback() != nil {
		return ctx.Edit(msg, telebot.ModeMarkdownV2, menu)
	}
	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

// HandleViewNote показує вміст нотатки
func (h *NoteHandler) HandleViewNote(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		// Показуємо коротке повідомлення вгорі екрана
		_ = ctx.Respond(&telebot.CallbackResponse{Text: "Завантаження нотатки..."})
	}

	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	noteID := ctx.Data()

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	n, err := h.noteQuery.GetNoteByID(ctxTimeout, note.GetNoteByIDQuery{
		ID:     domainNote.NoteID(noteID),
		UserID: userID,
	})
	if err != nil {
		h.logger.Error("failed to get note", slog.String("id", noteID), slog.String("error", err.Error()))
		return ctx.Send("❌ Помилка: " + utils.EscapeMarkdownV2(err.Error()))
	}

	if n == nil {
		return ctx.Send("❌ Нотатку не знайдено\\.")
	}

	menu := &telebot.ReplyMarkup{}
	btnEdit := menu.Data("✏️ Редагувати", "note_edit", string(n.ID))
	btnArchive := menu.Data("📥 Архів", "note_archive", string(n.ID))
	btnDelete := menu.Data("🗑️ Видалити", "note_delete", string(n.ID))
	btnBack := menu.Data("⬅️ Назад", "note_list")
	btnMain := *h.BtnMainMenu

	menu.Inline(
		menu.Row(btnEdit),
		menu.Row(btnArchive, btnDelete),
		menu.Row(btnBack, btnMain),
	)

	// Екрануємо ВСЕ окремо для безпеки
	title := utils.EscapeMarkdownV2(n.Title)
	content := utils.EscapeMarkdownV2(n.Content)
	idStr := utils.EscapeMarkdownV2(string(n.ID))
	dateStr := utils.EscapeMarkdownV2(n.CreatedAt.Format("02.01.2006 15:04"))

	msg := fmt.Sprintf("📝 *%s*\n\n%s\n\n_ID: `%s`_\n_Створено: %s_",
		title, content, idStr, dateStr)

	msg += "\n\n💡 _Щоб змінити текст, натисніть кнопку «Редагувати» та надішліть новий текст у відповідь\\._"

	// Спробуємо відредагувати, якщо не вийде - надішлемо нове
	err = ctx.Edit(msg, telebot.ModeMarkdownV2, menu)
	if err != nil {
		h.logger.Error("Edit failed, falling back to Send", slog.String("error", err.Error()))
		return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
	}
	return nil
}

// HandleArchiveNoteCallback обробляє архівування через кнопку
func (h *NoteHandler) HandleArchiveNoteCallback(ctx telebot.Context) error {
	defer func() { _ = ctx.Respond() }()
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	noteID := ctx.Data()

	_, err := h.noteService.ArchiveNote(context.Background(), note.ArchiveNoteCommand{
		ID:     domainNote.NoteID(noteID),
		UserID: userID,
	})
	if err != nil {
		return ctx.Respond(&telebot.CallbackResponse{Text: "Помилка: " + err.Error()})
	}

	menu := &telebot.ReplyMarkup{}
	menu.Inline(menu.Row(menu.Data("⬅️ Назад до списку", "note_list"), *h.BtnMainMenu))

	return ctx.Edit("📥 *Нотатку архівовано\\.*", telebot.ModeMarkdownV2, menu)
}

// HandleDeleteNoteCallback обробляє видалення через кнопку
func (h *NoteHandler) HandleDeleteNoteCallback(ctx telebot.Context) error {
	defer func() { _ = ctx.Respond() }()
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	noteID := ctx.Data()

	_, err := h.noteService.DeleteNote(context.Background(), note.DeleteNoteCommand{
		ID:     domainNote.NoteID(noteID),
		UserID: userID,
	})
	if err != nil {
		return ctx.Respond(&telebot.CallbackResponse{Text: "Помилка: " + err.Error()})
	}

	menu := &telebot.ReplyMarkup{}
	menu.Inline(menu.Row(menu.Data("⬅️ Назад до списку", "note_list"), *h.BtnMainMenu))

	return ctx.Edit("🗑️ *Нотатку видалено\\.*", telebot.ModeMarkdownV2, menu)
}

// Решта методів залишаються для команд
func (h *NoteHandler) HandleSearchNotes(ctx telebot.Context) error {
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	if len(ctx.Args()) < 1 {
		return ctx.Send("🔍 *Введіть запит для пошуку\\.*", telebot.ModeMarkdownV2)
	}

	query := strings.Join(ctx.Args(), " ")
	res, err := h.noteQuery.SearchAdvanced(context.Background(), note.SearchAdvancedQuery{
		UserID:   userID,
		Criteria: domainNote.SearchCriteria{Query: query},
	})
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	if len(res.Notes) == 0 {
		return ctx.Send("🤷 *Нічого не знайдено за запитом:* "+utils.EscapeMarkdownV2(query), telebot.ModeMarkdownV2)
	}

	menu := &telebot.ReplyMarkup{}
	var rows []telebot.Row
	for _, n := range res.Notes {
		btn := menu.Data("📝 "+n.Title, "note_view", string(n.ID))
		rows = append(rows, menu.Row(btn))
	}
	menu.Inline(rows...)

	return ctx.Send(fmt.Sprintf("🔍 *Знайдено нотаток: %d*", len(res.Notes)), telebot.ModeMarkdownV2, menu)
}

func (h *NoteHandler) HandleArchiveNote(ctx telebot.Context) error {
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	if len(ctx.Args()) < 1 {
		return ctx.Send("❌ *Введіть ID нотатки\\.*", telebot.ModeMarkdownV2)
	}

	_, err := h.noteService.ArchiveNote(context.Background(), note.ArchiveNoteCommand{
		ID:     domainNote.NoteID(ctx.Args()[0]),
		UserID: userID,
	})
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	return ctx.Send("📥 *Нотатку архівовано\\.*", telebot.ModeMarkdownV2)
}

func (h *NoteHandler) HandleUnarchiveNote(ctx telebot.Context) error {
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	if len(ctx.Args()) < 1 {
		return ctx.Send("❌ *Введіть ID нотатки\\.*", telebot.ModeMarkdownV2)
	}

	_, err := h.noteService.UnarchiveNote(context.Background(), note.UnarchiveNoteCommand{
		ID:     domainNote.NoteID(ctx.Args()[0]),
		UserID: userID,
	})
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	return ctx.Send("📤 *Нотатку відновлено з архіву\\.*", telebot.ModeMarkdownV2)
}

func (h *NoteHandler) HandleDeleteNote(ctx telebot.Context) error {
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	if len(ctx.Args()) < 1 {
		return ctx.Send("❌ *Введіть ID нотатки\\.*", telebot.ModeMarkdownV2)
	}

	_, err := h.noteService.DeleteNote(context.Background(), note.DeleteNoteCommand{
		ID:     domainNote.NoteID(ctx.Args()[0]),
		UserID: userID,
	})
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	return ctx.Send("🗑️ *Нотатку видалено\\.*", telebot.ModeMarkdownV2)
}

func (h *NoteHandler) HandleEditNoteCallback(ctx telebot.Context) error {
	defer func() { _ = ctx.Respond() }()
	noteID := ctx.Data()

	msg := fmt.Sprintf("✏️ *Редагування нотатки*\n\nНадішліть новий текст у відповідь \\(Reply\\) на це повідомлення\\.\n\n_ID: %s_",
		utils.EscapeMarkdownV2(noteID))

	return ctx.Send(msg, telebot.ModeMarkdownV2, telebot.ForceReply)
}

func (h *NoteHandler) HandleText(ctx telebot.Context) error {
	if ctx.Message().ReplyTo == nil {
		return nil
	}

	replyTo := ctx.Message().ReplyTo
	newVal := ctx.Text()
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)

	// Telegram повертає текст без форматування.
	// Наш новий формат: ... ID: n_123
	fullText := replyTo.Text
	var targetID string

	if strings.Contains(fullText, "ID: ") {
		parts := strings.Split(fullText, "ID: ")
		if len(parts) >= 2 {
			// Беремо все після "ID: " і очищуємо від пробілів та спецсимволів
			targetID = strings.TrimSpace(parts[1])
			targetID = strings.ReplaceAll(targetID, "\\", "")
			targetID = strings.ReplaceAll(targetID, "_", "_") // про всяк випадок
		}
	}

	if targetID == "" {
		return nil
	}

	menu := &telebot.ReplyMarkup{}

	if strings.Contains(fullText, "Редагування нотатки") {
		_, err := h.noteService.UpdateNote(context.Background(), note.UpdateNoteCommand{
			ID:      domainNote.NoteID(targetID),
			UserID:  userID,
			Content: &newVal,
		})
		if err != nil {
			return ctx.Send("❌ *Помилка оновлення:* "+utils.EscapeMarkdownV2(err.Error()), telebot.ModeMarkdownV2)
		}
		menu.Inline(
			menu.Row(menu.Data("👁️ Переглянути", "note_view", targetID)),
			menu.Row(menu.Data("⬅️ До списку", "note_list"), *h.BtnMainMenu),
		)
		return ctx.Send("✅ *Нотатку оновлено\\!*", telebot.ModeMarkdownV2, menu)

	} else if strings.Contains(fullText, "Редагування назви задачі") {
		err := h.taskService.UpdateTask(context.Background(), targetID, newVal)
		if err != nil {
			return ctx.Send("❌ *Помилка оновлення:* "+utils.EscapeMarkdownV2(err.Error()), telebot.ModeMarkdownV2)
		}
		menu.Inline(
			menu.Row(menu.Data("👁️ Переглянути", "task_view", targetID)),
			menu.Row(menu.Data("⬅️ До списку", "task_list"), *h.BtnMainMenu),
		)
		return ctx.Send("✅ *Назву задачі оновлено\\!*", telebot.ModeMarkdownV2, menu)

	} else if strings.Contains(fullText, "Редагування назви звички") {
		err := h.habitService.UpdateHabit(context.Background(), targetID, newVal)
		if err != nil {
			return ctx.Send("❌ *Помилка оновлення:* "+utils.EscapeMarkdownV2(err.Error()), telebot.ModeMarkdownV2)
		}
		menu.Inline(
			menu.Row(menu.Data("👁️ Переглянути", "habit_view", targetID)),
			menu.Row(menu.Data("⬅️ До списку", "habit_list"), *h.BtnMainMenu),
		)
		return ctx.Send("✅ *Назву звички оновлено\\!*", telebot.ModeMarkdownV2, menu)
	}

	return nil
}

func (h *NoteHandler) buildMainMenu() *telebot.ReplyMarkup {
	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}
	menu.Reply(
		menu.Row(menu.Text("📝 Нотатки"), menu.Text("📋 Задачі")),
		menu.Row(menu.Text("📊 Фінанси"), menu.Text("🚀 Звички")),
	)
	return menu
}
