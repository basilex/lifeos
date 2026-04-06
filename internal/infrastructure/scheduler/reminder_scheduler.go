package scheduler

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/basilex/lifeos/internal/domain/reminder"
)

// ReminderCallback визначає функцію, яка буде викликана при спрацюванні нагадування
type ReminderCallback func(ctx context.Context, r *reminder.Reminder) error

// ReminderScheduler відповідає за планування та виконання нагадувань
type ReminderScheduler struct {
	repo     reminder.Repository
	callback ReminderCallback
	logger   *slog.Logger
	stop     chan struct{}
	mu       sync.Mutex
	timers   map[reminder.ReminderID]*time.Timer
}

func NewReminderScheduler(repo reminder.Repository, callback ReminderCallback, logger *slog.Logger) *ReminderScheduler {
	return &ReminderScheduler{
		repo:     repo,
		callback: callback,
		logger:   logger,
		stop:     make(chan struct{}),
		timers:   make(map[reminder.ReminderID]*time.Timer),
	}
}

// Start запускає цикл опитування бази даних
func (s *ReminderScheduler) Start(ctx context.Context) {
	s.logger.Info("starting reminder scheduler")
	
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	// Перший запуск одразу
	s.checkDueReminders(ctx)

	for {
		select {
		case <-ticker.C:
			s.checkDueReminders(ctx)
		case <-s.stop:
			return
		case <-ctx.Done():
			return
		}
	}
}

// Stop зупиняє планувальник
func (s *ReminderScheduler) Stop() {
	close(s.stop)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, timer := range s.timers {
		timer.Stop()
	}
}

func (s *ReminderScheduler) checkDueReminders(ctx context.Context) {
	now := time.Now()
	// Шукаємо нагадування, які мають спрацювати протягом наступних 2 хвилин
	dueReminders, err := s.repo.FindDue(ctx, now.Add(2*time.Minute))
	if err != nil {
		s.logger.Error("failed to find due reminders", slog.String("error", err.Error()))
		return
	}

	for _, r := range dueReminders {
		s.schedule(ctx, r)
	}
}

func (s *ReminderScheduler) schedule(ctx context.Context, r *reminder.Reminder) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.timers[r.ID()]; exists {
		return // Вже заплановано
	}

	delay := time.Until(r.RemindAt())
	if delay < 0 {
		delay = 0
	}

	s.logger.Debug("scheduling reminder", slog.String("id", string(r.ID())), slog.Duration("delay", delay))

	s.timers[r.ID()] = time.AfterFunc(delay, func() {
		s.logger.Info("executing reminder", slog.String("id", string(r.ID())))
		
		if err := s.callback(ctx, r); err != nil {
			s.logger.Error("failed to execute reminder callback", slog.String("id", string(r.ID())), slog.String("error", err.Error()))
		}

		// Видаляємо таймер
		s.mu.Lock()
		delete(s.timers, r.ID())
		s.mu.Unlock()

		// Обробляємо наступне спрацювання для повторюваних нагадувань
		r.NextOccurrence()
		if r.IsActive() {
			if err := s.repo.Save(ctx, r); err != nil {
				s.logger.Error("failed to update reminder after execution", slog.String("id", string(r.ID())), slog.String("error", err.Error()))
			}
		} else {
			// Якщо одноразове, оновлюємо статус в базі
			if err := s.repo.Save(ctx, r); err != nil {
				s.logger.Error("failed to deactivate reminder after execution", slog.String("id", string(r.ID())), slog.String("error", err.Error()))
			}
		}
	})
}
