package task

import (
	"testing"
)

func TestNewTask(t *testing.T) {
	tests := []struct {
		name     string
		userID   string
		title    string
		priority Priority
		wantErr  bool
	}{
		{
			name:     "valid task",
			userID:   "user1",
			title:    "Task 1",
			priority: Medium,
			wantErr:  false,
		},
		{
			name:     "empty title",
			userID:   "user1",
			title:    "",
			priority: Medium,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTask("t1", tt.userID, tt.title, tt.priority)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Title() != tt.title {
					t.Errorf("Title() = %v, want %v", got.Title(), tt.title)
				}
				if got.Status() != Backlog {
					t.Errorf("Status() = %v, want Backlog", got.Status())
				}
			}
		})
	}
}

func TestTask_Complete(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Title", Medium)
	
	task.Complete()
	
	if task.Status() != Done {
		t.Errorf("Status() = %v, want Done", task.Status())
	}
}

func TestTask_SetTitle(t *testing.T) {
	task, _ := NewTask("t1", "u1", "Old Title", Medium)
	newTitle := "New Title"
	
	task.SetTitle(newTitle)
	
	if task.Title() != newTitle {
		t.Errorf("Title() = %v, want %v", task.Title(), newTitle)
	}
}
