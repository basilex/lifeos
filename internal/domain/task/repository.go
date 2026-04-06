package task

import (
	"context"
)

type Repository interface {
	Save(ctx context.Context, t *Task) error
	FindByID(ctx context.Context, id TaskID) (*Task, error)
	FindByUserID(ctx context.Context, userID string) ([]*Task, error)
	Delete(ctx context.Context, id TaskID) error
}
