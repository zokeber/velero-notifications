package notifications

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestNewTelegramNotifierRequiresFields(t *testing.T) {
	t.Parallel()

	if _, err := NewTelegramNotifier(TelegramConfig{ChatID: "123"}); err == nil {
		t.Fatal("expected error when bot token is empty")
	}

	if _, err := NewTelegramNotifier(TelegramConfig{BotToken: "token"}); err == nil {
		t.Fatal("expected error when chat ID is empty")
	}
}

func TestTelegramNotifierNotifySendsMessage(t *testing.T) {
	t.Parallel()

	var (
		capturedPath string
		capturedBody telegramMessagePayload
		handlerErr   error
		mu           sync.Mutex
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		capturedPath = r.URL.Path

		body, err := io.ReadAll(r.Body)
		if err != nil {
			handlerErr = fmt.Errorf("read request body: %w", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if err := json.Unmarshal(body, &capturedBody); err != nil {
			handlerErr = fmt.Errorf("unmarshal request body: %w", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":1}}`))
	}))
	defer server.Close()

	notifier, err := NewTelegramNotifier(TelegramConfig{
		BotToken:   "test-token",
		ChatID:     "-10012345",
		Prefix:     "[Velero]",
		APIBaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("new notifier: %v", err)
	}

	if err := notifier.Notify("Completed", "Backup demo completed successfully."); err != nil {
		t.Fatalf("notify: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if handlerErr != nil {
		t.Fatalf("handler error: %v", handlerErr)
	}

	if !strings.Contains(capturedPath, "/bottest-token/sendMessage") {
		t.Fatalf("unexpected request path %q", capturedPath)
	}

	if capturedBody.ChatID != "-10012345" {
		t.Fatalf("expected chat_id -10012345, got %q", capturedBody.ChatID)
	}

	if capturedBody.ParseMode != "HTML" {
		t.Fatalf("expected parse mode HTML, got %q", capturedBody.ParseMode)
	}

	if !capturedBody.DisableWebPagePreview {
		t.Fatal("expected disable_web_page_preview to be true")
	}

	if !strings.Contains(capturedBody.Text, "<b>Velero Backup Report - Completed</b>") {
		t.Fatalf("expected status in text, got %q", capturedBody.Text)
	}

	if !strings.Contains(capturedBody.Text, "<b>Cluster:</b>") {
		t.Fatalf("expected cluster section in message, got %q", capturedBody.Text)
	}
}

func TestTelegramNotifierNotifyEscapesHTMLContent(t *testing.T) {
	t.Parallel()

	var (
		capturedBody telegramMessagePayload
		handlerErr   error
		mu           sync.Mutex
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		body, err := io.ReadAll(r.Body)
		if err != nil {
			handlerErr = fmt.Errorf("read request body: %w", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if err := json.Unmarshal(body, &capturedBody); err != nil {
			handlerErr = fmt.Errorf("unmarshal request body: %w", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	notifier, err := NewTelegramNotifier(TelegramConfig{
		BotToken:   "test-token",
		ChatID:     "-10012345",
		APIBaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("new notifier: %v", err)
	}

	err = notifier.Notify(
		"PartiallyFailed",
		"Backup velero-homelab-16-20260318172303 finished with status: PartiallyFailed.\n\nStart Time: Wed, Mar 18, 2026 at 5:23 PM UTC, End Time: Wed, Mar 18, 2026 at 5:49 PM UTC.\n\nProgress: 341/341 items processed (with 2 errors).\nFailure Reason: Failed <prod> & needs <@U123>",
	)
	if err != nil {
		t.Fatalf("notify: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if handlerErr != nil {
		t.Fatalf("handler error: %v", handlerErr)
	}

	if !strings.Contains(capturedBody.Text, "&lt;@U123&gt;") {
		t.Fatalf("expected escaped mention token in payload, got %q", capturedBody.Text)
	}

	if !strings.Contains(capturedBody.Text, "<b>Failure Reason:</b>") {
		t.Fatalf("expected failure reason section, got %q", capturedBody.Text)
	}

	if !strings.Contains(capturedBody.Text, "03/18/26 at 5:23 PM UTC") {
		t.Fatalf("expected normalized start time, got %q", capturedBody.Text)
	}

	if !strings.Contains(capturedBody.Text, "03/18/26 at 5:49 PM UTC") {
		t.Fatalf("expected normalized end time, got %q", capturedBody.Text)
	}
}

func TestTelegramNotifierFailuresOnlySkipsCompleted(t *testing.T) {
	t.Parallel()

	var (
		mu         sync.Mutex
		requestCnt int
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requestCnt++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	notifier, err := NewTelegramNotifier(TelegramConfig{
		BotToken:     "test-token",
		ChatID:       "-10012345",
		FailuresOnly: true,
		APIBaseURL:   server.URL,
	})
	if err != nil {
		t.Fatalf("new notifier: %v", err)
	}

	if err := notifier.Notify("Completed", "Backup done"); err != nil {
		t.Fatalf("notify completed: %v", err)
	}

	if err := notifier.Notify("Failed", "Backup failed"); err != nil {
		t.Fatalf("notify failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if requestCnt != 1 {
		t.Fatalf("expected only one request for failures_only=true, got %d", requestCnt)
	}
}
