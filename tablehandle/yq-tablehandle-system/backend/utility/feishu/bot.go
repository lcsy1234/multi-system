// Package feishu implements Feishu (Lark) custom-bot webhooks.
//
// Only the custom bot API is used: each bot is identified by a webhook URL and
// an optional signing secret. Enterprise app APIs (tenant_access_token, message
// cards sent to users/groups by id) are intentionally out of scope.
package feishu

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"time"

	"multi-system/yq-tablehandle-system/backend/utility/config"
)

// DefaultBotName is used when the caller does not name a bot.
const DefaultBotName = "default"

// ErrNotConfigured is returned when a bot has no webhook configured. Template
// projects start without Feishu credentials, so this is a normal condition.
var ErrNotConfigured = errors.New("feishu bot webhook is not configured")

// ErrUnknownBot is returned when the requested bot name is not configured.
// It is a configuration error, not a transient failure, so workers skip it
// instead of retrying.
var ErrUnknownBot = errors.New("feishu bot is not configured")

// Manager owns all configured bots and is safe for concurrent use after
// construction. Bot configuration changes require rebuilding the manager (the
// worker reconstructs it after a config reload).
var bots map[string]*Bot

type Bot struct {
	name    string
	webhook string
	secret  string
	client  *http.Client
}

// Init builds bots from configuration. Bots without a webhook are kept so
// calls fail with ErrNotConfigured instead of "unknown bot".
func Init(cfg config.Feishu) {
	bots = make(map[string]*Bot, len(cfg.Bots))
	for name, botCfg := range cfg.Bots {
		timeout := botCfg.Timeout
		if timeout <= 0 {
			timeout = 5 * time.Second
		}
		bots[name] = &Bot{
			name:    name,
			webhook: botCfg.Webhook,
			secret:  botCfg.Secret,
			client:  &http.Client{Timeout: timeout},
		}
	}
	return
}

// GetBot returns the named bot, or the default bot when name is empty.
func GetBot(name string) (*Bot, error) {
	if name == "" {
		name = DefaultBotName
	}
	bot, ok := bots[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownBot, name)
	}
	return bot, nil
}

// Names returns configured bot names in a stable order.
func Names() []string {
	names := make([]string, 0, len(bots))
	for name := range bots {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// SendText sends a plain text message with the named bot.
func SendText(ctx context.Context, botName, text string) error {
	bot, err := GetBot(botName)
	if err != nil {
		return err
	}
	return bot.SendText(ctx, text)
}

// SendCard sends an interactive card with a title and Markdown body.
func SendCard(ctx context.Context, botName, title, content string) error {
	bot, err := GetBot(botName)
	if err != nil {
		return err
	}
	return bot.SendCard(ctx, title, content)
}

func (b *Bot) SendText(ctx context.Context, text string) error {
	if text == "" {
		return errors.New("feishu text is empty")
	}
	return b.send(ctx, "text", map[string]any{"text": text})
}

func (b *Bot) SendCard(ctx context.Context, title, content string) error {
	if title == "" && content == "" {
		return errors.New("feishu card title and content are both empty")
	}
	card := map[string]any{
		"config": map[string]any{"wide_screen_mode": true},
		"elements": []any{
			map[string]any{
				"tag":  "div",
				"text": map[string]any{"tag": "lark_md", "content": content},
			},
		},
	}
	if title != "" {
		card["header"] = map[string]any{
			"title": map[string]any{"tag": "plain_text", "content": title},
		}
	}
	return b.send(ctx, "interactive", card)
}

func (b *Bot) send(ctx context.Context, msgType string, content any) error {
	if b.webhook == "" {
		return fmt.Errorf("%w: bot %q", ErrNotConfigured, b.name)
	}

	payload := map[string]any{
		"msg_type": msgType,
		"content":  content,
	}
	if b.secret != "" {
		timestamp := time.Now().Unix()
		payload["timestamp"] = strconv.FormatInt(timestamp, 10)
		payload["sign"] = Sign(b.secret, timestamp)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode feishu payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.webhook, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build feishu request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := b.client.Do(req)
	if err != nil {
		return fmt.Errorf("send feishu request: %w", err)
	}
	defer resp.Body.Close()

	// Feishu normally returns 200 even for rejected messages; both HTTP status
	// and the response body carry the outcome.
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("feishu webhook returned http %d: %s", resp.StatusCode, truncate(raw, 512))
	}
	var result response
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("decode feishu response %q: %w", truncate(raw, 256), err)
	}
	if !result.success() {
		return fmt.Errorf("feishu rejected message: code=%d msg=%s statusCode=%d statusMessage=%s",
			result.Code, result.Msg, result.StatusCode, result.StatusMessage)
	}
	return nil
}

// Sign computes the custom-bot signature:
//
//	stringToSign = timestamp + "\n" + secret
//	sign         = base64(HmacSHA256(key=stringToSign, data=""))
func Sign(secret string, timestamp int64) string {
	stringToSign := strconv.FormatInt(timestamp, 10) + "\n" + secret
	mac := hmac.New(sha256.New, []byte(stringToSign))
	mac.Write(nil)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

type response struct {
	Code          int    `json:"code"`
	Msg           string `json:"msg"`
	StatusCode    int    `json:"StatusCode"`
	StatusMessage string `json:"StatusMessage"`
}

func (r response) success() bool {
	return r.Code == 0 && r.StatusCode == 0
}

func truncate(b []byte, max int) string {
	if len(b) <= max {
		return string(b)
	}
	return string(b[:max]) + "..."
}
