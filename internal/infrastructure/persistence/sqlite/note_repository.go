package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/basilex/lifeos/internal/domain/note"
	"github.com/jmoiron/sqlx"
)

type noteRow struct {
	ID         string         `db:"id"`
	UserID     string         `db:"user_id"`
	Title      string         `db:"title"`
	Content    string         `db:"content"`
	IsArchived bool           `db:"is_archived"`
	ArchivedAt sql.NullTime   `db:"archived_at"`
	CreatedAt  time.Time      `db:"created_at"`
	UpdatedAt  time.Time      `db:"updated_at"`
	Tags       sql.NullString `db:"tags"`
}

type noteRepository struct {
	db *sqlx.DB
}

func NewNoteRepository(db *sqlx.DB) note.Repository {
	return &noteRepository{db: db}
}

func (r *noteRepository) Save(ctx context.Context, n *note.Note) error {
	query := `
		INSERT INTO notes (id, user_id, title, content, is_archived, archived_at, created_at, updated_at)
		VALUES (:id, :user_id, :title, :content, :is_archived, :archived_at, :created_at, :updated_at)
		ON CONFLICT(id) DO UPDATE SET
			title = EXCLUDED.title,
			content = EXCLUDED.content,
			is_archived = EXCLUDED.is_archived,
			archived_at = EXCLUDED.archived_at,
			updated_at = EXCLUDED.updated_at
	`
	row := noteRow{
		ID:         string(n.ID()),
		UserID:     n.UserID(),
		Title:      n.Title(),
		Content:    n.Content(),
		IsArchived: n.IsArchived(),
		CreatedAt:  n.CreatedAt(),
		UpdatedAt:  n.UpdatedAt(),
	}
	if n.ArchivedAt() != nil {
		row.ArchivedAt = sql.NullTime{Time: *n.ArchivedAt(), Valid: true}
	}

	_, err := r.db.NamedExecContext(ctx, query, row)
	if err != nil {
		return fmt.Errorf("sqlite.SaveNote: %w", err)
	}

	// Оновлення тегів (це спрощена реалізація, за вимогами треба junction table)
	// Для простоти поки що видалимо старі та додамо нові
	_, _ = r.db.ExecContext(ctx, "DELETE FROM note_tags WHERE note_id = ?", string(n.ID()))
	for _, tag := range n.Tags() {
		if tag.Name() != nil {
			_, _ = r.db.ExecContext(ctx, "INSERT OR IGNORE INTO note_tags (note_id, tag_name) VALUES (?, ?)", string(n.ID()), tag.Name().Value())
		}
	}

	return nil
}

func (r *noteRepository) FindByID(ctx context.Context, id note.NoteID) (*note.Note, error) {
	query := `
		SELECT n.*, GROUP_CONCAT(nt.tag_name) as tags
		FROM notes n
		LEFT JOIN note_tags nt ON n.id = nt.note_id
		WHERE n.id = ?
		GROUP BY n.id
	`
	var row noteRow
	err := r.db.GetContext(ctx, &row, query, string(id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindNoteByID: %w", err)
	}
	return r.toDomain(&row)
}

func (r *noteRepository) FindByUserID(ctx context.Context, userID string, withArchived bool) ([]*note.Note, error) {
	query := `
		SELECT n.*, GROUP_CONCAT(nt.tag_name) as tags
		FROM notes n
		LEFT JOIN note_tags nt ON n.id = nt.note_id
		WHERE n.user_id = ? AND (n.is_archived = 0 OR ? = 1)
		GROUP BY n.id
		ORDER BY n.created_at DESC
	`
	var rows []noteRow
	err := r.db.SelectContext(ctx, &rows, query, userID, withArchived)
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindNotesByUserID: %w", err)
	}

	notes := make([]*note.Note, len(rows))
	for i, row := range rows {
		n, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		notes[i] = n
	}
	return notes, nil
}

func (r *noteRepository) SearchByTag(ctx context.Context, userID string, tagName string) ([]*note.Note, error) {
	query := `
		SELECT n.*, GROUP_CONCAT(nt.tag_name) as tags
		FROM notes n
		JOIN note_tags nt ON n.id = nt.note_id
		WHERE n.user_id = ? AND LOWER(nt.tag_name) = LOWER(?)
		GROUP BY n.id
	`
	var rows []noteRow
	err := r.db.SelectContext(ctx, &rows, query, userID, tagName)
	if err != nil {
		return nil, fmt.Errorf("sqlite.SearchByTag: %w", err)
	}

	notes := make([]*note.Note, len(rows))
	for i, row := range rows {
		n, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		notes[i] = n
	}
	return notes, nil
}

func (r *noteRepository) SearchByText(ctx context.Context, userID string, queryStr string) ([]*note.Note, error) {
	likeQuery := "%" + strings.ToLower(queryStr) + "%"
	query := `
		SELECT n.*, GROUP_CONCAT(nt.tag_name) as tags
		FROM notes n
		LEFT JOIN note_tags nt ON n.id = nt.note_id
		WHERE n.user_id = ? AND (LOWER(n.title) LIKE ? OR LOWER(n.content) LIKE ?)
		GROUP BY n.id
	`
	var rows []noteRow
	err := r.db.SelectContext(ctx, &rows, query, userID, likeQuery, likeQuery)
	if err != nil {
		return nil, fmt.Errorf("sqlite.SearchByText: %w", err)
	}

	notes := make([]*note.Note, len(rows))
	for i, row := range rows {
		n, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		notes[i] = n
	}
	return notes, nil
}

func (r *noteRepository) ArchiveByID(ctx context.Context, id note.NoteID) error {
	_, err := r.db.ExecContext(ctx, "UPDATE notes SET is_archived = 1, archived_at = ? WHERE id = ?", time.Now(), string(id))
	return err
}

func (r *noteRepository) UnarchiveByID(ctx context.Context, id note.NoteID) error {
	_, err := r.db.ExecContext(ctx, "UPDATE notes SET is_archived = 0, archived_at = NULL WHERE id = ?", string(id))
	return err
}

func (r *noteRepository) DeleteByID(ctx context.Context, id note.NoteID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM notes WHERE id = ?", string(id))
	return err
}

func (r *noteRepository) CountByStatus(ctx context.Context, userID string, status note.Status) (int64, error) {
	var count int64
	archived := 0
	if status == note.StatusArchived {
		archived = 1
	}
	err := r.db.GetContext(ctx, &count, "SELECT COUNT(*) FROM notes WHERE user_id = ? AND is_archived = ?", userID, archived)
	return count, err
}

func (r *noteRepository) ListArchived(ctx context.Context, userID string, criteria note.ArchiveCriteria) ([]*note.Note, error) {
	// Спрощена реалізація для рефакторингу
	return r.FindByUserID(ctx, userID, true)
}

func (r *noteRepository) SearchAdvanced(ctx context.Context, userID string, criteria note.SearchCriteria) ([]*note.Note, int64, error) {
	notes, err := r.SearchByText(ctx, userID, criteria.Query)
	return notes, int64(len(notes)), err
}

func (r *noteRepository) Exists(ctx context.Context, id note.NoteID) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists, "SELECT EXISTS(SELECT 1 FROM notes WHERE id = ?)", string(id))
	return exists, err
}

func (r *noteRepository) GetTagCounts(ctx context.Context, userID string) (map[string]int64, error) {
	query := `
		SELECT nt.tag_name, COUNT(*) as count
		FROM note_tags nt
		JOIN notes n ON nt.note_id = n.id
		WHERE n.user_id = ?
		GROUP BY nt.tag_name
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	counts := make(map[string]int64)
	for rows.Next() {
		var name string
		var count int64
		if err := rows.Scan(&name, &count); err != nil {
			return nil, err
		}
		counts[name] = count
	}
	return counts, nil
}

func (r *noteRepository) toDomain(row *noteRow) (*note.Note, error) {
	n, err := note.NewNoteWithID(note.NoteID(row.ID), row.UserID, row.Title, row.Content)
	if err != nil {
		return nil, err
	}

	if row.IsArchived {
		_ = n.Archive()
	}

	if row.Tags.Valid && row.Tags.String != "" {
		_ = n.SetTags(strings.Split(row.Tags.String, ","))
	}

	return n, nil
}
