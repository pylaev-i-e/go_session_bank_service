package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/sirupsen/logrus"

	"bank-service/internal/models"
	"bank-service/internal/repository"
	"bank-service/internal/security"
	"bank-service/internal/utils"
)

func (s *Service) CreateCard(ctx context.Context, userID, accountID int64, expiry, cvv string) (models.Card, error) {
	if len(strings.TrimSpace(expiry)) < 4 {
		return models.Card{}, errors.New("invalid expiry")
	}
	if len(strings.TrimSpace(cvv)) < 3 {
		return models.Card{}, errors.New("invalid cvv")
	}
	acc, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return models.Card{}, err
	}
	if acc.UserID != userID {
		return models.Card{}, errors.New("forbidden")
	}

	number := utils.GenerateLuhnCardNumber("400000")
	if !utils.ValidateLuhn(number) {
		return models.Card{}, errors.New("invalid card generated")
	}

	cvvHash, err := security.HashCVV(cvv)
	if err != nil {
		return models.Card{}, err
	}

	encNum := security.PGPEncrypt(number, s.cfg.PGPKey)
	encExp := security.PGPEncrypt(expiry, s.cfg.PGPKey)
	h := security.HMACSHA256(encNum+"|"+encExp, s.cfg.HMACSecret)
	card, err := s.repo.CreateCard(ctx, models.Card{
		AccountID:       accountID,
		EncryptedNumber: encNum,
		EncryptedExpiry: encExp,
		CVVHash:         cvvHash,
		HMAC:            h,
		Last4:           number[len(number)-4:],
	})
	if err == nil {
		s.log.WithFields(logrus.Fields{"user_id": userID, "account_id": accountID, "card_id": card.ID}).Info("card created")
	}
	return card, err
}

func (s *Service) ListCards(ctx context.Context, userID, accountID int64) ([]map[string]any, error) {
	acc, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, errors.New("forbidden")
	}
	cards, err := s.repo.ListCardsByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(cards))
	for _, c := range cards {
		if !security.VerifyHMAC(c.EncryptedNumber+"|"+c.EncryptedExpiry, s.cfg.HMACSecret, c.HMAC) {
			return nil, errors.New("card data integrity check failed")
		}
		num, _ := security.PGPDecrypt(c.EncryptedNumber)
		exp, _ := security.PGPDecrypt(c.EncryptedExpiry)
		out = append(out, map[string]any{
			"id":         c.ID,
			"account_id": c.AccountID,
			"number":     num,
			"expiry":     exp,
			"last4":      c.Last4,
		})
	}
	return out, nil
}

func (s *Service) PayByCard(ctx context.Context, userID, cardID int64, cvv string, amount float64, description string) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	if len(strings.TrimSpace(cvv)) < 3 {
		return errors.New("invalid cvv")
	}
	card, err := s.repo.GetCard(ctx, cardID)
	if err != nil {
		return err
	}
	if !security.VerifyHMAC(card.EncryptedNumber+"|"+card.EncryptedExpiry, s.cfg.HMACSecret, card.HMAC) {
		return errors.New("card data integrity check failed")
	}
	if err = security.ComparePassword(card.CVVHash, cvv); err != nil {
		return errors.New("invalid cvv")
	}
	acc, err := s.repo.GetAccount(ctx, card.AccountID)
	if err != nil {
		return err
	}
	if acc.UserID != userID {
		return errors.New("forbidden")
	}
	details := strings.TrimSpace(description)
	if details == "" {
		details = fmt.Sprintf("card payment by card %d", card.ID)
	}
	if err = s.repo.WithdrawWithLog(ctx, acc.ID, amount, "card_payment", details); err != nil {
		if errors.Is(err, repository.ErrInsufficientFunds) {
			return errors.New("insufficient funds")
		}
		return err
	}
	if u, err := s.repo.GetUserByID(ctx, userID); err == nil {
		_ = s.mailer.Send(u.Email, "Оплата картой", fmt.Sprintf("Оплата картой на сумму %.2f руб. выполнена.", amount))
	}
	s.log.WithFields(logrus.Fields{"user_id": userID, "card_id": card.ID, "account_id": acc.ID, "amount": amount}).Info("card payment completed")
	return nil
}
