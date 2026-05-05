package alert

import (
	"fmt"
	"html"
	"strings"
)

var allowedSeverities = map[string]struct{}{
	"info":      {},
	"warning":   {},
	"critical":  {},
	"recovered": {},
}

type Alert struct {
	Source   string `json:"source"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Message  string `json:"message"`
}

func (a *Alert) Validate() error {
	a.Source = strings.TrimSpace(a.Source)
	a.Severity = strings.TrimSpace(a.Severity)
	a.Title = strings.TrimSpace(a.Title)
	a.Message = strings.TrimSpace(a.Message)

	switch {
	case a.Source == "":
		return fmt.Errorf("field %q is required", "source")
	case a.Severity == "":
		return fmt.Errorf("field %q is required", "severity")
	case a.Title == "":
		return fmt.Errorf("field %q is required", "title")
	case a.Message == "":
		return fmt.Errorf("field %q is required", "message")
	}

	if _, ok := allowedSeverities[a.Severity]; !ok {
		return fmt.Errorf("unsupported severity %q", a.Severity)
	}

	return nil
}

func (a Alert) TelegramMessage() string {
	header := "🚨 <b>DB ALERT</b>"
	if a.Severity == "recovered" {
		header = "✅ <b>DB RECOVERED</b>"
	}

	return fmt.Sprintf(
		"%s\nsource: <b>%s</b>\nseverity: <b>%s</b>\ntitle: %s\n\n%s",
		header,
		html.EscapeString(strings.TrimSpace(a.Source)),
		html.EscapeString(strings.TrimSpace(a.Severity)),
		html.EscapeString(strings.TrimSpace(a.Title)),
		html.EscapeString(strings.TrimSpace(a.Message)),
	)
}
