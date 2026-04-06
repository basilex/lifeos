package handlers

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/basilex/lifeos/internal/application/finance"
	"github.com/basilex/lifeos/internal/application/habit"
	"github.com/basilex/lifeos/internal/application/note"
	"github.com/basilex/lifeos/internal/application/reminder"
	"github.com/basilex/lifeos/internal/application/task"
	telebot "gopkg.in/telebot.v3"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
}

// --- Mock telebot.Context ---

type mockContext struct {
	args         []string
	data         string
	text         string
	sender       *telebot.User
	callback     *telebot.Callback
	sendCalls    []mockSendCall
	editCalls    []mockEditCall
	respondCalls []*telebot.CallbackResponse
	deleteCalled bool
	sendErr      error
	editErr      error
	respondErr   error
	deleteErr    error
}

type mockSendCall struct {
	what interface{}
	opts []interface{}
}

type mockEditCall struct {
	what interface{}
	opts []interface{}
}

func (m *mockContext) Bot() *telebot.Bot                           { return nil }
func (m *mockContext) Update() telebot.Update                      { return telebot.Update{} }
func (m *mockContext) Message() *telebot.Message                   { return nil }
func (m *mockContext) Callback() *telebot.Callback                 { return m.callback }
func (m *mockContext) Query() *telebot.Query                       { return nil }
func (m *mockContext) InlineResult() *telebot.InlineResult         { return nil }
func (m *mockContext) ShippingQuery() *telebot.ShippingQuery       { return nil }
func (m *mockContext) PreCheckoutQuery() *telebot.PreCheckoutQuery { return nil }
func (m *mockContext) Poll() *telebot.Poll                         { return nil }
func (m *mockContext) PollAnswer() *telebot.PollAnswer             { return nil }
func (m *mockContext) ChatMember() *telebot.ChatMemberUpdate       { return nil }
func (m *mockContext) ChatJoinRequest() *telebot.ChatJoinRequest   { return nil }
func (m *mockContext) Topic() *telebot.Topic                       { return nil }
func (m *mockContext) Boost() *telebot.BoostUpdated                { return nil }
func (m *mockContext) BoostRemoved() *telebot.BoostRemoved         { return nil }
func (m *mockContext) Migration() (int64, int64)                   { return 0, 0 }
func (m *mockContext) Sender() *telebot.User                       { return m.sender }
func (m *mockContext) Chat() *telebot.Chat                         { return nil }
func (m *mockContext) Recipient() telebot.Recipient                { return nil }
func (m *mockContext) Text() string                                { return m.text }
func (m *mockContext) Entities() telebot.Entities                  { return nil }
func (m *mockContext) Data() string                                { return m.data }
func (m *mockContext) Args() []string                              { return m.args }
func (m *mockContext) Send(what interface{}, opts ...interface{}) error {
	m.sendCalls = append(m.sendCalls, mockSendCall{what: what, opts: opts})
	return m.sendErr
}
func (m *mockContext) SendAlbum(a telebot.Album, opts ...interface{}) error      { return nil }
func (m *mockContext) Reply(what interface{}, opts ...interface{}) error         { return nil }
func (m *mockContext) Forward(msg telebot.Editable, opts ...interface{}) error   { return nil }
func (m *mockContext) ForwardTo(to telebot.Recipient, opts ...interface{}) error { return nil }
func (m *mockContext) Edit(what interface{}, opts ...interface{}) error {
	m.editCalls = append(m.editCalls, mockEditCall{what: what, opts: opts})
	return m.editErr
}
func (m *mockContext) EditCaption(caption string, opts ...interface{}) error   { return nil }
func (m *mockContext) EditOrSend(what interface{}, opts ...interface{}) error  { return nil }
func (m *mockContext) EditOrReply(what interface{}, opts ...interface{}) error { return nil }
func (m *mockContext) Delete() error {
	m.deleteCalled = true
	return m.deleteErr
}
func (m *mockContext) DeleteAfter(d time.Duration) *time.Timer  { return nil }
func (m *mockContext) Notify(action telebot.ChatAction) error   { return nil }
func (m *mockContext) Ship(what ...interface{}) error           { return nil }
func (m *mockContext) Accept(errorMessage ...string) error      { return nil }
func (m *mockContext) Answer(resp *telebot.QueryResponse) error { return nil }
func (m *mockContext) Respond(resp ...*telebot.CallbackResponse) error {
	if len(resp) > 0 {
		m.respondCalls = append(m.respondCalls, resp[0])
	}
	return m.respondErr
}
func (m *mockContext) RespondText(text string) error   { return nil }
func (m *mockContext) RespondAlert(text string) error  { return nil }
func (m *mockContext) Get(key string) interface{}      { return nil }
func (m *mockContext) Set(key string, val interface{}) {}

// --- Mock Services ---

type mockTaskService struct {
	createTaskFn   func(ctx context.Context, cmd task.CreateTaskCommand) (*task.TaskDTO, error)
	getTaskByIDFn  func(ctx context.Context, id string) (*task.TaskDTO, error)
	updateTaskFn   func(ctx context.Context, id string, title string) error
	completeTaskFn func(ctx context.Context, id string) error
	listTasksFn    func(ctx context.Context, userID string) ([]*task.TaskDTO, error)
	deleteTaskFn   func(ctx context.Context, id string) error
}

func (m *mockTaskService) CreateTask(ctx context.Context, cmd task.CreateTaskCommand) (*task.TaskDTO, error) {
	return m.createTaskFn(ctx, cmd)
}
func (m *mockTaskService) GetTaskByID(ctx context.Context, id string) (*task.TaskDTO, error) {
	return m.getTaskByIDFn(ctx, id)
}
func (m *mockTaskService) UpdateTask(ctx context.Context, id string, title string) error {
	return m.updateTaskFn(ctx, id, title)
}
func (m *mockTaskService) CompleteTask(ctx context.Context, id string) error {
	return m.completeTaskFn(ctx, id)
}
func (m *mockTaskService) ListTasks(ctx context.Context, userID string) ([]*task.TaskDTO, error) {
	return m.listTasksFn(ctx, userID)
}
func (m *mockTaskService) DeleteTask(ctx context.Context, id string) error {
	return m.deleteTaskFn(ctx, id)
}

type mockHabitService struct {
	createHabitFn func(ctx context.Context, cmd habit.CreateHabitCommand) (*habit.HabitDTO, error)
	getByIDFn     func(ctx context.Context, id string) (*habit.HabitDTO, error)
	updateHabitFn func(ctx context.Context, id string, title string) error
	markHabitFn   func(ctx context.Context, id string) error
	listHabitsFn  func(ctx context.Context, userID string) ([]*habit.HabitDTO, error)
	deleteHabitFn func(ctx context.Context, id string) error
}

func (m *mockHabitService) CreateHabit(ctx context.Context, cmd habit.CreateHabitCommand) (*habit.HabitDTO, error) {
	return m.createHabitFn(ctx, cmd)
}
func (m *mockHabitService) GetHabitByID(ctx context.Context, id string) (*habit.HabitDTO, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockHabitService) UpdateHabit(ctx context.Context, id string, title string) error {
	return m.updateHabitFn(ctx, id, title)
}
func (m *mockHabitService) MarkHabit(ctx context.Context, id string) error {
	return m.markHabitFn(ctx, id)
}
func (m *mockHabitService) ListHabits(ctx context.Context, userID string) ([]*habit.HabitDTO, error) {
	return m.listHabitsFn(ctx, userID)
}
func (m *mockHabitService) DeleteHabit(ctx context.Context, id string) error {
	return m.deleteHabitFn(ctx, id)
}

type mockFinanceService struct {
	addTransactionFn  func(ctx context.Context, cmd finance.AddTransactionCommand) (*finance.TransactionDTO, error)
	getMonthlyStatsFn func(ctx context.Context, userID string, month time.Month, year int) (*finance.FinanceStatsDTO, error)
	listRecentFn      func(ctx context.Context, userID string, limit int) ([]*finance.TransactionDTO, error)
	deleteFn          func(ctx context.Context, id string) error
}

func (m *mockFinanceService) AddTransaction(ctx context.Context, cmd finance.AddTransactionCommand) (*finance.TransactionDTO, error) {
	return m.addTransactionFn(ctx, cmd)
}
func (m *mockFinanceService) GetMonthlyStats(ctx context.Context, userID string, month time.Month, year int) (*finance.FinanceStatsDTO, error) {
	return m.getMonthlyStatsFn(ctx, userID, month, year)
}
func (m *mockFinanceService) ListRecentTransactions(ctx context.Context, userID string, limit int) ([]*finance.TransactionDTO, error) {
	return m.listRecentFn(ctx, userID, limit)
}
func (m *mockFinanceService) DeleteTransaction(ctx context.Context, id string) error {
	return m.deleteFn(ctx, id)
}

type mockReminderService struct {
	createFn  func(ctx context.Context, cmd reminder.CreateReminderCommand) (*reminder.ReminderDTO, error)
	getByIDFn func(ctx context.Context, id string) (*reminder.ReminderDTO, error)
	listFn    func(ctx context.Context, userID string) ([]*reminder.ReminderDTO, error)
	deleteFn  func(ctx context.Context, id string) error
}

func (m *mockReminderService) CreateReminder(ctx context.Context, cmd reminder.CreateReminderCommand) (*reminder.ReminderDTO, error) {
	return m.createFn(ctx, cmd)
}
func (m *mockReminderService) GetReminderByID(ctx context.Context, id string) (*reminder.ReminderDTO, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockReminderService) ListReminders(ctx context.Context, userID string) ([]*reminder.ReminderDTO, error) {
	return m.listFn(ctx, userID)
}
func (m *mockReminderService) DeleteReminder(ctx context.Context, id string) error {
	return m.deleteFn(ctx, id)
}

type mockNoteService struct {
	createNoteFn    func(ctx context.Context, cmd note.CreateNoteCommand) (*note.CreateNoteResult, error)
	updateNoteFn    func(ctx context.Context, cmd note.UpdateNoteCommand) (*note.UpdateNoteResult, error)
	archiveNoteFn   func(ctx context.Context, cmd note.ArchiveNoteCommand) (*note.ArchiveResult, error)
	unarchiveNoteFn func(ctx context.Context, cmd note.UnarchiveNoteCommand) (*note.UnarchiveResult, error)
	deleteNoteFn    func(ctx context.Context, cmd note.DeleteNoteCommand) (*note.DeleteResult, error)
}

func (m *mockNoteService) CreateNote(ctx context.Context, cmd note.CreateNoteCommand) (*note.CreateNoteResult, error) {
	return m.createNoteFn(ctx, cmd)
}
func (m *mockNoteService) UpdateNote(ctx context.Context, cmd note.UpdateNoteCommand) (*note.UpdateNoteResult, error) {
	return m.updateNoteFn(ctx, cmd)
}
func (m *mockNoteService) ArchiveNote(ctx context.Context, cmd note.ArchiveNoteCommand) (*note.ArchiveResult, error) {
	return m.archiveNoteFn(ctx, cmd)
}
func (m *mockNoteService) UnarchiveNote(ctx context.Context, cmd note.UnarchiveNoteCommand) (*note.UnarchiveResult, error) {
	return m.unarchiveNoteFn(ctx, cmd)
}
func (m *mockNoteService) DeleteNote(ctx context.Context, cmd note.DeleteNoteCommand) (*note.DeleteResult, error) {
	return m.deleteNoteFn(ctx, cmd)
}

type mockNoteQuery struct {
	listNotesFn      func(ctx context.Context, query note.ListNotesQuery) ([]*note.NoteDTO, error)
	getNoteByIDFn    func(ctx context.Context, query note.GetNoteByIDQuery) (*note.NoteDTO, error)
	searchNotesFn    func(ctx context.Context, query note.SearchNoteQuery) ([]*note.NoteDTO, error)
	searchAdvancedFn func(ctx context.Context, query note.SearchAdvancedQuery) (*note.NoteListResult, error)
	listArchivedFn   func(ctx context.Context, query note.ArchiveCriteriaQuery) ([]*note.NoteDTO, error)
	countByStatusFn  func(ctx context.Context, query note.CountNotesByStatusQuery) (*note.CountByStatusResult, error)
}

func (m *mockNoteQuery) ListNotes(ctx context.Context, query note.ListNotesQuery) ([]*note.NoteDTO, error) {
	return m.listNotesFn(ctx, query)
}
func (m *mockNoteQuery) GetNoteByID(ctx context.Context, query note.GetNoteByIDQuery) (*note.NoteDTO, error) {
	return m.getNoteByIDFn(ctx, query)
}
func (m *mockNoteQuery) SearchNotes(ctx context.Context, query note.SearchNoteQuery) ([]*note.NoteDTO, error) {
	return m.searchNotesFn(ctx, query)
}
func (m *mockNoteQuery) SearchAdvanced(ctx context.Context, query note.SearchAdvancedQuery) (*note.NoteListResult, error) {
	return m.searchAdvancedFn(ctx, query)
}
func (m *mockNoteQuery) ListArchived(ctx context.Context, query note.ArchiveCriteriaQuery) ([]*note.NoteDTO, error) {
	return m.listArchivedFn(ctx, query)
}
func (m *mockNoteQuery) CountByStatus(ctx context.Context, query note.CountNotesByStatusQuery) (*note.CountByStatusResult, error) {
	return m.countByStatusFn(ctx, query)
}

type mockNoteStats struct {
	getStatsFn func(ctx context.Context, query note.GetStatsQuery) (*note.NoteStatsResult, error)
}

func (m *mockNoteStats) GetStats(ctx context.Context, query note.GetStatsQuery) (*note.NoteStatsResult, error) {
	return m.getStatsFn(ctx, query)
}

type mockTagStats struct {
	getTagStatsFn func(ctx context.Context, query note.GetTagStatsQuery) (*note.TagStatsResult, error)
}

func (m *mockTagStats) GetTagStats(ctx context.Context, query note.GetTagStatsQuery) (*note.TagStatsResult, error) {
	return m.getTagStatsFn(ctx, query)
}

type mockMessage struct {
	text    string
	replyTo *telebot.Message
}

type mockContextWithMessage struct {
	*mockContext
	message *mockMessage
}

func (m *mockContextWithMessage) Message() *telebot.Message {
	if m.message == nil {
		return nil
	}
	return &telebot.Message{Text: m.message.text, ReplyTo: m.message.replyTo}
}

// --- Note Handler Tests ---

func TestNoteHandler_HandleStart(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleStart(ctx)
	if err != nil {
		t.Fatalf("HandleStart() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleStart_Callback(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1"},
	}

	err := h.HandleStart(ctx)
	if err != nil {
		t.Fatalf("HandleStart() error = %v", err)
	}
	if !ctx.deleteCalled {
		t.Error("Delete should be called for callback")
	}
}

func TestNoteHandler_HandleCreateNote_MissingArgs(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleCreateNote(ctx)
	if err != nil {
		t.Fatalf("HandleCreateNote() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleCreateNote_Success(t *testing.T) {
	ns := &mockNoteService{
		createNoteFn: func(ctx context.Context, cmd note.CreateNoteCommand) (*note.CreateNoteResult, error) {
			return &note.CreateNoteResult{
				NoteID:    "n_1",
				Title:     cmd.Title,
				CreatedAt: time.Now(),
			}, nil
		},
	}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"My Note", "Some content"},
	}

	err := h.HandleCreateNote(ctx)
	if err != nil {
		t.Fatalf("HandleCreateNote() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleListNotes_Empty(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{
		listNotesFn: func(ctx context.Context, query note.ListNotesQuery) ([]*note.NoteDTO, error) {
			return []*note.NoteDTO{}, nil
		},
	}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleListNotes(ctx)
	if err != nil {
		t.Fatalf("HandleListNotes() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleListNotes_Callback(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{
		listNotesFn: func(ctx context.Context, query note.ListNotesQuery) ([]*note.NoteDTO, error) {
			return []*note.NoteDTO{}, nil
		},
	}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1"},
	}

	err := h.HandleListNotes(ctx)
	if err != nil {
		t.Fatalf("HandleListNotes() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call for callback, got %d", len(ctx.editCalls))
	}
}

func TestNoteHandler_HandleListNotes_WithData(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{
		listNotesFn: func(ctx context.Context, query note.ListNotesQuery) ([]*note.NoteDTO, error) {
			return []*note.NoteDTO{
				{ID: "n_1", Title: "Note 1", Content: "Content 1"},
				{ID: "n_2", Title: "Note 2", Content: "Content 2"},
			}, nil
		},
	}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleListNotes(ctx)
	if err != nil {
		t.Fatalf("HandleListNotes() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleViewNote_NotFound(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{
		getNoteByIDFn: func(ctx context.Context, query note.GetNoteByIDQuery) (*note.NoteDTO, error) {
			return nil, nil
		},
	}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "n_1"},
		data:     "n_1",
	}

	err := h.HandleViewNote(ctx)
	if err != nil {
		t.Fatalf("HandleViewNote() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleViewNote_Success(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{
		getNoteByIDFn: func(ctx context.Context, query note.GetNoteByIDQuery) (*note.NoteDTO, error) {
			return &note.NoteDTO{
				ID:        "n_1",
				Title:     "Test Note",
				Content:   "Test Content",
				CreatedAt: time.Now(),
			}, nil
		},
	}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "n_1"},
		data:     "n_1",
	}

	err := h.HandleViewNote(ctx)
	if err != nil {
		t.Fatalf("HandleViewNote() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call, got %d", len(ctx.editCalls))
	}
}

func TestNoteHandler_HandleArchiveNoteCallback(t *testing.T) {
	ns := &mockNoteService{
		archiveNoteFn: func(ctx context.Context, cmd note.ArchiveNoteCommand) (*note.ArchiveResult, error) {
			return &note.ArchiveResult{ID: cmd.ID, ArchivedAt: time.Now()}, nil
		},
	}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "n_1"},
		data:     "n_1",
	}

	err := h.HandleArchiveNoteCallback(ctx)
	if err != nil {
		t.Fatalf("HandleArchiveNoteCallback() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call, got %d", len(ctx.editCalls))
	}
}

func TestNoteHandler_HandleDeleteNoteCallback(t *testing.T) {
	ns := &mockNoteService{
		deleteNoteFn: func(ctx context.Context, cmd note.DeleteNoteCommand) (*note.DeleteResult, error) {
			return &note.DeleteResult{ID: cmd.ID, Deleted: true}, nil
		},
	}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "n_1"},
		data:     "n_1",
	}

	err := h.HandleDeleteNoteCallback(ctx)
	if err != nil {
		t.Fatalf("HandleDeleteNoteCallback() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call, got %d", len(ctx.editCalls))
	}
}

func TestNoteHandler_HandleSearchNotes_MissingQuery(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleSearchNotes(ctx)
	if err != nil {
		t.Fatalf("HandleSearchNotes() should return nil (Send succeeds), got error = %v", err)
	}
}

func TestNoteHandler_HandleSearchNotes_NoResults(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{
		searchAdvancedFn: func(ctx context.Context, query note.SearchAdvancedQuery) (*note.NoteListResult, error) {
			return &note.NoteListResult{Notes: []*note.NoteDTO{}}, nil
		},
	}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"search query"},
	}

	err := h.HandleSearchNotes(ctx)
	if err != nil {
		t.Fatalf("HandleSearchNotes() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleSearchNotes_WithResults(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{
		searchAdvancedFn: func(ctx context.Context, query note.SearchAdvancedQuery) (*note.NoteListResult, error) {
			return &note.NoteListResult{
				Notes: []*note.NoteDTO{
					{ID: "n_1", Title: "Found Note"},
				},
			}, nil
		},
	}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"search"},
	}

	err := h.HandleSearchNotes(ctx)
	if err != nil {
		t.Fatalf("HandleSearchNotes() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleArchiveNote_MissingID(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleArchiveNote(ctx)
	if err != nil {
		t.Fatalf("HandleArchiveNote() should return nil (Send succeeds), got error = %v", err)
	}
}

func TestNoteHandler_HandleArchiveNote_Success(t *testing.T) {
	ns := &mockNoteService{
		archiveNoteFn: func(ctx context.Context, cmd note.ArchiveNoteCommand) (*note.ArchiveResult, error) {
			return &note.ArchiveResult{ID: cmd.ID, ArchivedAt: time.Now()}, nil
		},
	}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"n_1"},
	}

	err := h.HandleArchiveNote(ctx)
	if err != nil {
		t.Fatalf("HandleArchiveNote() error = %v", err)
	}
}

func TestNoteHandler_HandleUnarchiveNote_Success(t *testing.T) {
	ns := &mockNoteService{
		unarchiveNoteFn: func(ctx context.Context, cmd note.UnarchiveNoteCommand) (*note.UnarchiveResult, error) {
			return &note.UnarchiveResult{ID: cmd.ID, UpdatedAt: time.Now()}, nil
		},
	}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"n_1"},
	}

	err := h.HandleUnarchiveNote(ctx)
	if err != nil {
		t.Fatalf("HandleUnarchiveNote() error = %v", err)
	}
}

func TestNoteHandler_HandleDeleteNote_Success(t *testing.T) {
	ns := &mockNoteService{
		deleteNoteFn: func(ctx context.Context, cmd note.DeleteNoteCommand) (*note.DeleteResult, error) {
			return &note.DeleteResult{ID: cmd.ID, Deleted: true}, nil
		},
	}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"n_1"},
	}

	err := h.HandleDeleteNote(ctx)
	if err != nil {
		t.Fatalf("HandleDeleteNote() error = %v", err)
	}
}

func TestNoteHandler_HandleEditNoteCallback(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "n_1"},
		data:     "n_1",
	}

	err := h.HandleEditNoteCallback(ctx)
	if err != nil {
		t.Fatalf("HandleEditNoteCallback() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleText_NoReply(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContextWithMessage{
		mockContext: &mockContext{sender: &telebot.User{ID: 12345}},
		message:     &mockMessage{text: "just text"},
	}

	err := h.HandleText(ctx)
	if err != nil {
		t.Fatalf("HandleText() error = %v", err)
	}
}

func TestNoteHandler_HandleText_NoteEdit(t *testing.T) {
	ns := &mockNoteService{
		updateNoteFn: func(ctx context.Context, cmd note.UpdateNoteCommand) (*note.UpdateNoteResult, error) {
			return &note.UpdateNoteResult{NoteID: cmd.ID, UpdatedAt: time.Now()}, nil
		},
	}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContextWithMessage{
		mockContext: &mockContext{
			sender: &telebot.User{ID: 12345},
			text:   "New content",
		},
		message: &mockMessage{
			text:    "✏️ Редагування нотатки\n\n_ID: n_1",
			replyTo: &telebot.Message{Text: "✏️ Редагування нотатки\n\n_ID: n_1"},
		},
	}

	err := h.HandleText(ctx)
	if err != nil {
		t.Fatalf("HandleText() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestNoteHandler_HandleText_TaskEdit(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{
		updateTaskFn: func(ctx context.Context, id string, title string) error { return nil },
	}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContextWithMessage{
		mockContext: &mockContext{
			sender: &telebot.User{ID: 12345},
			text:   "New task title",
		},
		message: &mockMessage{
			replyTo: &telebot.Message{Text: "✏️ Редагування назви задачі\n\n_ID: t_1"},
		},
	}

	err := h.HandleText(ctx)
	if err != nil {
		t.Fatalf("HandleText() error = %v", err)
	}
}

func TestNoteHandler_HandleText_HabitEdit(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{
		updateHabitFn: func(ctx context.Context, id string, title string) error { return nil },
	}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())
	ctx := &mockContextWithMessage{
		mockContext: &mockContext{
			sender: &telebot.User{ID: 12345},
			text:   "New habit title",
		},
		message: &mockMessage{
			replyTo: &telebot.Message{Text: "✏️ Редагування назви звички\n\n_ID: h_1"},
		},
	}

	err := h.HandleText(ctx)
	if err != nil {
		t.Fatalf("HandleText() error = %v", err)
	}
}

func TestNoteHandler_buildMainMenu(t *testing.T) {
	ns := &mockNoteService{}
	nq := &mockNoteQuery{}
	nst := &mockNoteStats{}
	ts := &mockTagStats{}
	tsk := &mockTaskService{}
	hs := &mockHabitService{}
	h := NewNoteHandler(ns, nq, nst, ts, tsk, hs, nil, newTestLogger())

	menu := h.buildMainMenu()
	if menu == nil {
		t.Fatal("buildMainMenu() returned nil")
	}
	if !menu.ResizeKeyboard {
		t.Error("ResizeKeyboard should be true")
	}
}

// --- Task Handler Tests ---

func TestTaskHandler_HandleCreateTask_MissingArgs(t *testing.T) {
	h := NewTaskHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleCreateTask(ctx)
	if err != nil {
		t.Fatalf("HandleCreateTask() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestTaskHandler_HandleCreateTask_Success(t *testing.T) {
	svc := &mockTaskService{
		createTaskFn: func(ctx context.Context, cmd task.CreateTaskCommand) (*task.TaskDTO, error) {
			return &task.TaskDTO{
				ID:       "task_1",
				Title:    cmd.Title,
				Priority: "medium",
				Status:   "backlog",
			}, nil
		},
	}
	h := NewTaskHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"Test Task"},
	}

	err := h.HandleCreateTask(ctx)
	if err != nil {
		t.Fatalf("HandleCreateTask() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestTaskHandler_HandleListTasks_Empty(t *testing.T) {
	svc := &mockTaskService{
		listTasksFn: func(ctx context.Context, userID string) ([]*task.TaskDTO, error) {
			return []*task.TaskDTO{}, nil
		},
	}
	h := NewTaskHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleListTasks(ctx)
	if err != nil {
		t.Fatalf("HandleListTasks() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestTaskHandler_HandleListTasks_WithCallback(t *testing.T) {
	svc := &mockTaskService{
		listTasksFn: func(ctx context.Context, userID string) ([]*task.TaskDTO, error) {
			return []*task.TaskDTO{}, nil
		},
	}
	h := NewTaskHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1"},
	}

	err := h.HandleListTasks(ctx)
	if err != nil {
		t.Fatalf("HandleListTasks() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call for callback, got %d", len(ctx.editCalls))
	}
}

func TestTaskHandler_HandleListTasks_WithData(t *testing.T) {
	svc := &mockTaskService{
		listTasksFn: func(ctx context.Context, userID string) ([]*task.TaskDTO, error) {
			return []*task.TaskDTO{
				{ID: "t1", Title: "Task 1", Priority: "high", Status: "backlog"},
				{ID: "t2", Title: "Task 2", Priority: "low", Status: "done"},
			}, nil
		},
	}
	h := NewTaskHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleListTasks(ctx)
	if err != nil {
		t.Fatalf("HandleListTasks() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestTaskHandler_HandleCompleteTask_MissingID(t *testing.T) {
	h := NewTaskHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleCompleteTask(ctx)
	if err != nil {
		t.Fatalf("HandleCompleteTask() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestTaskHandler_HandleCompleteTask_Success(t *testing.T) {
	svc := &mockTaskService{
		completeTaskFn: func(ctx context.Context, id string) error { return nil },
	}
	h := NewTaskHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"task_1"},
	}

	err := h.HandleCompleteTask(ctx)
	if err != nil {
		t.Fatalf("HandleCompleteTask() error = %v", err)
	}
}

func TestTaskHandler_HandleCompleteTask_Callback(t *testing.T) {
	svc := &mockTaskService{
		completeTaskFn: func(ctx context.Context, id string) error { return nil },
	}
	h := NewTaskHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "task_1"},
	}

	err := h.HandleCompleteTask(ctx)
	if err != nil {
		t.Fatalf("HandleCompleteTask() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call for callback, got %d", len(ctx.editCalls))
	}
}

func TestTaskHandler_HandleViewTask_NotFound(t *testing.T) {
	svc := &mockTaskService{
		getTaskByIDFn: func(ctx context.Context, id string) (*task.TaskDTO, error) {
			return nil, nil
		},
	}
	h := NewTaskHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "task_1"},
		data:     "task_1",
	}

	err := h.HandleViewTask(ctx)
	if err != nil {
		t.Fatalf("HandleViewTask() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with not-found message, got %d", len(ctx.sendCalls))
	}
}

func TestTaskHandler_HandleDeleteTaskCallback(t *testing.T) {
	svc := &mockTaskService{
		deleteTaskFn: func(ctx context.Context, id string) error { return nil },
	}
	h := NewTaskHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "task_1"},
		data:     "task_1",
	}

	err := h.HandleDeleteTaskCallback(ctx)
	if err != nil {
		t.Fatalf("HandleDeleteTaskCallback() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call, got %d", len(ctx.editCalls))
	}
}

func TestTaskHandler_HandleEditTaskCallback(t *testing.T) {
	h := NewTaskHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "task_1"},
		data:     "task_1",
	}

	err := h.HandleEditTaskCallback(ctx)
	if err != nil {
		t.Fatalf("HandleEditTaskCallback() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

// --- Habit Handler Tests ---

func TestHabitHandler_HandleCreateHabit_MissingArgs(t *testing.T) {
	h := NewHabitHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleCreateHabit(ctx)
	if err != nil {
		t.Fatalf("HandleCreateHabit() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestHabitHandler_HandleCreateHabit_Success(t *testing.T) {
	svc := &mockHabitService{
		createHabitFn: func(ctx context.Context, cmd habit.CreateHabitCommand) (*habit.HabitDTO, error) {
			return &habit.HabitDTO{
				ID:    "h_1",
				Title: cmd.Title,
			}, nil
		},
	}
	h := NewHabitHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"Exercise"},
	}

	err := h.HandleCreateHabit(ctx)
	if err != nil {
		t.Fatalf("HandleCreateHabit() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestHabitHandler_HandleListHabits_Empty(t *testing.T) {
	svc := &mockHabitService{
		listHabitsFn: func(ctx context.Context, userID string) ([]*habit.HabitDTO, error) {
			return []*habit.HabitDTO{}, nil
		},
	}
	h := NewHabitHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleListHabits(ctx)
	if err != nil {
		t.Fatalf("HandleListHabits() error = %v", err)
	}
}

func TestHabitHandler_HandleListHabits_Callback(t *testing.T) {
	svc := &mockHabitService{
		listHabitsFn: func(ctx context.Context, userID string) ([]*habit.HabitDTO, error) {
			return []*habit.HabitDTO{}, nil
		},
	}
	h := NewHabitHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1"},
	}

	err := h.HandleListHabits(ctx)
	if err != nil {
		t.Fatalf("HandleListHabits() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call for callback, got %d", len(ctx.editCalls))
	}
}

func TestHabitHandler_HandleMarkHabit_MissingID(t *testing.T) {
	h := NewHabitHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleMarkHabit(ctx)
	if err != nil {
		t.Fatalf("HandleMarkHabit() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestHabitHandler_HandleMarkHabit_Success(t *testing.T) {
	svc := &mockHabitService{
		markHabitFn: func(ctx context.Context, id string) error { return nil },
	}
	h := NewHabitHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"h_1"},
	}

	err := h.HandleMarkHabit(ctx)
	if err != nil {
		t.Fatalf("HandleMarkHabit() error = %v", err)
	}
}

func TestHabitHandler_HandleViewHabit_NotFound(t *testing.T) {
	svc := &mockHabitService{
		getByIDFn: func(ctx context.Context, id string) (*habit.HabitDTO, error) {
			return nil, nil
		},
	}
	h := NewHabitHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "h_1"},
		data:     "h_1",
	}

	err := h.HandleViewHabit(ctx)
	if err != nil {
		t.Fatalf("HandleViewHabit() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with not-found message, got %d", len(ctx.sendCalls))
	}
}

func TestHabitHandler_HandleDeleteHabitCallback(t *testing.T) {
	svc := &mockHabitService{
		deleteHabitFn: func(ctx context.Context, id string) error { return nil },
	}
	h := NewHabitHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "h_1"},
		data:     "h_1",
	}

	err := h.HandleDeleteHabitCallback(ctx)
	if err != nil {
		t.Fatalf("HandleDeleteHabitCallback() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call, got %d", len(ctx.editCalls))
	}
}

func TestHabitHandler_HandleEditHabitCallback(t *testing.T) {
	h := NewHabitHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "h_1"},
		data:     "h_1",
	}

	err := h.HandleEditHabitCallback(ctx)
	if err != nil {
		t.Fatalf("HandleEditHabitCallback() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

// --- Finance Handler Tests ---

func TestFinanceHandler_HandleExpense_MissingArgs(t *testing.T) {
	h := NewFinanceHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleExpense(ctx)
	if err != nil {
		t.Fatalf("HandleExpense() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestFinanceHandler_HandleExpense_InvalidAmount(t *testing.T) {
	h := NewFinanceHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"not_a_number", "food"},
	}

	err := h.HandleExpense(ctx)
	if err != nil {
		t.Fatalf("HandleExpense() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestFinanceHandler_HandleExpense_Success(t *testing.T) {
	svc := &mockFinanceService{
		addTransactionFn: func(ctx context.Context, cmd finance.AddTransactionCommand) (*finance.TransactionDTO, error) {
			return &finance.TransactionDTO{
				ID:       "tr_1",
				Amount:   cmd.Amount,
				Category: cmd.Category,
				Type:     "expense",
			}, nil
		},
	}
	h := NewFinanceHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"150.50", "food", "Lunch"},
	}

	err := h.HandleExpense(ctx)
	if err != nil {
		t.Fatalf("HandleExpense() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestFinanceHandler_HandleIncome_Success(t *testing.T) {
	svc := &mockFinanceService{
		addTransactionFn: func(ctx context.Context, cmd finance.AddTransactionCommand) (*finance.TransactionDTO, error) {
			return &finance.TransactionDTO{
				ID:       "tr_1",
				Amount:   cmd.Amount,
				Category: cmd.Category,
				Type:     "income",
			}, nil
		},
	}
	h := NewFinanceHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"5000", "salary"},
	}

	err := h.HandleIncome(ctx)
	if err != nil {
		t.Fatalf("HandleIncome() error = %v", err)
	}
}

func TestFinanceHandler_HandleStats_Success(t *testing.T) {
	svc := &mockFinanceService{
		getMonthlyStatsFn: func(ctx context.Context, userID string, month time.Month, year int) (*finance.FinanceStatsDTO, error) {
			return &finance.FinanceStatsDTO{
				TotalIncome:  5000,
				TotalExpense: 2000,
				Balance:      3000,
			}, nil
		},
	}
	h := NewFinanceHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleStats(ctx)
	if err != nil {
		t.Fatalf("HandleStats() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestFinanceHandler_HandleListTransactions_Empty(t *testing.T) {
	svc := &mockFinanceService{
		listRecentFn: func(ctx context.Context, userID string, limit int) ([]*finance.TransactionDTO, error) {
			return []*finance.TransactionDTO{}, nil
		},
	}
	h := NewFinanceHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleListTransactions(ctx)
	if err != nil {
		t.Fatalf("HandleListTransactions() error = %v", err)
	}
}

func TestFinanceHandler_HandleListTransactions_WithData(t *testing.T) {
	svc := &mockFinanceService{
		listRecentFn: func(ctx context.Context, userID string, limit int) ([]*finance.TransactionDTO, error) {
			return []*finance.TransactionDTO{
				{ID: "tr_1", Amount: 100, Category: "food", Type: "expense", Date: time.Now()},
			}, nil
		},
	}
	h := NewFinanceHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleListTransactions(ctx)
	if err != nil {
		t.Fatalf("HandleListTransactions() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestFinanceHandler_HandleDeleteTransactionCallback(t *testing.T) {
	svc := &mockFinanceService{
		deleteFn: func(ctx context.Context, id string) error { return nil },
	}
	h := NewFinanceHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "tr_1"},
		data:     "tr_1",
	}

	err := h.HandleDeleteTransactionCallback(ctx)
	if err != nil {
		t.Fatalf("HandleDeleteTransactionCallback() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call, got %d", len(ctx.editCalls))
	}
}

// --- Reminder Handler Tests ---

func TestReminderHandler_HandleRemind_MissingArgs(t *testing.T) {
	h := NewReminderHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleRemind(ctx)
	if err != nil {
		t.Fatalf("HandleRemind() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestReminderHandler_HandleRemind_InvalidTime(t *testing.T) {
	h := NewReminderHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"invalid", "message"},
	}

	err := h.HandleRemind(ctx)
	if err != nil {
		t.Fatalf("HandleRemind() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestReminderHandler_HandleRemind_Success(t *testing.T) {
	svc := &mockReminderService{
		createFn: func(ctx context.Context, cmd reminder.CreateReminderCommand) (*reminder.ReminderDTO, error) {
			return &reminder.ReminderDTO{
				ID:        "rem_1",
				Message:   cmd.Message,
				RemindAt:  cmd.RemindAt,
				Frequency: "once",
			}, nil
		},
	}
	h := NewReminderHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"15:30", "Buy bread"},
	}

	err := h.HandleRemind(ctx)
	if err != nil {
		t.Fatalf("HandleRemind() error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call, got %d", len(ctx.sendCalls))
	}
}

func TestReminderHandler_HandleRemind_FullDateTime(t *testing.T) {
	svc := &mockReminderService{
		createFn: func(ctx context.Context, cmd reminder.CreateReminderCommand) (*reminder.ReminderDTO, error) {
			return &reminder.ReminderDTO{
				ID:        "rem_1",
				Message:   cmd.Message,
				RemindAt:  cmd.RemindAt,
				Frequency: "once",
			}, nil
		},
	}
	h := NewReminderHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{"31.12.2026 23:59", "New Year"},
	}

	err := h.HandleRemind(ctx)
	if err != nil {
		t.Fatalf("HandleRemind() error = %v", err)
	}
}

func TestReminderHandler_HandleListReminders_Empty(t *testing.T) {
	svc := &mockReminderService{
		listFn: func(ctx context.Context, userID string) ([]*reminder.ReminderDTO, error) {
			return []*reminder.ReminderDTO{}, nil
		},
	}
	h := NewReminderHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
	}

	err := h.HandleListReminders(ctx)
	if err != nil {
		t.Fatalf("HandleListReminders() error = %v", err)
	}
}

func TestReminderHandler_HandleListReminders_Callback(t *testing.T) {
	svc := &mockReminderService{
		listFn: func(ctx context.Context, userID string) ([]*reminder.ReminderDTO, error) {
			return []*reminder.ReminderDTO{}, nil
		},
	}
	h := NewReminderHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1"},
	}

	err := h.HandleListReminders(ctx)
	if err != nil {
		t.Fatalf("HandleListReminders() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call for callback, got %d", len(ctx.editCalls))
	}
}

func TestReminderHandler_HandleViewReminder_NotFound(t *testing.T) {
	svc := &mockReminderService{
		getByIDFn: func(ctx context.Context, id string) (*reminder.ReminderDTO, error) {
			return nil, nil
		},
	}
	h := NewReminderHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "rem_1"},
		data:     "rem_1",
	}

	err := h.HandleViewReminder(ctx)
	if err != nil {
		t.Fatalf("HandleViewReminder() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with not-found message, got %d", len(ctx.sendCalls))
	}
}

func TestReminderHandler_HandleDeleteReminder_MissingID(t *testing.T) {
	h := NewReminderHandler(nil, newTestLogger())
	ctx := &mockContext{
		sender: &telebot.User{ID: 12345},
		args:   []string{},
	}

	err := h.HandleDeleteReminder(ctx)
	if err != nil {
		t.Fatalf("HandleDeleteReminder() should return nil (Send succeeds), got error = %v", err)
	}
	if len(ctx.sendCalls) != 1 {
		t.Fatalf("Expected 1 send call with error message, got %d", len(ctx.sendCalls))
	}
}

func TestReminderHandler_HandleDeleteReminder_Success(t *testing.T) {
	svc := &mockReminderService{
		deleteFn: func(ctx context.Context, id string) error { return nil },
	}
	h := NewReminderHandler(svc, newTestLogger())
	ctx := &mockContext{
		sender:   &telebot.User{ID: 12345},
		callback: &telebot.Callback{ID: "cb1", Data: "rem_1"},
		data:     "rem_1",
	}

	err := h.HandleDeleteReminder(ctx)
	if err != nil {
		t.Fatalf("HandleDeleteReminder() error = %v", err)
	}
	if len(ctx.editCalls) != 1 {
		t.Fatalf("Expected 1 edit call, got %d", len(ctx.editCalls))
	}
}
