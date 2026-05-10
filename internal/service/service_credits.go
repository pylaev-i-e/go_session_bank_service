package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"

	"bank-service/internal/models"
	"bank-service/internal/repository"
	"bank-service/internal/utils"
)

func (s *Service) CreateCredit(ctx context.Context, userID, accountID int64, principal float64, months int) (models.Credit, error) {
	if principal <= 0 {
		return models.Credit{}, errors.New("principal must be positive")
	}
	if months <= 0 {
		return models.Credit{}, errors.New("months must be positive")
	}
	acc, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return models.Credit{}, err
	}
	if acc.UserID != userID {
		return models.Credit{}, errors.New("forbidden")
	}
	rate, err := s.cbr.KeyRate(ctx)
	if err != nil {
		return models.Credit{}, err
	}
	effectiveRate := rate + s.cfg.CBRMargin
	monthly := utils.AnnuityPayment(principal, effectiveRate, months)

	now := time.Now()
	schedules := make([]models.PaymentSchedule, 0, months)
	for i := 1; i <= months; i++ {
		schedules = append(schedules, models.PaymentSchedule{
			DueDate: now.AddDate(0, i, 0),
			Amount:  monthly,
		})
	}

	cr, err := s.repo.IssueCredit(ctx, models.Credit{
		UserID:        userID,
		AccountID:     accountID,
		Principal:     principal,
		AnnualRate:    effectiveRate,
		TermMonths:    months,
		MonthlyAmount: monthly,
	}, schedules)
	if err != nil {
		return models.Credit{}, err
	}

	if u, err := s.repo.GetUserByID(ctx, userID); err == nil {
		_ = s.mailer.Send(u.Email, "Кредит одобрен", fmt.Sprintf("Кредит №%d одобрен. Ежемесячный платёж: %.2f руб.", cr.ID, monthly))
	}
	s.log.WithFields(logrus.Fields{
		"user_id":        userID,
		"credit_id":      cr.ID,
		"cbr_rate":       rate,
		"margin":         s.cfg.CBRMargin,
		"effective_rate": effectiveRate,
	}).Info("credit created")
	return cr, nil
}

func (s *Service) CreditSchedule(ctx context.Context, userID, creditID int64) ([]models.PaymentSchedule, error) {
	c, err := s.repo.GetCredit(ctx, creditID)
	if err != nil {
		return nil, err
	}
	if c.UserID != userID {
		return nil, errors.New("forbidden")
	}
	return s.repo.GetSchedule(ctx, creditID)
}

func (s *Service) RunCreditAutopay(ctx context.Context) error {
	// получаем список платежей, которые не оплачены и срок платежа меньше текущей даты
	due, err := s.repo.DueSchedules(ctx, time.Now())
	if err != nil {
		return err
	}

	// обрабатываем платежи
	for _, p := range due {
		credit, err := s.repo.GetCredit(ctx, p.CreditID)
		if err != nil {
			s.log.WithError(err).WithField("credit_id", p.CreditID).Warn("autopay: get credit failed")
			continue
		}
		description := fmt.Sprintf("Платёж по кредиту №%d", credit.ID)
		// атомарно: списываем сумму со счёта, помечаем платёж оплаченным,
		// пишем запись в transactions. Если средств не хватает — изменения откатываются.
		err = s.repo.PaySchedule(ctx, p.ID, credit.AccountID, p.Amount, description)
		switch {
		case err == nil:
			if u, err := s.repo.GetUserByID(ctx, credit.UserID); err == nil {
				_ = s.mailer.Send(u.Email, "Платёж по кредиту", fmt.Sprintf("Запланированный платёж на сумму %.2f руб. списан со счёта.", p.Amount))
			}
		case errors.Is(err, repository.ErrInsufficientFunds):
			penalty := p.Amount * 0.10
			if perr := s.repo.AddPenalty(ctx, p.ID, penalty); perr != nil {
				s.log.WithError(perr).WithField("schedule_id", p.ID).Error("autopay: add penalty failed")
				continue
			}
			if u, err := s.repo.GetUserByID(ctx, credit.UserID); err == nil {
				_ = s.mailer.Send(u.Email, "Просрочка по кредиту", fmt.Sprintf("Недостаточно средств на счёте. Начислен штраф %.2f руб.", penalty))
			}
		default:
			s.log.WithError(err).WithField("schedule_id", p.ID).Error("autopay: pay schedule failed")
		}
	}
	s.log.Info("credit scheduler iteration completed")
	return nil
}
