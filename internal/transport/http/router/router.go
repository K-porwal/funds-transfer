package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/kshitijporwal/fundstransfer/internal/service"
	"github.com/kshitijporwal/fundstransfer/internal/transport/http/handlers"
)

func New(svc service.Service) http.Handler {
	h := handlers.New(svc)
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Post("/accounts", h.CreateAccount)
	r.Get("/accounts/{accountID}", h.GetAccount)
	r.Post("/transactions", h.CreateTransaction)

	return r
}
