package note

import (
	"context"
	"testing"

	"github.com/basilex/lifeos/internal/domain/note"
)

type mockNoteRepoFull struct {
	notes         map[note.NoteID]*note.Note
	saved         bool
	deleted       bool
	exists        bool
	findErr       error
	deleteErr     error
	findByUserID  []*note.Note
	searchByText  []*note.Note
	searchByTag   []*note.Note
	listArchived  []*note.Note
	countByStatus int64
	tagCounts     map[string]int64
}

func NewMockNoteRepoFull() *mockNoteRepoFull {
	return &mockNoteRepoFull{
		notes: make(map[note.NoteID]*note.Note),
	}
}

func (m *mockNoteRepoFull) Save(ctx context.Context, n *note.Note) error {
	m.notes[n.ID()] = n
	m.saved = true
	return nil
}

func (m *mockNoteRepoFull) FindByID(ctx context.Context, id note.NoteID) (*note.Note, error) {
	n, ok := m.notes[id]
	if !ok {
		return nil, m.findErr
	}
	return n, nil
}

func (m *mockNoteRepoFull) Exists(ctx context.Context, id note.NoteID) (bool, error) {
	_, ok := m.notes[id]
	return ok || m.exists, nil
}

func (m *mockNoteRepoFull) FindByUserID(ctx context.Context, userID string, withArchived bool) ([]*note.Note, error) {
	return m.findByUserID, nil
}

func (m *mockNoteRepoFull) SearchByTag(ctx context.Context, userID string, tagName string) ([]*note.Note, error) {
	return m.searchByTag, nil
}

func (m *mockNoteRepoFull) SearchByText(ctx context.Context, userID string, query string) ([]*note.Note, error) {
	return m.searchByText, nil
}

func (m *mockNoteRepoFull) ArchiveByID(ctx context.Context, id note.NoteID) error {
	return nil
}

func (m *mockNoteRepoFull) UnarchiveByID(ctx context.Context, id note.NoteID) error {
	return nil
}

func (m *mockNoteRepoFull) DeleteByID(ctx context.Context, id note.NoteID) error {
	m.deleted = true
	delete(m.notes, id)
	return m.deleteErr
}

func (m *mockNoteRepoFull) CountByStatus(ctx context.Context, userID string, status note.Status) (int64, error) {
	return m.countByStatus, nil
}

func (m *mockNoteRepoFull) ListArchived(ctx context.Context, userID string, criteria note.ArchiveCriteria) ([]*note.Note, error) {
	return m.listArchived, nil
}

func (m *mockNoteRepoFull) SearchAdvanced(ctx context.Context, userID string, criteria note.SearchCriteria) ([]*note.Note, int64, error) {
	return nil, 0, nil
}

func (m *mockNoteRepoFull) GetTagCounts(ctx context.Context, userID string) (map[string]int64, error) {
	return m.tagCounts, nil
}

func TestNoteService_CreateNote_WithTags(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	cmd := CreateNoteCommand{
		UserID:  "u1",
		Title:   "Test Note",
		Content: "Content",
		Tags:    []string{"work", "urgent"},
	}

	result, err := svc.CreateNote(context.Background(), cmd)
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	if result.Title != "Test Note" {
		t.Errorf("Result title = %v, want 'Test Note'", result.Title)
	}
	if !repo.saved {
		t.Error("Save not called")
	}
}

func TestNoteService_CreateNote_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	cmd := CreateNoteCommand{
		Title: "Test Note",
	}

	_, err := svc.CreateNote(context.Background(), cmd)
	if err == nil {
		t.Error("CreateNote() with empty UserID should fail")
	}
}

func TestNoteService_UpdateNote(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	n, _ := note.NewNote("u1", "Old Title", "Old Content")
	_ = repo.Save(context.Background(), n)

	newTitle := "New Title"
	cmd := UpdateNoteCommand{
		ID:     n.ID(),
		UserID: "u1",
		Title:  &newTitle,
	}

	result, err := svc.UpdateNote(context.Background(), cmd)
	if err != nil {
		t.Fatalf("UpdateNote() error = %v", err)
	}

	if result.NoteID != n.ID() {
		t.Errorf("Result NoteID mismatch")
	}
}

func TestNoteService_UpdateNote_NotFound(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	title := "New Title"
	cmd := UpdateNoteCommand{
		ID:     note.NoteID("nonexistent"),
		UserID: "u1",
		Title:  &title,
	}

	_, err := svc.UpdateNote(context.Background(), cmd)
	if err == nil {
		t.Error("UpdateNote() for non-existing note should fail")
	}
}

func TestNoteService_UpdateNote_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	title := "New Title"
	cmd := UpdateNoteCommand{
		ID:    note.NoteID("n1"),
		Title: &title,
	}

	_, err := svc.UpdateNote(context.Background(), cmd)
	if err == nil {
		t.Error("UpdateNote() with empty UserID should fail")
	}
}

func TestNoteService_ArchiveNote_NotFound(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	cmd := ArchiveNoteCommand{
		ID:     note.NoteID("nonexistent"),
		UserID: "u1",
	}

	_, err := svc.ArchiveNote(context.Background(), cmd)
	if err == nil {
		t.Error("ArchiveNote() for non-existing note should fail")
	}
}

func TestNoteService_ArchiveNote_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	cmd := ArchiveNoteCommand{
		ID: note.NoteID("n1"),
	}

	_, err := svc.ArchiveNote(context.Background(), cmd)
	if err == nil {
		t.Error("ArchiveNote() with empty UserID should fail")
	}
}

func TestNoteService_UnarchiveNote_NotFound(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	cmd := UnarchiveNoteCommand{
		ID:     note.NoteID("nonexistent"),
		UserID: "u1",
	}

	_, err := svc.UnarchiveNote(context.Background(), cmd)
	if err == nil {
		t.Error("UnarchiveNote() for non-existing note should fail")
	}
}

func TestNoteService_UnarchiveNote_NotArchived(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	n, _ := note.NewNote("u1", "Title", "Content")
	_ = repo.Save(context.Background(), n)

	cmd := UnarchiveNoteCommand{
		ID:     n.ID(),
		UserID: "u1",
	}

	_, err := svc.UnarchiveNote(context.Background(), cmd)
	if err == nil {
		t.Error("UnarchiveNote() for non-archived note should fail")
	}
}

func TestNoteService_DeleteNote(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	n, _ := note.NewNote("u1", "Title", "Content")
	_ = repo.Save(context.Background(), n)

	cmd := DeleteNoteCommand{
		ID:     n.ID(),
		UserID: "u1",
	}

	result, err := svc.DeleteNote(context.Background(), cmd)
	if err != nil {
		t.Fatalf("DeleteNote() error = %v", err)
	}

	if !result.Deleted {
		t.Error("Note should be deleted")
	}
}

func TestNoteService_DeleteNote_NotFound(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	cmd := DeleteNoteCommand{
		ID:     note.NoteID("nonexistent"),
		UserID: "u1",
	}

	result, err := svc.DeleteNote(context.Background(), cmd)
	if err != nil {
		t.Fatalf("DeleteNote() error = %v", err)
	}

	if result.Deleted {
		t.Error("Non-existing note should not be marked as deleted")
	}
}

func TestNoteService_DeleteNote_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteService(repo)

	cmd := DeleteNoteCommand{
		ID: note.NoteID("n1"),
	}

	_, err := svc.DeleteNote(context.Background(), cmd)
	if err == nil {
		t.Error("DeleteNote() with empty UserID should fail")
	}
}

func TestNoteServiceQuery_ListNotes(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	n, _ := note.NewNote("u1", "Test", "Content")
	repo.findByUserID = []*note.Note{n}

	results, err := svc.ListNotes(context.Background(), ListNotesQuery{
		UserID:       "u1",
		WithArchived: false,
	})
	if err != nil {
		t.Fatalf("ListNotes() error = %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 note, got %v", len(results))
	}
	if results[0].Title != "Test" {
		t.Errorf("Result title = %v, want 'Test'", results[0].Title)
	}
}

func TestNoteServiceQuery_ListNotes_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	_, err := svc.ListNotes(context.Background(), ListNotesQuery{})
	if err == nil {
		t.Error("ListNotes() with empty UserID should fail")
	}
}

func TestNoteServiceQuery_GetNoteByID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	n, _ := note.NewNoteWithID("n1", "u1", "Test", "Content")
	repo.notes["n1"] = n

	result, err := svc.GetNoteByID(context.Background(), GetNoteByIDQuery{
		ID:     "n1",
		UserID: "u1",
	})
	if err != nil {
		t.Fatalf("GetNoteByID() error = %v", err)
	}

	if result.Title != "Test" {
		t.Errorf("Result title = %v, want 'Test'", result.Title)
	}
}

func TestNoteServiceQuery_GetNoteByID_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	_, err := svc.GetNoteByID(context.Background(), GetNoteByIDQuery{
		ID: "n1",
	})
	if err == nil {
		t.Error("GetNoteByID() with empty UserID should fail")
	}
}

func TestNoteServiceQuery_SearchNotes_ByQuery(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	n, _ := note.NewNoteWithID("n1", "u1", "Test Note", "Search content")
	repo.searchByText = []*note.Note{n}

	results, err := svc.SearchNotes(context.Background(), SearchNoteQuery{
		UserID: "u1",
		Query:  "search",
	})
	if err != nil {
		t.Fatalf("SearchNotes() error = %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 note, got %v", len(results))
	}
}

func TestNoteServiceQuery_SearchNotes_ByTag(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	n, _ := note.NewNoteWithID("n1", "u1", "Test", "Content")
	repo.searchByTag = []*note.Note{n}

	results, err := svc.SearchNotes(context.Background(), SearchNoteQuery{
		UserID:  "u1",
		TagName: "work",
	})
	if err != nil {
		t.Fatalf("SearchNotes() error = %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 note, got %v", len(results))
	}
}

func TestNoteServiceQuery_SearchNotes_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	_, err := svc.SearchNotes(context.Background(), SearchNoteQuery{
		Query: "test",
	})
	if err == nil {
		t.Error("SearchNotes() with empty UserID should fail")
	}
}

func TestNoteServiceQuery_CountByStatus(t *testing.T) {
	repo := NewMockNoteRepoFull()
	repo.countByStatus = 5
	svc := NewNoteServiceQuery(repo)

	result, err := svc.CountByStatus(context.Background(), CountNotesByStatusQuery{
		UserID: "u1",
		Status: note.StatusActive,
	})
	if err != nil {
		t.Fatalf("CountByStatus() error = %v", err)
	}

	if result.Count != 5 {
		t.Errorf("Count = %v, want 5", result.Count)
	}
}

func TestNoteServiceQuery_CountByStatus_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	_, err := svc.CountByStatus(context.Background(), CountNotesByStatusQuery{})
	if err == nil {
		t.Error("CountByStatus() with empty UserID should fail")
	}
}

func TestNoteServiceQuery_ListArchived(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	n, _ := note.NewNoteWithID("n1", "u1", "Archived", "Content")
	repo.listArchived = []*note.Note{n}

	results, err := svc.ListArchived(context.Background(), ArchiveCriteriaQuery{
		UserID: "u1",
	})
	if err != nil {
		t.Fatalf("ListArchived() error = %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 note, got %v", len(results))
	}
}

func TestNoteServiceQuery_ListArchived_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	_, err := svc.ListArchived(context.Background(), ArchiveCriteriaQuery{})
	if err == nil {
		t.Error("ListArchived() with empty UserID should fail")
	}
}

func TestNoteServiceQuery_SearchAdvanced(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	result, err := svc.SearchAdvanced(context.Background(), SearchAdvancedQuery{
		UserID:   "u1",
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("SearchAdvanced() error = %v", err)
	}

	if result.Page != 1 {
		t.Errorf("Page = %v, want 1", result.Page)
	}
	if result.PageSize != 10 {
		t.Errorf("PageSize = %v, want 10", result.PageSize)
	}
}

func TestNoteServiceQuery_SearchAdvanced_DefaultPageSize(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	result, err := svc.SearchAdvanced(context.Background(), SearchAdvancedQuery{
		UserID: "u1",
	})
	if err != nil {
		t.Fatalf("SearchAdvanced() error = %v", err)
	}

	if result.PageSize != 20 {
		t.Errorf("Default PageSize = %v, want 20", result.PageSize)
	}
}

func TestNoteServiceQuery_SearchAdvanced_MaxPageSize(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	result, err := svc.SearchAdvanced(context.Background(), SearchAdvancedQuery{
		UserID:   "u1",
		PageSize: 200,
	})
	if err != nil {
		t.Fatalf("SearchAdvanced() error = %v", err)
	}

	if result.PageSize != 100 {
		t.Errorf("Max PageSize = %v, want 100", result.PageSize)
	}
}

func TestNoteServiceQuery_SearchAdvanced_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteServiceQuery(repo)

	_, err := svc.SearchAdvanced(context.Background(), SearchAdvancedQuery{})
	if err == nil {
		t.Error("SearchAdvanced() with empty UserID should fail")
	}
}

func TestNoteStatsService_GetStats(t *testing.T) {
	repo := NewMockNoteRepoFull()
	repo.countByStatus = 3
	svc := NewNoteStatsService(repo)

	result, err := svc.GetStats(context.Background(), GetStatsQuery{
		UserID: "u1",
	})
	if err != nil {
		t.Fatalf("GetStats() error = %v", err)
	}

	if result.TotalNotes != 6 {
		t.Errorf("TotalNotes = %v, want 6 (active + archived)", result.TotalNotes)
	}
	if result.ActiveNotes != 3 {
		t.Errorf("ActiveNotes = %v, want 3", result.ActiveNotes)
	}
}

func TestNoteStatsService_GetStats_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewNoteStatsService(repo)

	_, err := svc.GetStats(context.Background(), GetStatsQuery{})
	if err == nil {
		t.Error("GetStats() with empty UserID should fail")
	}
}

func TestTagStatsService_GetTagStats(t *testing.T) {
	repo := NewMockNoteRepoFull()
	repo.tagCounts = map[string]int64{
		"work":     5,
		"personal": 3,
		"urgent":   1,
	}
	svc := NewTagStatsService(repo)

	result, err := svc.GetTagStats(context.Background(), GetTagStatsQuery{
		UserID: "u1",
		Limit:  2,
	})
	if err != nil {
		t.Fatalf("GetTagStats() error = %v", err)
	}

	if result.TotalTags != 3 {
		t.Errorf("TotalTags = %v, want 3", result.TotalTags)
	}
	if len(result.MostUsed) != 2 {
		t.Errorf("MostUsed length = %v, want 2", len(result.MostUsed))
	}
}

func TestTagStatsService_GetTagStats_EmptyUserID(t *testing.T) {
	repo := NewMockNoteRepoFull()
	svc := NewTagStatsService(repo)

	_, err := svc.GetTagStats(context.Background(), GetTagStatsQuery{})
	if err == nil {
		t.Error("GetTagStats() with empty UserID should fail")
	}
}

func TestTagStatsService_GetTagStats_DefaultLimit(t *testing.T) {
	repo := NewMockNoteRepoFull()
	repo.tagCounts = map[string]int64{"work": 1}
	svc := NewTagStatsService(repo)

	result, err := svc.GetTagStats(context.Background(), GetTagStatsQuery{
		UserID: "u1",
	})
	if err != nil {
		t.Fatalf("GetTagStats() error = %v", err)
	}

	if len(result.MostUsed) != 1 {
		t.Errorf("MostUsed length = %v, want 1", len(result.MostUsed))
	}
}

func TestNoteToDto_Nil(t *testing.T) {
	result := noteToDto(nil)
	if result != nil {
		t.Error("noteToDto(nil) should return nil")
	}
}

func TestNoteToDto_WithTags(t *testing.T) {
	n, _ := note.NewNote("u1", "Title", "Content")
	_ = n.AddTag("work")

	dto := noteToDto(n)
	if dto == nil {
		t.Fatal("DTO should not be nil")
	}
	if len(dto.Tags) != 1 || dto.Tags[0] != "work" {
		t.Errorf("DTO Tags = %v, want [work]", dto.Tags)
	}
	if dto.Status != "active" {
		t.Errorf("DTO Status = %v, want 'active'", dto.Status)
	}
	if dto.UserID != "u1" {
		t.Errorf("DTO UserID = %v, want 'u1'", dto.UserID)
	}
}

func TestNoteToDto_Archived(t *testing.T) {
	n, _ := note.NewNote("u1", "Title", "Content")
	_ = n.Archive()

	dto := noteToDto(n)
	if !dto.IsArchived {
		t.Error("DTO IsArchived should be true")
	}
	if dto.ArchivedAt == nil {
		t.Error("DTO ArchivedAt should not be nil")
	}
}
