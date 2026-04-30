package alert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// TelegramAlerter sends messages to a Telegram chat via the Bot API
type TelegramAlerter struct {
	token  string
	chatID string
}

// New creates a TelegramAlerter with your bot token and target chat ID
func New(token, chatID string) *TelegramAlerter {
	return &TelegramAlerter{token: token, chatID: chatID}
}

// SendAlert posts a message to the configured Telegram chat
func (t *TelegramAlerter) SendAlert(message string) error {
	if t.token == "" || t.chatID == "" {
		// Skip silently if not configured (useful during development)
		return nil
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.token)

	body, err := json.Marshal(map[string]string{
		"chat_id": t.chatID,
		"text":    message,
	})
	if err != nil {
		return fmt.Errorf("telegram marshal: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("telegram request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram responded with status %d", resp.StatusCode)
	}

	return nil
}
