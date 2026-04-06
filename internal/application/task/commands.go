package task

import (
	"context"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/task"
)

type CreateTaskCommand struct {
	UserID      string
	Title       string
	Description string
	Priority    string
	Deadline    *time.Time
}

type TaskDTO struct {
	ID          string
	Title       string
	Description string
	Priority    string
	Status      string
	Deadline    *time.Time
}

type TaskService interface {
	CreateTask(ctx context.Context, cmd CreateTaskCommand) (*TaskDTO, error)
	GetTaskByID(ctx context.Context, id string) (*TaskDTO, error)
	UpdateTask(ctx context.Context, id string, title string) error
	CompleteTask(ctx context.Context, id string) error
	ListTasks(ctx context.Context, userID string) ([]*TaskDTO, error)
	DeleteTask(ctx context.Context, id string) error
}

type taskService struct {
	repo task.Repository
}

func NewTaskService(repo task.Repository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) CreateTask(ctx context.Context, cmd CreateTaskCommand) (*TaskDTO, error) {
	priority, err := task.NewPriority(cmd.Priority)
	if err != nil {
		priority = task.Medium
	}

	id := fmt.Sprintf("task_%d", time.Now().UnixNano())
	t, err := task.NewTask(task.TaskID(id), cmd.UserID, cmd.Title, priority)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	if cmd.Description != "" {
		t.SetDescription(cmd.Description)
	}
	if cmd.Deadline != nil {
		t.SetDeadline(*cmd.Deadline)
	}

	if err := s.repo.Save(ctx, t); err != nil {
		return nil, fmt.Errorf("save task: %w", err)
	}

	return &TaskDTO{
		ID:          string(t.ID()),
		Title:       t.Title(),
		Description: t.Description(),
		Priority:    string(t.Priority()),
		Status:      string(t.Status()),
		Deadline:    t.Deadline(),
	}, nil
}

func (s *taskService) GetTaskByID(ctx context.Context, id string) (*TaskDTO, error) {
	t, err := s.repo.FindByID(ctx, task.TaskID(id))
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, nil
	}
	return &TaskDTO{
		ID:          string(t.ID()),
		Title:       t.Title(),
		Description: t.Description(),
		Priority:    string(t.Priority()),
		Status:      string(t.Status()),
		Deadline:    t.Deadline(),
	}, nil
}

func (s *taskService) UpdateTask(ctx context.Context, id string, title string) error {
	t, err := s.repo.FindByID(ctx, task.TaskID(id))
	if err != nil {
		return err
	}
	if t == nil {
		return fmt.Errorf("task not found")
	}

	t.SetTitle(title)
	return s.repo.Save(ctx, t)
}

func (s *taskService) CompleteTask(ctx context.Context, id string) error {
	t, err := s.repo.FindByID(ctx, task.TaskID(id))
	if err != nil {
		return err
	}
	if t == nil {
		return fmt.Errorf("task not found")
	}

	t.Complete()
	return s.repo.Save(ctx, t)
}

func (s *taskService) ListTasks(ctx context.Context, userID string) ([]*TaskDTO, error) {
	tasks, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	dtos := make([]*TaskDTO, len(tasks))
	for i, t := range tasks {
		dtos[i] = &TaskDTO{
			ID:          string(t.ID()),
			Title:       t.Title(),
			Description: t.Description(),
			Priority:    string(t.Priority()),
			Status:      string(t.Status()),
			Deadline:    t.Deadline(),
		}
	}
	return dtos, nil
}

func (s *taskService) DeleteTask(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, task.TaskID(id))
}
