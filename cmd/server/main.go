// Command server starts the codeWalk HTTP API on port 8080.
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/sudarshan233/codeWalk-backend/api"
	"github.com/sudarshan233/codeWalk-backend/modules/health"
)

func main() {
	// Wiring: repository → service → controller. This is the only place the layers meet.
	healthController := health.NewController(health.NewService(health.Repository{}))

	router := chi.NewRouter()
	api.HandlerFromMux(api.NewStrictHandler(healthController, nil), router)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second, // guards against slow-header attacks
	}

	slog.Info("server starting", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
