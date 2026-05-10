package config

import (
	"os"
	"strconv"

	"github.com/sirupsen/logrus"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	PGPKey      string
	HMACSecret  string
	CBRMargin   float64
	SMTPHost    string
	SMTPPort    string
	SMTPUser    string
	SMTPPass    string
	LogLevel    logrus.Level
}

func Load() Config {
	level, err := logrus.ParseLevel(getEnv("LOG_LEVEL", "info"))
	if err != nil {
		level = logrus.InfoLevel
	}
	return Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/bank?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "dev-secret"),
		PGPKey:      getEnv("PGP_KEY", "pgp-dev-key"),
		HMACSecret:  getEnv("HMAC_SECRET", "hmac-dev-key"),
		CBRMargin:   getEnvFloat("CBR_MARGIN", 5),
		SMTPHost:    getEnv("SMTP_HOST", "localhost"),
		SMTPPort:    getEnv("SMTP_PORT", "1025"),
		SMTPUser:    getEnv("SMTP_USER", ""),
		SMTPPass:    getEnv("SMTP_PASS", ""),
		LogLevel:    level,
	}
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func getEnvFloat(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return parsed
}
