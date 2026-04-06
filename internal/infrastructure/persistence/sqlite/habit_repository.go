package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/habit"
	"github.com/jmoiron/sqlx"
)

type habitRow struct {
	ID            string         `db:"id"`
	UserID        string         `db:"user_id"`
	Title         string         `db:"title"`
	Description   sql.NullString `db:"description"`
	CurrentStreak int            `db:"current_streak"`
	MaxStreak     int            `db:"max_streak"`
	LastCheckIn   sql.NullTime   `db:"last_check_in"`
	CreatedAt     time.Time      `db:"created_at"`
}

type habitRepository struct {
	db *sqlx.DB
}

func NewHabitRepository(db *sqlx.DB) habit.Repository {
	return &habitRepository{db: db}
}

func (r *habitRepository) Save(ctx context.Context, h *habit.Habit) error {
	query := `
		INSERT INTO habits (id, user_id, title, description, current_streak, max_streak, last_check_in, created_at)
		VALUES (:id, :user_id, :title, :description, :current_streak, :max_streak, :last_check_in, :created_at)
		ON CONFLICT(id) DO UPDATE SET
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			current_streak = EXCLUDED.current_streak,
			max_streak = EXCLUDED.max_streak,
			last_check_in = EXCLUDED.last_check_in
	`
	row := habitRow{
		ID:            string(h.ID()),
		UserID:        h.UserID(),
		Title:         h.Title(),
		CurrentStreak: h.Streak().Current,
		MaxStreak:     h.Streak().Max,
		CreatedAt:     time.Now(),
	}
	if h.Description() != "" {
		row.Description = sql.NullString{String: h.Description(), Valid: true}
	}
	if h.LastCheckIn() != nil {
		row.LastCheckIn = sql.NullTime{Time: *h.LastCheckIn(), Valid: true}
	}

	_, err := r.db.NamedExecContext(ctx, query, row)
	if err != nil {
		return fmt.Errorf("sqlite.SaveHabit: %w", err)
	}
	return nil
}

func (r *habitRepository) FindByID(ctx context.Context, id habit.HabitID) (*habit.Habit, error) {
	var row habitRow
	err := r.db.GetContext(ctx, &row, "SELECT * FROM habits WHERE id = ?", string(id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindHabitByID: %w", err)
	}
	return r.toDomain(&row)
}

func (r *habitRepository) FindByUserID(ctx context.Context, userID string) ([]*habit.Habit, error) {
	var rows []habitRow
	err := r.db.SelectContext(ctx, &rows, "SELECT * FROM habits WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindHabitsByUserID: %w", err)
	}

	habits := make([]*habit.Habit, len(rows))
	for i, row := range rows {
		h, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		habits[i] = h
	}
	return habits, nil
}

func (r *habitRepository) Delete(ctx context.Context, id habit.HabitID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM habits WHERE id = ?", string(id))
	if err != nil {
		return fmt.Errorf("sqlite.DeleteHabit: %w", err)
	}
	return nil
}

func (r *habitRepository) toDomain(row *habitRow) (*habit.Habit, error) {
	h, err := habit.NewHabit(habit.HabitID(row.ID), row.UserID, row.Title)
	if err != nil {
		return nil, err
	}

	if row.Description.Valid {
		h.SetDescription(row.Description.String)
	}

	var lastCheckIn *time.Time
	if row.LastCheckIn.Valid {
		temp := row.LastCheckIn.Time
		lastCheckIn = &temp
	}

	h.RestoreStreak(row.CurrentStreak, row.MaxStreak, lastCheckIn)
	return h, nil
}
