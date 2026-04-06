package reminder

import (
	"fmt"
	"time"
)

// ReminderID представляє унікальний ідентифікатор нагадування
type ReminderID string

// Frequency представляє частоту нагадування
type Frequency string

const (
	Once   Frequency = "once"
	Daily  Frequency = "daily"
	Weekly Frequency = "weekly"
)

// Reminder представляє сутність нагадування
type Reminder struct {
	id        ReminderID
	userID    string
	message   string
	remindAt  time.Time
	frequency Frequency
	isActive  bool
	createdAt time.Time
}

// NewReminder створює нове нагадування з валідацією
func NewReminder(id ReminderID, userID, message string, remindAt time.Time, freq Frequency) (*Reminder, error) {
	if id == "" {
		return nil, fmt.Errorf("reminder ID cannot be empty")
	}
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if message == "" {
		return nil, fmt.Errorf("message cannot be empty")
	}
	if freq != Once && freq != Daily && freq != Weekly {
		return nil, fmt.Errorf("invalid frequency: %s", freq)
	}
	if remindAt.Before(time.Now()) && freq == Once {
		return nil, fmt.Errorf("remind_at cannot be in the past for once-off reminders")
	}

	return &Reminder{
		id:        id,
		userID:    userID,
		message:   message,
		remindAt:  remindAt,
		frequency: freq,
		isActive:  true,
		createdAt: time.Now(),
	}, nil
}

// RestoreReminder відновлює нагадування з бази даних (без валідації часу)
func RestoreReminder(id ReminderID, userID, message string, remindAt time.Time, freq Frequency, isActive bool, createdAt time.Time) *Reminder {
	return &Reminder{
		id:        id,
		userID:    userID,
		message:   message,
		remindAt:  remindAt,
		frequency: freq,
		isActive:  isActive,
		createdAt: createdAt,
	}
}

// Getters
func (r *Reminder) ID() ReminderID       { return r.id }
func (r *Reminder) UserID() string       { return r.userID }
func (r *Reminder) Message() string      { return r.message }
func (r *Reminder) RemindAt() time.Time  { return r.remindAt }
func (r *Reminder) Frequency() Frequency { return r.frequency }
func (r *Reminder) IsActive() bool       { return r.isActive }
func (r *Reminder) CreatedAt() time.Time { return r.createdAt }

// Deactivate деактивує нагадування
func (r *Reminder) Deactivate() {
	r.isActive = false
}

// NextOccurrence розраховує наступний час нагадування (для повторюваних)
func (r *Reminder) NextOccurrence() {
	switch r.frequency {
	case Daily:
		r.remindAt = r.remindAt.AddDate(0, 0, 1)
	case Weekly:
		r.remindAt = r.remindAt.AddDate(0, 0, 7)
	case Once:
		r.isActive = false
	}
}
