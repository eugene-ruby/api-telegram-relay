package config

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr             string
	Token            string
	AllowedIPs       map[netip.Addr]struct{}
	MaxBodyBytes     int64
	TelegramTimeout  time.Duration
	TelegramBotToken string
	TelegramChatID   string
}

func Load() (Config, error) {
	cfg := Config{
		Addr:             getEnv("ALERT_RELAY_ADDR", "127.0.0.1:8099"),
		Token:            getEnv("ALERT_RELAY_TOKEN", ""),
		MaxBodyBytes:     8192,
		TelegramTimeout:  10 * time.Second,
		TelegramBotToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramChatID:   getEnv("TELEGRAM_CHAT_ID", ""),
	}

	if cfg.Token == "" {
		return Config{}, errors.New("ALERT_RELAY_TOKEN is required")
	}

	if cfg.TelegramBotToken == "" {
		return Config{}, errors.New("TELEGRAM_BOT_TOKEN is required")
	}

	if cfg.TelegramChatID == "" {
		return Config{}, errors.New("TELEGRAM_CHAT_ID is required")
	}

	maxBodyBytesRaw := getEnv("ALERT_RELAY_MAX_BODY_BYTES", "8192")
	maxBodyBytes, err := strconv.ParseInt(maxBodyBytesRaw, 10, 64)
	if err != nil || maxBodyBytes <= 0 {
		return Config{}, fmt.Errorf("invalid ALERT_RELAY_MAX_BODY_BYTES: %q", maxBodyBytesRaw)
	}
	cfg.MaxBodyBytes = maxBodyBytes

	timeoutRaw := getEnv("ALERT_RELAY_TELEGRAM_TIMEOUT", "10s")
	timeout, err := time.ParseDuration(timeoutRaw)
	if err != nil || timeout <= 0 {
		return Config{}, fmt.Errorf("invalid ALERT_RELAY_TELEGRAM_TIMEOUT: %q", timeoutRaw)
	}
	cfg.TelegramTimeout = timeout

	allowedIPs, err := parseAllowedIPs(getEnv("ALERT_RELAY_ALLOWED_IPS", ""))
	if err != nil {
		return Config{}, err
	}
	cfg.AllowedIPs = allowedIPs

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(value)
	}

	return fallback
}

func parseAllowedIPs(raw string) (map[netip.Addr]struct{}, error) {
	allowedIPs := make(map[netip.Addr]struct{})
	if strings.TrimSpace(raw) == "" {
		return allowedIPs, nil
	}

	for _, item := range strings.Split(raw, ",") {
		ipText := strings.TrimSpace(item)
		if ipText == "" {
			continue
		}

		ip, err := netip.ParseAddr(ipText)
		if err != nil {
			return nil, fmt.Errorf("invalid ALERT_RELAY_ALLOWED_IPS entry %q: %w", ipText, err)
		}

		allowedIPs[ip.Unmap()] = struct{}{}
	}

	return allowedIPs, nil
}
