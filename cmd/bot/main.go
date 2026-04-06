package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/basilex/lifeos/internal/application/finance"
	"github.com/basilex/lifeos/internal/application/habit"
	"github.com/basilex/lifeos/internal/application/note"
	"github.com/basilex/lifeos/internal/application/reminder"
	"github.com/basilex/lifeos/internal/application/task"

	domainFinance "github.com/basilex/lifeos/internal/domain/finance"
	domainHabit "github.com/basilex/lifeos/internal/domain/habit"
	domainNote "github.com/basilex/lifeos/internal/domain/note"
	domainReminder "github.com/basilex/lifeos/internal/domain/reminder"
	domainTask "github.com/basilex/lifeos/internal/domain/task"
	domainUser "github.com/basilex/lifeos/internal/domain/user"

	"github.com/basilex/lifeos/internal/infrastructure/persistence/sqlite"
	"github.com/basilex/lifeos/internal/infrastructure/scheduler"
	"github.com/basilex/lifeos/internal/interfaces/telegram/handlers"

	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	telebot "gopkg.in/telebot.v3"
	_ "modernc.org/sqlite"
)

// Config зберігає конфігурацію додатка
type Config struct {
	BotToken    string
	DatabaseDSN string
	LogLevel    string
}

// Container містить всі залежності для DI
type Container struct {
	Config *Config
	DB     *sqlx.DB
	Logger *slog.Logger

	// Repositories
	UserRepo     domainUser.Repository
	NoteRepo     domainNote.Repository
	TaskRepo     domainTask.Repository
	HabitRepo    domainHabit.Repository
	FinanceRepo  domainFinance.Repository
	ReminderRepo domainReminder.Repository

	// Services
	NoteService     note.NoteService
	NoteQuery       note.NoteServiceQuery
	NoteStats       note.NoteStatsService
	TagStats        note.TagStatsService
	TaskService     task.TaskService
	HabitService    habit.HabitService
	FinanceService  finance.FinanceService
	ReminderService reminder.ReminderService

	// Bot
	Bot *telebot.Bot

	// Scheduler
	Scheduler *scheduler.ReminderScheduler
}

func main() {
	_ = godotenv.Load()

	logger := initLogger()
	logger.Info("starting LifeOS bot...")

	config, err := loadConfig()
	if err != nil {
		logger.Error("failed to load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	container := &Container{
		Config: config,
		Logger: logger,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := container.Init(ctx); err != nil {
		logger.Error("failed to initialize container", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Запуск планувальника
	go container.Scheduler.Start(ctx)

	logger.Info("bot is running...")
	go func() {
		container.Bot.Start()
	}()

	<-ctx.Done()
	logger.Info("shutting down gracefully...")

	container.Bot.Stop()
	if err := container.DB.Close(); err != nil {
		logger.Error("failed to close database", slog.String("error", err.Error()))
	}

	logger.Info("shutdown complete")
}

func initLogger() *slog.Logger {
	level := slog.LevelInfo
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}

func loadConfig() (*Config, error) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "lifeos.db"
	}
	return &Config{
		BotToken:    token,
		DatabaseDSN: dsn,
		LogLevel:    os.Getenv("LOG_LEVEL"),
	}, nil
}

func (c *Container) Init(ctx context.Context) error {
	var err error

	// Налаштування SQLite для уникнення "database is locked"
	dsn := c.Config.DatabaseDSN
	if !strings.Contains(dsn, "_journal=WAL") {
		if strings.Contains(dsn, "?") {
			dsn += "&_journal=WAL"
		} else {
			dsn += "?_journal=WAL"
		}
	}

	c.DB, err = sqlx.ConnectContext(ctx, "sqlite", dsn)
	if err != nil {
		return fmt.Errorf("db connect: %w", err)
	}

	// Дозволяємо більше з'єднань для паралельних запитів (читання)
	c.DB.SetMaxOpenConns(10)
	c.DB.SetMaxIdleConns(5)
	c.DB.SetConnMaxLifetime(time.Hour)

	if err := c.runMigrations(); err != nil {
		c.Logger.Error("failed to run migrations", slog.String("error", err.Error()))
	}

	// Repositories
	c.UserRepo = sqlite.NewUserRepository(c.DB)
	c.NoteRepo = sqlite.NewNoteRepository(c.DB)
	c.TaskRepo = sqlite.NewTaskRepository(c.DB)
	c.HabitRepo = sqlite.NewHabitRepository(c.DB)
	c.FinanceRepo = sqlite.NewFinanceRepository(c.DB)
	c.ReminderRepo = sqlite.NewReminderRepository(c.DB)

	// Services
	c.NoteService = note.NewNoteService(c.NoteRepo)
	c.NoteQuery = note.NewNoteServiceQuery(c.NoteRepo)
	c.NoteStats = note.NewNoteStatsService(c.NoteRepo)
	c.TagStats = note.NewTagStatsService(c.NoteRepo)
	c.TaskService = task.NewTaskService(c.TaskRepo)
	c.HabitService = habit.NewHabitService(c.HabitRepo)
	c.FinanceService = finance.NewFinanceService(c.FinanceRepo)
	c.ReminderService = reminder.NewReminderService(c.ReminderRepo, c.Logger)

	// Scheduler Callback
	reminderCallback := func(ctx context.Context, r *domainReminder.Reminder) error {
		userIDStr := strings.TrimPrefix(r.UserID(), "u")
		userID, _ := strconv.ParseInt(userIDStr, 10, 64)
		_, err := c.Bot.Send(&telebot.User{ID: userID}, fmt.Sprintf("🔔 **Нагадування!**\n\n%s", r.Message()))
		return err
	}
	c.Scheduler = scheduler.NewReminderScheduler(c.ReminderRepo, reminderCallback, c.Logger)

	// Bot
	pref := telebot.Settings{
		Token:  c.Config.BotToken,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}
	c.Bot, err = telebot.NewBot(pref)
	if err != nil {
		return fmt.Errorf("bot init: %w", err)
	}

	c.Bot.Use(c.middlewareAuth())
	c.registerHandlers()

	return nil
}

func (c *Container) middlewareAuth() telebot.MiddlewareFunc {
	return func(next telebot.HandlerFunc) telebot.HandlerFunc {
		return func(ctx telebot.Context) error {
			tgID := ctx.Sender().ID
			u, err := c.UserRepo.FindByTelegramID(context.Background(), tgID)
			if err != nil || u == nil {
				// Auto-registration
				newUser, _ := domainUser.NewUser(
					domainUser.UserID(fmt.Sprintf("u%d", tgID)),
					tgID,
					ctx.Sender().Username,
				)
				_ = c.UserRepo.Save(context.Background(), newUser)
			}
			return next(ctx)
		}
	}
}

func (c *Container) registerHandlers() {
	financeHandler := handlers.NewFinanceHandler(c.FinanceService, c.Logger)
	reminderHandler := handlers.NewReminderHandler(c.ReminderService, c.Logger)
	taskHandler := handlers.NewTaskHandler(c.TaskService, c.Logger)
	habitHandler := handlers.NewHabitHandler(c.HabitService, c.Logger)
	noteHandler := handlers.NewNoteHandler(c.NoteService, c.NoteQuery, c.NoteStats, c.TagStats, c.TaskService, c.HabitService, c.Bot, c.Logger)

	// Базові команди
	c.Bot.Handle("/start", noteHandler.HandleStart)
	c.Bot.Handle("/menu", noteHandler.HandleStart)
	c.Bot.Handle("/help", noteHandler.HandleStart)

	// Обробка кнопок головного меню
	c.Bot.Handle(&telebot.Btn{Text: "📝 Нотатки"}, noteHandler.HandleListNotes)
	c.Bot.Handle(&telebot.Btn{Text: "📋 Задачі"}, taskHandler.HandleListTasks)
	c.Bot.Handle(&telebot.Btn{Text: "📊 Фінанси"}, financeHandler.HandleStats)
	c.Bot.Handle(&telebot.Btn{Text: "🚀 Звички"}, habitHandler.HandleListHabits)
	c.Bot.Handle(&telebot.Btn{Text: "🏠 Головне меню"}, noteHandler.HandleStart)

	// Нотатки
	c.Bot.Handle("/note", noteHandler.HandleCreateNote)
	c.Bot.Handle("/notes", noteHandler.HandleListNotes)
	c.Bot.Handle("/search", noteHandler.HandleSearchNotes)
	c.Bot.Handle("/archive", noteHandler.HandleArchiveNote)
	c.Bot.Handle("/unarchive", noteHandler.HandleUnarchiveNote)
	c.Bot.Handle("/delete", noteHandler.HandleDeleteNote)

	// Фінанси
	c.Bot.Handle("/expense", financeHandler.HandleExpense)
	c.Bot.Handle("/income", financeHandler.HandleIncome)
	c.Bot.Handle("/finance_stats", financeHandler.HandleStats)
	c.Bot.Handle("/finance", financeHandler.HandleStats)
	c.Bot.Handle("/expenses", financeHandler.HandleStats)
	c.Bot.Handle("/transactions", financeHandler.HandleListTransactions)

	// Нагадування
	c.Bot.Handle("/remind", reminderHandler.HandleRemind)
	c.Bot.Handle("/reminders", reminderHandler.HandleListReminders)

	// Задачі
	c.Bot.Handle("/task", taskHandler.HandleCreateTask)
	c.Bot.Handle("/tasks", taskHandler.HandleListTasks)
	c.Bot.Handle("/done", taskHandler.HandleCompleteTask)

	// Обробка Inline-кнопок задач
	c.Bot.Handle("\ftask_view", taskHandler.HandleViewTask)
	c.Bot.Handle("\ftask_list", taskHandler.HandleListTasks)
	c.Bot.Handle("\ftask_edit", taskHandler.HandleEditTaskCallback)
	c.Bot.Handle("\ftask_done", taskHandler.HandleCompleteTask)
	c.Bot.Handle("\ftask_delete", taskHandler.HandleDeleteTaskCallback)

	// Обробка Inline-кнопок нотаток
	c.Bot.Handle("\fnote_view", noteHandler.HandleViewNote)
	c.Bot.Handle("\fnote_list", noteHandler.HandleListNotes)
	c.Bot.Handle("\fnote_edit", noteHandler.HandleEditNoteCallback)
	c.Bot.Handle("\fnote_archive", noteHandler.HandleArchiveNoteCallback)
	c.Bot.Handle("\fnote_delete", noteHandler.HandleDeleteNoteCallback)

	// Обробка Inline-кнопок звичок
	c.Bot.Handle("\fhabit_view", habitHandler.HandleViewHabit)
	c.Bot.Handle("\fhabit_list", habitHandler.HandleListHabits)
	c.Bot.Handle("\fhabit_edit", habitHandler.HandleEditHabitCallback)
	c.Bot.Handle("\fhabit_mark", habitHandler.HandleMarkHabit)
	c.Bot.Handle("\fhabit_delete", habitHandler.HandleDeleteHabitCallback)

	// Обробка Inline-кнопок нагадувань
	c.Bot.Handle("\freminder_view", reminderHandler.HandleViewReminder)
	c.Bot.Handle("\freminder_list", reminderHandler.HandleListReminders)
	c.Bot.Handle("\freminder_delete", reminderHandler.HandleDeleteReminder)

	// Фінанси
	c.Bot.Handle("\ffinance_delete", financeHandler.HandleDeleteTransactionCallback)

	// Загальні Inline-кнопки
	c.Bot.Handle(noteHandler.BtnMainMenu, noteHandler.HandleStart)

	// Обробка тексту
	c.Bot.Handle(telebot.OnText, noteHandler.HandleText)

	// Обробка кнопок меню фінансів
	c.Bot.Handle(&telebot.Btn{Text: "🔴 Додати витрату"}, func(ctx telebot.Context) error {
		return ctx.Send("Введіть витрату у форматі: `/expense \\[сума\\] \\[категорія\\]`", telebot.ModeMarkdownV2)
	})
	c.Bot.Handle(&telebot.Btn{Text: "🟢 Додати дохід"}, func(ctx telebot.Context) error {
		return ctx.Send("Введіть дохід у форматі: `/income \\[сума\\] \\[категорія\\]`", telebot.ModeMarkdownV2)
	})
	c.Bot.Handle(&telebot.Btn{Text: "📜 Останні транзакції"}, financeHandler.HandleListTransactions)

	// Звички
	c.Bot.Handle("/habit", habitHandler.HandleCreateHabit)
	c.Bot.Handle("/habits", habitHandler.HandleListHabits)
	c.Bot.Handle("/mark", habitHandler.HandleMarkHabit)

	// TODO: Підключити решту хендлерів
}

func (c *Container) runMigrations() error {
	migrationsDir := "internal/infrastructure/persistence/sqlite/migrations"
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return err
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".up.sql") {
			c.Logger.Info("running migration", slog.String("file", file.Name()))
			content, err := os.ReadFile(filepath.Join(migrationsDir, file.Name()))
			if err != nil {
				return err
			}
			_, err = c.DB.Exec(string(content))
			if err != nil {
				return fmt.Errorf("exec %s: %w", file.Name(), err)
			}
		}
	}
	return nil
}
