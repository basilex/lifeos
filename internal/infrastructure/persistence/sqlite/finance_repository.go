package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/basilex/lifeos/internal/domain/finance"
	"github.com/jmoiron/sqlx"
)

type transactionRow struct {
	ID          string         `db:"id"`
	UserID      string         `db:"user_id"`
	Amount      float64        `db:"amount"`
	Category    string         `db:"category"`
	Type        string         `db:"type"`
	Description sql.NullString `db:"description"`
	Date        time.Time      `db:"date"`
	CreatedAt   time.Time      `db:"created_at"`
}

type financeRepository struct {
	db *sqlx.DB
}

func NewFinanceRepository(db *sqlx.DB) finance.Repository {
	return &financeRepository{db: db}
}

func (r *financeRepository) Save(ctx context.Context, t *finance.Transaction) error {
	query := `
		INSERT INTO transactions (id, user_id, amount, category, type, description, date, created_at)
		VALUES (:id, :user_id, :amount, :category, :type, :description, :date, :created_at)
	`
	row := transactionRow{
		ID:        string(t.ID()),
		UserID:    t.UserID(),
		Amount:    t.Amount(),
		Category:  t.Category(),
		Type:      string(t.Type()),
		Date:      t.Date(),
		CreatedAt: t.CreatedAt(),
	}
	if t.Description() != "" {
		row.Description = sql.NullString{String: t.Description(), Valid: true}
	}

	_, err := r.db.NamedExecContext(ctx, query, row)
	if err != nil {
		return fmt.Errorf("sqlite.SaveTransaction: %w", err)
	}
	return nil
}

func (r *financeRepository) FindByID(ctx context.Context, id finance.TransactionID) (*finance.Transaction, error) {
	var row transactionRow
	err := r.db.GetContext(ctx, &row, "SELECT * FROM transactions WHERE id = ?", string(id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindTransactionByID: %w", err)
	}

	return r.toDomain(&row)
}

func (r *financeRepository) FindByUserID(ctx context.Context, userID string, from, to time.Time) ([]*finance.Transaction, error) {
	var rows []transactionRow
	query := `SELECT * FROM transactions WHERE user_id = ? AND date BETWEEN ? AND ? ORDER BY date DESC`
	err := r.db.SelectContext(ctx, &rows, query, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("sqlite.FindTransactionsByUserID: %w", err)
	}

	transactions := make([]*finance.Transaction, len(rows))
	for i, row := range rows {
		t, err := r.toDomain(&row)
		if err != nil {
			return nil, err
		}
		transactions[i] = t
	}
	return transactions, nil
}

func (r *financeRepository) GetBalance(ctx context.Context, userID string) (float64, error) {
	var balance float64
	query := `
		SELECT COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE -amount END), 0)
		FROM transactions WHERE user_id = ?
	`
	err := r.db.GetContext(ctx, &balance, query, userID)
	if err != nil {
		return 0, fmt.Errorf("sqlite.GetBalance: %w", err)
	}
	return balance, nil
}

func (r *financeRepository) Delete(ctx context.Context, id finance.TransactionID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM transactions WHERE id = ?", string(id))
	if err != nil {
		return fmt.Errorf("sqlite.DeleteTransaction: %w", err)
	}
	return nil
}

func (r *financeRepository) toDomain(row *transactionRow) (*finance.Transaction, error) {
	tType := finance.Expense
	if row.Type == "income" {
		tType = finance.Income
	}

	t, err := finance.NewTransaction(
		finance.TransactionID(row.ID),
		row.UserID,
		row.Amount,
		row.Category,
		tType,
		row.Date,
	)
	if err != nil {
		return nil, err
	}

	if row.Description.Valid {
		t.SetDescription(row.Description.String)
	}

	return t, nil
}
