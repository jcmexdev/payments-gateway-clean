package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type BankHandlers struct {
	GetBalanceHandler Handler
}

func NewRouter(h BankHandlers) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Get("/account/{id}/balance", WrapHandler(h.GetBalanceHandler))

	return r
}
