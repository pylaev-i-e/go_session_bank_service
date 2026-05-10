package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sirupsen/logrus"

	"bank-service/internal/models"
	"bank-service/internal/repository"
)

func (s *Service) CreateAccount(ctx context.Context, userID int64, name string) (models.Account, error) {
	if strings.TrimSpace(name) == "" {
		return models.Account{}, errors.New("name is required")
	}
	acc, err := s.repo.CreateAccount(ctx, models.Account{
		UserID:   userID,
		Name:     name,
		Currency: models.CurrencyRUB,
		Balance:  0,
	})
	if err == nil {
		s.log.WithFields(logrus.Fields{"user_id": userID, "account_id": acc.ID}).Info("account created")
	}
	return acc, err
}

func (s *Service) Transfer(ctx context.Context, userID, fromID, toID int64, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	from, err := s.repo.GetAccount(ctx, fromID)
	if err != nil {
		return err
	}
	if from.UserID != userID {
		return errors.New("forbidden")
	}
	if err = s.repo.Transfer(ctx, fromID, toID, amount); err != nil {
		if errors.Is(err, repository.ErrInsufficientFunds) {
			return errors.New("insufficient funds")
		}
		return err
	}
	_ = s.repo.CreateTransaction(ctx, models.Transaction{AccountID: fromID, Type: "transfer_out", Amount: amount, Description: fmt.Sprintf("to account %d", toID)})
	_ = s.repo.CreateTransaction(ctx, models.Transaction{AccountID: toID, Type: "transfer_in", Amount: amount, Description: fmt.Sprintf("from account %d", fromID)})
	if u, err := s.repo.GetUserByID(ctx, userID); err == nil {
		_ = s.mailer.Send(u.Email, "Перевод выполнен", fmt.Sprintf("Перевод %.2f руб. со счёта %d на счёт %d выполнен.", amount, fromID, toID))
	}
	s.log.WithFields(logrus.Fields{"user_id": userID, "from": fromID, "to": toID, "amount": amount}).Info("transfer completed")
	return nil
}

func (s *Service) Deposit(ctx context.Context, userID, accountID int64, amount float64) error {
	acc, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return err
	}
	if acc.UserID != userID {
		return errors.New("forbidden")
	}
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	if err = s.repo.CreditAccount(ctx, accountID, amount); err != nil {
		return err
	}
	if err = s.repo.CreateTransaction(ctx, models.Transaction{AccountID: accountID, Type: "deposit", Amount: amount}); err != nil {
		return err
	}
	if u, err := s.repo.GetUserByID(ctx, userID); err == nil {
		_ = s.mailer.Send(u.Email, "Пополнение выполнено", fmt.Sprintf("Счёт %d пополнен на %.2f руб.", accountID, amount))
	}
	s.log.WithFields(logrus.Fields{"user_id": userID, "account_id": accountID, "amount": amount}).Info("deposit completed")
	return nil
}

func (s *Service) Withdraw(ctx context.Context, userID, accountID int64, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	acc, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return err
	}
	if acc.UserID != userID {
		return errors.New("forbidden")
	}
	if err = s.repo.WithdrawWithLog(ctx, accountID, amount, "withdraw", ""); err != nil {
		if errors.Is(err, repository.ErrInsufficientFunds) {
			return errors.New("insufficient funds")
		}
		return err
	}
	if u, err := s.repo.GetUserByID(ctx, userID); err == nil {
		_ = s.mailer.Send(u.Email, "Списание выполнено", fmt.Sprintf("Со счёта %d списано %.2f руб.", accountID, amount))
	}
	s.log.WithFields(logrus.Fields{"user_id": userID, "account_id": accountID, "amount": amount}).Info("withdraw completed")
	return nil
}

func (s *Service) Analytics(ctx context.Context, userID, accountID int64) (map[string]float64, error) {
	acc, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, errors.New("forbidden")
	}
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	txs, err := s.repo.MonthlyTransactions(ctx, accountID, from, now)
	if err != nil {
		return nil, err
	}
	var income, expense float64
	for _, t := range txs {
		if t.Amount > 0 {
			income += t.Amount
		} else {
			expense += -t.Amount
		}
	}
	return map[string]float64{"income": income, "expense": expense, "credit_load": expense / (income + 1)}, nil
}

// PredictAccountBalance — прогноз баланса конкретного счёта пользователя на N дней
// с учётом запланированных платежей по кредитам, привязанным к этому счёту.
func (s *Service) PredictAccountBalance(ctx context.Context, userID, accountID int64, days int) (float64, error) {
	if days <= 0 {
		return 0, errors.New("days must be positive")
	}
	if days > 365 {
		return 0, errors.New("max forecast period is 365 days")
	}
	acc, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return 0, err
	}
	if acc.UserID != userID {
		return 0, errors.New("forbidden")
	}
	pred := acc.Balance
	now := time.Now()
	due, err := s.repo.DueSchedulesForAccount(ctx, now.AddDate(0, 0, days), accountID)
	if err != nil {
		return 0, err
	}
	for _, p := range due {
		pred -= p.Amount + p.Penalty
	}
	return pred, nil
}
