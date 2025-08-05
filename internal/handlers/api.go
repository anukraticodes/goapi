package handlers

import (
	"github.com/anukraticodes/goapi/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func Handler(r *chi.Mux) {
	// Middleware setup
	r.Use(middleware.Authorization)

	// Route setup
	r.Get("/get-coin-balance/{username}", GetCoinBalance)
}
