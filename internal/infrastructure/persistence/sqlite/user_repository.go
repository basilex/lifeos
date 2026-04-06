package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/user"
	"github.com/jmoiron/sqlx"
)

type userRow struct {
	ID         string    `db:"id"`
	TelegramID int64     `db:"telegram_id"`
	Name       string    `db:"name"`
	Language   string    `db:"language"`
	Timezone   string    `db:"timezone"`
	Onboarding int       `db:"onboarding_status"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) user.Repository {
	return &userRepository{db: db}
}

func (r *userRepository) Save(ctx context.Context, u *user.User) error {
	query := `
		INSERT INTO users (id, telegram_id, name, language, timezone, onboarding_status, created_at, updated_at)
		VALUES (:id, :telegram_id, :name, :language, :timezone, :onboarding_status, :created_at, :updated_at)
		ON CONFLICT(id) DO UPDATE SET
			name = EXCLUDED.name,
			language = EXCLUDED.language,
			timezone = EXCLUDED.timezone,
			onboarding_status = EXCLUDED.onboarding_status,
			updated_at = EXCLUDED.updated_at
	`
	row := userRow{
		ID:         string(u.ID()),
		TelegramID: u.TelegramID().Value(),
		Name:       u.Name(),
		Onboarding: int(u.OnboardingStatus()),
		CreatedAt:  u.CreatedAt(),
		UpdatedAt:  u.UpdatedAt(),
	}
	if u.Language() != nil {
		row.Language = u.Language().Value()
	} else {
		row.Language = "en"
	}
	if u.Timezone() != nil {
		row.Timezone = u.Timezone().Value()
	} else {
		row.Timezone = "UTC"
	}

	_, err := r.db.NamedExecContext(ctx, query, row)
	if err != nil {
		return fmt.Errorf("sqlite.SaveUser: %w", err)
	}
	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id user.UserID) (*user.User, error) {
	var row userRow
	err := r.db.GetContext(ctx, &row, "SELECT * FROM users WHERE id = ?", string(id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindUserByID: %w", err)
	}
	return r.toDomain(&row)
}

func (r *userRepository) FindByTelegramID(ctx context.Context, tgID int64) (*user.User, error) {
	var row userRow
	err := r.db.GetContext(ctx, &row, "SELECT * FROM users WHERE telegram_id = ?", tgID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindUserByTelegramID: %w", err)
	}
	return r.toDomain(&row)
}

func (r *userRepository) ListAll(ctx context.Context) ([]*user.User, error) {
	var rows []userRow
	err := r.db.SelectContext(ctx, &rows, "SELECT * FROM users")
	if err != nil {
		return nil, fmt.Errorf("sqlite.ListAllUsers: %w", err)
	}

	users := make([]*user.User, len(rows))
	for i, row := range rows {
		u, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		users[i] = u
	}
	return users, nil
}

func (r *userRepository) Delete(ctx context.Context, id user.UserID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", string(id))
	return err
}

func (r *userRepository) Exists(ctx context.Context, id user.UserID) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists, "SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", string(id))
	return exists, err
}

func (r *userRepository) UpdateOnboardingStatus(ctx context.Context, id user.UserID, status user.OnboardingStatus) error {
	_, err := r.db.ExecContext(ctx, "UPDATE users SET onboarding_status = ? WHERE id = ?", int(status), string(id))
	return err
}

func (r *userRepository) toDomain(row *userRow) (*user.User, error) {
	u, err := user.NewUser(user.UserID(row.ID), row.TelegramID, row.Name)
	if err != nil {
		return nil, err
	}

	_ = u.SetLanguage(row.Language)
	_ = u.SetTimezone(row.Timezone)
	_ = u.SetOnboardingStatus(user.OnboardingStatus(row.Onboarding))

	return u, nil
}
