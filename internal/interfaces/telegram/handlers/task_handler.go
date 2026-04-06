package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/basilex/lifeos/internal/application/task"
	"github.com/basilex/lifeos/internal/interfaces/telegram/utils"
	telebot "gopkg.in/telebot.v3"
)

type TaskHandler struct {
	service task.TaskService
	logger  *slog.Logger
}

func NewTaskHandler(service task.TaskService, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{service: service, logger: logger}
}

func (h *TaskHandler) HandleCreateTask(ctx telebot.Context) error {
	args := ctx.Args()
	if len(args) < 1 {
		return ctx.Send("❌ *Помилка*: Будь ласка, введіть назву задачи\\.\n\n_Використання: /task назва задачи_", telebot.ModeMarkdownV2)
	}

	title := strings.Join(args, " ")
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)

	cmd := task.CreateTaskCommand{
		UserID:   userID,
		Title:    title,
		Priority: "medium",
	}

	result, err := h.service.CreateTask(context.Background(), cmd)
	if err != nil {
		h.logger.Error("failed to create task", slog.String("error", err.Error()))
		return ctx.Send(fmt.Sprintf("❌ *Помилка створення*: %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	msg := fmt.Sprintf("✨ *Задачу створено\\!*\n\n📝 *Назва:* %s\n🏷️ *ID:* `%s`",
		utils.EscapeMarkdownV2(result.Title),
		utils.EscapeMarkdownV2(result.ID))

	menu := &telebot.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("👁️ Керувати задачею", "task_view", result.ID)),
		menu.Row(telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}),
	)

	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

func (h *TaskHandler) HandleListTasks(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		defer func() { _ = ctx.Respond() }()
	}

	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	tasks, err := h.service.ListTasks(context.Background(), userID)
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	if len(tasks) == 0 {
		msg := "📭 *У вас немає активних задач\\.*"
		if ctx.Callback() != nil {
			return ctx.Edit(msg, telebot.ModeMarkdownV2)
		}
		return ctx.Send(msg, telebot.ModeMarkdownV2)
	}

	menu := &telebot.ReplyMarkup{}
	var rows []telebot.Row

	for _, t := range tasks {
		priorityIcon := "⚪"
		switch strings.ToLower(t.Priority) {
		case "high", "critical":
			priorityIcon = "🔴"
		case "medium":
			priorityIcon = "🟡"
		case "low":
			priorityIcon = "🔵"
		}

		statusIcon := "⏳"
		if t.Status == "done" {
			statusIcon = "✅"
		}

		label := fmt.Sprintf("%s %s %s | ⚙️", statusIcon, priorityIcon, t.Title)
		btnTask := menu.Data(label, "task_view", t.ID)
		rows = append(rows, menu.Row(btnTask))
	}

	btnMain := telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}
	rows = append(rows, menu.Row(btnMain))

	menu.Inline(rows...)

	msg := "📋 *Ваші активні задачі:* \n_\\(натисніть на назву, щоб відмітити як виконану\\)_"
	if ctx.Callback() != nil {
		return ctx.Edit(msg, telebot.ModeMarkdownV2, menu)
	}
	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

func (h *TaskHandler) HandleCompleteTask(ctx telebot.Context) error {
	var taskID string
	if ctx.Callback() != nil {
		taskID = ctx.Callback().Data
	} else if len(ctx.Args()) >= 1 {
		taskID = ctx.Args()[0]
	} else {
		return ctx.Send("❌ *Введіть ID задачи\\.*", telebot.ModeMarkdownV2)
	}

	err := h.service.CompleteTask(context.Background(), taskID)
	if err != nil {
		if ctx.Callback() != nil {
			return ctx.Respond(&telebot.CallbackResponse{Text: "Помилка: " + err.Error()})
		}
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	if ctx.Callback() != nil {
		menu := &telebot.ReplyMarkup{}
		menu.Inline(menu.Row(menu.Data("⬅️ Назад до списку", "task_list"), telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}))
		return ctx.Edit("✅ *Задачу виконано\\!*", telebot.ModeMarkdownV2, menu)
	}

	return ctx.Send(fmt.Sprintf("✅ *Задачу `%s` виконано\\!*", utils.EscapeMarkdownV2(taskID)), telebot.ModeMarkdownV2)
}

func (h *TaskHandler) HandleViewTask(ctx telebot.Context) error {
	if ctx.Callback() != nil {
		_ = ctx.Respond(&telebot.CallbackResponse{Text: "Завантаження задачі..."})
	}
	taskID := ctx.Data()

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	t, err := h.service.GetTaskByID(ctxTimeout, taskID)
	if err != nil {
		h.logger.Error("failed to get task", slog.String("id", taskID), slog.String("error", err.Error()))
		return ctx.Send("❌ Помилка: " + utils.EscapeMarkdownV2(err.Error()))
	}

	if t == nil {
		return ctx.Send("❌ Задачу не знайдено\\.")
	}

	priorityIcon := "⚪"
	switch strings.ToLower(t.Priority) {
	case "high", "critical":
		priorityIcon = "🔴"
	case "medium":
		priorityIcon = "🟡"
	case "low":
		priorityIcon = "🔵"
	}

	statusIcon := "⏳"
	if t.Status == "done" {
		statusIcon = "✅"
	}

	title := utils.EscapeMarkdownV2(t.Title)
	prio := utils.EscapeMarkdownV2(t.Priority)
	status := utils.EscapeMarkdownV2(t.Status)
	idStr := utils.EscapeMarkdownV2(t.ID)

	msg := fmt.Sprintf("%s *%s*\n\n🔹 *Пріоритет:* %s %s\n🔹 *Статус:* %s %s",
		priorityIcon, title,
		priorityIcon, prio,
		statusIcon, status)

	if t.Description != "" {
		msg += fmt.Sprintf("\n\n📝 *Опис:* %s", utils.EscapeMarkdownV2(t.Description))
	}

	if t.Deadline != nil {
		dateStr := utils.EscapeMarkdownV2(t.Deadline.Format("02.01.2006"))
		msg += fmt.Sprintf("\n\n📅 *Дедлайн:* %s", dateStr)
	}

	msg += "\n\n_ID: `" + idStr + "`_"
	msg += "\n\n💡 _Щоб змінити назву, натисніть кнопку «Редагувати» та надішліть новий текст у відповідь\\._"

	menu := &telebot.ReplyMarkup{}
	var rows []telebot.Row

	if t.Status != "done" {
		rows = append(rows, menu.Row(menu.Data("✅ Виконати", "task_done", t.ID)))
	}

	rows = append(rows, menu.Row(menu.Data("✏️ Редагувати назву", "task_edit", t.ID)))
	rows = append(rows, menu.Row(menu.Data("🗑️ Видалити", "task_delete", t.ID)))
	rows = append(rows, menu.Row(menu.Data("⬅️ Назад", "task_list"), telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}))

	menu.Inline(rows...)

	err = ctx.Edit(msg, telebot.ModeMarkdownV2, menu)
	if err != nil {
		h.logger.Error("Edit failed in HandleViewTask, falling back to Send", slog.String("error", err.Error()))
		return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
	}
	return nil
}

func (h *TaskHandler) HandleDeleteTaskCallback(ctx telebot.Context) error {
	defer func() { _ = ctx.Respond() }()
	taskID := ctx.Data()

	err := h.service.DeleteTask(context.Background(), taskID)
	if err != nil {
		return ctx.Respond(&telebot.CallbackResponse{Text: "Помилка: " + err.Error()})
	}

	menu := &telebot.ReplyMarkup{}
	menu.Inline(menu.Row(menu.Data("⬅️ Назад до списку", "task_list"), telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}))

	return ctx.Edit("🗑️ *Задачу видалено\\.*", telebot.ModeMarkdownV2, menu)
}

func (h *TaskHandler) HandleEditTaskCallback(ctx telebot.Context) error {
	defer func() { _ = ctx.Respond() }()
	taskID := ctx.Data()

	msg := fmt.Sprintf("✏️ *Редагування назви задачі*\n\nНадішліть нову назву у відповідь \\(Reply\\) на це повідомлення\\.\n\n_ID: %s_",
		utils.EscapeMarkdownV2(taskID))

	return ctx.Send(msg, telebot.ModeMarkdownV2, telebot.ForceReply)
}
