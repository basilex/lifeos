package note

import (
	"testing"
	"time"
)

func TestNewNoteWithID(t *testing.T) {
	n, err := NewNoteWithID("n1", "u1", "Title", "Content")
	if err != nil {
		t.Fatalf("NewNoteWithID() error = %v", err)
	}
	if n.ID() != "n1" {
		t.Errorf("ID() = %v, want n1", n.ID())
	}
	if n.UserID() != "u1" {
		t.Errorf("UserID() = %v, want u1", n.UserID())
	}
	if n.Title() != "Title" {
		t.Errorf("Title() = %v, want Title", n.Title())
	}
	if n.Content() != "Content" {
		t.Errorf("Content() = %v, want Content", n.Content())
	}
	if n.Status() != StatusActive {
		t.Errorf("Status() = %v, want StatusActive", n.Status())
	}
	if n.IsArchived() {
		t.Error("New note should not be archived")
	}
}

func TestNewNoteWithID_Errors(t *testing.T) {
	_, err := NewNoteWithID("", "u1", "Title", "Content")
	if err == nil {
		t.Error("Empty ID should fail")
	}

	_, err = NewNoteWithID("n1", "u1", "", "Content")
	if err == nil {
		t.Error("Empty title should fail")
	}

	_, err = NewNoteWithID("n1", "u1", string(make([]byte, 201)), "Content")
	if err == nil {
		t.Error("Title too long should fail")
	}
}

func TestNote_Tags(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")

	tags := n.Tags()
	if len(tags) != 0 {
		t.Errorf("New note should have 0 tags, got %d", len(tags))
	}
}

func TestNote_AddTag(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")

	err := n.AddTag("work")
	if err != nil {
		t.Fatalf("AddTag() error = %v", err)
	}
	if !n.HasTag("work") {
		t.Error("Note should have 'work' tag")
	}

	err = n.AddTag("WORK")
	if err == nil {
		t.Error("Adding duplicate tag (case-insensitive) should fail")
	}

	err = n.AddTag("")
	if err == nil {
		t.Error("Adding empty tag should fail")
	}
}

func TestNote_SetTags(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")

	err := n.SetTags([]string{"work", "urgent"})
	if err != nil {
		t.Fatalf("SetTags() error = %v", err)
	}
	if len(n.Tags()) != 2 {
		t.Errorf("Tags length = %v, want 2", len(n.Tags()))
	}

	err = n.SetTags([]string{"valid", ""})
	if err == nil {
		t.Error("SetTags() with invalid tag should fail")
	}
}

func TestNote_RemoveTag(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	_ = n.AddTag("work")
	_ = n.AddTag("personal")

	found := n.RemoveTag("work")
	if !found {
		t.Error("RemoveTag should return true for existing tag")
	}
	if n.HasTag("work") {
		t.Error("Tag should be removed")
	}
	if !n.HasTag("personal") {
		t.Error("Other tag should remain")
	}

	found = n.RemoveTag("nonexistent")
	if found {
		t.Error("RemoveTag should return false for non-existing tag")
	}
}

func TestNote_HasTag(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	_ = n.AddTag("work")

	if !n.HasTag("work") {
		t.Error("HasTag('work') should be true")
	}
	if !n.HasTag("WORK") {
		t.Error("HasTag should be case-insensitive")
	}
	if n.HasTag("personal") {
		t.Error("HasTag('personal') should be false")
	}
}

func TestNote_Archive_AlreadyArchived(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	_ = n.Archive()

	err := n.Archive()
	if err == nil {
		t.Error("Archiving already archived note should fail")
	}
}

func TestNote_Unarchive_NotArchived(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")

	err := n.Unarchive()
	if err == nil {
		t.Error("Unarchiving non-archived note should fail")
	}
}

func TestNote_UpdateTitle(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")

	err := n.UpdateTitle("New Title")
	if err != nil {
		t.Fatalf("UpdateTitle() error = %v", err)
	}
	if n.Title() != "New Title" {
		t.Errorf("Title() = %v, want 'New Title'", n.Title())
	}

	err = n.UpdateTitle("")
	if err == nil {
		t.Error("Empty title should fail")
	}

	err = n.UpdateTitle("  trimmed  ")
	if err != nil {
		t.Fatalf("UpdateTitle() with whitespace error = %v", err)
	}
	if n.Title() != "trimmed" {
		t.Errorf("Title() = %v, want 'trimmed'", n.Title())
	}
}

func TestNote_UpdateContent(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")

	err := n.UpdateContent("New Content")
	if err != nil {
		t.Fatalf("UpdateContent() error = %v", err)
	}
	if n.Content() != "New Content" {
		t.Errorf("Content() = %v, want 'New Content'", n.Content())
	}
}

func TestNote_SetStatus(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")

	err := n.SetStatus(StatusActive)
	if err != nil {
		t.Fatalf("SetStatus(StatusActive) error = %v", err)
	}

	err = n.SetStatus(StatusArchived)
	if err != nil {
		t.Fatalf("SetStatus(StatusArchived) error = %v", err)
	}

	err = n.SetStatus(Status(99))
	if err == nil {
		t.Error("Invalid status should fail")
	}
}

func TestStatus_String(t *testing.T) {
	if StatusActive.String() != "active" {
		t.Errorf("StatusActive.String() = %v, want 'active'", StatusActive.String())
	}
	if StatusArchived.String() != "archived" {
		t.Errorf("StatusArchived.String() = %v, want 'archived'", StatusArchived.String())
	}
	unknown := Status(99)
	if unknown.String() != "unknown_99" {
		t.Errorf("Unknown status String() = %v, want 'unknown_99'", unknown.String())
	}
}

func TestNote_TimestampsUpdated(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	before := n.UpdatedAt()

	time.Sleep(10 * time.Millisecond)
	_ = n.UpdateTitle("New")
	after := n.UpdatedAt()

	if !after.After(before) {
		t.Error("UpdatedAt should change after UpdateTitle")
	}
}

func TestNoteCreated_Event(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	_ = n.AddTag("work")

	event := NewNoteCreated(n)
	if event.UserID != "u1" {
		t.Errorf("Event UserID = %v, want u1", event.UserID)
	}
	if event.Title != "Title" {
		t.Errorf("Event Title = %v, want Title", event.Title)
	}
	if len(event.Tags) != 1 || event.Tags[0] != "work" {
		t.Errorf("Event Tags = %v, want [work]", event.Tags)
	}
}

func TestNoteUpdated_Event(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	changes := map[string]interface{}{"title": "New Title"}

	event := NewNoteUpdated(n, changes)
	if event.NoteID != n.ID() {
		t.Errorf("Event NoteID mismatch")
	}
	if event.Changes["title"] != "New Title" {
		t.Errorf("Event Changes['title'] = %v, want 'New Title'", event.Changes["title"])
	}
}

func TestNoteArchived_Event(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	_ = n.Archive()

	event := NewNoteArchived(n)
	if event.UserID != "u1" {
		t.Errorf("Event UserID = %v, want u1", event.UserID)
	}
	if event.ArchivedAt.IsZero() {
		t.Error("ArchivedAt should not be zero")
	}
}

func TestNoteUnarchived_Event(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	_ = n.Archive()
	_ = n.Unarchive()

	event := NewNoteUnarchived(n)
	if event.UserID != "u1" {
		t.Errorf("Event UserID = %v, want u1", event.UserID)
	}
}

func TestNoteDeleted_Event(t *testing.T) {
	n, _ := NewNote("u1", "Title", "Content")
	deletedAt := time.Now()

	event := NewNoteDeleted(n, deletedAt)
	if event.NoteID != n.ID() {
		t.Errorf("Event NoteID mismatch")
	}
	if !event.DeletedAt.Equal(deletedAt) {
		t.Error("DeletedAt mismatch")
	}
}
