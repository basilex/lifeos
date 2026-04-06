package finance

import (
	"testing"
	"time"
)

func TestNewTransaction(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		id      TransactionID
		userID  string
		amount  float64
		cat     string
		tType   TransactionType
		wantErr bool
	}{
		{"valid expense", "t1", "u1", 100.0, "food", Expense, false},
		{"valid income", "t2", "u1", 500.0, "salary", Income, false},
		{"empty id", "", "u1", 100.0, "food", Expense, true},
		{"empty user id", "t1", "", 100.0, "food", Expense, true},
		{"zero amount", "t1", "u1", 0, "food", Expense, true},
		{"negative amount", "t1", "u1", -50.0, "food", Expense, true},
		{"empty category", "t1", "u1", 100.0, "", Expense, true},
		{"invalid type", "t1", "u1", 100.0, "food", TransactionType("invalid"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTransaction(tt.id, tt.userID, tt.amount, tt.cat, tt.tType, now)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTransaction() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.ID() != tt.id {
					t.Errorf("ID() = %v, want %v", got.ID(), tt.id)
				}
				if got.UserID() != tt.userID {
					t.Errorf("UserID() = %v, want %v", got.UserID(), tt.userID)
				}
				if got.Amount() != tt.amount {
					t.Errorf("Amount() = %v, want %v", got.Amount(), tt.amount)
				}
				if got.Category() != tt.cat {
					t.Errorf("Category() = %v, want %v", got.Category(), tt.cat)
				}
				if got.Type() != tt.tType {
					t.Errorf("Type() = %v, want %v", got.Type(), tt.tType)
				}
				if got.Description() != "" {
					t.Error("Description should be empty initially")
				}
			}
		})
	}
}

func TestTransaction_SetDescription(t *testing.T) {
	now := time.Now()
	txn, _ := NewTransaction("t1", "u1", 100.0, "food", Expense, now)

	txn.SetDescription("Lunch at restaurant")
	if txn.Description() != "Lunch at restaurant" {
		t.Errorf("Description() = %v, want 'Lunch at restaurant'", txn.Description())
	}

	txn.SetDescription("")
	if txn.Description() != "" {
		t.Errorf("Description() = %v, want empty", txn.Description())
	}
}

func TestTransaction_Getters(t *testing.T) {
	now := time.Now()
	txn, _ := NewTransaction("t1", "u1", 100.0, "food", Expense, now)

	if txn.ID() != "t1" {
		t.Errorf("ID() = %v, want t1", txn.ID())
	}
	if txn.UserID() != "u1" {
		t.Errorf("UserID() = %v, want u1", txn.UserID())
	}
	if txn.Amount() != 100.0 {
		t.Errorf("Amount() = %v, want 100.0", txn.Amount())
	}
	if txn.Category() != "food" {
		t.Errorf("Category() = %v, want food", txn.Category())
	}
	if txn.Type() != Expense {
		t.Errorf("Type() = %v, want Expense", txn.Type())
	}
	if !txn.Date().Equal(now) {
		t.Errorf("Date() = %v, want %v", txn.Date(), now)
	}
	if txn.CreatedAt().IsZero() {
		t.Error("CreatedAt() should not be zero")
	}
}

func TestTransactionType_Constants(t *testing.T) {
	if Expense != "expense" {
		t.Errorf("Expense = %v, want 'expense'", Expense)
	}
	if Income != "income" {
		t.Errorf("Income = %v, want 'income'", Income)
	}
}
