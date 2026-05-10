package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"bank-service/internal/models"
	"bank-service/internal/repository"
	"bank-service/internal/security"
)

// Register создает нового пользователя.
func (s *Service) Register(ctx context.Context, email, username, password string) (models.User, error) {
	email = strings.TrimSpace(email)
	username = strings.TrimSpace(username)

	if err := models.ValidateEmail(email); err != nil {
		return models.User{}, err
	}
	if err := models.ValidateUsername(username); err != nil {
		return models.User{}, err
	}
	if err := models.ValidatePassword(password); err != nil {
		return models.User{}, err
	}

	if _, err := s.repo.GetUserByEmail(ctx, email); err == nil {
		return models.User{}, errors.New("email already exists")
	}
	if _, err := s.repo.GetUserByUsername(ctx, username); err == nil {
		return models.User{}, errors.New("username already exists")
	}

	hash, err := security.HashPassword(password)
	if err != nil {
		return models.User{}, err
	}

	u, err := s.repo.CreateUser(ctx, models.User{Email: email, Username: username, PasswordHash: hash})
	if err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return models.User{}, errors.New("email or username already exists")
		}
		return models.User{}, err
	}

	s.log.WithField("user_id", u.ID).Info("user registered")
	return u, nil
}

// Login - логинит пользователя по почте и паролю
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if err = security.ComparePassword(u.PasswordHash, password); err != nil {
		return "", errors.New("invalid credentials")
	}

	regClaims := jwt.RegisteredClaims{
		Subject:   fmt.Sprintf("%d", u.ID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, regClaims)

	tokenStr, err := token.SignedString([]byte(s.cfg.JWTSecret))
	if err == nil {
		s.log.WithField("email", email).Info("user logged in")
	}
	
	// возвращаем токен
	return tokenStr, err
}

// ParseToken парсит токен и возвращает ID пользователя.
func (s *Service) ParseToken(token string) (int64, error) {
	claims := &jwt.RegisteredClaims{}
	t, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !t.Valid {
		return 0, errors.New("invalid token")
	}
	if claims.Subject == "" {
		return 0, errors.New("invalid subject")
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, errors.New("invalid subject")
	}
	return userID, nil
}
