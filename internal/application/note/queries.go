package note

import (
	"context"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/note"
)

// ListNotesQuery є запитом для отримання нотаток користувача
type ListNotesQuery struct {
	UserID       string
	WithArchived bool
}

// SearchNoteQuery є запитом для пошуку нотаток
type SearchNoteQuery struct {
	UserID  string
	Query   string
	TagName string
	Status  note.Status
}

// ArchiveCriteriaQuery є запитом для отримання архівованих нотаток з критеріями
type ArchiveCriteriaQuery struct {
	UserID   string
	Criteria note.ArchiveCriteria
}

// SearchAdvancedQuery є запитом для розширеного пошуку
type SearchAdvancedQuery struct {
	UserID   string
	Criteria note.SearchCriteria
	Page     int
	PageSize int
}

// GetNoteByIDQuery є запитом для отримання нотатки за ID
type GetNoteByIDQuery struct {
	ID     note.NoteID
	UserID string
}

// CountNotesByStatusQuery є запитом для підрахунку нотаток за статусом
type CountNotesByStatusQuery struct {
	UserID string
	Status note.Status
}

// NoteDTO є DTO для нотатки
type NoteDTO struct {
	ID         note.NoteID `json:"id"`
	UserID     string      `json:"user_id"`
	Title      string      `json:"title"`
	Content    string      `json:"content"`
	Tags       []string    `json:"tags"`
	Status     string      `json:"status"`
	IsArchived bool        `json:"is_archived"`
	ArchivedAt *time.Time  `json:"archived_at,omitempty"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// NoteListResult є результатом списку нотаток
type NoteListResult struct {
	Notes    []*NoteDTO
	Total    int64
	Page     int
	PageSize int
}

// CountByStatusResult є результатом підрахунку за статусом
type CountByStatusResult struct {
	UserID string
	Status string
	Count  int64
}

// NoteServiceQuery є інтерфейсом для запитів нотаток
type NoteServiceQuery interface {
	ListNotes(ctx context.Context, query ListNotesQuery) ([]*NoteDTO, error)
	GetNoteByID(ctx context.Context, query GetNoteByIDQuery) (*NoteDTO, error)
	SearchNotes(ctx context.Context, query SearchNoteQuery) ([]*NoteDTO, error)
	SearchAdvanced(ctx context.Context, query SearchAdvancedQuery) (*NoteListResult, error)
	ListArchived(ctx context.Context, query ArchiveCriteriaQuery) ([]*NoteDTO, error)
	CountByStatus(ctx context.Context, query CountNotesByStatusQuery) (*CountByStatusResult, error)
}

// noteServiceQuery є реалізацією NoteServiceQuery
type noteServiceQuery struct {
	repo note.Repository
}

// NewNoteServiceQuery створює новий NoteServiceQuery
func NewNoteServiceQuery(repo note.Repository) *noteServiceQuery {
	return &noteServiceQuery{repo: repo}
}

// ListNotes повертає список нотаток користувача
func (q *noteServiceQuery) ListNotes(ctx context.Context, query ListNotesQuery) ([]*NoteDTO, error) {
	if query.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	noteObjs, err := q.repo.FindByUserID(ctx, query.UserID, query.WithArchived)
	if err != nil {
		return nil, fmt.Errorf("failed to list notes: %w", err)
	}

	var dtos []*NoteDTO
	for _, noteObj := range noteObjs {
		dto := noteToDto(noteObj)
		dtos = append(dtos, dto)
	}

	return dtos, nil
}

// GetNoteByID повертає нотатку за ідентифікатором
func (q *noteServiceQuery) GetNoteByID(ctx context.Context, query GetNoteByIDQuery) (*NoteDTO, error) {
	if query.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	noteObj, err := q.repo.FindByID(ctx, query.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get note: %w", err)
	}

	return noteToDto(noteObj), nil
}

// SearchNotes виконує пошук нотаток за текстом або тегом
func (q *noteServiceQuery) SearchNotes(ctx context.Context, query SearchNoteQuery) ([]*NoteDTO, error) {
	if query.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	var noteObjs []*note.Note
	var err error

	if query.Query != "" {
		noteObjs, err = q.repo.SearchByText(ctx, query.UserID, query.Query)
		if err != nil {
			return nil, fmt.Errorf("failed to search by text: %w", err)
		}
	} else if query.TagName != "" {
		noteObjs, err = q.repo.SearchByTag(ctx, query.UserID, query.TagName)
		if err != nil {
			return nil, fmt.Errorf("failed to search by tag: %w", err)
		}
	}

	var dtos []*NoteDTO
	for _, noteObj := range noteObjs {
		dto := noteToDto(noteObj)
		if query.Status != 0 && dto.Status != query.Status.String() {
			continue
		}
		dtos = append(dtos, dto)
	}

	return dtos, nil
}

// SearchAdvanced виконує розширений пошук з пагінацією
func (q *noteServiceQuery) SearchAdvanced(ctx context.Context, query SearchAdvancedQuery) (*NoteListResult, error) {
	if query.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	noteObjs, total, err := q.repo.SearchAdvanced(ctx, query.UserID, query.Criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search advanced: %w", err)
	}

	var dtos []*NoteDTO
	for _, noteObj := range noteObjs {
		dto := noteToDto(noteObj)
		dtos = append(dtos, dto)
	}

	page := query.Page
	if page < 1 {
		page = 1
	}

	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	} else if pageSize > 100 {
		pageSize = 100
	}

	result := &NoteListResult{
		Notes:    dtos,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	return result, nil
}

// ListArchived повертає список архівованих нотаток з критеріями
func (q *noteServiceQuery) ListArchived(ctx context.Context, query ArchiveCriteriaQuery) ([]*NoteDTO, error) {
	if query.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	noteObjs, err := q.repo.ListArchived(ctx, query.UserID, query.Criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to list archived: %w", err)
	}

	var dtos []*NoteDTO
	for _, noteObj := range noteObjs {
		dto := noteToDto(noteObj)
		dtos = append(dtos, dto)
	}

	return dtos, nil
}

// CountByStatus повертає кількість нотаток за статусом
func (q *noteServiceQuery) CountByStatus(ctx context.Context, query CountNotesByStatusQuery) (*CountByStatusResult, error) {
	if query.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	count, err := q.repo.CountByStatus(ctx, query.UserID, query.Status)
	if err != nil {
		return nil, fmt.Errorf("failed to count by status: %w", err)
	}

	result := &CountByStatusResult{
		UserID: query.UserID,
		Status: query.Status.String(),
		Count:  count,
	}

	return result, nil
}

// noteToDto конвертує сутність нотатки в DTO
func noteToDto(noteObj *note.Note) *NoteDTO {
	if noteObj == nil {
		return nil
	}

	tags := make([]string, 0, len(noteObj.Tags()))
	for _, tag := range noteObj.Tags() {
		if tag != nil && tag.Name() != nil {
			tags = append(tags, tag.Name().Value())
		}
	}

	var archivedAt *time.Time
	if noteObj.ArchivedAt() != nil {
		temp := *noteObj.ArchivedAt()
		archivedAt = &temp
	}

	return &NoteDTO{
		ID:         noteObj.ID(),
		UserID:     noteObj.UserID(),
		Title:      noteObj.Title(),
		Content:    noteObj.Content(),
		Tags:       tags,
		Status:     noteObj.Status().String(),
		IsArchived: noteObj.IsArchived(),
		ArchivedAt: archivedAt,
		CreatedAt:  noteObj.CreatedAt(),
		UpdatedAt:  noteObj.UpdatedAt(),
	}
}

// SearchCriteriaQuery є структурою для пошукових критеріїв
type SearchCriteriaQuery struct {
	Query       string    `json:"query"`
	TagNames    []string  `json:"tag_names,omitempty"`
	Status      string    `json:"status,omitempty"`
	MinDate     time.Time `json:"min_date,omitempty"`
	MaxDate     time.Time `json:"max_date,omitempty"`
	TitlePrefix string    `json:"title_prefix,omitempty"`
}

// ArchiveCriteriaQueryDTO є структурою для архівованих критеріїв
type ArchiveCriteriaQueryDTO struct {
	Before      time.Time `json:"before,omitempty"`
	After       time.Time `json:"after,omitempty"`
	MinTags     int       `json:"min_tags,omitempty"`
	MaxTags     int       `json:"max_tags,omitempty"`
	TitlePrefix string    `json:"title_prefix,omitempty"`
}

// NoteStatsResult є результатом статистики нотаток
type NoteStatsResult struct {
	UserID      string `json:"user_id"`
	TotalNotes  int64  `json:"total_notes"`
	ActiveNotes int64  `json:"active_notes"`
	Archived    int64  `json:"archived"`
	WithTags    int64  `json:"with_tags"`
}

// GetStats є запитом для отримання статистики нотаток
type GetStatsQuery struct {
	UserID string
}

// NoteStatsService є інтерфейсом для статистики нотаток
type NoteStatsService interface {
	GetStats(ctx context.Context, query GetStatsQuery) (*NoteStatsResult, error)
}

// noteStatsService є реалізацією NoteStatsService
type noteStatsService struct {
	repo note.Repository
}

// NewNoteStatsService створює новий NoteStatsService
func NewNoteStatsService(repo note.Repository) *noteStatsService {
	return &noteStatsService{repo: repo}
}

// GetStats повертає статистику нотаток користувача
func (s *noteStatsService) GetStats(ctx context.Context, query GetStatsQuery) (*NoteStatsResult, error) {
	if query.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	activeCount, err := s.repo.CountByStatus(ctx, query.UserID, note.StatusActive)
	if err != nil {
		return nil, fmt.Errorf("failed to count active notes: %w", err)
	}

	archivedCount, err := s.repo.CountByStatus(ctx, query.UserID, note.StatusArchived)
	if err != nil {
		return nil, fmt.Errorf("failed to count archived notes: %w", err)
	}

	totalCount := activeCount + archivedCount

	result := &NoteStatsResult{
		UserID:      query.UserID,
		TotalNotes:  totalCount,
		ActiveNotes: activeCount,
		Archived:    archivedCount,
		WithTags:    0, // TODO: Реалізувати підрахунок нотаток з тегами
	}

	return result, nil
}

// TagStatsResult є результатом статистики тегів
type TagStatsResult struct {
	UserID    string           `json:"user_id"`
	TagCounts map[string]int64 `json:"tag_counts"`
	TotalTags int              `json:"total_tags"`
	MostUsed  map[string]int64 `json:"most_used,omitempty"` // Топ тегів за частотою використання
}

// GetTagStats є запитом для отримання статистики тегів
type GetTagStatsQuery struct {
	UserID string
	Limit  int // Кількість топ тегів (за замовчуванням 10)
}

// TagStatsService є інтерфейсом для статистики тегів
type TagStatsService interface {
	GetTagStats(ctx context.Context, query GetTagStatsQuery) (*TagStatsResult, error)
}

// tagStatsService є реалізацією TagStatsService
type tagStatsService struct {
	repo note.Repository
}

// NewTagStatsService створює новий TagStatsService
func NewTagStatsService(repo note.Repository) *tagStatsService {
	return &tagStatsService{repo: repo}
}

// GetTagStats повертає статистику тегів користувача
func (s *tagStatsService) GetTagStats(ctx context.Context, query GetTagStatsQuery) (*TagStatsResult, error) {
	if query.UserID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	limit := query.Limit
	if limit <= 0 {
		limit = 10
	} else if limit > 50 {
		limit = 50
	}

	tagCounts, err := s.repo.GetTagCounts(ctx, query.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag counts: %w", err)
	}

	totalTags := len(tagCounts)

	mostUsed := make(map[string]int64)
	for _, tagName := range getTopTags(tagCounts, limit) {
		count := tagCounts[tagName]
		mostUsed[tagName] = count
	}

	result := &TagStatsResult{
		UserID:    query.UserID,
		TagCounts: tagCounts,
		TotalTags: totalTags,
		MostUsed:  mostUsed,
	}

	return result, nil
}

// getTopTags повертає топ тегів за частотою використання
func getTopTags(tagCounts map[string]int64, limit int) []string {
	type tagCount struct {
		name  string
		count int64
	}

	tags := make([]tagCount, 0, len(tagCounts))
	for name, count := range tagCounts {
		tags = append(tags, tagCount{name: name, count: count})
	}

	// Сортування за спаданням
	for i := 0; i < len(tags)-1; i++ {
		for j := i + 1; j < len(tags); j++ {
			if tags[j].count > tags[i].count {
				tags[i], tags[j] = tags[j], tags[i]
			}
		}
	}

	result := make([]string, 0, limit)
	for i := 0; i < len(tags) && i < limit; i++ {
		result = append(result, tags[i].name)
	}

	return result
}
