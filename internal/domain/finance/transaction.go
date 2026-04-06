package finance

import (
	"fmt"
	"time"
)

// TransactionID представляє унікальний ідентифікатор транзакції
type TransactionID string

// TransactionType представляє тип транзакції (витрата або дохід)
type TransactionType string

const (
	Expense TransactionType = "expense"
	Income  TransactionType = "income"
)

// Transaction представляє грошову операцію
type Transaction struct {
	id          TransactionID
	userID      string
	amount      float64
	category    string
	transactionType TransactionType
	description string
	date        time.Time
	createdAt   time.Time
}

// NewTransaction створює нову транзакцію з валідацією
func NewTransaction(id TransactionID, userID string, amount float64, category string, tType TransactionType, date time.Time) (*Transaction, error) {
	if id == "" {
		return nil, fmt.Errorf("transaction ID cannot be empty")
	}
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	if category == "" {
		return nil, fmt.Errorf("category cannot be empty")
	}
	if tType != Expense && tType != Income {
		return nil, fmt.Errorf("invalid transaction type: %s", tType)
	}

	return &Transaction{
		id:              id,
		userID:          userID,
		amount:          amount,
		category:        category,
		transactionType: tType,
		date:            date,
		createdAt:       time.Now(),
	}, nil
}

// Getters
func (t *Transaction) ID() TransactionID           { return t.id }
func (t *Transaction) UserID() string              { return t.userID }
func (t *Transaction) Amount() float64             { return t.amount }
func (t *Transaction) Category() string            { return t.category }
func (t *Transaction) Type() TransactionType       { return t.transactionType }
func (t *Transaction) Description() string         { return t.description }
func (t *Transaction) Date() time.Time             { return t.date }
func (t *Transaction) CreatedAt() time.Time        { return t.createdAt }

// SetDescription встановлює опис для транзакції
func (t *Transaction) SetDescription(desc string) {
	t.description = desc
}
