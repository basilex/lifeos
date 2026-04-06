package habit

import (
	"context"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/habit"
)

type CreateHabitCommand struct {
	UserID string
	Title  string
}

type HabitDTO struct {
	ID            string
	Title         string
	CurrentStreak int
	MaxStreak     int
	LastCheckIn   *time.Time
}

type HabitService interface {
	CreateHabit(ctx context.Context, cmd CreateHabitCommand) (*HabitDTO, error)
	GetHabitByID(ctx context.Context, id string) (*HabitDTO, error)
	UpdateHabit(ctx context.Context, id string, title string) error
	MarkHabit(ctx context.Context, id string) error
	ListHabits(ctx context.Context, userID string) ([]*HabitDTO, error)
	DeleteHabit(ctx context.Context, id string) error
}

type habitService struct {
	repo habit.Repository
}

func NewHabitService(repo habit.Repository) HabitService {
	return &habitService{repo: repo}
}

func (s *habitService) CreateHabit(ctx context.Context, cmd CreateHabitCommand) (*HabitDTO, error) {
	id := fmt.Sprintf("h_%d", time.Now().UnixNano())
	h, err := habit.NewHabit(habit.HabitID(id), cmd.UserID, cmd.Title)
	if err != nil {
		return nil, fmt.Errorf("create habit: %w", err)
	}

	if err := s.repo.Save(ctx, h); err != nil {
		return nil, fmt.Errorf("save habit: %w", err)
	}

	return &HabitDTO{
		ID:            string(h.ID()),
		Title:         h.Title(),
		CurrentStreak: h.Streak().Current,
		MaxStreak:     h.Streak().Max,
	}, nil
}

func (s *habitService) GetHabitByID(ctx context.Context, id string) (*HabitDTO, error) {
	h, err := s.repo.FindByID(ctx, habit.HabitID(id))
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, nil
	}
	return &HabitDTO{
		ID:            string(h.ID()),
		Title:         h.Title(),
		CurrentStreak: h.Streak().Current,
		MaxStreak:     h.Streak().Max,
		LastCheckIn:   h.LastCheckIn(),
	}, nil
}

func (s *habitService) UpdateHabit(ctx context.Context, id string, title string) error {
	h, err := s.repo.FindByID(ctx, habit.HabitID(id))
	if err != nil {
		return err
	}
	if h == nil {
		return fmt.Errorf("habit not found")
	}

	h.SetTitle(title)
	return s.repo.Save(ctx, h)
}

func (s *habitService) MarkHabit(ctx context.Context, id string) error {
	h, err := s.repo.FindByID(ctx, habit.HabitID(id))
	if err != nil {
		return err
	}
	if h == nil {
		return fmt.Errorf("habit not found")
	}

	h.MarkDone()
	return s.repo.Save(ctx, h)
}

func (s *habitService) ListHabits(ctx context.Context, userID string) ([]*HabitDTO, error) {
	habits, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	dtos := make([]*HabitDTO, len(habits))
	for i, h := range habits {
		dtos[i] = &HabitDTO{
			ID:            string(h.ID()),
			Title:         h.Title(),
			CurrentStreak: h.Streak().Current,
			MaxStreak:     h.Streak().Max,
			LastCheckIn:   h.LastCheckIn(),
		}
	}
	return dtos, nil
}

func (s *habitService) DeleteHabit(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, habit.HabitID(id))
}
