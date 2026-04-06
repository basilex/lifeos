package reminder

import (
	"testing"
	"time"
)

func TestNewReminder(t *testing.T) {
	future := time.Now().Add(time.Hour)

	tests := []struct {
		name     string
		id       ReminderID
		userID   string
		message  string
		remindAt time.Time
		freq     Frequency
		wantErr  bool
	}{
		{"valid once", "r1", "u1", "Meeting", future, Once, false},
		{"valid daily", "r2", "u1", "Exercise", future, Daily, false},
		{"valid weekly", "r3", "u1", "Review", future, Weekly, false},
		{"empty id", "", "u1", "Meeting", future, Once, true},
		{"empty user id", "r1", "", "Meeting", future, Once, true},
		{"empty message", "r1", "u1", "", future, Once, true},
		{"invalid frequency", "r1", "u1", "Meeting", future, Frequency("invalid"), true},
		{"past time for once", "r1", "u1", "Meeting", time.Now().Add(-time.Hour), Once, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewReminder(tt.id, tt.userID, tt.message, tt.remindAt, tt.freq)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewReminder() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.ID() != tt.id {
					t.Errorf("ID() = %v, want %v", got.ID(), tt.id)
				}
				if got.UserID() != tt.userID {
					t.Errorf("UserID() = %v, want %v", got.UserID(), tt.userID)
				}
				if got.Message() != tt.message {
					t.Errorf("Message() = %v, want %v", got.Message(), tt.message)
				}
				if got.Frequency() != tt.freq {
					t.Errorf("Frequency() = %v, want %v", got.Frequency(), tt.freq)
				}
				if !got.IsActive() {
					t.Error("New reminder should be active")
				}
			}
		})
	}
}

func TestRestoreReminder(t *testing.T) {
	now := time.Now()
	r := RestoreReminder("r1", "u1", "Test", now, Daily, false, now)

	if r.ID() != "r1" {
		t.Errorf("ID() = %v, want r1", r.ID())
	}
	if r.UserID() != "u1" {
		t.Errorf("UserID() = %v, want u1", r.UserID())
	}
	if r.Message() != "Test" {
		t.Errorf("Message() = %v, want Test", r.Message())
	}
	if r.IsActive() {
		t.Error("Restored reminder should be inactive")
	}
	if r.Frequency() != Daily {
		t.Errorf("Frequency() = %v, want Daily", r.Frequency())
	}
}

func TestReminder_Deactivate(t *testing.T) {
	future := time.Now().Add(time.Hour)
	r, _ := NewReminder("r1", "u1", "Test", future, Once)

	if !r.IsActive() {
		t.Fatal("Reminder should be active initially")
	}

	r.Deactivate()
	if r.IsActive() {
		t.Error("Reminder should be inactive after Deactivate()")
	}
}

func TestReminder_NextOccurrence_Once(t *testing.T) {
	future := time.Now().Add(time.Hour)
	r, _ := NewReminder("r1", "u1", "Test", future, Once)

	r.NextOccurrence()
	if r.IsActive() {
		t.Error("Once reminder should be inactive after NextOccurrence()")
	}
}

func TestReminder_NextOccurrence_Daily(t *testing.T) {
	future := time.Now().Add(time.Hour)
	r, _ := NewReminder("r1", "u1", "Test", future, Daily)

	originalTime := r.RemindAt()
	r.NextOccurrence()

	expected := originalTime.AddDate(0, 0, 1)
	if !r.RemindAt().Equal(expected) {
		t.Errorf("RemindAt() = %v, want %v", r.RemindAt(), expected)
	}
	if !r.IsActive() {
		t.Error("Daily reminder should remain active")
	}
}

func TestReminder_NextOccurrence_Weekly(t *testing.T) {
	future := time.Now().Add(time.Hour)
	r, _ := NewReminder("r1", "u1", "Test", future, Weekly)

	originalTime := r.RemindAt()
	r.NextOccurrence()

	expected := originalTime.AddDate(0, 0, 7)
	if !r.RemindAt().Equal(expected) {
		t.Errorf("RemindAt() = %v, want %v", r.RemindAt(), expected)
	}
	if !r.IsActive() {
		t.Error("Weekly reminder should remain active")
	}
}

func TestFrequency_Constants(t *testing.T) {
	if Once != "once" {
		t.Errorf("Once = %v, want 'once'", Once)
	}
	if Daily != "daily" {
		t.Errorf("Daily = %v, want 'daily'", Daily)
	}
	if Weekly != "weekly" {
		t.Errorf("Weekly = %v, want 'weekly'", Weekly)
	}
}

func TestReminder_Getters(t *testing.T) {
	future := time.Now().Add(time.Hour)
	created := time.Now()
	r := RestoreReminder("r1", "u1", "Test msg", future, Daily, true, created)

	if r.ID() != "r1" {
		t.Errorf("ID() = %v, want r1", r.ID())
	}
	if r.UserID() != "u1" {
		t.Errorf("UserID() = %v, want u1", r.UserID())
	}
	if r.Message() != "Test msg" {
		t.Errorf("Message() = %v, want 'Test msg'", r.Message())
	}
	if !r.RemindAt().Equal(future) {
		t.Errorf("RemindAt() mismatch")
	}
	if r.Frequency() != Daily {
		t.Errorf("Frequency() = %v, want Daily", r.Frequency())
	}
	if !r.IsActive() {
		t.Error("IsActive() should be true")
	}
	if !r.CreatedAt().Equal(created) {
		t.Errorf("CreatedAt() mismatch")
	}
}
