package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/task"
	"github.com/jmoiron/sqlx"
)

type taskRow struct {
	ID          string         `db:"id"`
	UserID      string         `db:"user_id"`
	Title       string         `db:"title"`
	Description sql.NullString `db:"description"`
	Priority    string         `db:"priority"`
	Status      string         `db:"status"`
	Deadline    sql.NullTime   `db:"deadline"`
	IsRecurring int            `db:"is_recurring"`
	Recurrence  sql.NullString `db:"recurrence"`
	CompletedAt sql.NullTime   `db:"completed_at"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at"`
}

type taskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) task.Repository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Save(ctx context.Context, t *task.Task) error {
	query := `
		INSERT INTO tasks (id, user_id, title, description, priority, status, deadline, is_recurring, recurrence, completed_at, created_at, updated_at)
		VALUES (:id, :user_id, :title, :description, :priority, :status, :deadline, :is_recurring, :recurrence, :completed_at, :created_at, :updated_at)
		ON CONFLICT(id) DO UPDATE SET
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			priority = EXCLUDED.priority,
			status = EXCLUDED.status,
			deadline = EXCLUDED.deadline,
			is_recurring = EXCLUDED.is_recurring,
			recurrence = EXCLUDED.recurrence,
			completed_at = EXCLUDED.completed_at,
			updated_at = EXCLUDED.updated_at
	`
	row := taskRow{
		ID:        string(t.ID()),
		UserID:    t.UserID(),
		Title:     t.Title(),
		Priority:  string(t.Priority()),
		Status:    string(t.Status()),
		CreatedAt: t.CreatedAt(),
		UpdatedAt: t.UpdatedAt(),
	}
	if t.Description() != "" {
		row.Description = sql.NullString{String: t.Description(), Valid: true}
	}
	if t.Deadline() != nil {
		row.Deadline = sql.NullTime{Time: *t.Deadline(), Valid: true}
	}

	_, err := r.db.NamedExecContext(ctx, query, row)
	if err != nil {
		return fmt.Errorf("sqlite.SaveTask: %w", err)
	}
	return nil
}

func (r *taskRepository) FindByID(ctx context.Context, id task.TaskID) (*task.Task, error) {
	var row taskRow
	err := r.db.GetContext(ctx, &row, "SELECT * FROM tasks WHERE id = ?", string(id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindTaskByID: %w", err)
	}
	return r.toDomain(&row)
}

func (r *taskRepository) FindByUserID(ctx context.Context, userID string) ([]*task.Task, error) {
	var rows []taskRow
	err := r.db.SelectContext(ctx, &rows, "SELECT * FROM tasks WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindTasksByUserID: %w", err)
	}

	tasks := make([]*task.Task, len(rows))
	for i, row := range rows {
		t, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		tasks[i] = t
	}
	return tasks, nil
}

func (r *taskRepository) Delete(ctx context.Context, id task.TaskID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = ?", string(id))
	if err != nil {
		return fmt.Errorf("sqlite.DeleteTask: %w", err)
	}
	return nil
}

func (r *taskRepository) toDomain(row *taskRow) (*task.Task, error) {
	priority, _ := task.NewPriority(row.Priority)
	t, err := task.NewTask(task.TaskID(row.ID), row.UserID, row.Title, priority)
	if err != nil {
		return nil, err
	}

	t.SetStatus(task.Status(row.Status))
	if row.Description.Valid {
		t.SetDescription(row.Description.String)
	}
	if row.Deadline.Valid {
		t.SetDeadline(row.Deadline.Time)
	}

	return t, nil
}
