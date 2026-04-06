package finance

import (
	"context"
	"time"
)

// Repository визначає інтерфейс для збереження транзакцій
type Repository interface {
	Save(ctx context.Context, t *Transaction) error
	FindByID(ctx context.Context, id TransactionID) (*Transaction, error)
	FindByUserID(ctx context.Context, userID string, from, to time.Time) ([]*Transaction, error)
	GetBalance(ctx context.Context, userID string) (float64, error)
	Delete(ctx context.Context, id TransactionID) error
}
