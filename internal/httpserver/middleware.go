package httpserver

import (
	"crypto/subtle"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return s.ipAllowlistMiddleware(s.authMiddleware(next))
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := r.Header.Get("X-Alert-Token")
		if subtle.ConstantTimeCompare([]byte(provided), []byte(s.cfg.Token)) != 1 {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) ipAllowlistMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(s.cfg.AllowedIPs) == 0 {
			next.ServeHTTP(w, r)
			return
		}

		clientIP, err := extractClientIP(r)
		if err != nil {
			s.logger.Warn("failed to resolve client IP", slog.Any("error", err))
			writeJSONError(w, http.StatusForbidden, "forbidden")
			return
		}

		if _, ok := s.cfg.AllowedIPs[clientIP.Unmap()]; !ok {
			writeJSONError(w, http.StatusForbidden, "forbidden")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.logger.Error("panic recovered", slog.Any("panic", recovered))
				writeJSONError(w, http.StatusInternalServerError, "internal server error")
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func extractClientIP(r *http.Request) (netip.Addr, error) {
	for _, header := range []string{"X-Forwarded-For", "X-Real-IP"} {
		value := strings.TrimSpace(r.Header.Get(header))
		if value == "" {
			continue
		}

		if header == "X-Forwarded-For" {
			parts := strings.Split(value, ",")
			value = strings.TrimSpace(parts[0])
		}

		ip, err := netip.ParseAddr(value)
		if err == nil {
			return ip, nil
		}
	}

	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		return netip.Addr{}, err
	}

	return netip.ParseAddr(host)
}
