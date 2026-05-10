package service

import (
	"github.com/sirupsen/logrus"

	"bank-service/internal/config"
	"bank-service/internal/integrations"
	"bank-service/internal/repository"
)

type Service struct {
	repo   repository.Repository
	cfg    config.Config
	log    *logrus.Logger
	cbr    *integrations.CBRClient
	mailer *integrations.Mailer
}

func New(repo repository.Repository, cfg config.Config, log *logrus.Logger) *Service {
	return &Service{
		repo:   repo,
		cfg:    cfg,
		log:    log,
		cbr:    integrations.NewCBRClient(),
		mailer: integrations.NewMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass),
	}
}
