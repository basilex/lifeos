package reminder

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/basilex/lifeos/internal/domain/reminder"
)

type CreateReminderCommand struct {
	UserID    string
	Message   string
	RemindAt  time.Time
	Frequency string // "once", "daily", "weekly"
}

type ReminderDTO struct {
	ID        string
	Message   string
	RemindAt  time.Time
	Frequency string
}

type ReminderService interface {
	CreateReminder(ctx context.Context, cmd CreateReminderCommand) (*ReminderDTO, error)
	GetReminderByID(ctx context.Context, id string) (*ReminderDTO, error)
	ListReminders(ctx context.Context, userID string) ([]*ReminderDTO, error)
	DeleteReminder(ctx context.Context, id string) error
}

type reminderService struct {
	repo   reminder.Repository
	logger *slog.Logger
}

func NewReminderService(repo reminder.Repository, logger *slog.Logger) ReminderService {
	return &reminderService{repo: repo, logger: logger}
}

func (s *reminderService) CreateReminder(ctx context.Context, cmd CreateReminderCommand) (*ReminderDTO, error) {
	id := fmt.Sprintf("rem_%d", time.Now().UnixNano())
	freq := reminder.Frequency(cmd.Frequency)

	rem, err := reminder.NewReminder(reminder.ReminderID(id), cmd.UserID, cmd.Message, cmd.RemindAt, freq)
	if err != nil {
		return nil, fmt.Errorf("create reminder: %w", err)
	}

	if err := s.repo.Save(ctx, rem); err != nil {
		return nil, fmt.Errorf("save reminder: %w", err)
	}

	return &ReminderDTO{
		ID:        string(rem.ID()),
		Message:   rem.Message(),
		RemindAt:  rem.RemindAt(),
		Frequency: string(rem.Frequency()),
	}, nil
}

func (s *reminderService) GetReminderByID(ctx context.Context, id string) (*ReminderDTO, error) {
	r, err := s.repo.FindByID(ctx, reminder.ReminderID(id))
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, nil
	}
	return &ReminderDTO{
		ID:        string(r.ID()),
		Message:   r.Message(),
		RemindAt:  r.RemindAt(),
		Frequency: string(r.Frequency()),
	}, nil
}

func (s *reminderService) ListReminders(ctx context.Context, userID string) ([]*ReminderDTO, error) {
	reminders, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list reminders: %w", err)
	}

	dtos := make([]*ReminderDTO, len(reminders))
	for i, r := range reminders {
		dtos[i] = &ReminderDTO{
			ID:        string(r.ID()),
			Message:   r.Message(),
			RemindAt:  r.RemindAt(),
			Frequency: string(r.Frequency()),
		}
	}
	return dtos, nil
}

func (s *reminderService) DeleteReminder(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, reminder.ReminderID(id))
}
