package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"

	"bank-service/internal/config"
	"bank-service/internal/repository"
	"bank-service/internal/scheduler"
	"bank-service/internal/service"
	httpRouter "bank-service/internal/transport/http/router"
)

func main() {
	// автоматически загружаем .env (если файла нет, продолжаем с дефолтными значениями)
	_ = godotenv.Load()

	// инициализируем конфигурацию из /internal/config/config.go
	cfg := config.Load()
	// инициализируем логгер
	log := logrus.New()
	// устанавливаем уровень логирования из конфигурации
	log.SetLevel(cfg.LogLevel)

	// инициализируем соединение с базой данных
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	// если ошибка, то логгируем и выходим
	if err != nil {
		log.WithError(err).Fatal("db connection failed")
	}
	// закрываем соединение с базой данных при завершении работы
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	// инициализируем репозиторий
	repo := repository.NewPostgresRepository(db)
	// инициализируем сервис
	svc := service.New(repo, cfg, log)
	// инициализируем маршруты из /internal/transport/http/router/router.go
	router := httpRouter.New(svc, cfg)
	// инициализируем сервер из /internal/transport/http/server/server.go

	// инициализируем сервер
	s := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// инициализируем шедулер для кредитных платежей, раз 12 часов
	stopScheduler := scheduler.StartCreditScheduler(svc, 12*time.Hour)
	// останавливаем шедулер при завершении работы
	defer stopScheduler()

	// запускаем сервер
	go func() {
		// логгируем что сервер запущен
		log.Infof("server started on :%s", cfg.Port)
		// если ошибка, то логгируем и выходим
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("server failed")
		}
	}()

	// инициализируем канал для сигналов
	sigCh := make(chan os.Signal, 1)
	// регистрируем сигналы для завершения работы
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	// ждем сигнала для завершения работы
	<-sigCh

	// создаем контекст с таймаутом для завершения работы
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// отменяем контекст при завершении работы
	defer cancel()
	// завершаем работу сервера
	_ = s.Shutdown(ctx)
}
