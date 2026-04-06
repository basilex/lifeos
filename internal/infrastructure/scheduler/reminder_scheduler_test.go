package scheduler

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/basilex/lifeos/internal/domain/reminder"
)

type mockReminderRepo struct {
	findDue []*reminder.Reminder
	findErr error
	saved   []*reminder.Reminder
	saveErr error
	mu      sync.Mutex
}

func (m *mockReminderRepo) Save(ctx context.Context, r *reminder.Reminder) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saved = append(m.saved, r)
	return m.saveErr
}

func (m *mockReminderRepo) FindByID(ctx context.Context, id reminder.ReminderID) (*reminder.Reminder, error) {
	return nil, nil
}

func (m *mockReminderRepo) FindByUserID(ctx context.Context, userID string) ([]*reminder.Reminder, error) {
	return nil, nil
}

func (m *mockReminderRepo) FindDue(ctx context.Context, now time.Time) ([]*reminder.Reminder, error) {
	return m.findDue, m.findErr
}

func (m *mockReminderRepo) Delete(ctx context.Context, id reminder.ReminderID) error {
	return nil
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestNewReminderScheduler(t *testing.T) {
	repo := &mockReminderRepo{}
	callback := func(ctx context.Context, r *reminder.Reminder) error { return nil }
	logger := newTestLogger()

	s := NewReminderScheduler(repo, callback, logger)

	if s == nil {
		t.Fatal("NewReminderScheduler() returned nil")
	}
	if s.repo != repo {
		t.Error("repo not set correctly")
	}
	if s.timers == nil {
		t.Error("timers map should be initialized")
	}
	if s.stop == nil {
		t.Error("stop channel should be initialized")
	}
}

func TestReminderScheduler_Stop(t *testing.T) {
	repo := &mockReminderRepo{}
	callback := func(ctx context.Context, r *reminder.Reminder) error { return nil }
	s := NewReminderScheduler(repo, callback, newTestLogger())

	s.Stop()

	select {
	case <-s.stop:
	default:
		t.Error("stop channel should be closed after Stop()")
	}
}

func TestReminderScheduler_checkDueReminders_FindsAndSchedules(t *testing.T) {
	repo := &mockReminderRepo{}
	var callbackCalled bool
	var mu sync.Mutex
	callback := func(ctx context.Context, r *reminder.Reminder) error {
		mu.Lock()
		defer mu.Unlock()
		callbackCalled = true
		return nil
	}
	s := NewReminderScheduler(repo, callback, newTestLogger())

	future := time.Now().Add(50 * time.Millisecond)
	r, _ := reminder.NewReminder("r1", "u1", "Test", future, reminder.Once)
	repo.findDue = []*reminder.Reminder{r}

	s.checkDueReminders(context.Background())

	if len(s.timers) != 1 {
		t.Errorf("Expected 1 timer, got %d", len(s.timers))
	}

	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if !callbackCalled {
		t.Error("Callback should have been called")
	}
}

func TestReminderScheduler_checkDueReminders_RepoError(t *testing.T) {
	repo := &mockReminderRepo{
		findErr: os.ErrNotExist,
	}
	s := NewReminderScheduler(repo, nil, newTestLogger())

	s.checkDueReminders(context.Background())

	if len(s.timers) != 0 {
		t.Errorf("Expected 0 timers on error, got %d", len(s.timers))
	}
}

func TestReminderScheduler_checkDueReminders_NoDueReminders(t *testing.T) {
	repo := &mockReminderRepo{
		findDue: []*reminder.Reminder{},
	}
	s := NewReminderScheduler(repo, nil, newTestLogger())

	s.checkDueReminders(context.Background())

	if len(s.timers) != 0 {
		t.Errorf("Expected 0 timers, got %d", len(s.timers))
	}
}

func TestReminderScheduler_schedule_DuplicateIgnored(t *testing.T) {
	repo := &mockReminderRepo{}
	callback := func(ctx context.Context, r *reminder.Reminder) error { return nil }
	s := NewReminderScheduler(repo, callback, newTestLogger())

	future := time.Now().Add(50 * time.Millisecond)
	r, _ := reminder.NewReminder("r1", "u1", "Test", future, reminder.Once)

	s.schedule(context.Background(), r)
	s.schedule(context.Background(), r)

	if len(s.timers) != 1 {
		t.Errorf("Expected 1 timer (duplicate should be ignored), got %d", len(s.timers))
	}
}

func TestReminderScheduler_schedule_PastReminder(t *testing.T) {
	repo := &mockReminderRepo{}
	var mu sync.Mutex
	callCount := 0
	callback := func(ctx context.Context, r *reminder.Reminder) error {
		mu.Lock()
		defer mu.Unlock()
		callCount++
		return nil
	}
	s := NewReminderScheduler(repo, callback, newTestLogger())

	past := time.Now().Add(-time.Hour)
	r := reminder.RestoreReminder("r1", "u1", "Test", past, reminder.Daily, true, time.Now())

	s.schedule(context.Background(), r)

	if len(s.timers) != 1 {
		t.Fatalf("Expected 1 timer, got %d", len(s.timers))
	}

	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if callCount != 1 {
		t.Errorf("Expected 1 callback call, got %d", callCount)
	}
	if len(repo.saved) != 1 {
		t.Errorf("Expected 1 saved reminder, got %d", len(repo.saved))
	}
}

func TestReminderScheduler_schedule_RecurringReminder(t *testing.T) {
	repo := &mockReminderRepo{}
	callback := func(ctx context.Context, r *reminder.Reminder) error { return nil }
	s := NewReminderScheduler(repo, callback, newTestLogger())

	past := time.Now().Add(-time.Hour)
	r := reminder.RestoreReminder("r1", "u1", "Test", past, reminder.Daily, true, time.Now())

	s.schedule(context.Background(), r)

	time.Sleep(150 * time.Millisecond)

	repo.mu.Lock()
	savedCount := len(repo.saved)
	repo.mu.Unlock()

	if savedCount < 1 {
		t.Errorf("Expected at least 1 save for recurring reminder, got %d", savedCount)
	}
}

func TestReminderScheduler_schedule_CallbackError(t *testing.T) {
	repo := &mockReminderRepo{}
	callback := func(ctx context.Context, r *reminder.Reminder) error {
		return os.ErrInvalid
	}
	s := NewReminderScheduler(repo, callback, newTestLogger())

	past := time.Now().Add(-time.Hour)
	r := reminder.RestoreReminder("r1", "u1", "Test", past, reminder.Once, true, time.Now())

	s.schedule(context.Background(), r)

	time.Sleep(100 * time.Millisecond)

	repo.mu.Lock()
	savedCount := len(repo.saved)
	repo.mu.Unlock()

	if savedCount != 1 {
		t.Errorf("Reminder should still be saved even if callback fails, got %d saves", savedCount)
	}
}

func TestReminderScheduler_Start_ContextCancellation(t *testing.T) {
	repo := &mockReminderRepo{}
	callback := func(ctx context.Context, r *reminder.Reminder) error { return nil }
	s := NewReminderScheduler(repo, callback, newTestLogger())

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		s.Start(ctx)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Start() did not return after context cancellation")
	}
}

func TestReminderScheduler_Start_Stop(t *testing.T) {
	repo := &mockReminderRepo{}
	callback := func(ctx context.Context, r *reminder.Reminder) error { return nil }
	s := NewReminderScheduler(repo, callback, newTestLogger())

	ctx := context.Background()

	done := make(chan struct{})
	go func() {
		s.Start(ctx)
		close(done)
	}()

	time.Sleep(50 * time.Millisecond)
	s.Stop()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Start() did not return after Stop()")
	}
}
