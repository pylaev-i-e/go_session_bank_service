package models

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

const CurrencyRUB = "RUB"

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Account struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Currency  string    `json:"currency"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}

type Card struct {
	ID              int64     `json:"id"`
	AccountID       int64     `json:"account_id"`
	EncryptedNumber string    `json:"-"`
	EncryptedExpiry string    `json:"-"`
	CVVHash         string    `json:"-"`
	HMAC            string    `json:"-"`
	Last4           string    `json:"last4"`
	CreatedAt       time.Time `json:"created_at"`
}

type Transaction struct {
	ID          int64     `json:"id"`
	AccountID   int64     `json:"account_id"`
	Type        string    `json:"type"`
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Credit struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	AccountID     int64     `json:"account_id"`
	Principal     float64   `json:"principal"`
	AnnualRate    float64   `json:"annual_rate"`
	TermMonths    int       `json:"term_months"`
	MonthlyAmount float64   `json:"monthly_amount"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type PaymentSchedule struct {
	ID         int64     `json:"id"`
	CreditID   int64     `json:"credit_id"`
	DueDate    time.Time `json:"due_date"`
	Amount     float64   `json:"amount"`
	Paid       bool      `json:"paid"`
	Penalty    float64   `json:"penalty"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	RecordedAt time.Time `json:"recorded_at"`
}

func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	if !emailRe.MatchString(email) {
		return errors.New("invalid email")
	}
	return nil
}

func ValidateUsername(username string) error {
	username = strings.TrimSpace(username)
	if !usernameRe.MatchString(username) {
		return errors.New("username must be 3-32 chars [a-zA-Z0-9_]")
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	return nil
}
