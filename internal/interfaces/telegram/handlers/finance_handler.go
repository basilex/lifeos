package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/basilex/lifeos/internal/application/finance"
	"github.com/basilex/lifeos/internal/interfaces/telegram/utils"
	telebot "gopkg.in/telebot.v3"
)

type FinanceHandler struct {
	service finance.FinanceService
	logger  *slog.Logger
}

func NewFinanceHandler(service finance.FinanceService, logger *slog.Logger) *FinanceHandler {
	return &FinanceHandler{service: service, logger: logger}
}

func (h *FinanceHandler) HandleExpense(ctx telebot.Context) error {
	return h.handleAddTransaction(ctx, "expense")
}

func (h *FinanceHandler) HandleIncome(ctx telebot.Context) error {
	return h.handleAddTransaction(ctx, "income")
}

func (h *FinanceHandler) handleAddTransaction(ctx telebot.Context, tType string) error {
	args := ctx.Args()
	if len(args) < 2 {
		cmdName := "expense"
		if tType == "income" {
			cmdName = "income"
		}
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* Недостатньо аргументів\\.\n\n_Приклад: /%s 150\\.50 Кава_", cmdName), telebot.ModeMarkdownV2)
	}

	amount, err := strconv.ParseFloat(args[0], 64)
	if err != nil {
		return ctx.Send("❌ *Помилка:* Сума має бути числом \\(напр\\. 100 або 100\\.50\\)\\.", telebot.ModeMarkdownV2)
	}

	category := args[1]
	description := ""
	if len(args) > 2 {
		description = strings.Join(args[2:], " ")
	}

	userID := fmt.Sprintf("u%d", ctx.Sender().ID)

	cmd := finance.AddTransactionCommand{
		UserID:      userID,
		Amount:      amount,
		Category:    category,
		Type:        tType,
		Description: description,
		Date:        time.Now(),
	}

	result, err := h.service.AddTransaction(context.Background(), cmd)
	if err != nil {
		h.logger.Error("failed to add transaction", slog.String("error", err.Error()))
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	symbol := "🔴"
	action := "Витрату"
	if tType == "income" {
		symbol = "🟢"
		action = "Дохід"
	}

	msg := fmt.Sprintf("%s *%s додано\\!*\n\n💰 *Сума:* `%.2f` грн\n📂 *Категорія:* %s",
		symbol, action, result.Amount, utils.EscapeMarkdownV2(result.Category))

	if result.Description != "" {
		msg += fmt.Sprintf("\n📝 *Опис:* %s", utils.EscapeMarkdownV2(result.Description))
	}

	menu := &telebot.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("🗑️ Видалити транзакцію", "finance_delete", result.ID)),
		menu.Row(telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}),
	)

	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

func (h *FinanceHandler) HandleStats(ctx telebot.Context) error {
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	now := time.Now()

	stats, err := h.service.GetMonthlyStats(context.Background(), userID, now.Month(), now.Year())
	if err != nil {
		return ctx.Send(fmt.Sprintf("❌ *Помилка:* %s", utils.EscapeMarkdownV2(err.Error())), telebot.ModeMarkdownV2)
	}

	balanceSymbol := "⚖️"
	if stats.Balance > 0 {
		balanceSymbol = "💰"
	} else if stats.Balance < 0 {
		balanceSymbol = "📉"
	}

	msg := fmt.Sprintf(
		"📊 *Статистика за %s %d*\n\n"+
			"🟢 *Доходи:*  `%s` грн\n"+
			"🔴 *Витрати:* `%s` грн\n\n"+
			"%s *Баланс:*  `%s%s` грн",
		utils.EscapeMarkdownV2(now.Month().String()), now.Year(),
		utils.EscapeMarkdownV2(fmt.Sprintf("%.2f", stats.TotalIncome)),
		utils.EscapeMarkdownV2(fmt.Sprintf("%.2f", stats.TotalExpense)),
		balanceSymbol,
		func() string {
			if stats.Balance > 0 {
				return "\\+"
			}
			return ""
		}(),
		utils.EscapeMarkdownV2(fmt.Sprintf("%.2f", stats.Balance)),
	)

	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}
	btnExpense := menu.Text("🔴 Додати витрату")
	btnIncome := menu.Text("🟢 Додати дохід")
	btnRecent := menu.Text("📜 Останні транзакції")
	btnMainMenu := menu.Text("🏠 Головне меню")
	menu.Reply(
		menu.Row(btnExpense, btnIncome),
		menu.Row(btnRecent, btnMainMenu),
	)

	return ctx.Send(msg, telebot.ModeMarkdownV2, menu)
}

func (h *FinanceHandler) HandleListTransactions(ctx telebot.Context) error {
	userID := fmt.Sprintf("u%d", ctx.Sender().ID)
	transactions, err := h.service.ListRecentTransactions(context.Background(), userID, 10)
	if err != nil {
		return ctx.Send("❌ *Помилка:* "+utils.EscapeMarkdownV2(err.Error()), telebot.ModeMarkdownV2)
	}

	if len(transactions) == 0 {
		return ctx.Send("📜 *Транзакцій не знайдено\\.*", telebot.ModeMarkdownV2)
	}

	var msg strings.Builder
	msg.WriteString("📜 *Останні 10 транзакцій:*\n\n")

	menu := &telebot.ReplyMarkup{}
	var rows []telebot.Row

	for _, t := range transactions {
		symbol := "🔴"
		if t.Type == "income" {
			symbol = "🟢"
		}

		fmt.Fprintf(&msg, "%s `%s` — *%s* грн \\(%s\\)\n",
			symbol,
			utils.EscapeMarkdownV2(t.Date.Format("02.01")),
			utils.EscapeMarkdownV2(fmt.Sprintf("%.2f", t.Amount)),
			utils.EscapeMarkdownV2(t.Category))

		// Кнопка видалення для кожної транзакції
		btnLabel := fmt.Sprintf("🗑️ Видалити %.0f грн", t.Amount)
		rows = append(rows, menu.Row(menu.Data(btnLabel, "finance_delete", t.ID)))
	}

	btnMain := telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}
	rows = append(rows, menu.Row(btnMain))
	menu.Inline(rows...)

	return ctx.Send(msg.String(), telebot.ModeMarkdownV2, menu)
}

func (h *FinanceHandler) HandleDeleteTransactionCallback(ctx telebot.Context) error {
	defer func() { _ = ctx.Respond() }()
	transactionID := ctx.Data()

	err := h.service.DeleteTransaction(context.Background(), transactionID)
	if err != nil {
		return ctx.Respond(&telebot.CallbackResponse{Text: "Помилка: " + err.Error()})
	}

	menu := &telebot.ReplyMarkup{}
	menu.Inline(menu.Row(telebot.Btn{Unique: "main_menu", Text: "🏠 Головне меню"}))

	return ctx.Edit("🗑️ *Транзакцію видалено\\.*", telebot.ModeMarkdownV2, menu)
}
