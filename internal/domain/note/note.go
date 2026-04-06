package note

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// NoteID унікальний ідентифікатор нотатки
type NoteID string

// Status визначає статус нотатки
type Status int

const (
	StatusActive   Status = iota // Нотатка активна
	StatusArchived               // Нотатка в архіві
)

// String повертає рядкове представлення статусу
func (s Status) String() string {
	switch s {
	case StatusActive:
		return "active"
	case StatusArchived:
		return "archived"
	default:
		return fmt.Sprintf("unknown_%d", s)
	}
}

// Note є сутністю нотатки з приватними полями
type Note struct {
	id         NoteID
	userID     string
	title      string
	content    string
	tags       Tags
	status     Status
	isArchived bool
	archivedAt *time.Time
	createdAt  time.Time
	updatedAt  time.Time
}

// NewNote створює нову нотатку з валідацією даних
func NewNote(userID, title, content string) (*Note, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	title = strings.TrimSpace(title)
	if len(title) < 1 || len(title) > 200 {
		return nil, fmt.Errorf("title must be between 1 and 200 characters")
	}

	now := time.Now()

	note := &Note{
		id:         generateID(),
		userID:     userID,
		title:      title,
		content:    content,
		tags:       make(Tags, 0),
		status:     StatusActive,
		isArchived: false,
		createdAt:  now,
		updatedAt:  now,
	}

	return note, nil
}

// NewNoteWithID створює нову нотатку з вказаним ID (для відновлення з БД)
func NewNoteWithID(id NoteID, userID, title, content string) (*Note, error) {
	if id == "" {
		return nil, fmt.Errorf("note ID cannot be empty")
	}

	title = strings.TrimSpace(title)
	if len(title) < 1 || len(title) > 200 {
		return nil, fmt.Errorf("title must be between 1 and 200 characters")
	}

	note := &Note{
		id:         id,
		userID:     userID,
		title:      title,
		content:    content,
		tags:       make(Tags, 0),
		status:     StatusActive,
		isArchived: false,
	}

	return note, nil
}

// generateID генерує унікальний ідентифікатор нотатки
func generateID() NoteID {
	return NoteID(fmt.Sprintf("note_%d", time.Now().UnixNano()))
}

// ID повертає ідентифікатор нотатки
func (n *Note) ID() NoteID {
	return n.id
}

// UserID повертає ідентифікатор користувача
func (n *Note) UserID() string {
	return n.userID
}

// Title повертає заголовок нотатки
func (n *Note) Title() string {
	return n.title
}

// Content повертає вміст нотатки
func (n *Note) Content() string {
	return n.content
}

// Tags повертає теги нотатки
func (n *Note) Tags() Tags {
	if n.tags == nil {
		return make(Tags, 0)
	}
	return n.tags
}

// Status повертає статус нотатки
func (n *Note) Status() Status {
	return n.status
}

// IsArchived повертає true, якщо нотатка в архіві
func (n *Note) IsArchived() bool {
	return n.isArchived
}

// ArchivedAt повертає дату архівування (якщо застосовно)
func (n *Note) ArchivedAt() *time.Time {
	return n.archivedAt
}

// CreatedAt повертає дату створення нотатки
func (n *Note) CreatedAt() time.Time {
	return n.createdAt
}

// UpdatedAt повертає дату останнього оновлення
func (n *Note) UpdatedAt() time.Time {
	return n.updatedAt
}

// SetTags встановлює теги нотатки з валідацією
func (n *Note) SetTags(tagNames []string) error {
	tags, err := NewTags(tagNames)
	if err != nil {
		return fmt.Errorf("invalid tags: %w", err)
	}

	n.tags = tags
	n.updatedAt = time.Now()
	return nil
}

// AddTag додає тег до нотатки
func (n *Note) AddTag(name string) error {
	tagName, err := NewTag(name)
	if err != nil {
		return fmt.Errorf("invalid tag name: %w", err)
	}

	// Перевірка на дублікати
	for _, tag := range n.tags {
		if tag.name != nil && strings.EqualFold(tag.name.value, tagName.value) {
			return fmt.Errorf("tag '%s' already exists", name)
		}
	}

	n.tags = append(n.tags, &Tag{
		name: tagName,
		id:   "", // ID буде встановлено при збереженні
	})
	n.updatedAt = time.Now()
	return nil
}

// RemoveTag видаляє тег з нотатки за назвою
func (n *Note) RemoveTag(name string) bool {
	result := make(Tags, 0, len(n.tags))
	found := false

	for _, tag := range n.tags {
		if tag.name != nil && strings.EqualFold(tag.name.value, name) {
			found = true
			continue
		}
		result = append(result, tag)
	}

	n.tags = result
	n.updatedAt = time.Now()
	return found
}

// HasTag перевіряє наявність тегу в нотатці
func (n *Note) HasTag(name string) bool {
	for _, tag := range n.tags {
		if tag.name != nil && strings.EqualFold(tag.name.value, name) {
			return true
		}
	}
	return false
}

// Archive архівує нотатку
func (n *Note) Archive() error {
	if n.isArchived {
		return fmt.Errorf("note is already archived")
	}

	now := time.Now()
	n.isArchived = true
	n.status = StatusArchived
	n.archivedAt = &now
	n.updatedAt = now
	return nil
}

// Unarchive відновлює нотатку з архіву
func (n *Note) Unarchive() error {
	if !n.isArchived {
		return fmt.Errorf("note is not archived")
	}

	now := time.Now()
	n.isArchived = false
	n.status = StatusActive
	n.archivedAt = nil
	n.updatedAt = now
	return nil
}

// UpdateTitle оновлює заголовок нотатки
func (n *Note) UpdateTitle(title string) error {
	title = strings.TrimSpace(title)
	if len(title) < 1 || len(title) > 200 {
		return fmt.Errorf("title must be between 1 and 200 characters")
	}

	n.title = title
	n.updatedAt = time.Now()
	return nil
}

// UpdateContent оновлює вміст нотатки
func (n *Note) UpdateContent(content string) error {
	n.content = content
	n.updatedAt = time.Now()
	return nil
}

// SetStatus встановує статус нотатки
func (n *Note) SetStatus(status Status) error {
	if status != StatusActive && status != StatusArchived {
		return fmt.Errorf("invalid status: %d", status)
	}

	n.status = status
	n.updatedAt = time.Now()
	return nil
}

// SearchCriteria є структурою для пошукових критеріїв нотаток
type SearchCriteria struct {
	Query       string    // Пошук за текстом (заголовок/вміст)
	TagNames    []string  // Фільтр за тегами
	Status      Status    // Фільтр за статусом
	MinDate     time.Time // Мінімальна дата створення
	MaxDate     time.Time // Максимальна дата створення
	TitlePrefix string    // Префікс назви для фільтрації
}

// ArchiveCriteria є структурою для критеріїв архівованих нотаток
type ArchiveCriteria struct {
	Before      time.Time // Архівування до цієї дати
	After       time.Time // Архівування після цієї дати
	MinTags     int       // Мінімум тегів
	MaxTags     int       // Максимум тегів
	TitlePrefix string    // Префікс назви для фільтрації
}

// NoteRepository є інтерфейсом для доступу до нотаток
type Repository interface {
	// Save зберігає або оновлює нотатку
	Save(ctx context.Context, note *Note) error

	// FindByID знаходить нотатку за ідентифікатором
	FindByID(ctx context.Context, id NoteID) (*Note, error)

	// FindByUserID повертає всі нотатки користувача
	FindByUserID(ctx context.Context, userID string, withArchived bool) ([]*Note, error)

	// SearchByTag шукає нотатки за тегом
	SearchByTag(ctx context.Context, userID string, tagName string) ([]*Note, error)

	// SearchByText виконує текстовий пошук в назві та вмісті
	SearchByText(ctx context.Context, userID string, query string) ([]*Note, error)

	// ArchiveByID архівує нотатку за ідентифікатором
	ArchiveByID(ctx context.Context, id NoteID) error

	// UnarchiveByID відновлює нотатку з архіву за ідентифікатором
	UnarchiveByID(ctx context.Context, id NoteID) error

	// DeleteByID видаляє нотатку за ідентифікатором
	DeleteByID(ctx context.Context, id NoteID) error

	// CountByStatus повертає кількість нотаток за статусом
	CountByStatus(ctx context.Context, userID string, status Status) (int64, error)

	// ListArchived повертає всі арівіровані нотатки з опціональними критеріями
	ListArchived(ctx context.Context, userID string, criteria ArchiveCriteria) ([]*Note, error)

	// SearchAdvanced виконує розширений пошук за різними критеріями
	SearchAdvanced(ctx context.Context, userID string, criteria SearchCriteria) ([]*Note, int64, error)

	// Exists перевіряє існування нотатки
	Exists(ctx context.Context, id NoteID) (bool, error)

	// GetTagCounts повертає кількість нотаток для кожного тегу
	GetTagCounts(ctx context.Context, userID string) (map[string]int64, error)
}

// NoteCreated є domain event при створенні нової нотатки
type NoteCreated struct {
	NoteID    NoteID
	UserID    string
	Title     string
	Tags      []string
	CreatedAt time.Time
}

// NewNoteCreated створює нову подію NoteCreated
func NewNoteCreated(note *Note) *NoteCreated {
	tagNames := make([]string, len(note.tags))
	for i, tag := range note.tags {
		if tag != nil && tag.name != nil {
			tagNames[i] = tag.name.value
		}
	}

	return &NoteCreated{
		NoteID:    note.ID(),
		UserID:    note.UserID(),
		Title:     note.Title(),
		Tags:      tagNames,
		CreatedAt: note.CreatedAt(),
	}
}

// NoteUpdated є domain event при оновленні нотатки
type NoteUpdated struct {
	NoteID    NoteID
	UserID    string
	Changes   map[string]interface{}
	UpdatedAt time.Time
}

// NewNoteUpdated створює нову подію NoteUpdated
func NewNoteUpdated(note *Note, changes map[string]interface{}) *NoteUpdated {
	return &NoteUpdated{
		NoteID:    note.ID(),
		UserID:    note.UserID(),
		Changes:   changes,
		UpdatedAt: note.UpdatedAt(),
	}
}

// NoteArchived є domain event при архівуванні нотатки
type NoteArchived struct {
	NoteID     NoteID
	UserID     string
	ArchivedAt time.Time
}

// NewNoteArchived створює нову подію NoteArchived
func NewNoteArchived(note *Note) *NoteArchived {
	return &NoteArchived{
		NoteID:     note.ID(),
		UserID:     note.UserID(),
		ArchivedAt: *note.archivedAt,
	}
}

// NoteUnarchived є domain event при відновленні нотатки з архіву
type NoteUnarchived struct {
	NoteID    NoteID
	UserID    string
	UpdatedAt time.Time
}

// NewNoteUnarchived створює нову подію NoteUnarchived
func NewNoteUnarchived(note *Note) *NoteUnarchived {
	return &NoteUnarchived{
		NoteID:    note.ID(),
		UserID:    note.UserID(),
		UpdatedAt: note.UpdatedAt(),
	}
}

// NoteDeleted є domain event при видаленні нотатки
type NoteDeleted struct {
	NoteID    NoteID
	UserID    string
	DeletedAt time.Time
}

// NewNoteDeleted створює нову подію NoteDeleted
func NewNoteDeleted(note *Note, deletedAt time.Time) *NoteDeleted {
	return &NoteDeleted{
		NoteID:    note.ID(),
		UserID:    note.UserID(),
		DeletedAt: deletedAt,
	}
}
