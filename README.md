# Slack Barrelman

<a href="#contributors"><img src="https://img.shields.io/badge/all_contributors-0-orange.svg?style=flat-square" alt="All Contributors"></a>

Delivers each alert to Slack through an incoming webhook or the Web API (`chat.postMessage` with a bot token and channel), rendered as one block-kit attachment: a header (`SEVERITY · title`), the rendered body, and structured fields (event, severity, cluster, domain, job, action, error) with a severity-colored bar — red for critical, amber for warning, blue for info.

Text is truncated to Slack's block limits (header 150, section 3000, field 2000, 10 fields). The Web API answers HTTP 200 even on failure (`{"ok":false,...}`), so the plugin checks `ok` and reports the Slack error.

## Installation via HarborMaster CLI

Install this barrelman into HarborMaster from its GitHub release
(SHA-256-verified) with one command:

```bash
harbormaster barrelman install goharbormaster/barrelman-slack
```

Requires the `barrelmen:manage` permission on the HarborMaster server.
Afterwards the barrelman appears in the Barrelmen view — configure its
connection and routing in Settings → Barrelmen (global scope), a domain's
detail view, or a cluster's Barrelmen tab. Building from source is covered
below.

## Connection fields

| Field | Required | Default | Description |
|---|---|---|---|
| `webhookURL` | one of | — | Slack incoming webhook URL. Stored write-only. |
| `botToken` | one of | — | Web API token (`xoxb-…`, `chat:write` scope), used with `channel` |
| `channel` | with token | — | Target channel for `chat.postMessage`, e.g. `#alerts` |
| `username` | no | `HarborMaster` | Message author name (webhook deliveries) |

Set **either** a webhook URL **or** a bot token + channel.

## Setup

1. In Slack: create an app with **Incoming Webhooks** and copy the URL, or
   install a bot with the `chat:write` scope and copy its token.
2. In HarborMaster, add this barrelman to a scope (Settings → Barrelmen for
   the global scope, a domain detail, or a cluster's Barrelmen tab), fill
   the fields, add a routing rule targeting `slack`, and use the editor's
   **Send test alert** button to verify delivery.

## Example rule

```json
{
  "name": "all-prod-events",
  "events": ["job.*"],
  "domains": ["prod"],
  "targets": ["slack"]
}
```

## Binary

Built by `cmd/tools/buildplugins` into `plugins/barrelmen/<os>/<arch>/slack.hbp` (+ this README as `slack.md`) like every plugin, or upload the binary in the Barrelmen view / `harbormaster barrelman install`.

## Notes

- **Scopes are unique:** each scope (global/domain/cluster) configures its own connection. Settings never inherit between scopes.
- **Message templates:** the reserved `template` connection key (same editor) replaces the alert `body` with a Go `text/template` rendering over the alert fields (`.Title`, `.Severity`, `.Domain`, `.Labels.scope`, …) — see the [Barrelmen documentation](../../../docs/barrelmen.md#message-templates).
- Requests time out after 15s; the host retries a failed delivery once.
- Webhook URL and bot token are stored write-only (redacted in API responses).

## Contributors

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->

This project follows the [all-contributors](https://github.com/all-contributors/all-contributors) specification. Contributions of any kind welcome!
