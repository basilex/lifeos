package reminder

import (
	"context"
	"time"
)

// Repository визначає інтерфейс для збереження нагадувань
type Repository interface {
	Save(ctx context.Context, r *Reminder) error
	FindByID(ctx context.Context, id ReminderID) (*Reminder, error)
	FindByUserID(ctx context.Context, userID string) ([]*Reminder, error)
	FindDue(ctx context.Context, now time.Time) ([]*Reminder, error)
	Delete(ctx context.Context, id ReminderID) error
}
