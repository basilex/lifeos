package sqlite

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/basilex/lifeos/internal/domain/finance"
	"github.com/basilex/lifeos/internal/domain/habit"
	"github.com/basilex/lifeos/internal/domain/note"
	"github.com/basilex/lifeos/internal/domain/reminder"
	"github.com/basilex/lifeos/internal/domain/task"
	"github.com/basilex/lifeos/internal/domain/user"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	dbPath := "file::memory:?cache=shared"
	db, err := sqlx.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("Failed to open test DB: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			telegram_id INTEGER NOT NULL UNIQUE,
			name TEXT NOT NULL,
			language TEXT NOT NULL DEFAULT 'en',
			timezone TEXT NOT NULL DEFAULT 'UTC',
			onboarding_status INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS notes (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL DEFAULT '',
			is_archived INTEGER NOT NULL DEFAULT 0,
			archived_at DATETIME,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS note_tags (
			note_id TEXT NOT NULL,
			tag_name TEXT NOT NULL,
			PRIMARY KEY (note_id, tag_name),
			FOREIGN KEY (note_id) REFERENCES notes(id) ON DELETE CASCADE
		);
		CREATE TABLE IF NOT EXISTS tasks (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			description TEXT,
			priority TEXT NOT NULL DEFAULT 'medium',
			status TEXT NOT NULL DEFAULT 'backlog',
			deadline DATETIME,
			is_recurring INTEGER NOT NULL DEFAULT 0,
			recurrence TEXT,
			completed_at DATETIME,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS habits (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			description TEXT,
			current_streak INTEGER NOT NULL DEFAULT 0,
			max_streak INTEGER NOT NULL DEFAULT 0,
			last_check_in DATETIME,
			created_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS transactions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			amount REAL NOT NULL,
			category TEXT NOT NULL,
			type TEXT NOT NULL,
			description TEXT,
			date DATETIME NOT NULL,
			created_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS reminders (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			message TEXT NOT NULL,
			remind_at DATETIME NOT NULL,
			frequency TEXT NOT NULL,
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL
		);
	`)
	if err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

func TestUserRepository_SaveAndFindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	u, _ := user.NewUser("u1", 12345, "testuser")
	_ = u.SetLanguage("uk")
	_ = u.SetTimezone("Europe/Kyiv")

	err := repo.Save(context.Background(), u)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.ID() != "u1" {
		t.Errorf("ID() = %v, want u1", found.ID())
	}
	if found.TelegramID().Value() != 12345 {
		t.Errorf("TelegramID() = %v, want 12345", found.TelegramID().Value())
	}
	if found.Name() != "testuser" {
		t.Errorf("Name() = %v, want testuser", found.Name())
	}
}

func TestUserRepository_FindByTelegramID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	u, _ := user.NewUser("u1", 12345, "testuser")
	_ = repo.Save(context.Background(), u)

	found, err := repo.FindByTelegramID(context.Background(), 12345)
	if err != nil {
		t.Fatalf("FindByTelegramID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByTelegramID() returned nil")
	}
	if found.ID() != "u1" {
		t.Errorf("ID() = %v, want u1", found.ID())
	}
}

func TestUserRepository_FindByTelegramID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	found, err := repo.FindByTelegramID(context.Background(), 99999)
	if err != nil {
		t.Fatalf("FindByTelegramID() error = %v", err)
	}
	if found != nil {
		t.Error("FindByTelegramID() should return nil for non-existing user")
	}
}

func TestUserRepository_ListAll(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	u1, _ := user.NewUser("u1", 111, "user1")
	u2, _ := user.NewUser("u2", 222, "user2")
	_ = repo.Save(context.Background(), u1)
	_ = repo.Save(context.Background(), u2)

	users, err := repo.ListAll(context.Background())
	if err != nil {
		t.Fatalf("ListAll() error = %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("Expected 2 users, got %d", len(users))
	}
}

func TestUserRepository_Exists(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	u, _ := user.NewUser("u1", 12345, "testuser")
	_ = repo.Save(context.Background(), u)

	exists, err := repo.Exists(context.Background(), "u1")
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if !exists {
		t.Error("User should exist")
	}

	exists, err = repo.Exists(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if exists {
		t.Error("Non-existing user should not exist")
	}
}

func TestUserRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	u, _ := user.NewUser("u1", 12345, "testuser")
	_ = repo.Save(context.Background(), u)

	err := repo.Delete(context.Background(), "u1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "u1")
	if found != nil {
		t.Error("User should be deleted")
	}
}

func TestUserRepository_UpdateOnboardingStatus(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	u, _ := user.NewUser("u1", 12345, "testuser")
	_ = repo.Save(context.Background(), u)

	err := repo.UpdateOnboardingStatus(context.Background(), "u1", user.OnboardingCompleted)
	if err != nil {
		t.Fatalf("UpdateOnboardingStatus() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "u1")
	if found.OnboardingStatus() != user.OnboardingCompleted {
		t.Errorf("OnboardingStatus() = %v, want completed", found.OnboardingStatus())
	}
}

func TestNoteRepository_SaveAndFindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n, _ := note.NewNoteWithID("n1", "u1", "Test Note", "Test Content")
	_ = n.AddTag("work")

	err := repo.Save(context.Background(), n)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "n1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Title() != "Test Note" {
		t.Errorf("Title() = %v, want Test Note", found.Title())
	}
	if found.Content() != "Test Content" {
		t.Errorf("Content() = %v, want Test Content", found.Content())
	}
	if !found.HasTag("work") {
		t.Error("Note should have 'work' tag")
	}
}

func TestNoteRepository_FindByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n1, _ := note.NewNoteWithID("n1", "u1", "Note 1", "Content 1")
	n2, _ := note.NewNoteWithID("n2", "u1", "Note 2", "Content 2")
	n3, _ := note.NewNoteWithID("n3", "u2", "Other User Note", "Content")
	_ = repo.Save(context.Background(), n1)
	_ = repo.Save(context.Background(), n2)
	_ = repo.Save(context.Background(), n3)

	notes, err := repo.FindByUserID(context.Background(), "u1", false)
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("Expected 2 notes, got %d", len(notes))
	}
}

func TestNoteRepository_SearchByText(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n1, _ := note.NewNoteWithID("n1", "u1", "Meeting Notes", "Discuss project")
	n2, _ := note.NewNoteWithID("n2", "u1", "Shopping List", "Buy groceries")
	_ = repo.Save(context.Background(), n1)
	_ = repo.Save(context.Background(), n2)

	results, err := repo.SearchByText(context.Background(), "u1", "meeting")
	if err != nil {
		t.Fatalf("SearchByText() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if results[0].Title() != "Meeting Notes" {
		t.Errorf("Title() = %v, want Meeting Notes", results[0].Title())
	}
}

func TestNoteRepository_CountByStatus(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n1, _ := note.NewNoteWithID("n1", "u1", "Active Note", "Content")
	_ = repo.Save(context.Background(), n1)

	count, err := repo.CountByStatus(context.Background(), "u1", note.StatusActive)
	if err != nil {
		t.Fatalf("CountByStatus() error = %v", err)
	}
	if count != 1 {
		t.Errorf("Count = %v, want 1", count)
	}
}

func TestNoteRepository_Exists(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n, _ := note.NewNoteWithID("n1", "u1", "Test", "Content")
	_ = repo.Save(context.Background(), n)

	exists, err := repo.Exists(context.Background(), "n1")
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if !exists {
		t.Error("Note should exist")
	}
}

func TestNoteRepository_DeleteByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n, _ := note.NewNoteWithID("n1", "u1", "Test", "Content")
	_ = repo.Save(context.Background(), n)

	err := repo.DeleteByID(context.Background(), "n1")
	if err != nil {
		t.Fatalf("DeleteByID() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "n1")
	if found != nil {
		t.Error("Note should be deleted")
	}
}

func TestTaskRepository_SaveAndFindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskRepository(db)

	tk, _ := task.NewTask("t1", "u1", "Test Task", task.High)
	tk.SetDescription("Description")
	tk.SetDeadline(time.Now().Add(24 * time.Hour))

	err := repo.Save(context.Background(), tk)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "t1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Title() != "Test Task" {
		t.Errorf("Title() = %v, want Test Task", found.Title())
	}
	if found.Priority() != task.High {
		t.Errorf("Priority() = %v, want High", found.Priority())
	}
}

func TestTaskRepository_FindByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskRepository(db)

	t1, _ := task.NewTask("t1", "u1", "Task 1", task.Medium)
	t2, _ := task.NewTask("t2", "u1", "Task 2", task.Low)
	_ = repo.Save(context.Background(), t1)
	_ = repo.Save(context.Background(), t2)

	tasks, err := repo.FindByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("Expected 2 tasks, got %d", len(tasks))
	}
}

func TestTaskRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskRepository(db)

	tk, _ := task.NewTask("t1", "u1", "Test Task", task.Medium)
	_ = repo.Save(context.Background(), tk)

	err := repo.Delete(context.Background(), "t1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "t1")
	if found != nil {
		t.Error("Task should be deleted")
	}
}

func TestHabitRepository_SaveAndFindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewHabitRepository(db)

	h, _ := habit.NewHabit("h1", "u1", "Exercise")
	h.SetDescription("Daily exercise")
	h.RestoreStreak(5, 10, nil)

	err := repo.Save(context.Background(), h)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "h1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Title() != "Exercise" {
		t.Errorf("Title() = %v, want Exercise", found.Title())
	}
	if found.Streak().Current != 5 {
		t.Errorf("Streak.Current = %v, want 5", found.Streak().Current)
	}
}

func TestHabitRepository_FindByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewHabitRepository(db)

	h1, _ := habit.NewHabit("h1", "u1", "Exercise")
	h2, _ := habit.NewHabit("h2", "u1", "Reading")
	_ = repo.Save(context.Background(), h1)
	_ = repo.Save(context.Background(), h2)

	habits, err := repo.FindByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}
	if len(habits) != 2 {
		t.Fatalf("Expected 2 habits, got %d", len(habits))
	}
}

func TestHabitRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewHabitRepository(db)

	h, _ := habit.NewHabit("h1", "u1", "Exercise")
	_ = repo.Save(context.Background(), h)

	err := repo.Delete(context.Background(), "h1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "h1")
	if found != nil {
		t.Error("Habit should be deleted")
	}
}

func TestFinanceRepository_SaveAndFindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewFinanceRepository(db)

	now := time.Now()
	txn, _ := finance.NewTransaction("tr1", "u1", 100.0, "food", finance.Expense, now)
	txn.SetDescription("Lunch")

	err := repo.Save(context.Background(), txn)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "tr1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Amount() != 100.0 {
		t.Errorf("Amount() = %v, want 100.0", found.Amount())
	}
	if found.Category() != "food" {
		t.Errorf("Category() = %v, want food", found.Category())
	}
	if found.Description() != "Lunch" {
		t.Errorf("Description() = %v, want Lunch", found.Description())
	}
}

func TestFinanceRepository_FindByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewFinanceRepository(db)

	now := time.Now()
	t1, _ := finance.NewTransaction("tr1", "u1", 100.0, "food", finance.Expense, now)
	t2, _ := finance.NewTransaction("tr2", "u1", 50.0, "transport", finance.Expense, now)
	_ = repo.Save(context.Background(), t1)
	_ = repo.Save(context.Background(), t2)

	from := now.AddDate(0, -1, 0)
	to := now.AddDate(0, 1, 0)
	transactions, err := repo.FindByUserID(context.Background(), "u1", from, to)
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}
	if len(transactions) != 2 {
		t.Fatalf("Expected 2 transactions, got %d", len(transactions))
	}
}

func TestFinanceRepository_GetBalance(t *testing.T) {
	db := setupTestDB(t)
	repo := NewFinanceRepository(db)

	now := time.Now()
	income, _ := finance.NewTransaction("tr1", "u1", 5000.0, "salary", finance.Income, now)
	expense, _ := finance.NewTransaction("tr2", "u1", 1000.0, "food", finance.Expense, now)
	_ = repo.Save(context.Background(), income)
	_ = repo.Save(context.Background(), expense)

	balance, err := repo.GetBalance(context.Background(), "u1")
	if err != nil {
		t.Fatalf("GetBalance() error = %v", err)
	}
	if balance != 4000.0 {
		t.Errorf("Balance = %v, want 4000.0", balance)
	}
}

func TestFinanceRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewFinanceRepository(db)

	now := time.Now()
	txn, _ := finance.NewTransaction("tr1", "u1", 100.0, "food", finance.Expense, now)
	_ = repo.Save(context.Background(), txn)

	err := repo.Delete(context.Background(), "tr1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "tr1")
	if found != nil {
		t.Error("Transaction should be deleted")
	}
}

func TestReminderRepository_SaveAndFindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewReminderRepository(db)

	future := time.Now().Add(time.Hour)
	rem := reminder.RestoreReminder("rem1", "u1", "Meeting", future, reminder.Once, true, time.Now())

	err := repo.Save(context.Background(), rem)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "rem1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Message() != "Meeting" {
		t.Errorf("Message() = %v, want Meeting", found.Message())
	}
	if !found.IsActive() {
		t.Error("Reminder should be active")
	}
}

func TestReminderRepository_FindByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewReminderRepository(db)

	future := time.Now().Add(time.Hour)
	r1 := reminder.RestoreReminder("rem1", "u1", "Reminder 1", future, reminder.Once, true, time.Now())
	r2 := reminder.RestoreReminder("rem2", "u1", "Reminder 2", future, reminder.Daily, true, time.Now())
	_ = repo.Save(context.Background(), r1)
	_ = repo.Save(context.Background(), r2)

	reminders, err := repo.FindByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}
	if len(reminders) != 2 {
		t.Fatalf("Expected 2 reminders, got %d", len(reminders))
	}
}

func TestReminderRepository_FindDue(t *testing.T) {
	db := setupTestDB(t)
	repo := NewReminderRepository(db)

	past := time.Now().Add(-time.Minute)
	future := time.Now().Add(time.Hour)
	r1 := reminder.RestoreReminder("rem1", "u1", "Due Reminder", past, reminder.Once, true, time.Now())
	r2 := reminder.RestoreReminder("rem2", "u1", "Future Reminder", future, reminder.Once, true, time.Now())
	_ = repo.Save(context.Background(), r1)
	_ = repo.Save(context.Background(), r2)

	due, err := repo.FindDue(context.Background(), time.Now().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("FindDue() error = %v", err)
	}
	if len(due) != 1 {
		t.Fatalf("Expected 1 due reminder, got %d", len(due))
	}
	if due[0].ID() != "rem1" {
		t.Errorf("Due reminder ID = %v, want rem1", due[0].ID())
	}
}

func TestReminderRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewReminderRepository(db)

	future := time.Now().Add(time.Hour)
	rem := reminder.RestoreReminder("rem1", "u1", "Meeting", future, reminder.Once, true, time.Now())
	_ = repo.Save(context.Background(), rem)

	err := repo.Delete(context.Background(), "rem1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "rem1")
	if found != nil {
		t.Error("Reminder should be deleted")
	}
}

func TestNoteRepository_SearchByTag(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n1, _ := note.NewNoteWithID("n1", "u1", "Work Note", "Content")
	_ = n1.AddTag("work")
	n2, _ := note.NewNoteWithID("n2", "u1", "Personal Note", "Content")
	_ = n2.AddTag("personal")
	_ = repo.Save(context.Background(), n1)
	_ = repo.Save(context.Background(), n2)

	results, err := repo.SearchByTag(context.Background(), "u1", "work")
	if err != nil {
		t.Fatalf("SearchByTag() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if results[0].Title() != "Work Note" {
		t.Errorf("Title() = %v, want Work Note", results[0].Title())
	}
}

func TestNoteRepository_ArchiveByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n, _ := note.NewNoteWithID("n1", "u1", "Test", "Content")
	_ = repo.Save(context.Background(), n)

	err := repo.ArchiveByID(context.Background(), "n1")
	if err != nil {
		t.Fatalf("ArchiveByID() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "n1")
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if !found.IsArchived() {
		t.Error("Note should be archived")
	}
}

func TestNoteRepository_UnarchiveByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n, _ := note.NewNoteWithID("n1", "u1", "Test", "Content")
	_ = repo.Save(context.Background(), n)
	_ = repo.ArchiveByID(context.Background(), "n1")

	err := repo.UnarchiveByID(context.Background(), "n1")
	if err != nil {
		t.Fatalf("UnarchiveByID() error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "n1")
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.IsArchived() {
		t.Error("Note should not be archived after unarchive")
	}
}

func TestNoteRepository_ListArchived(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n1, _ := note.NewNoteWithID("n1", "u1", "Active Note", "Content")
	n2, _ := note.NewNoteWithID("n2", "u1", "Archived Note", "Content")
	_ = n2.Archive()
	_ = repo.Save(context.Background(), n1)
	_ = repo.Save(context.Background(), n2)

	results, err := repo.ListArchived(context.Background(), "u1", note.ArchiveCriteria{})
	if err != nil {
		t.Fatalf("ListArchived() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("Expected 2 results (ListArchived returns all), got %d", len(results))
	}
}

func TestNoteRepository_SearchAdvanced(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n1, _ := note.NewNoteWithID("n1", "u1", "Meeting Notes", "Discuss project")
	n2, _ := note.NewNoteWithID("n2", "u1", "Shopping List", "Buy groceries")
	_ = repo.Save(context.Background(), n1)
	_ = repo.Save(context.Background(), n2)

	results, total, err := repo.SearchAdvanced(context.Background(), "u1", note.SearchCriteria{Query: "meeting"})
	if err != nil {
		t.Fatalf("SearchAdvanced() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if total != 1 {
		t.Errorf("Total = %v, want 1", total)
	}
}

func TestNoteRepository_GetTagCounts(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n1, _ := note.NewNoteWithID("n1", "u1", "Note 1", "Content")
	_ = n1.AddTag("work")
	n2, _ := note.NewNoteWithID("n2", "u1", "Note 2", "Content")
	_ = n2.AddTag("work")
	n3, _ := note.NewNoteWithID("n3", "u1", "Note 3", "Content")
	_ = n3.AddTag("personal")
	_ = repo.Save(context.Background(), n1)
	_ = repo.Save(context.Background(), n2)
	_ = repo.Save(context.Background(), n3)

	counts, err := repo.GetTagCounts(context.Background(), "u1")
	if err != nil {
		t.Fatalf("GetTagCounts() error = %v", err)
	}
	if counts["work"] != 2 {
		t.Errorf("work count = %v, want 2", counts["work"])
	}
	if counts["personal"] != 1 {
		t.Errorf("personal count = %v, want 1", counts["personal"])
	}
}

func TestNoteRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	found, err := repo.FindByID(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found != nil {
		t.Error("FindByID() should return nil for non-existing note")
	}
}

func TestNoteRepository_FindByUserID_WithArchived(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n1, _ := note.NewNoteWithID("n1", "u1", "Active", "Content")
	n2, _ := note.NewNoteWithID("n2", "u1", "Archived", "Content")
	_ = n2.Archive()
	_ = repo.Save(context.Background(), n1)
	_ = repo.Save(context.Background(), n2)

	notes, err := repo.FindByUserID(context.Background(), "u1", true)
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("Expected 2 notes with archived, got %d", len(notes))
	}

	notes, err = repo.FindByUserID(context.Background(), "u1", false)
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}
	if len(notes) != 1 {
		t.Fatalf("Expected 1 note without archived, got %d", len(notes))
	}
}

func TestNoteRepository_Save_WithArchived(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n, _ := note.NewNoteWithID("n1", "u1", "Test", "Content")
	_ = n.Archive()

	err := repo.Save(context.Background(), n)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "n1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if !found.IsArchived() {
		t.Error("Note should be archived")
	}
}

func TestNoteRepository_Save_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := NewNoteRepository(db)

	n, _ := note.NewNoteWithID("n1", "u1", "Old Title", "Old Content")
	_ = repo.Save(context.Background(), n)

	_ = n.UpdateTitle("New Title")
	_ = n.UpdateContent("New Content")
	err := repo.Save(context.Background(), n)
	if err != nil {
		t.Fatalf("Save() update error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "n1")
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Title() != "New Title" {
		t.Errorf("Title() = %v, want New Title", found.Title())
	}
	if found.Content() != "New Content" {
		t.Errorf("Content() = %v, want New Content", found.Content())
	}
}

func TestTaskRepository_Save_WithOptionalFields(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskRepository(db)

	deadline := time.Now().Add(24 * time.Hour)
	tk, _ := task.NewTask("t1", "u1", "Test Task", task.High)
	tk.SetDescription("Important task")
	tk.SetDeadline(deadline)

	err := repo.Save(context.Background(), tk)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "t1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Description() != "Important task" {
		t.Errorf("Description() = %v, want 'Important task'", found.Description())
	}
	if found.Deadline() == nil {
		t.Fatal("Deadline() should not be nil")
	}
}

func TestTaskRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskRepository(db)

	found, err := repo.FindByID(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found != nil {
		t.Error("FindByID() should return nil for non-existing task")
	}
}

func TestHabitRepository_Save_WithOptionalFields(t *testing.T) {
	db := setupTestDB(t)
	repo := NewHabitRepository(db)

	h, _ := habit.NewHabit("h1", "u1", "Exercise")
	h.SetDescription("Daily exercise")
	lastCheckIn := time.Now()
	h.RestoreStreak(5, 10, &lastCheckIn)

	err := repo.Save(context.Background(), h)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "h1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Description() != "Daily exercise" {
		t.Errorf("Description() = %v, want 'Daily exercise'", found.Description())
	}
	if found.Streak().Current != 5 {
		t.Errorf("Streak.Current = %v, want 5", found.Streak().Current)
	}
	if found.Streak().Max != 10 {
		t.Errorf("Streak.Max = %v, want 10", found.Streak().Max)
	}
}

func TestHabitRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewHabitRepository(db)

	found, err := repo.FindByID(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found != nil {
		t.Error("FindByID() should return nil for non-existing habit")
	}
}

func TestFinanceRepository_Save_WithDescription(t *testing.T) {
	db := setupTestDB(t)
	repo := NewFinanceRepository(db)

	now := time.Now()
	txn, _ := finance.NewTransaction("tr1", "u1", 100.0, "food", finance.Expense, now)
	txn.SetDescription("Lunch at restaurant")

	err := repo.Save(context.Background(), txn)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(context.Background(), "tr1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Description() != "Lunch at restaurant" {
		t.Errorf("Description() = %v, want 'Lunch at restaurant'", found.Description())
	}
}

func TestFinanceRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewFinanceRepository(db)

	found, err := repo.FindByID(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found != nil {
		t.Error("FindByID() should return nil for non-existing transaction")
	}
}

func TestFinanceRepository_GetBalance_Empty(t *testing.T) {
	db := setupTestDB(t)
	repo := NewFinanceRepository(db)

	balance, err := repo.GetBalance(context.Background(), "u1")
	if err != nil {
		t.Fatalf("GetBalance() error = %v", err)
	}
	if balance != 0 {
		t.Errorf("Balance = %v, want 0", balance)
	}
}

func TestReminderRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewReminderRepository(db)

	found, err := repo.FindByID(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found != nil {
		t.Error("FindByID() should return nil for non-existing reminder")
	}
}

func TestReminderRepository_Save_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := NewReminderRepository(db)

	future := time.Now().Add(time.Hour)
	rem := reminder.RestoreReminder("rem1", "u1", "Meeting", future, reminder.Once, true, time.Now())
	_ = repo.Save(context.Background(), rem)

	rem.Deactivate()
	err := repo.Save(context.Background(), rem)
	if err != nil {
		t.Fatalf("Save() update error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "rem1")
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.IsActive() {
		t.Error("Reminder should be inactive after update")
	}
}

func TestUserRepository_Save_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	u, _ := user.NewUser("u1", 12345, "oldname")
	_ = repo.Save(context.Background(), u)

	_ = u.UpdateName("newname")
	_ = u.SetLanguage("uk")
	_ = u.SetTimezone("Europe/Kyiv")
	_ = u.SetOnboardingStatus(user.OnboardingCompleted)
	err := repo.Save(context.Background(), u)
	if err != nil {
		t.Fatalf("Save() update error = %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "u1")
	if found == nil {
		t.Fatal("FindByID() returned nil")
	}
	if found.Name() != "newname" {
		t.Errorf("Name() = %v, want newname", found.Name())
	}
	if found.Language().Value() != "uk" {
		t.Errorf("Language() = %v, want uk", found.Language().Value())
	}
	if found.Timezone().Value() != "Europe/Kyiv" {
		t.Errorf("Timezone() = %v, want Europe/Kyiv", found.Timezone().Value())
	}
	if found.OnboardingStatus() != user.OnboardingCompleted {
		t.Errorf("OnboardingStatus() = %v, want completed", found.OnboardingStatus())
	}
}

func TestUserRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	found, err := repo.FindByID(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found != nil {
		t.Error("FindByID() should return nil for non-existing user")
	}
}

func TestUserRepository_ListAll_Empty(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	users, err := repo.ListAll(context.Background())
	if err != nil {
		t.Fatalf("ListAll() error = %v", err)
	}
	if len(users) != 0 {
		t.Errorf("Expected 0 users, got %d", len(users))
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
