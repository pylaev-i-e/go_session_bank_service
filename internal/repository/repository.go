package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"bank-service/internal/models"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")
var ErrInsufficientFunds = errors.New("insufficient funds")

type Repository interface {
	CreateUser(ctx context.Context, u models.User) (models.User, error)
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
	GetUserByUsername(ctx context.Context, username string) (models.User, error)
	GetUserByID(ctx context.Context, userID int64) (models.User, error)

	CreateAccount(ctx context.Context, a models.Account) (models.Account, error)
	GetAccount(ctx context.Context, id int64) (models.Account, error)
	ListAccountsByUserID(ctx context.Context, userID int64) ([]models.Account, error)
	CreditAccount(ctx context.Context, id int64, amount float64) error
	WithdrawWithLog(ctx context.Context, accountID int64, amount float64, txType, description string) error
	Transfer(ctx context.Context, fromID, toID int64, amount float64) error

	CreateCard(ctx context.Context, c models.Card) (models.Card, error)
	GetCard(ctx context.Context, cardID int64) (models.Card, error)
	ListCardsByAccount(ctx context.Context, accountID int64) ([]models.Card, error)

	CreateTransaction(ctx context.Context, t models.Transaction) error
	MonthlyTransactions(ctx context.Context, accountID int64, from time.Time, to time.Time) ([]models.Transaction, error)

	IssueCredit(ctx context.Context, credit models.Credit, schedules []models.PaymentSchedule) (models.Credit, error)
	GetCredit(ctx context.Context, creditID int64) (models.Credit, error)
	ListCreditsByUserID(ctx context.Context, userID int64) ([]models.Credit, error)
	GetSchedule(ctx context.Context, creditID int64) ([]models.PaymentSchedule, error)
	DueSchedules(ctx context.Context, now time.Time) ([]models.PaymentSchedule, error)
	DueSchedulesForAccount(ctx context.Context, now time.Time, accountID int64) ([]models.PaymentSchedule, error)
	PaySchedule(ctx context.Context, scheduleID, accountID int64, amount float64, description string) error
	AddPenalty(ctx context.Context, scheduleID int64, penalty float64) error
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository { return &PostgresRepository{db: db} }
