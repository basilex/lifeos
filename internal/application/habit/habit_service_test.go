package habit

import (
	"context"
	"testing"

	"github.com/basilex/lifeos/internal/domain/habit"
)

type mockHabitRepo struct {
	saved        []*habit.Habit
	deleted      []habit.HabitID
	findByID     *habit.Habit
	findByUserID []*habit.Habit
	findErr      error
	deleteErr    error
}

func (m *mockHabitRepo) Save(ctx context.Context, h *habit.Habit) error {
	m.saved = append(m.saved, h)
	return nil
}

func (m *mockHabitRepo) FindByID(ctx context.Context, id habit.HabitID) (*habit.Habit, error) {
	return m.findByID, m.findErr
}

func (m *mockHabitRepo) FindByUserID(ctx context.Context, userID string) ([]*habit.Habit, error) {
	return m.findByUserID, m.findErr
}

func (m *mockHabitRepo) Delete(ctx context.Context, id habit.HabitID) error {
	m.deleted = append(m.deleted, id)
	return m.deleteErr
}

func TestHabitService_CreateHabit(t *testing.T) {
	repo := &mockHabitRepo{}
	svc := NewHabitService(repo)

	cmd := CreateHabitCommand{
		UserID: "u1",
		Title:  "Exercise",
	}

	result, err := svc.CreateHabit(context.Background(), cmd)
	if err != nil {
		t.Fatalf("CreateHabit() error = %v", err)
	}

	if result.Title != "Exercise" {
		t.Errorf("Result title = %v, want 'Exercise'", result.Title)
	}
	if result.CurrentStreak != 0 {
		t.Errorf("CurrentStreak = %v, want 0", result.CurrentStreak)
	}
	if len(repo.saved) != 1 {
		t.Error("Save not called")
	}
}

func TestHabitService_CreateHabit_EmptyTitle(t *testing.T) {
	repo := &mockHabitRepo{}
	svc := NewHabitService(repo)

	cmd := CreateHabitCommand{
		UserID: "u1",
		Title:  "",
	}

	_, err := svc.CreateHabit(context.Background(), cmd)
	if err == nil {
		t.Error("CreateHabit() with empty title should fail")
	}
}

func TestHabitService_GetHabitByID(t *testing.T) {
	h, _ := habit.NewHabit("h1", "u1", "Exercise")
	repo := &mockHabitRepo{
		findByID: h,
	}
	svc := NewHabitService(repo)

	result, err := svc.GetHabitByID(context.Background(), "h1")
	if err != nil {
		t.Fatalf("GetHabitByID() error = %v", err)
	}

	if result == nil {
		t.Fatal("Result should not be nil")
	}
	if result.Title != "Exercise" {
		t.Errorf("Result title = %v, want 'Exercise'", result.Title)
	}
}

func TestHabitService_GetHabitByID_NotFound(t *testing.T) {
	repo := &mockHabitRepo{
		findByID: nil,
	}
	svc := NewHabitService(repo)

	result, err := svc.GetHabitByID(context.Background(), "h1")
	if err != nil {
		t.Fatalf("GetHabitByID() error = %v", err)
	}

	if result != nil {
		t.Error("Result should be nil for not found habit")
	}
}

func TestHabitService_UpdateHabit(t *testing.T) {
	h, _ := habit.NewHabit("h1", "u1", "Old Title")
	repo := &mockHabitRepo{
		findByID: h,
	}
	svc := NewHabitService(repo)

	err := svc.UpdateHabit(context.Background(), "h1", "New Title")
	if err != nil {
		t.Fatalf("UpdateHabit() error = %v", err)
	}

	if h.Title() != "New Title" {
		t.Errorf("Habit title = %v, want 'New Title'", h.Title())
	}
}

func TestHabitService_UpdateHabit_NotFound(t *testing.T) {
	repo := &mockHabitRepo{
		findByID: nil,
	}
	svc := NewHabitService(repo)

	err := svc.UpdateHabit(context.Background(), "h1", "Title")
	if err == nil {
		t.Error("UpdateHabit() for non-existing habit should fail")
	}
}

func TestHabitService_MarkHabit(t *testing.T) {
	h, _ := habit.NewHabit("h1", "u1", "Exercise")
	repo := &mockHabitRepo{
		findByID: h,
	}
	svc := NewHabitService(repo)

	err := svc.MarkHabit(context.Background(), "h1")
	if err != nil {
		t.Fatalf("MarkHabit() error = %v", err)
	}

	if h.Streak().Current != 1 {
		t.Errorf("Streak.Current = %v, want 1", h.Streak().Current)
	}
}

func TestHabitService_MarkHabit_NotFound(t *testing.T) {
	repo := &mockHabitRepo{
		findByID: nil,
	}
	svc := NewHabitService(repo)

	err := svc.MarkHabit(context.Background(), "h1")
	if err == nil {
		t.Error("MarkHabit() for non-existing habit should fail")
	}
}

func TestHabitService_ListHabits(t *testing.T) {
	h1, _ := habit.NewHabit("h1", "u1", "Exercise")
	h2, _ := habit.NewHabit("h2", "u1", "Reading")
	repo := &mockHabitRepo{
		findByUserID: []*habit.Habit{h1, h2},
	}
	svc := NewHabitService(repo)

	results, err := svc.ListHabits(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListHabits() error = %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 habits, got %v", len(results))
	}
}

func TestHabitService_DeleteHabit(t *testing.T) {
	repo := &mockHabitRepo{}
	svc := NewHabitService(repo)

	err := svc.DeleteHabit(context.Background(), "h1")
	if err != nil {
		t.Fatalf("DeleteHabit() error = %v", err)
	}

	if len(repo.deleted) != 1 {
		t.Error("Delete not called")
	}
}
