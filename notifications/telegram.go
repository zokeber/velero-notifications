package notifications

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultTelegramAPIBaseURL = "https://api.telegram.org"

type TelegramConfig struct {
	BotToken     string
	ChatID       string
	FailuresOnly bool
	Prefix       string
	APIBaseURL   string
}

type TelegramNotifier struct {
	config TelegramConfig
	client *http.Client
}

type telegramMessagePayload struct {
	ChatID                string `json:"chat_id"`
	Text                  string `json:"text"`
	ParseMode             string `json:"parse_mode,omitempty"`
	DisableWebPagePreview bool   `json:"disable_web_page_preview,omitempty"`
}

type telegramAPIResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

func NewTelegramNotifier(cfg TelegramConfig) (*TelegramNotifier, error) {
	if strings.TrimSpace(cfg.BotToken) == "" {
		return nil, fmt.Errorf("empty telegram bot token")
	}

	if strings.TrimSpace(cfg.ChatID) == "" {
		return nil, fmt.Errorf("empty telegram chat ID")
	}

	if strings.TrimSpace(cfg.APIBaseURL) == "" {
		cfg.APIBaseURL = defaultTelegramAPIBaseURL
	}

	return &TelegramNotifier{
		config: cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (t *TelegramNotifier) Notify(status, message string) error {
	finalMessage := strings.TrimSpace(strings.TrimSpace(t.config.Prefix) + " " + strings.TrimSpace(message))
	backupStatus := inferBackupStatus(status, message)

	if t.config.FailuresOnly {
		switch backupStatus {
		case "failed", "partiallyfailed", "finalizingpartiallyfailed", "unknown", "finalizing":
		default:
			return nil
		}
	}

	statusInfo := lookupStateInfo(backupStatus)
	ts := time.Now().Unix()
	payload := telegramMessagePayload{
		ChatID:                t.config.ChatID,
		Text:                  buildTelegramMessage(finalMessage, statusInfo, ts, t.config.Prefix),
		ParseMode:             "HTML",
		DisableWebPagePreview: true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal telegram payload: %w", err)
	}

	apiBase := strings.TrimRight(t.config.APIBaseURL, "/")
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", apiBase, t.config.BotToken)

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("build telegram request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("send telegram request: %w", err)
	}

	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read telegram response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("non-OK response from Telegram: %d (%s)", resp.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var apiResponse telegramAPIResponse
	if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
		return fmt.Errorf("decode telegram response: %w", err)
	}

	if !apiResponse.OK {
		return fmt.Errorf("telegram API returned ok=false: %s", apiResponse.Description)
	}

	return nil
}

func buildTelegramMessage(finalMessage string, statusInfo backupStateInfo, ts int64, clusterPrefix string) string {
	details := parseBackupMessageDetails(finalMessage, statusInfo.displayName, clusterPrefix)
	timestamp := time.Unix(ts, 0).Format("2006-01-02 15:04:05 MST")

	lines := []string{
		fmt.Sprintf("%s <b>Velero Backup Report - %s</b>", statusInfo.headerIcon, escapeTelegramHTML(statusInfo.displayName)),
		"",
		fmt.Sprintf("<b>Cluster:</b> %s", escapeTelegramHTML(details.cluster)),
		fmt.Sprintf("<b>%s</b>", escapeTelegramHTML(details.summaryHeader)),
		escapeTelegramHTML(details.statusValue),
	}

	if details.startTime != "" {
		lines = append(lines, fmt.Sprintf("<b>Start Time:</b> %s", escapeTelegramHTML(details.startTime)))
	}

	if details.endTime != "" {
		lines = append(lines, fmt.Sprintf("<b>End Time:</b> %s", escapeTelegramHTML(details.endTime)))
	}

	if details.progress != "" {
		lines = append(lines, fmt.Sprintf("<b>Progress:</b> %s", escapeTelegramHTML(details.progress)))
	}

	if details.failureReason != "" {
		lines = append(lines, fmt.Sprintf("<b>Failure Reason:</b> %s", escapeTelegramHTML(details.failureReason)))
	}

	lines = append(lines, "", fmt.Sprintf("<i>Velero Notifications | %s</i>", escapeTelegramHTML(timestamp)))

	return strings.Join(lines, "\n")
}

func escapeTelegramHTML(input string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)

	return replacer.Replace(input)
}
