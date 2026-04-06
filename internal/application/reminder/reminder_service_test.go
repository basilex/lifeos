package reminder

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/basilex/lifeos/internal/domain/reminder"
)

type mockReminderRepo struct {
	saved        []*reminder.Reminder
	deleted      []reminder.ReminderID
	findByID     *reminder.Reminder
	findByUserID []*reminder.Reminder
	findErr      error
	deleteErr    error
}

func (m *mockReminderRepo) Save(ctx context.Context, r *reminder.Reminder) error {
	m.saved = append(m.saved, r)
	return nil
}

func (m *mockReminderRepo) FindByID(ctx context.Context, id reminder.ReminderID) (*reminder.Reminder, error) {
	return m.findByID, m.findErr
}

func (m *mockReminderRepo) FindByUserID(ctx context.Context, userID string) ([]*reminder.Reminder, error) {
	return m.findByUserID, m.findErr
}

func (m *mockReminderRepo) FindDue(ctx context.Context, now time.Time) ([]*reminder.Reminder, error) {
	return nil, nil
}

func (m *mockReminderRepo) Delete(ctx context.Context, id reminder.ReminderID) error {
	m.deleted = append(m.deleted, id)
	return m.deleteErr
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestReminderService_CreateReminder(t *testing.T) {
	repo := &mockReminderRepo{}
	svc := NewReminderService(repo, newTestLogger())

	cmd := CreateReminderCommand{
		UserID:    "u1",
		Message:   "Meeting at 3pm",
		RemindAt:  time.Now().Add(time.Hour),
		Frequency: "once",
	}

	result, err := svc.CreateReminder(context.Background(), cmd)
	if err != nil {
		t.Fatalf("CreateReminder() error = %v", err)
	}

	if result.Message != "Meeting at 3pm" {
		t.Errorf("Result message = %v, want 'Meeting at 3pm'", result.Message)
	}
	if result.Frequency != "once" {
		t.Errorf("Result frequency = %v, want 'once'", result.Frequency)
	}
	if len(repo.saved) != 1 {
		t.Error("Save not called")
	}
}

func TestReminderService_CreateReminder_InvalidFrequency(t *testing.T) {
	repo := &mockReminderRepo{}
	svc := NewReminderService(repo, newTestLogger())

	cmd := CreateReminderCommand{
		UserID:    "u1",
		Message:   "Test",
		RemindAt:  time.Now().Add(time.Hour),
		Frequency: "invalid",
	}

	_, err := svc.CreateReminder(context.Background(), cmd)
	if err == nil {
		t.Error("CreateReminder() with invalid frequency should fail")
	}
}

func TestReminderService_CreateReminder_EmptyMessage(t *testing.T) {
	repo := &mockReminderRepo{}
	svc := NewReminderService(repo, newTestLogger())

	cmd := CreateReminderCommand{
		UserID:    "u1",
		Message:   "",
		RemindAt:  time.Now().Add(time.Hour),
		Frequency: "once",
	}

	_, err := svc.CreateReminder(context.Background(), cmd)
	if err == nil {
		t.Error("CreateReminder() with empty message should fail")
	}
}

func TestReminderService_GetReminderByID(t *testing.T) {
	future := time.Now().Add(time.Hour)
	r := reminder.RestoreReminder("r1", "u1", "Test", future, reminder.Once, true, time.Now())
	repo := &mockReminderRepo{
		findByID: r,
	}
	svc := NewReminderService(repo, newTestLogger())

	result, err := svc.GetReminderByID(context.Background(), "r1")
	if err != nil {
		t.Fatalf("GetReminderByID() error = %v", err)
	}

	if result == nil {
		t.Fatal("Result should not be nil")
	}
	if result.Message != "Test" {
		t.Errorf("Result message = %v, want 'Test'", result.Message)
	}
}

func TestReminderService_GetReminderByID_NotFound(t *testing.T) {
	repo := &mockReminderRepo{
		findByID: nil,
	}
	svc := NewReminderService(repo, newTestLogger())

	result, err := svc.GetReminderByID(context.Background(), "r1")
	if err != nil {
		t.Fatalf("GetReminderByID() error = %v", err)
	}

	if result != nil {
		t.Error("Result should be nil for not found reminder")
	}
}

func TestReminderService_ListReminders(t *testing.T) {
	future := time.Now().Add(time.Hour)
	r1 := reminder.RestoreReminder("r1", "u1", "Reminder 1", future, reminder.Once, true, time.Now())
	r2 := reminder.RestoreReminder("r2", "u1", "Reminder 2", future, reminder.Daily, true, time.Now())
	repo := &mockReminderRepo{
		findByUserID: []*reminder.Reminder{r1, r2},
	}
	svc := NewReminderService(repo, newTestLogger())

	results, err := svc.ListReminders(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListReminders() error = %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 reminders, got %v", len(results))
	}
}

func TestReminderService_DeleteReminder(t *testing.T) {
	repo := &mockReminderRepo{}
	svc := NewReminderService(repo, newTestLogger())

	err := svc.DeleteReminder(context.Background(), "r1")
	if err != nil {
		t.Fatalf("DeleteReminder() error = %v", err)
	}

	if len(repo.deleted) != 1 {
		t.Error("Delete not called")
	}
}
