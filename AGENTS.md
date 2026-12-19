# AGENTS.md — HarborMaster barrelman: Slack

Guidance for AI assistants and maintainers working in this repository
(`goharbormaster/barrelman-slack`, a HarborMaster barrelman plugin).

## Layout

- `main.go` — plugin entry point (go-plugin serve, protocol 1
  handshake) and the `GetSchema` method.
- `slack.go` / `schema.go` — the Slack delivery implementation (webhook
  or Web API POST, block-kit rendering, truncation) and its connection
  fields.
- `slack_test.go` — fake Slack endpoint tests.
- `.github/workflows/` — CI (vet, race tests, cross-builds incl.
  windows/arm64) and `release.yml` (tagged releases only).

## Build and test

```bash
go vet ./...
go test ./...
gofmt -l .              # must print nothing
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -o /tmp/slack-windows-arm64.hbp .
```

`go.mod` requires the released SDK module. For local development against
an unreleased SDK, add a temporary `replace` to a sibling
`harbormaster` checkout and leave it uncommitted; CI rewrites it against
a fresh SDK checkout.

## Rules

- Protocol 1 (`HARBORMASTER_PLUGIN` / `HARBORMASTER_v1`) is additive
  only — never break older HarborMaster binaries.
- Every schema field needs a `Hint` (locales map is optional; the
  English hint is the fallback).
- Secrets are write-only: never log the webhook URL, bot token, or
  other credential values. Error messages must not echo them.
- Respect Slack limits when rendering blocks (header 150, section
  3000, field 2000, 10 fields) - truncate, never send an oversized
  payload.
- The Web API answers HTTP 200 even on failure (`{"ok":false,...}`) -
  always check `ok`.
- Commits: one-line subjects. Releases: annotated `vX.Y.Z` tags from
  `main`; tags are immutable once pushed — fix forward with a patch
  tag.
- **No force-pushes** (branches or tags) without explicit maintainer
  instruction. Docs/CI-only pushes may use `[skip ci]` in the subject.
- CI checkouts initialize SHA-256 repos
  (`GIT_DEFAULT_HASH`/`GIT_DEFAULT_OBJECT_FORMAT` + pre-checkout
  `git config`); keep new workflows consistent with that pattern.
