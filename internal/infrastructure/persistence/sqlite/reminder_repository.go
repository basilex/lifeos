package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/reminder"
	"github.com/jmoiron/sqlx"
)

type reminderRow struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	Message   string    `db:"message"`
	RemindAt  time.Time `db:"remind_at"`
	Frequency string    `db:"frequency"`
	IsActive  bool      `db:"is_active"`
	CreatedAt time.Time `db:"created_at"`
}

type reminderRepository struct {
	db *sqlx.DB
}

func NewReminderRepository(db *sqlx.DB) reminder.Repository {
	return &reminderRepository{db: db}
}

func (r *reminderRepository) Save(ctx context.Context, rem *reminder.Reminder) error {
	query := `
		INSERT INTO reminders (id, user_id, message, remind_at, frequency, is_active, created_at)
		VALUES (:id, :user_id, :message, :remind_at, :frequency, :is_active, :created_at)
		ON CONFLICT(id) DO UPDATE SET
			remind_at = EXCLUDED.remind_at,
			is_active = EXCLUDED.is_active
	`
	row := reminderRow{
		ID:        string(rem.ID()),
		UserID:    rem.UserID(),
		Message:   rem.Message(),
		RemindAt:  rem.RemindAt(),
		Frequency: string(rem.Frequency()),
		IsActive:  rem.IsActive(),
		CreatedAt: rem.CreatedAt(),
	}

	_, err := r.db.NamedExecContext(ctx, query, row)
	if err != nil {
		return fmt.Errorf("sqlite.SaveReminder: %w", err)
	}
	return nil
}

func (r *reminderRepository) FindByID(ctx context.Context, id reminder.ReminderID) (*reminder.Reminder, error) {
	var row reminderRow
	err := r.db.GetContext(ctx, &row, "SELECT * FROM reminders WHERE id = ?", string(id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindReminderByID: %w", err)
	}
	return r.toDomain(&row)
}

func (r *reminderRepository) FindByUserID(ctx context.Context, userID string) ([]*reminder.Reminder, error) {
	var rows []reminderRow
	err := r.db.SelectContext(ctx, &rows, "SELECT * FROM reminders WHERE user_id = ? ORDER BY remind_at ASC", userID)
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindRemindersByUserID: %w", err)
	}

	reminders := make([]*reminder.Reminder, len(rows))
	for i, row := range rows {
		rem, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		reminders[i] = rem
	}
	return reminders, nil
}

func (r *reminderRepository) FindDue(ctx context.Context, now time.Time) ([]*reminder.Reminder, error) {
	var rows []reminderRow
	query := `SELECT * FROM reminders WHERE is_active = 1 AND remind_at <= ?`
	err := r.db.SelectContext(ctx, &rows, query, now)
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindDueReminders: %w", err)
	}

	reminders := make([]*reminder.Reminder, len(rows))
	for i, row := range rows {
		rem, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		reminders[i] = rem
	}
	return reminders, nil
}

func (r *reminderRepository) Delete(ctx context.Context, id reminder.ReminderID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM reminders WHERE id = ?", string(id))
	if err != nil {
		return fmt.Errorf("sqlite.DeleteReminder: %w", err)
	}
	return nil
}

func (r *reminderRepository) toDomain(row *reminderRow) (*reminder.Reminder, error) {
	rem := reminder.RestoreReminder(
		reminder.ReminderID(row.ID),
		row.UserID,
		row.Message,
		row.RemindAt,
		reminder.Frequency(row.Frequency),
		row.IsActive,
		row.CreatedAt,
	)
	return rem, nil
}
