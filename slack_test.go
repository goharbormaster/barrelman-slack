package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	plugins "github.com/goharbormaster/harbormaster/pkg/plugins"
)

func TestSchemaHints(t *testing.T) {
	s := &SlackBarrelman{}
	schema, err := s.GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	if len(schema) == 0 {
		t.Fatal("schema is empty")
	}
	for _, f := range schema {
		if f.Hint == "" {
			t.Errorf("field %q has no Hint", f.Key)
		}
	}
}

func TestInitValidation(t *testing.T) {
	if err := (&SlackBarrelman{}).Init(map[string]string{}); err == nil {
		t.Fatal("Init with no webhook and no bot credentials must fail")
	}
	if err := (&SlackBarrelman{}).Init(map[string]string{"botToken": "xoxb-1"}); err == nil {
		t.Fatal("bot token without a channel must fail")
	}
	if err := (&SlackBarrelman{}).Init(map[string]string{"webhookURL": "https://hooks.slack.example/1"}); err != nil {
		t.Fatalf("webhook-only Init: %v", err)
	}
	if err := (&SlackBarrelman{}).Init(map[string]string{"botToken": "xoxb-1", "channel": "#alerts"}); err != nil {
		t.Fatalf("bot token + channel Init: %v", err)
	}
}

func TestNotifyWebhookPostsBlocks(t *testing.T) {
	var got slackPayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Errorf("webhook body is not a Slack payload: %v", err)
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	s := &SlackBarrelman{}
	if err := s.Init(map[string]string{"webhookURL": srv.URL}); err != nil {
		t.Fatal(err)
	}
	err := s.Notify(plugins.Alert{
		Event:       "job.failed",
		Severity:    "critical",
		Title:       "Deploy failed",
		Body:        "boom",
		ClusterName: "prod",
		Error:       "timeout",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "HarborMaster" {
		t.Errorf("username = %q, want default", got.Username)
	}
	if !strings.Contains(got.Text, "CRITICAL") || !strings.Contains(got.Text, "Deploy failed") {
		t.Errorf("fallback text = %q", got.Text)
	}
	if len(got.Attachments) != 1 {
		t.Fatalf("attachments = %d, want 1", len(got.Attachments))
	}
	att := got.Attachments[0]
	if att.Color != "#EF4444" {
		t.Errorf("critical color = %q, want red", att.Color)
	}
	joined := ""
	for _, b := range att.Blocks {
		if b.Text != nil {
			joined += b.Text.Text + "\n"
		}
		for _, f := range b.Fields {
			joined += f.Text + "\n"
		}
	}
	for _, want := range []string{"Deploy failed", "boom", "job.failed", "prod", "timeout"} {
		if !strings.Contains(joined, want) {
			t.Errorf("blocks missing %q:\n%s", want, joined)
		}
	}
}

func TestNotifyBotAPI(t *testing.T) {
	var got slackPayload
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	s := &SlackBarrelman{
		channel:  "#alerts",
		botToken: "xoxb-secret",
		username: "OpsBot",
		apiURL:   srv.URL,
		client:   srv.Client(),
	}
	if err := s.Notify(plugins.Alert{Event: "job.finished", Title: "Done"}); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer xoxb-secret" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if got.Channel != "#alerts" {
		t.Errorf("channel = %q", got.Channel)
	}
}

func TestNotifyBotAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":false,"error":"channel_not_found"}`))
	}))
	defer srv.Close()

	s := &SlackBarrelman{channel: "#nope", botToken: "xoxb-1", apiURL: srv.URL, client: srv.Client()}
	err := s.Notify(plugins.Alert{Event: "e"})
	if err == nil || !strings.Contains(err.Error(), "channel_not_found") {
		t.Fatalf("err = %v, want the Slack API error", err)
	}
}

func TestNotifyHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	s := &SlackBarrelman{}
	if err := s.Init(map[string]string{"webhookURL": srv.URL}); err != nil {
		t.Fatal(err)
	}
	err := s.Notify(plugins.Alert{Event: "e"})
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("err = %v, want HTTP 500", err)
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("short", 10); got != "short" {
		t.Errorf("truncate short = %q", got)
	}
	long := truncate(strings.Repeat("x", 20), 10)
	if len([]rune(long)) != 10 || !strings.HasSuffix(long, "…") {
		t.Errorf("truncate long = %q", long)
	}
}
