package router

import (
	"net/http"

	"github.com/gorilla/mux"

	"bank-service/internal/config"
	"bank-service/internal/service"
	"bank-service/internal/transport/http/handlers"
	"bank-service/internal/transport/http/middleware"
)

func New(svc *service.Service, _ config.Config) http.Handler {
	r := mux.NewRouter()
	h := handlers.New(svc)

	r.HandleFunc("/register", h.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", h.Login).Methods(http.MethodPost)

	protected := r.PathPrefix("/").Subrouter()
	protected.Use(middleware.JWTAuth(svc))
	protected.HandleFunc("/accounts", h.CreateAccount).Methods(http.MethodPost)
	protected.HandleFunc("/accounts/{accountId}/deposit", h.Deposit).Methods(http.MethodPost)
	protected.HandleFunc("/accounts/{accountId}/withdraw", h.Withdraw).Methods(http.MethodPost)
	protected.HandleFunc("/accounts/{accountId}/predict", h.PredictAccountBalance).Methods(http.MethodGet)
	protected.HandleFunc("/cards", h.CreateCard).Methods(http.MethodPost)
	protected.HandleFunc("/cards", h.ListCards).Methods(http.MethodGet)
	protected.HandleFunc("/cards/pay", h.PayByCard).Methods(http.MethodPost)
	protected.HandleFunc("/transfer", h.Transfer).Methods(http.MethodPost)
	protected.HandleFunc("/credits", h.CreateCredit).Methods(http.MethodPost)
	protected.HandleFunc("/analytics", h.Analytics).Methods(http.MethodGet)
	protected.HandleFunc("/credits/{creditId}/schedule", h.CreditSchedule).Methods(http.MethodGet)

	return r
}
