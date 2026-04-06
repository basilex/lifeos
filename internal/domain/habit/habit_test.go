package habit

import (
	"testing"
	"time"
)

func TestHabit_Getters(t *testing.T) {
	h, _ := NewHabit("h1", "u1", "Exercise")

	if h.ID() != "h1" {
		t.Errorf("ID() = %v, want h1", h.ID())
	}
	if h.UserID() != "u1" {
		t.Errorf("UserID() = %v, want u1", h.UserID())
	}
	if h.Title() != "Exercise" {
		t.Errorf("Title() = %v, want Exercise", h.Title())
	}
	if h.Description() != "" {
		t.Errorf("Description() = %v, want empty", h.Description())
	}
	if h.Streak().Current != 0 {
		t.Errorf("Streak.Current = %v, want 0", h.Streak().Current)
	}
	if h.Streak().Max != 0 {
		t.Errorf("Streak.Max = %v, want 0", h.Streak().Max)
	}
	if h.LastCheckIn() != nil {
		t.Error("LastCheckIn should be nil initially")
	}
}

func TestNewHabit_Errors(t *testing.T) {
	_, err := NewHabit("", "u1", "Title")
	if err == nil {
		t.Error("Empty ID should fail")
	}

	_, err = NewHabit("h1", "", "Title")
	if err == nil {
		t.Error("Empty userID should fail")
	}

	_, err = NewHabit("h1", "u1", "")
	if err == nil {
		t.Error("Empty title should fail")
	}
}

func TestHabit_SetTitle(t *testing.T) {
	h, _ := NewHabit("h1", "u1", "Old Title")
	h.SetTitle("New Title")
	if h.Title() != "New Title" {
		t.Errorf("Title() = %v, want 'New Title'", h.Title())
	}
}

func TestHabit_SetDescription(t *testing.T) {
	h, _ := NewHabit("h1", "u1", "Title")
	h.SetDescription("Daily exercise routine")
	if h.Description() != "Daily exercise routine" {
		t.Errorf("Description() = %v, want 'Daily exercise routine'", h.Description())
	}
}

func TestHabit_RestoreStreak(t *testing.T) {
	h, _ := NewHabit("h1", "u1", "Title")
	lastCheckIn := time.Now().AddDate(0, 0, -1)

	h.RestoreStreak(5, 10, &lastCheckIn)

	if h.Streak().Current != 5 {
		t.Errorf("Streak.Current = %v, want 5", h.Streak().Current)
	}
	if h.Streak().Max != 10 {
		t.Errorf("Streak.Max = %v, want 10", h.Streak().Max)
	}
	if h.LastCheckIn() == nil {
		t.Fatal("LastCheckIn should not be nil")
	}
}

func TestHabit_MarkDone_MaxStreak(t *testing.T) {
	h, _ := NewHabit("h1", "u1", "Title")

	yesterday := time.Now().AddDate(0, 0, -1)
	h.RestoreStreak(4, 4, &yesterday)
	h.MarkDone()

	if h.Streak().Max != 5 {
		t.Errorf("Streak.Max = %v, want 5", h.Streak().Max)
	}
	if h.Streak().Current != 5 {
		t.Errorf("Streak.Current = %v, want 5", h.Streak().Current)
	}
}
