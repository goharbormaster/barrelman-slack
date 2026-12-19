package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	plugins "github.com/goharbormaster/harbormaster/pkg/plugins"
)

// SlackBarrelman delivers alerts to Slack through an incoming webhook or
// the Web API (chat.postMessage with a bot token). Each alert renders as
// one block-kit attachment colored by severity.
type SlackBarrelman struct {
	webhookURL string
	botToken   string
	channel    string
	username   string
	/** Web API endpoint; overridable in tests. */
	apiURL string
	client *http.Client
}

// Slack block-kit limits.
// https://api.slack.com/reference/block-kit/blocks
const (
	slackMaxHeader      = 150
	slackMaxSection     = 3000
	slackMaxField       = 2000
	slackMaxFields      = 10
	slackMaxFallback    = 3000
	slackAPIPostMessage = "https://slack.com/api/chat.postMessage"
)

type slackText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type slackBlock struct {
	Type   string      `json:"type"`
	Text   *slackText  `json:"text,omitempty"`
	Fields []slackText `json:"fields,omitempty"`
}

type slackAttachment struct {
	Color  string       `json:"color,omitempty"`
	Blocks []slackBlock `json:"blocks"`
}

type slackPayload struct {
	Text        string            `json:"text"`
	Channel     string            `json:"channel,omitempty"`
	Username    string            `json:"username,omitempty"`
	Attachments []slackAttachment `json:"attachments"`
}

func (s *SlackBarrelman) Init(config map[string]string) error {
	s.webhookURL = strings.TrimSpace(config["webhookURL"])
	s.botToken = strings.TrimSpace(config["botToken"])
	s.channel = strings.TrimSpace(config["channel"])
	if s.webhookURL == "" && (s.botToken == "" || s.channel == "") {
		return fmt.Errorf("slack barrelman: set a webhook URL, or a bot token and channel")
	}
	s.username = strings.TrimSpace(config["username"])
	if s.username == "" {
		s.username = "HarborMaster"
	}
	if s.apiURL == "" {
		s.apiURL = slackAPIPostMessage
	}
	s.client = &http.Client{Timeout: 15 * time.Second}
	return nil
}

func (s *SlackBarrelman) Notify(alert plugins.Alert) error {
	payload := slackPayload{
		Text:        truncate(slackFallback(alert), slackMaxFallback),
		Username:    s.username,
		Attachments: []slackAttachment{attachmentForAlert(alert)},
	}

	endpoint := s.webhookURL
	if endpoint == "" {
		endpoint = s.apiURL
		payload.Channel = s.channel
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("slack barrelman: marshal payload: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("slack barrelman: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if s.webhookURL == "" {
		req.Header.Set("Authorization", "Bearer "+s.botToken)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("slack barrelman: deliver alert: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("slack barrelman: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	// The Web API answers 200 even on failure: {"ok":false,"error":"..."}.
	if s.webhookURL == "" {
		var apiResp struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(raw, &apiResp); err == nil && !apiResp.OK {
			return fmt.Errorf("slack barrelman: api error: %s", apiResp.Error)
		}
	}
	slog.Info("alert delivered", "channel", "slack", "event", alert.Event, "severity", alert.Severity, "title", alert.Title)
	return nil
}

// slackFallback is the plain-text preview shown in notifications.
func slackFallback(alert plugins.Alert) string {
	title := strings.TrimSpace(alert.Title)
	if title == "" {
		title = alert.Event
	}
	if sev := strings.TrimSpace(alert.Severity); sev != "" {
		return fmt.Sprintf("[%s] %s", strings.ToUpper(sev), title)
	}
	return title
}

// attachmentForAlert renders one alert as a colored block-kit attachment.
func attachmentForAlert(alert plugins.Alert) slackAttachment {
	title := strings.TrimSpace(alert.Title)
	if title == "" {
		title = alert.Event
	}
	header := title
	if sev := strings.TrimSpace(alert.Severity); sev != "" {
		header = fmt.Sprintf("%s · %s", strings.ToUpper(sev), title)
	}
	blocks := []slackBlock{
		{Type: "header", Text: &slackText{Type: "plain_text", Text: truncate(header, slackMaxHeader)}},
	}
	if body := strings.TrimSpace(alert.Body); body != "" {
		blocks = append(blocks, slackBlock{
			Type: "section",
			Text: &slackText{Type: "mrkdwn", Text: truncate(body, slackMaxSection)},
		})
	}
	var fields []slackText
	addField := func(name, value string) {
		value = strings.TrimSpace(value)
		if value == "" || len(fields) >= slackMaxFields {
			return
		}
		fields = append(fields, slackText{
			Type: "mrkdwn",
			Text: truncate(fmt.Sprintf("*%s:* %s", name, value), slackMaxField),
		})
	}
	addField("Event", alert.Event)
	addField("Severity", alert.Severity)
	if alert.ClusterName != "" {
		addField("Cluster", alert.ClusterName)
	} else {
		addField("Cluster", alert.ClusterID)
	}
	addField("Domain", alert.Domain)
	addField("Job", alert.JobID)
	addField("Action", alert.Action)
	addField("Error", alert.Error)
	if len(fields) > 0 {
		blocks = append(blocks, slackBlock{Type: "section", Fields: fields})
	}
	return slackAttachment{Color: severityColorHex(alert.Severity), Blocks: blocks}
}

// severityColorHex maps a severity to Slack's attachment color bar.
func severityColorHex(severity string) string {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "critical":
		return "#EF4444"
	case "warning":
		return "#F59E0B"
	default:
		return "#3B82F6"
	}
}

// truncate shortens s to at most max runes, appending an ellipsis when cut.
func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max == 1 {
		return string(r[:1])
	}
	return string(r[:max-1]) + "…"
}
