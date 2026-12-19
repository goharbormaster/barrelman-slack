package main

import plugins "github.com/goharbormaster/harbormaster/pkg/plugins"

// Connection fields rendered by the host UI in every scope editor
// (Settings → Barrelmen, domain detail, cluster Barrelmen tab).
// Values arrive in Init keyed by schema key.
var ConnectionSchema = []plugins.ConnFieldSchema{
	{
		Key:         "webhookURL",
		Label:       "Slack webhook URL",
		Type:        "password",
		Placeholder: "https://hooks.slack.com/services/...",
		Hint:        "Incoming webhook URL (Slack app → Incoming Webhooks → Add New Webhook). Leave empty to use a bot token + channel instead.",
	},
	{
		Key:      "botToken",
		Label:    "Bot token",
		Type:     "password",
		Hint:     "Web API token (xoxb-...) used with chat.postMessage when no webhook URL is set. Needs the chat:write scope.",
		Required: false,
	},
	{
		Key:         "channel",
		Label:       "Channel",
		Type:        "text",
		Placeholder: "#alerts",
		Hint:        "Target channel for the bot token (required with a bot token, ignored for webhooks).",
	},
	{
		Key:     "username",
		Label:   "Display name",
		Type:    "text",
		Default: "HarborMaster",
		Hint:    "Message author name (webhook deliveries). Defaults to HarborMaster.",
	},
}
