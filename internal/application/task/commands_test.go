package task

import (
	"context"
	"testing"
	"time"

	"github.com/basilex/lifeos/internal/domain/task"
)

type mockTaskRepo struct {
	saved        []*task.Task
	deleted      []task.TaskID
	findByID     *task.Task
	findByUserID []*task.Task
	findErr      error
	deleteErr    error
}

func (m *mockTaskRepo) Save(ctx context.Context, t *task.Task) error {
	m.saved = append(m.saved, t)
	return nil
}

func (m *mockTaskRepo) FindByID(ctx context.Context, id task.TaskID) (*task.Task, error) {
	return m.findByID, m.findErr
}

func (m *mockTaskRepo) FindByUserID(ctx context.Context, userID string) ([]*task.Task, error) {
	return m.findByUserID, m.findErr
}

func (m *mockTaskRepo) Delete(ctx context.Context, id task.TaskID) error {
	m.deleted = append(m.deleted, id)
	return m.deleteErr
}

func TestTaskService_CreateTask(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	cmd := CreateTaskCommand{
		UserID:      "u1",
		Title:       "Test Task",
		Description: "Description",
		Priority:    "high",
	}

	result, err := svc.CreateTask(context.Background(), cmd)
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	if result.Title != "Test Task" {
		t.Errorf("Result title = %v, want 'Test Task'", result.Title)
	}
	if result.Description != "Description" {
		t.Errorf("Result description = %v, want 'Description'", result.Description)
	}
	if result.Priority != "high" {
		t.Errorf("Result priority = %v, want 'high'", result.Priority)
	}
	if result.Status != "backlog" {
		t.Errorf("Result status = %v, want 'backlog'", result.Status)
	}
	if len(repo.saved) != 1 {
		t.Error("Save not called")
	}
}

func TestTaskService_CreateTask_DefaultPriority(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	cmd := CreateTaskCommand{
		UserID: "u1",
		Title:  "Test Task",
	}

	result, err := svc.CreateTask(context.Background(), cmd)
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	if result.Priority != "medium" {
		t.Errorf("Result priority = %v, want 'medium' (default)", result.Priority)
	}
}

func TestTaskService_CreateTask_EmptyTitle(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	cmd := CreateTaskCommand{
		UserID: "u1",
		Title:  "",
	}

	_, err := svc.CreateTask(context.Background(), cmd)
	if err == nil {
		t.Error("CreateTask() with empty title should fail")
	}
}

func TestTaskService_CreateTask_WithDeadline(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	deadline := time.Now().Add(24 * time.Hour)
	cmd := CreateTaskCommand{
		UserID:   "u1",
		Title:    "Test Task",
		Deadline: &deadline,
	}

	result, err := svc.CreateTask(context.Background(), cmd)
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	if result.Deadline == nil {
		t.Error("Deadline should not be nil")
	}
}

func TestTaskService_GetTaskByID(t *testing.T) {
	tsk, _ := task.NewTask("t1", "u1", "Test Task", task.Medium)
	repo := &mockTaskRepo{
		findByID: tsk,
	}
	svc := NewTaskService(repo)

	result, err := svc.GetTaskByID(context.Background(), "t1")
	if err != nil {
		t.Fatalf("GetTaskByID() error = %v", err)
	}

	if result == nil {
		t.Fatal("Result should not be nil")
	}
	if result.Title != "Test Task" {
		t.Errorf("Result title = %v, want 'Test Task'", result.Title)
	}
}

func TestTaskService_GetTaskByID_NotFound(t *testing.T) {
	repo := &mockTaskRepo{
		findByID: nil,
	}
	svc := NewTaskService(repo)

	result, err := svc.GetTaskByID(context.Background(), "t1")
	if err != nil {
		t.Fatalf("GetTaskByID() error = %v", err)
	}

	if result != nil {
		t.Error("Result should be nil for not found task")
	}
}

func TestTaskService_UpdateTask(t *testing.T) {
	tsk, _ := task.NewTask("t1", "u1", "Old Title", task.Medium)
	repo := &mockTaskRepo{
		findByID: tsk,
	}
	svc := NewTaskService(repo)

	err := svc.UpdateTask(context.Background(), "t1", "New Title")
	if err != nil {
		t.Fatalf("UpdateTask() error = %v", err)
	}

	if tsk.Title() != "New Title" {
		t.Errorf("Task title = %v, want 'New Title'", tsk.Title())
	}
}

func TestTaskService_UpdateTask_NotFound(t *testing.T) {
	repo := &mockTaskRepo{
		findByID: nil,
	}
	svc := NewTaskService(repo)

	err := svc.UpdateTask(context.Background(), "t1", "Title")
	if err == nil {
		t.Error("UpdateTask() for non-existing task should fail")
	}
}

func TestTaskService_CompleteTask(t *testing.T) {
	tsk, _ := task.NewTask("t1", "u1", "Task", task.Medium)
	repo := &mockTaskRepo{
		findByID: tsk,
	}
	svc := NewTaskService(repo)

	err := svc.CompleteTask(context.Background(), "t1")
	if err != nil {
		t.Fatalf("CompleteTask() error = %v", err)
	}

	if tsk.Status() != task.Done {
		t.Errorf("Task status = %v, want Done", tsk.Status())
	}
}

func TestTaskService_CompleteTask_NotFound(t *testing.T) {
	repo := &mockTaskRepo{
		findByID: nil,
	}
	svc := NewTaskService(repo)

	err := svc.CompleteTask(context.Background(), "t1")
	if err == nil {
		t.Error("CompleteTask() for non-existing task should fail")
	}
}

func TestTaskService_ListTasks(t *testing.T) {
	t1, _ := task.NewTask("t1", "u1", "Task 1", task.Medium)
	t2, _ := task.NewTask("t2", "u1", "Task 2", task.High)
	repo := &mockTaskRepo{
		findByUserID: []*task.Task{t1, t2},
	}
	svc := NewTaskService(repo)

	results, err := svc.ListTasks(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 tasks, got %v", len(results))
	}
}

func TestTaskService_DeleteTask(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	err := svc.DeleteTask(context.Background(), "t1")
	if err != nil {
		t.Fatalf("DeleteTask() error = %v", err)
	}

	if len(repo.deleted) != 1 {
		t.Error("Delete not called")
	}
}
