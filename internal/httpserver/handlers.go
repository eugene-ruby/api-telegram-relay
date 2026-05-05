package httpserver

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"alert-relay/internal/alert"
	"alert-relay/internal/telegram"
)

type errorResponse struct {
	Error string `json:"error"`
}

type okResponse struct {
	Status string `json:"status"`
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, okResponse{Status: "ok"})
}

func (s *Server) handleAlert(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxBodyBytes)
	defer r.Body.Close()

	var incoming alert.Alert
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&incoming); err != nil {
		s.logValidationError(r, "invalid JSON", err)
		if strings.Contains(err.Error(), "http: request body too large") {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}

		writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != nil && !errors.Is(err, io.EOF) {
		s.logValidationError(r, "unexpected trailing data", err)
		writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := incoming.Validate(); err != nil {
		s.logValidationError(r, "alert validation failed", err)
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.logger.Info("received alert",
		slog.String("client_ip", requestClientIP(r)),
		slog.String("source", incoming.Source),
		slog.String("severity", incoming.Severity),
		slog.String("title", incoming.Title),
	)

	if err := s.telegram.SendMessage(r.Context(), s.cfg.TelegramChatID, incoming.TelegramMessage()); err != nil {
		var apiErr *telegram.APIError
		if errors.As(err, &apiErr) {
			s.logger.Error("telegram API error",
				slog.Int("status_code", apiErr.StatusCode),
				slog.String("description", apiErr.Description),
			)
			writeJSONError(w, http.StatusBadGateway, "telegram API error")
			return
		}

		s.logger.Error("failed to send telegram message", slog.Any("error", err))
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, okResponse{Status: "ok"})
}

func (s *Server) logValidationError(r *http.Request, message string, err error) {
	s.logger.Warn(message,
		slog.String("client_ip", requestClientIP(r)),
		slog.Any("error", err),
	)
}

func requestClientIP(r *http.Request) string {
	ip, err := extractClientIP(r)
	if err != nil {
		return ""
	}

	return ip.String()
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}
