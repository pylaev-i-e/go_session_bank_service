package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"bank-service/internal/models"
)

// IssueCredit оформляет кредит атомарно: создаёт запись в credits, зачисляет
// сумму на счёт, пишет транзакцию выдачи и весь график платежей в одной БД-транзакции.
func (r *PostgresRepository) IssueCredit(ctx context.Context, c models.Credit, schedules []models.PaymentSchedule) (models.Credit, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Credit{}, err
	}
	defer tx.Rollback()

	// Создаем запись в credits
	if err = tx.QueryRowContext(ctx, `
		INSERT INTO credits (user_id, account_id, principal, annual_rate, term_months, monthly_amount, status) 
		VALUES ($1,$2,$3,$4,$5,$6,'active') RETURNING id, status, created_at`,
		c.UserID, c.AccountID, c.Principal, c.AnnualRate, c.TermMonths, c.MonthlyAmount).
		Scan(&c.ID, &c.Status, &c.CreatedAt); err != nil {
		return models.Credit{}, err
	}

	// Зачисляем сумму на счет
	if _, err = tx.ExecContext(ctx, `
		UPDATE accounts 
		SET balance = balance + $1 
		WHERE id=$2`, c.Principal, c.AccountID); err != nil {
		return models.Credit{}, err
	}

	// Пишем запись в transactions
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO transactions (account_id, type, amount, description) 
		VALUES ($1,'credit_disbursement',$2,$3)`,
		c.AccountID, c.Principal, fmt.Sprintf("Выдача кредита №%d", c.ID)); err != nil {
		return models.Credit{}, err
	}

	// Пишем график платежей
	for _, p := range schedules {
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO payment_schedules (credit_id, due_date, amount, paid, penalty, recorded_at) 
			VALUES ($1,$2,$3,$4,$5,NOW())`,
			c.ID, p.DueDate, p.Amount, p.Paid, p.Penalty); err != nil {
			return models.Credit{}, err
		}
	}

	if err = tx.Commit(); err != nil {
		return models.Credit{}, err
	}
	return c, nil
}

func (r *PostgresRepository) GetCredit(ctx context.Context, creditID int64) (models.Credit, error) {
	var c models.Credit
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, account_id, principal, annual_rate, term_months, monthly_amount, status, created_at 
		FROM credits 
		WHERE id=$1`, creditID).
		Scan(&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.AnnualRate, &c.TermMonths, &c.MonthlyAmount, &c.Status, &c.CreatedAt)
	if isNoRows(err) {
		return models.Credit{}, ErrNotFound
	}
	return c, err
}

func (r *PostgresRepository) ListCreditsByUserID(ctx context.Context, userID int64) ([]models.Credit, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, account_id, principal, annual_rate, term_months, monthly_amount, status, created_at
		FROM credits WHERE user_id=$1 
		ORDER BY created_at 
		DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Credit
	for rows.Next() {
		var c models.Credit
		if err = rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.AnnualRate, &c.TermMonths, &c.MonthlyAmount, &c.Status, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// GetSchedule получает список платежей по кредиту - один кредит/все платежи
func (r *PostgresRepository) GetSchedule(ctx context.Context, creditID int64) ([]models.PaymentSchedule, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, credit_id, due_date, amount, paid, penalty, paid_at, recorded_at 
		FROM payment_schedules 
		WHERE credit_id=$1 
		ORDER BY due_date`, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ps []models.PaymentSchedule
	for rows.Next() {
		var p models.PaymentSchedule
		var paidAt sql.NullTime
		if err = rows.Scan(&p.ID, &p.CreditID, &p.DueDate, &p.Amount, &p.Paid, &p.Penalty, &paidAt, &p.RecordedAt); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			t := paidAt.Time
			p.PaidAt = &t
		}
		ps = append(ps, p)
	}
	return ps, rows.Err()
}

// DueSchedulesForAccount — неоплаченные платежи по кредитам, привязанным к конкретному счёту,
// с due_date <= now. Используется для прогноза баланса по счёту.
func (r *PostgresRepository) DueSchedulesForAccount(ctx context.Context, now time.Time, accountID int64) ([]models.PaymentSchedule, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ps.id, ps.credit_id, ps.due_date, ps.amount, ps.paid, ps.penalty, ps.paid_at, ps.recorded_at
		FROM payment_schedules ps
		INNER JOIN credits c ON c.id = ps.credit_id
		WHERE c.account_id = $2 AND ps.paid = false AND ps.due_date <= $1
		ORDER BY ps.due_date
	`, now, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ps []models.PaymentSchedule
	for rows.Next() {
		var p models.PaymentSchedule
		var paidAt sql.NullTime
		if err = rows.Scan(&p.ID, &p.CreditID, &p.DueDate, &p.Amount, &p.Paid, &p.Penalty, &paidAt, &p.RecordedAt); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			t := paidAt.Time
			p.PaidAt = &t
		}
		ps = append(ps, p)
	}
	return ps, rows.Err()
}

// DueSchedules получает список платежей, которые не оплачены и срок платежа меньше текущей даты
// Это вообще для всех пользователей и всех кредитов
func (r *PostgresRepository) DueSchedules(ctx context.Context, now time.Time) ([]models.PaymentSchedule, error) {
	// получаем список платежей, которые не оплачены и срок платежа меньше текущей даты
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, credit_id, due_date, amount, paid, penalty, paid_at, recorded_at 
		FROM payment_schedules 
		WHERE paid=false AND due_date <= $1`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ps []models.PaymentSchedule
	for rows.Next() {
		var p models.PaymentSchedule
		var paidAt sql.NullTime
		if err = rows.Scan(&p.ID, &p.CreditID, &p.DueDate, &p.Amount, &p.Paid, &p.Penalty, &paidAt, &p.RecordedAt); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			t := paidAt.Time
			p.PaidAt = &t
		}
		ps = append(ps, p)
	}
	// возвращаем список платежей
	return ps, rows.Err()
}

// PaySchedule атомарно списывает сумму со счёта, отмечает платёж по графику
// как оплаченный и пишет запись в transactions
func (r *PostgresRepository) PaySchedule(ctx context.Context, scheduleID, accountID int64, amount float64, description string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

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

	if _, err = tx.ExecContext(ctx, `
		UPDATE payment_schedules 
		SET paid=true, paid_at=NOW() 
		WHERE id=$1`, scheduleID); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO transactions (account_id, type, amount, description) 
		VALUES ($1,'credit_payment',$2,$3)`,
		accountID, -amount, description); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepository) AddPenalty(ctx context.Context, scheduleID int64, penalty float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE payment_schedules 
		SET penalty=penalty+$1 
		WHERE id=$2`, penalty, scheduleID)
	return err
}
