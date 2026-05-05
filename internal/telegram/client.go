package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type sendMessageResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

type APIError struct {
	StatusCode  int
	Description string
}

func (e *APIError) Error() string {
	if e.Description == "" {
		return fmt.Sprintf("telegram API returned status %d", e.StatusCode)
	}

	return fmt.Sprintf("telegram API returned status %d: %s", e.StatusCode, e.Description)
}

func NewClient(botToken string, timeout time.Duration) *Client {
	return &Client{
		baseURL: fmt.Sprintf("https://api.telegram.org/bot%s", botToken),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) SendMessage(ctx context.Context, chatID, text string) error {
	form := url.Values{}
	form.Set("chat_id", chatID)
	form.Set("text", text)
	form.Set("parse_mode", "HTML")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/sendMessage", bytes.NewBufferString(form.Encode()))
	if err != nil {
		return fmt.Errorf("build telegram request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send telegram request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read telegram response: %w", err)
	}

	var apiResp sendMessageResponse
	if len(body) > 0 {
		_ = json.Unmarshal(body, &apiResp)
	}

	if resp.StatusCode != http.StatusOK {
		return &APIError{
			StatusCode:  resp.StatusCode,
			Description: apiResp.Description,
		}
	}

	if !apiResp.OK {
		return &APIError{
			StatusCode:  resp.StatusCode,
			Description: apiResp.Description,
		}
	}

	return nil
}
