package habit

import (
	"context"
	"fmt"
	"time"
)

type HabitID string

// Streak представляє серію виконань звички
type Streak struct {
	Current int
	Max     int
}

// Habit представляє сутність звички
type Habit struct {
	id          HabitID
	userID      string
	title       string
	description string
	streak      Streak
	lastCheckIn *time.Time
	createdAt   time.Time
}

func NewHabit(id HabitID, userID, title string) (*Habit, error) {
	if id == "" {
		return nil, fmt.Errorf("habit ID cannot be empty")
	}
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if title == "" {
		return nil, fmt.Errorf("title cannot be empty")
	}

	return &Habit{
		id:        id,
		userID:    userID,
		title:     title,
		streak:    Streak{Current: 0, Max: 0},
		createdAt: time.Now(),
	}, nil
}

// Getters
func (h *Habit) ID() HabitID             { return h.id }
func (h *Habit) UserID() string          { return h.userID }
func (h *Habit) Title() string           { return h.title }
func (h *Habit) Description() string     { return h.description }
func (h *Habit) Streak() Streak          { return h.streak }
func (h *Habit) LastCheckIn() *time.Time { return h.lastCheckIn }

// MarkDone відмічає виконання звички та оновлює серію
func (h *Habit) MarkDone() {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if h.lastCheckIn != nil {
		lastDate := time.Date(h.lastCheckIn.Year(), h.lastCheckIn.Month(), h.lastCheckIn.Day(), 0, 0, 0, 0, h.lastCheckIn.Location())

		if lastDate.Equal(today) {
			return // Вже відмічено сьогодні
		}

		yesterday := today.AddDate(0, 0, -1)
		if lastDate.Equal(yesterday) {
			h.streak.Current++
		} else {
			h.streak.Current = 1
		}
	} else {
		h.streak.Current = 1
	}

	if h.streak.Current > h.streak.Max {
		h.streak.Max = h.streak.Current
	}

	h.lastCheckIn = &now
}

// RestoreStreak відновлює стан звички з бази даних
func (h *Habit) RestoreStreak(current, max int, lastCheckIn *time.Time) {
	h.streak = Streak{Current: current, Max: max}
	h.lastCheckIn = lastCheckIn
}

func (h *Habit) SetTitle(title string) {
	h.title = title
}

func (h *Habit) SetDescription(desc string) {
	h.description = desc
}

// Repository інтерфейс для звичок
type Repository interface {
	Save(ctx context.Context, h *Habit) error
	FindByID(ctx context.Context, id HabitID) (*Habit, error)
	FindByUserID(ctx context.Context, userID string) ([]*Habit, error)
	Delete(ctx context.Context, id HabitID) error
}
