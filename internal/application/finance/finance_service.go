package finance

import (
	"context"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/finance"
)

// AddTransactionCommand представляє дані для створення транзакції
type AddTransactionCommand struct {
	UserID      string
	Amount      float64
	Category    string
	Type        string // "expense" або "income"
	Description string
	Date        time.Time
}

// TransactionDTO представляє дані транзакції для повернення
type TransactionDTO struct {
	ID          string
	Amount      float64
	Category    string
	Type        string
	Description string
	Date        time.Time
}

// FinanceStatsDTO представляє статистику за місяць
type FinanceStatsDTO struct {
	TotalIncome  float64
	TotalExpense float64
	Balance      float64
}

type FinanceService interface {
	AddTransaction(ctx context.Context, cmd AddTransactionCommand) (*TransactionDTO, error)
	GetMonthlyStats(ctx context.Context, userID string, month time.Month, year int) (*FinanceStatsDTO, error)
	ListRecentTransactions(ctx context.Context, userID string, limit int) ([]*TransactionDTO, error)
	DeleteTransaction(ctx context.Context, id string) error
}

type financeService struct {
	repo finance.Repository
}

func NewFinanceService(repo finance.Repository) FinanceService {
	return &financeService{repo: repo}
}

func (s *financeService) AddTransaction(ctx context.Context, cmd AddTransactionCommand) (*TransactionDTO, error) {
	tType := finance.Expense
	if cmd.Type == "income" {
		tType = finance.Income
	}

	id := fmt.Sprintf("tr_%d", time.Now().UnixNano())
	t, err := finance.NewTransaction(finance.TransactionID(id), cmd.UserID, cmd.Amount, cmd.Category, tType, cmd.Date)
	if err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	if cmd.Description != "" {
		t.SetDescription(cmd.Description)
	}

	if err := s.repo.Save(ctx, t); err != nil {
		return nil, fmt.Errorf("save transaction: %w", err)
	}

	return &TransactionDTO{
		ID:          string(t.ID()),
		Amount:      t.Amount(),
		Category:    t.Category(),
		Type:        string(t.Type()),
		Description: t.Description(),
		Date:        t.Date(),
	}, nil
}

func (s *financeService) GetMonthlyStats(ctx context.Context, userID string, month time.Month, year int) (*FinanceStatsDTO, error) {
	from := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0).Add(-time.Nanosecond)

	transactions, err := s.repo.FindByUserID(ctx, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("find transactions: %w", err)
	}

	stats := &FinanceStatsDTO{}
	for _, t := range transactions {
		if t.Type() == finance.Income {
			stats.TotalIncome += t.Amount()
		} else {
			stats.TotalExpense += t.Amount()
		}
	}
	stats.Balance = stats.TotalIncome - stats.TotalExpense

	return stats, nil
}

func (s *financeService) ListRecentTransactions(ctx context.Context, userID string, limit int) ([]*TransactionDTO, error) {
	// FindByUserID doesn't support limit yet, so we'll fetch all from a large enough range
	// but better update the repo. For now, let's assume we want last 30 days.
	from := time.Now().AddDate(0, 0, -30)
	to := time.Now()
	
	transactions, err := s.repo.FindByUserID(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}

	// Simple limit
	count := len(transactions)
	if count > limit {
		count = limit
	}

	dtos := make([]*TransactionDTO, count)
	for i := 0; i < count; i++ {
		t := transactions[i]
		dtos[i] = &TransactionDTO{
			ID:          string(t.ID()),
			Amount:      t.Amount(),
			Category:    t.Category(),
			Type:        string(t.Type()),
			Description: t.Description(),
			Date:        t.Date(),
		}
	}
	return dtos, nil
}

func (s *financeService) DeleteTransaction(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, finance.TransactionID(id))
}
