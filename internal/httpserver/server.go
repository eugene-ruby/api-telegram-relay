package httpserver

import (
	"log/slog"
	"net/http"

	"alert-relay/internal/config"
	"alert-relay/internal/telegram"
)

type Server struct {
	cfg      config.Config
	telegram *telegram.Client
	logger   *slog.Logger
}

func NewHandler(cfg config.Config, tgClient *telegram.Client, logger *slog.Logger) http.Handler {
	srv := &Server{
		cfg:      cfg,
		telegram: tgClient,
		logger:   logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", srv.handleHealthz)
	mux.Handle("POST /v1/alerts", srv.withMiddleware(http.HandlerFunc(srv.handleAlert)))

	return srv.recoverMiddleware(mux)
}
