package feishu

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"multi-system/yq-tablehandle-system/backend/utility/config"
)

func TestSign(t *testing.T) {
	const (
		secret    = "my-secret"
		timestamp = int64(1600000000)
		expected  = "bbXebVQGlwRg1GIoQmg7AOYkzRA9p+yfRiQGEpfodRA="
	)
	if got := Sign(secret, timestamp); got != expected {
		t.Fatalf("Sign() = %q, want %q", got, expected)
	}
	if got := Sign("other-secret", timestamp); got == expected {
		t.Fatal("Sign() did not change with the secret")
	}
}

func TestManagerRejectsUnknownAndUnconfiguredBots(t *testing.T) {
	Init(config.Feishu{Bots: map[string]config.Bot{
		DefaultBotName: {},
	}})

	if _, err := GetBot("missing"); !errors.Is(err, ErrUnknownBot) {
		t.Fatalf("Bot() error = %v, want ErrUnknownBot", err)
	}
	err := SendText(context.Background(), DefaultBotName, "hello")
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("SendText() error = %v, want ErrNotConfigured", err)
	}
}

func TestSendTextWithSign(t *testing.T) {
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode request: %v", err)
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"success"}`))
	}))
	defer server.Close()

	bot := &Bot{
		name:    DefaultBotName,
		webhook: server.URL,
		secret:  "my-secret",
		client:  server.Client(),
	}
	if err := bot.SendText(context.Background(), "hello world"); err != nil {
		t.Fatalf("SendText() error = %v", err)
	}

	if received["msg_type"] != "text" {
		t.Fatalf("msg_type = %v, want text", received["msg_type"])
	}
	content, _ := received["content"].(map[string]any)
	if content["text"] != "hello world" {
		t.Fatalf("content.text = %v, want hello world", content["text"])
	}
	timestamp, ok := received["timestamp"].(string)
	if !ok || timestamp == "" {
		t.Fatalf("timestamp = %v, want a non-empty string", received["timestamp"])
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		t.Fatalf("timestamp %q is not unix seconds: %v", timestamp, err)
	}
	if received["sign"] != Sign("my-secret", ts) {
		t.Fatalf("sign = %v, does not match the payload", received["sign"])
	}
}

func TestSendTextReportsRejection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":19021,"msg":"sign match fail"}`))
	}))
	defer server.Close()

	bot := &Bot{name: DefaultBotName, webhook: server.URL, client: server.Client()}
	err := bot.SendText(context.Background(), "hello")
	if err == nil {
		t.Fatal("expected an error for a rejected message")
	}
}
