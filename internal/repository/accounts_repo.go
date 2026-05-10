package repository

import (
	"context"

	"bank-service/internal/models"
)

func (r *PostgresRepository) CreateAccount(ctx context.Context, a models.Account) (models.Account, error) {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO accounts (user_id, name, currency, balance) 
		VALUES ($1,$2,$3,$4) RETURNING id, created_at`,
		a.UserID, a.Name, a.Currency, a.Balance).Scan(&a.ID, &a.CreatedAt)
	return a, err
}

func (r *PostgresRepository) GetAccount(ctx context.Context, id int64) (models.Account, error) {
	var a models.Account
	err := r.db.QueryRowContext(ctx, `SELECT id, user_id, name, currency, balance, created_at FROM accounts WHERE id=$1`, id).
		Scan(&a.ID, &a.UserID, &a.Name, &a.Currency, &a.Balance, &a.CreatedAt)
	if isNoRows(err) {
		return models.Account{}, ErrNotFound
	}
	return a, err
}

func (r *PostgresRepository) ListAccountsByUserID(ctx context.Context, userID int64) ([]models.Account, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, name, currency, balance, created_at
		FROM accounts 
		WHERE user_id=$1 
		ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Account
	for rows.Next() {
		var a models.Account
		if err = rows.Scan(&a.ID, &a.UserID, &a.Name, &a.Currency, &a.Balance, &a.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// CreditAccount зачисляет сумму на счёт
func (r *PostgresRepository) CreditAccount(ctx context.Context, id int64, amount float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE accounts 
		SET balance = balance + $1 
		WHERE id=$2`, amount, id)
	return err
}

// WithdrawWithLog атомарно списывает сумму со счёта и пишет запись в transactions.
func (r *PostgresRepository) WithdrawWithLog(ctx context.Context, accountID int64, amount float64, txType, description string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Проверяем, что на счете достаточно средств
	res, err := tx.ExecContext(ctx, `
		UPDATE accounts 
		SET balance = balance - $1 
		WHERE id=$2 AND balance >= $1`, amount, accountID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrInsufficientFunds
	}

	// Пишем запись в transactions
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO transactions (account_id, type, amount, description) 
		VALUES ($1,$2,$3,$4)`,
		accountID, txType, -amount, description); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepository) Transfer(ctx context.Context, fromID, toID int64, amount float64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE accounts 
		SET balance = balance - $1 
		WHERE id=$2 
		  AND balance >= $1`, amount, fromID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrInsufficientFunds
	}

	res, err = tx.ExecContext(ctx, `
		UPDATE accounts 
		SET balance = balance + $1 
		WHERE id=$2`, amount, toID)
	if err != nil {
		return err
	}
	rows, err = res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}
