package notification

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// SlackMessage represents a Slack message payload
type SlackMessage struct {
	Text        string            `json:"text,omitempty"`
	Blocks      []SlackBlock      `json:"blocks,omitempty"`
	Attachments []SlackAttachment `json:"attachments,omitempty"`
}

// SlackBlock represents a Slack block
type SlackBlock struct {
	Type string                 `json:"type"`
	Text *SlackBlockText        `json:"text,omitempty"`
	Fields []SlackBlockText     `json:"fields,omitempty"`
}

// SlackBlockText represents text in a Slack block
type SlackBlockText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// SlackAttachment represents a Slack attachment
type SlackAttachment struct {
	Color  string `json:"color,omitempty"`
	Text   string `json:"text,omitempty"`
	Footer string `json:"footer,omitempty"`
}

// NotificationEvent represents an event that triggers a notification
type NotificationEvent struct {
	Type         string // "erratum", "reference", "post"
	BookTitle    string
	PageLabel    string
	EditionLabel string
	Author       string
	Content      string // Brief summary of the content
	URL          string // Direct link to the item
}

// SendSlackNotification sends a notification to Slack
func SendSlackNotification(webhookURL string, event NotificationEvent) error {
	if webhookURL == "" {
		return nil // No webhook configured, skip silently
	}

	message := buildSlackMessage(event)

	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal slack message: %w", err)
	}

	req, err := http.NewRequest("POST", webhookURL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send slack notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack returned status %d", resp.StatusCode)
	}

	return nil
}

// buildSlackMessage builds a Slack message from an event
func buildSlackMessage(event NotificationEvent) SlackMessage {
	var emoji, title string
	var color string

	switch event.Type {
	case "erratum":
		emoji = "📝"
		title = "新しい正誤情報"
		color = "#e74c3c"
	case "reference":
		emoji = "💡"
		title = "新しい参考情報"
		color = "#27ae60"
	case "post":
		emoji = "💬"
		title = "新しいコメント"
		color = "#3498db"
	default:
		emoji = "📢"
		title = "新しい通知"
		color = "#95a5a6"
	}

	text := fmt.Sprintf("%s *%s*\n『%s』%s p.%s",
		emoji, title, event.BookTitle, event.EditionLabel, event.PageLabel)

	blocks := []SlackBlock{
		{
			Type: "section",
			Text: &SlackBlockText{
				Type: "mrkdwn",
				Text: text,
			},
		},
	}

	// Add content if available
	if event.Content != "" {
		blocks = append(blocks, SlackBlock{
			Type: "section",
			Text: &SlackBlockText{
				Type: "mrkdwn",
				Text: fmt.Sprintf("```\n%s\n```", truncate(event.Content, 200)),
			},
		})
	}

	// Add author and link
	fields := []SlackBlockText{
		{
			Type: "mrkdwn",
			Text: fmt.Sprintf("*登録者*\n%s", event.Author),
		},
		{
			Type: "mrkdwn",
			Text: fmt.Sprintf("*リンク*\n<%s|詳細を見る>", event.URL),
		},
	}

	blocks = append(blocks, SlackBlock{
		Type:   "section",
		Fields: fields,
	})

	return SlackMessage{
		Blocks: blocks,
		Attachments: []SlackAttachment{
			{
				Color:  color,
				Footer: "書籍正誤管理システム",
			},
		},
	}
}

// truncate truncates a string to maxLen characters
func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-3]) + "..."
}
