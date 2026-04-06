package task

import (
	"testing"
	"time"
)

func TestNewPriority(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Priority
		wantErr bool
	}{
		{"low", "low", Low, false},
		{"medium", "medium", Medium, false},
		{"high", "high", High, false},
		{"critical", "critical", Critical, false},
		{"invalid", "urgent", "", true},
		{"empty", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPriority(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewPriority() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("NewPriority() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewStatus(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Status
		wantErr bool
	}{
		{"backlog", "backlog", Backlog, false},
		{"in_progress", "in_progress", InProgress, false},
		{"done", "done", Done, false},
		{"cancelled", "cancelled", Cancelled, false},
		{"invalid", "pending", "", true},
		{"empty", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewStatus(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewStatus() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("NewStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTask_Complete_Status(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Title", Medium)

	task.Complete()

	if task.Status() != Done {
		t.Errorf("Status() = %v, want Done", task.Status())
	}
}

func TestTask_SetTitle_Status(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Old Title", Medium)
	before := task.UpdatedAt()

	time.Sleep(time.Millisecond)
	task.SetTitle("New Title")

	if task.Title() != "New Title" {
		t.Errorf("Title() = %v, want 'New Title'", task.Title())
	}
	if !task.UpdatedAt().After(before) {
		t.Error("UpdatedAt should change after SetTitle")
	}
}

func TestTask_SetDescription(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Title", Medium)
	before := task.UpdatedAt()

	time.Sleep(time.Millisecond)
	task.SetDescription("Description")

	if task.Description() != "Description" {
		t.Errorf("Description() = %v, want 'Description'", task.Description())
	}
	if !task.UpdatedAt().After(before) {
		t.Error("UpdatedAt should change after SetDescription")
	}
}

func TestTask_SetStatus(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Title", Medium)

	task.SetStatus(InProgress)
	if task.Status() != InProgress {
		t.Errorf("Status() = %v, want InProgress", task.Status())
	}
}

func TestTask_SetPriority(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Title", Low)
	before := task.UpdatedAt()

	time.Sleep(time.Millisecond)
	task.SetPriority(High)

	if task.Priority() != High {
		t.Errorf("Priority() = %v, want High", task.Priority())
	}
	if !task.UpdatedAt().After(before) {
		t.Error("UpdatedAt should change after SetPriority")
	}
}

func TestTask_SetDeadline(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Title", Medium)
	if task.Deadline() != nil {
		t.Error("Deadline should be nil initially")
	}

	deadline := time.Now().Add(24 * time.Hour)
	task.SetDeadline(deadline)

	if task.Deadline() == nil {
		t.Fatal("Deadline should not be nil after SetDeadline")
	}
	if !task.Deadline().Equal(deadline) {
		t.Errorf("Deadline() mismatch")
	}
}

func TestTask_Getters(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Title", Medium)

	if task.ID() != "t1" {
		t.Errorf("ID() = %v, want t1", task.ID())
	}
	if task.UserID() != "u1" {
		t.Errorf("UserID() = %v, want u1", task.UserID())
	}
	if task.Title() != "Title" {
		t.Errorf("Title() = %v, want Title", task.Title())
	}
	if task.Priority() != Medium {
		t.Errorf("Priority() = %v, want Medium", task.Priority())
	}
	if task.Status() != Backlog {
		t.Errorf("Status() = %v, want Backlog", task.Status())
	}
	if task.CreatedAt().IsZero() {
		t.Error("CreatedAt should not be zero")
	}
	if task.UpdatedAt().IsZero() {
		t.Error("UpdatedAt should not be zero")
	}
}

func TestStatus_Constants(t *testing.T) {
	if Backlog != "backlog" {
		t.Errorf("Backlog = %v, want 'backlog'", Backlog)
	}
	if InProgress != "in_progress" {
		t.Errorf("InProgress = %v, want 'in_progress'", InProgress)
	}
	if Done != "done" {
		t.Errorf("Done = %v, want 'done'", Done)
	}
	if Cancelled != "cancelled" {
		t.Errorf("Cancelled = %v, want 'cancelled'", Cancelled)
	}
}

func TestPriority_Constants(t *testing.T) {
	if Low != "low" {
		t.Errorf("Low = %v, want 'low'", Low)
	}
	if Medium != "medium" {
		t.Errorf("Medium = %v, want 'medium'", Medium)
	}
	if High != "high" {
		t.Errorf("High = %v, want 'high'", High)
	}
	if Critical != "critical" {
		t.Errorf("Critical = %v, want 'critical'", Critical)
	}
}
