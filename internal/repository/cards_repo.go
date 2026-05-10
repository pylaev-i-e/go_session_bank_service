package repository

import (
	"context"

	"bank-service/internal/models"
)

func (r *PostgresRepository) CreateCard(ctx context.Context, c models.Card) (models.Card, error) {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO cards (account_id, enc_number, enc_expiry, cvv_hash, data_hmac, last4) 
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at`,
		c.AccountID, c.EncryptedNumber, c.EncryptedExpiry, c.CVVHash, c.HMAC, c.Last4).Scan(&c.ID, &c.CreatedAt)
	return c, err
}

func (r *PostgresRepository) GetCard(ctx context.Context, cardID int64) (models.Card, error) {
	var c models.Card
	err := r.db.QueryRowContext(ctx, `
		SELECT id, account_id, enc_number, enc_expiry, cvv_hash, data_hmac, last4, created_at 
		FROM cards 
		WHERE id=$1`, cardID).
		Scan(&c.ID, &c.AccountID, &c.EncryptedNumber, &c.EncryptedExpiry, &c.CVVHash, &c.HMAC, &c.Last4, &c.CreatedAt)
	if isNoRows(err) {
		return models.Card{}, ErrNotFound
	}
	return c, err
}

func (r *PostgresRepository) ListCardsByAccount(ctx context.Context, accountID int64) ([]models.Card, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, account_id, enc_number, enc_expiry, cvv_hash, data_hmac, last4, created_at 
		FROM cards 
		WHERE account_id=$1`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []models.Card
	for rows.Next() {
		var c models.Card
		if err = rows.Scan(&c.ID, &c.AccountID, &c.EncryptedNumber, &c.EncryptedExpiry, &c.CVVHash, &c.HMAC, &c.Last4, &c.CreatedAt); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}
