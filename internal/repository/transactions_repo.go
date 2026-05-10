package repository

import (
	"context"
	"time"

	"bank-service/internal/models"
)

func (r *PostgresRepository) CreateTransaction(ctx context.Context, t models.Transaction) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO transactions (account_id, type, amount, description) 
		VALUES ($1,$2,$3,$4)`,
		t.AccountID, t.Type, t.Amount, t.Description)
	return err
}

func (r *PostgresRepository) MonthlyTransactions(ctx context.Context, accountID int64, from time.Time, to time.Time) ([]models.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, account_id, type, amount, description, created_at 
		FROM transactions 
		WHERE account_id=$1 
		  AND created_at BETWEEN $2 AND $3`,
		accountID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err = rows.Scan(&t.ID, &t.AccountID, &t.Type, &t.Amount, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		txs = append(txs, t)
	}
	return txs, rows.Err()
}
