package task

import (
	"fmt"
	"time"
)

type TaskID string

type Task struct {
	id          TaskID
	userID      string
	title       string
	description string
	priority    Priority
	status      Status
	deadline    *time.Time
	createdAt   time.Time
	updatedAt   time.Time
}

func NewTask(id TaskID, userID, title string, priority Priority) (*Task, error) {
	if id == "" {
		return nil, fmt.Errorf("task ID cannot be empty")
	}
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if title == "" {
		return nil, fmt.Errorf("title cannot be empty")
	}

	now := time.Now()
	return &Task{
		id:        id,
		userID:    userID,
		title:     title,
		priority:  priority,
		status:    Backlog,
		createdAt: now,
		updatedAt: now,
	}, nil
}

// Getters
func (t *Task) ID() TaskID             { return t.id }
func (t *Task) UserID() string          { return t.userID }
func (t *Task) Title() string           { return t.title }
func (t *Task) Description() string     { return t.description }
func (t *Task) Priority() Priority      { return t.priority }
func (t *Task) Status() Status          { return t.status }
func (t *Task) Deadline() *time.Time    { return t.deadline }
func (t *Task) CreatedAt() time.Time    { return t.createdAt }
func (t *Task) UpdatedAt() time.Time    { return t.updatedAt }

// Setters with logic
func (t *Task) SetTitle(title string) {
	t.title = title
	t.updatedAt = time.Now()
}

func (t *Task) SetDescription(desc string) {
	t.description = desc
	t.updatedAt = time.Now()
}

func (t *Task) SetStatus(status Status) {
	t.status = status
	t.updatedAt = time.Now()
}

func (t *Task) SetPriority(priority Priority) {
	t.priority = priority
	t.updatedAt = time.Now()
}

func (t *Task) SetDeadline(deadline time.Time) {
	t.deadline = &deadline
	t.updatedAt = time.Now()
}

func (t *Task) Complete() {
	t.status = Done
	t.updatedAt = time.Now()
}
