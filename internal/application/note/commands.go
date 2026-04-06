package note

import (
	"context"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/note"
)

// CreateNoteCommand є командою для створення нової нотатки
type CreateNoteCommand struct {
	UserID  string
	Title   string
	Content string
	Tags    []string
}

// UpdateNoteCommand є командою для оновлення існуючої нотатки
type UpdateNoteCommand struct {
	ID      note.NoteID
	UserID  string
	Title   *string
	Content *string
	Status  *note.Status
	Tags    *[]string
}

// ArchiveNoteCommand є командою для архівування нотатки
type ArchiveNoteCommand struct {
	ID     note.NoteID
	UserID string
}

// UnarchiveNoteCommand є командою для відновлення нотатки з архіву
type UnarchiveNoteCommand struct {
	ID     note.NoteID
	UserID string
}

// DeleteNoteCommand є командою для видалення нотатки
type DeleteNoteCommand struct {
	ID     note.NoteID
	UserID string
}

// CreateNoteResult є результатом створення нотатки
type CreateNoteResult struct {
	NoteID    note.NoteID
	Title     string
	CreatedAt time.Time
}

// UpdateNoteResult є результатом оновлення нотатки
type UpdateNoteResult struct {
	NoteID    note.NoteID
	UpdatedAt time.Time
}

// ArchiveResult є результатом архівування
type ArchiveResult struct {
	ID         note.NoteID
	ArchivedAt time.Time
}

// UnarchiveResult є результатом відновлення з архіву
type UnarchiveResult struct {
	ID        note.NoteID
	UpdatedAt time.Time
}

// DeleteResult є результатом видалення
type DeleteResult struct {
	ID      note.NoteID
	Deleted bool
}

// NoteService є інтерфейсом для бізнес-логіки нотаток
type NoteService interface {
	CreateNote(ctx context.Context, cmd CreateNoteCommand) (*CreateNoteResult, error)
	UpdateNote(ctx context.Context, cmd UpdateNoteCommand) (*UpdateNoteResult, error)
	ArchiveNote(ctx context.Context, cmd ArchiveNoteCommand) (*ArchiveResult, error)
	UnarchiveNote(ctx context.Context, cmd UnarchiveNoteCommand) (*UnarchiveResult, error)
	DeleteNote(ctx context.Context, cmd DeleteNoteCommand) (*DeleteResult, error)
}

// noteService є реалізацією NoteService
type noteService struct {
	repo note.Repository
}

// NewNoteService створює новий NoteService
func NewNoteService(repo note.Repository) *noteService {
	return &noteService{repo: repo}
}

// CreateNote створює нову нотатку з валідацією даних
func (s *noteService) CreateNote(ctx context.Context, cmd CreateNoteCommand) (*CreateNoteResult, error) {
	if cmd.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	noteObj, err := note.NewNote(cmd.UserID, cmd.Title, cmd.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to create note: %w", err)
	}

	if len(cmd.Tags) > 0 {
		if err = noteObj.SetTags(cmd.Tags); err != nil {
			return nil, fmt.Errorf("failed to set tags: %w", err)
		}
	}

	if err := s.repo.Save(ctx, noteObj); err != nil {
		return nil, fmt.Errorf("failed to save note: %w", err)
	}

	result := &CreateNoteResult{
		NoteID:    noteObj.ID(),
		Title:     noteObj.Title(),
		CreatedAt: noteObj.CreatedAt(),
	}

	return result, nil
}

// UpdateNote оновлює існуючу нотатку з валідацією даних
func (s *noteService) UpdateNote(ctx context.Context, cmd UpdateNoteCommand) (*UpdateNoteResult, error) {
	if cmd.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	exists, err := s.repo.Exists(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existence: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("note with ID %s does not exist", cmd.ID)
	}

	noteObj, err := s.repo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to find note: %w", err)
	}

	changes := make(map[string]interface{})

	if cmd.Title != nil {
		if err := noteObj.UpdateTitle(*cmd.Title); err != nil {
			return nil, fmt.Errorf("failed to update title: %w", err)
		}
		changes["title"] = *cmd.Title
	}

	if cmd.Content != nil {
		if err := noteObj.UpdateContent(*cmd.Content); err != nil {
			return nil, fmt.Errorf("failed to update content: %w", err)
		}
		changes["content"] = *cmd.Content
	}

	if cmd.Status != nil {
		if err := noteObj.SetStatus(*cmd.Status); err != nil {
			return nil, fmt.Errorf("failed to set status: %w", err)
		}
		changes["status"] = *cmd.Status
	}

	if cmd.Tags != nil {
		if err := noteObj.SetTags(*cmd.Tags); err != nil {
			return nil, fmt.Errorf("failed to update tags: %w", err)
		}
		changes["tags"] = *cmd.Tags
	}

	if err := s.repo.Save(ctx, noteObj); err != nil {
		return nil, fmt.Errorf("failed to save note: %w", err)
	}

	result := &UpdateNoteResult{
		NoteID:    cmd.ID,
		UpdatedAt: noteObj.UpdatedAt(),
	}

	return result, nil
}

// ArchiveNote архівує нотатку за ідентифікатором
func (s *noteService) ArchiveNote(ctx context.Context, cmd ArchiveNoteCommand) (*ArchiveResult, error) {
	if cmd.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	exists, err := s.repo.Exists(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existence: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("note with ID %s does not exist", cmd.ID)
	}

	noteObj, err := s.repo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to find note: %w", err)
	}

	if err := noteObj.Archive(); err != nil {
		return nil, fmt.Errorf("failed to archive note: %w", err)
	}

	if err := s.repo.Save(ctx, noteObj); err != nil {
		return nil, fmt.Errorf("failed to save note: %w", err)
	}

	result := &ArchiveResult{
		ID:         cmd.ID,
		ArchivedAt: *noteObj.ArchivedAt(),
	}

	return result, nil
}

// UnarchiveNote відновлює нотатку з архіву за ідентифікатором
func (s *noteService) UnarchiveNote(ctx context.Context, cmd UnarchiveNoteCommand) (*UnarchiveResult, error) {
	if cmd.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	exists, err := s.repo.Exists(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existence: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("note with ID %s does not exist", cmd.ID)
	}

	noteObj, err := s.repo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to find note: %w", err)
	}

	if !noteObj.IsArchived() {
		return nil, fmt.Errorf("note is not archived")
	}

	if err := noteObj.Unarchive(); err != nil {
		return nil, fmt.Errorf("failed to unarchive note: %w", err)
	}

	if err := s.repo.Save(ctx, noteObj); err != nil {
		return nil, fmt.Errorf("failed to save note: %w", err)
	}

	result := &UnarchiveResult{
		ID:        cmd.ID,
		UpdatedAt: noteObj.UpdatedAt(),
	}

	return result, nil
}

// DeleteNote видаляє нотатку за ідентифікатором
func (s *noteService) DeleteNote(ctx context.Context, cmd DeleteNoteCommand) (*DeleteResult, error) {
	if cmd.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	exists, err := s.repo.Exists(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existence: %w", err)
	}

	if !exists {
		return &DeleteResult{ID: cmd.ID, Deleted: false}, nil
	}

	if err := s.repo.DeleteByID(ctx, cmd.ID); err != nil {
		return nil, fmt.Errorf("failed to delete note: %w", err)
	}

	result := &DeleteResult{
		ID:      cmd.ID,
		Deleted: true,
	}

	return result, nil
}
