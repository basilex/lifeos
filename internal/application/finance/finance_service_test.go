package finance

import (
	"context"
	"testing"
	"time"

	"github.com/basilex/lifeos/internal/domain/finance"
)

type mockFinanceRepo struct {
	saved        []*finance.Transaction
	deleted      []finance.TransactionID
	findByUserID []*finance.Transaction
	findErr      error
	deleteErr    error
}

func (m *mockFinanceRepo) Save(ctx context.Context, t *finance.Transaction) error {
	m.saved = append(m.saved, t)
	return nil
}

func (m *mockFinanceRepo) FindByID(ctx context.Context, id finance.TransactionID) (*finance.Transaction, error) {
	return nil, nil
}

func (m *mockFinanceRepo) FindByUserID(ctx context.Context, userID string, from, to time.Time) ([]*finance.Transaction, error) {
	return m.findByUserID, m.findErr
}

func (m *mockFinanceRepo) GetBalance(ctx context.Context, userID string) (float64, error) {
	return 0, nil
}

func (m *mockFinanceRepo) Delete(ctx context.Context, id finance.TransactionID) error {
	m.deleted = append(m.deleted, id)
	return m.deleteErr
}

func TestFinanceService_AddTransaction_Expense(t *testing.T) {
	repo := &mockFinanceRepo{}
	svc := NewFinanceService(repo)

	cmd := AddTransactionCommand{
		UserID:      "u1",
		Amount:      100.50,
		Category:    "food",
		Type:        "expense",
		Description: "Lunch",
		Date:        time.Now(),
	}

	result, err := svc.AddTransaction(context.Background(), cmd)
	if err != nil {
		t.Fatalf("AddTransaction() error = %v", err)
	}

	if result.Amount != cmd.Amount {
		t.Errorf("Result amount = %v, want %v", result.Amount, cmd.Amount)
	}
	if result.Category != cmd.Category {
		t.Errorf("Result category = %v, want %v", result.Category, cmd.Category)
	}
	if result.Type != "expense" {
		t.Errorf("Result type = %v, want 'expense'", result.Type)
	}
	if result.Description != "Lunch" {
		t.Errorf("Result description = %v, want 'Lunch'", result.Description)
	}
	if len(repo.saved) != 1 {
		t.Errorf("Save not called, saved count = %v", len(repo.saved))
	}
}

func TestFinanceService_AddTransaction_Income(t *testing.T) {
	repo := &mockFinanceRepo{}
	svc := NewFinanceService(repo)

	cmd := AddTransactionCommand{
		UserID:   "u1",
		Amount:   5000,
		Category: "salary",
		Type:     "income",
		Date:     time.Now(),
	}

	result, err := svc.AddTransaction(context.Background(), cmd)
	if err != nil {
		t.Fatalf("AddTransaction() error = %v", err)
	}

	if result.Type != "income" {
		t.Errorf("Result type = %v, want 'income'", result.Type)
	}
}

func TestFinanceService_AddTransaction_InvalidAmount(t *testing.T) {
	repo := &mockFinanceRepo{}
	svc := NewFinanceService(repo)

	cmd := AddTransactionCommand{
		UserID:   "u1",
		Amount:   -100,
		Category: "food",
		Type:     "expense",
		Date:     time.Now(),
	}

	_, err := svc.AddTransaction(context.Background(), cmd)
	if err == nil {
		t.Error("AddTransaction() with negative amount should fail")
	}
}

func TestFinanceService_AddTransaction_EmptyCategory(t *testing.T) {
	repo := &mockFinanceRepo{}
	svc := NewFinanceService(repo)

	cmd := AddTransactionCommand{
		UserID: "u1",
		Amount: 100,
		Date:   time.Now(),
	}

	_, err := svc.AddTransaction(context.Background(), cmd)
	if err == nil {
		t.Error("AddTransaction() with empty category should fail")
	}
}

func TestFinanceService_GetMonthlyStats(t *testing.T) {
	repo := &mockFinanceRepo{
		findByUserID: []*finance.Transaction{
			func() *finance.Transaction {
				t, _ := finance.NewTransaction("t1", "u1", 1000, "salary", finance.Income, time.Now())
				return t
			}(),
			func() *finance.Transaction {
				t, _ := finance.NewTransaction("t2", "u1", 200, "food", finance.Expense, time.Now())
				return t
			}(),
		},
	}
	svc := NewFinanceService(repo)

	stats, err := svc.GetMonthlyStats(context.Background(), "u1", time.Now().Month(), time.Now().Year())
	if err != nil {
		t.Fatalf("GetMonthlyStats() error = %v", err)
	}

	if stats.TotalIncome != 1000 {
		t.Errorf("TotalIncome = %v, want 1000", stats.TotalIncome)
	}
	if stats.TotalExpense != 200 {
		t.Errorf("TotalExpense = %v, want 200", stats.TotalExpense)
	}
	if stats.Balance != 800 {
		t.Errorf("Balance = %v, want 800", stats.Balance)
	}
}

func TestFinanceService_ListRecentTransactions(t *testing.T) {
	repo := &mockFinanceRepo{
		findByUserID: []*finance.Transaction{
			func() *finance.Transaction {
				t, _ := finance.NewTransaction("t1", "u1", 100, "food", finance.Expense, time.Now())
				return t
			}(),
		},
	}
	svc := NewFinanceService(repo)

	txs, err := svc.ListRecentTransactions(context.Background(), "u1", 10)
	if err != nil {
		t.Fatalf("ListRecentTransactions() error = %v", err)
	}

	if len(txs) != 1 {
		t.Fatalf("Expected 1 transaction, got %v", len(txs))
	}
	if txs[0].ID != "t1" {
		t.Errorf("Transaction ID = %v, want t1", txs[0].ID)
	}
}

func TestFinanceService_DeleteTransaction(t *testing.T) {
	repo := &mockFinanceRepo{}
	svc := NewFinanceService(repo)

	err := svc.DeleteTransaction(context.Background(), "t1")
	if err != nil {
		t.Fatalf("DeleteTransaction() error = %v", err)
	}

	if len(repo.deleted) != 1 {
		t.Errorf("Delete not called")
	}
	if string(repo.deleted[0]) != "t1" {
		t.Errorf("Deleted ID = %v, want t1", repo.deleted[0])
	}
}
