# optikk

The `optikk` CLI is a query and API-client tool for the Optikk observability stack. It hits the query API directly for data commands and handles onboarding/authentication.

## Install

macOS and Linux (amd64/arm64), installs to `/usr/local/bin`:
```bash
curl -fsSL https://optikk.in/install.sh | sh
```

The script ([install.sh](install.sh)) downloads the latest [GitHub Release](https://github.com/optikklabs/optikk/releases) tarball for your platform over HTTPS, verifies its SHA-256 checksum, and verifies the Cosign keyless signature bundle (`.sigstore.json`) when `cosign` is installed (set `OPTIKK_VERIFY_COSIGN=required` to require it). Use `OPTIKK_VERSION=v<x.y.z>` to pin a version and `OPTIKK_INSTALL_DIR` to change the destination — or grab a release tarball manually.

Once installed, `optikk update` keeps itself current (and defers to `brew upgrade --cask optikklabs/tap/optikk` when installed via Homebrew).

## Releases

Pushing a semver tag (`v*.*.*`) runs tests with `-race`, `go vet`, `goreleaser check`, keyless Cosign v3 signing (`checksums.txt.sigstore.json`), publishes the GitHub Release via pinned action SHAs, and updates `optikklabs/homebrew-tap` (using `TAP_GITHUB_TOKEN`). Archives include pre-generated `bash`/`zsh`/`fish` completions.

Install via Homebrew Cask (macOS & Linux):
```bash
brew install --cask optikklabs/tap/optikk
```

## Quick Start

```bash
optikk signup
optikk status
```
Log into the web UI (`optikk open`) using the created account. Point your OpenTelemetry SDK at the endpoint and use the printed `api_key` for `OTEL_EXPORTER_OTLP_HEADERS=x-api-key=<key>`.

Optikk is a hosted service: the CLI talks to `https://api.optikk.in` by default, and **only over HTTPS** — a plaintext `--api-url` is rejected rather than silently downgraded.

## Global Flags

- `--api-url` / `OPTIKK_API_URL` (default: `https://api.optikk.in`, https only; CWD `./optikk.yaml` is ignored so untrusted repos cannot redirect traffic)
- `--tenant-id` / `OPTIKK_TENANT_ID`
- `-o/--output` (format: `table|json|yaml`)
- `--color` (`auto|always|never`; respects `NO_COLOR`, `FORCE_COLOR`, and `TERM=dumb`)
- `--fields` (comma-separated JSON/YAML field projection; supports dot paths and preserves `int64` precision)
- `--dry-run` (on mutating commands: validates inputs and prints the planned request without sending it)
- `--from` / `--to` (e.g., `15m`, `1h`, `7d`, `now`)
- `-q/--query` (e.g., `service:api status:error`)

## Config & Credential Storage

- Config and session metadata live at `$XDG_CONFIG_HOME/optikk/config.json` (default `~/.config/optikk/config.json`). Existing `~/.optikk/config.json` files continue to be used in place until migrated.
- Session tokens are stored in the OS keyring (`optikk-cli`, `CGO_ENABLED=0`) and scoped to their API origin. For headless environments without a keyring daemon, set `OPTIKK_NO_KEYRING=1` to use `0600` file storage.
- Non-data status messages and progress output are written to `stderr` so `stdout` stays pure data.

## Core Commands

### Account & Config
- `optikk config init` - Initialize a new context interactively.
- `optikk config show` - Print merged config.
- `optikk config set <key> <value>` / `unset <key>` - Change one field (`api_url`, `tenant_id`) on the active context.
- `optikk config current-context` / `use-context` / `get-contexts` / `delete-context` - Manage contexts.
- `optikk signup` / `onboard` - Create account & tenant, print ingest api_key + OTLP env pair.
- `optikk verify` - Confirm telemetry is arriving (exits non-zero when the window is empty).
- `optikk users add|list|set-role|remove` - Invite and manage tenant members.
- `optikk auth login|list|switch|status|print-access-token|logout` - Browser PKCE loopback login (`--no-launch-browser` or `--agent` for device-code flow; `optikk login` is an alias), multi-context listing/switching, auto-refreshed access token output, and server-revoking logout. Password reset, email verification, password changes, and device approval are also native commands.
- `optikk whoami` - Show the account, tenant, and API of the current session.
- `optikk keys rotate|revoke|endpoints` - Manage the ingest key and print OTLP endpoints.

### Getting Around
- `optikk status` - Is the API reachable, am I signed in, is there an update?
- `optikk update` - Update to the latest release (`--check` exits `10` when an update exists).
- `optikk open [page]` - Open the web app (`traces`, `logs`, `dashboards`, …).
- `optikk docs` / `support` / `feedback` - Open documentation, support, or file an issue.

### Data & Query
- **Traces:** search, facets, suggestions, trends, consolidated detail, span events/attributes, related traces, critical/error paths, and service maps.
- **Logs:** search, get, suggestions, trace correlation, facets, summary, and trends.
- **Errors:** filtered groups, facets, overview, hotspots, service rates, group detail, occurrences, timeseries, and environment/version facets.
- **Metrics:** names, tag values, single-query exploration, and full multi-query JSON requests (`metrics query-file`).
- **Services:** fleet overview, topology, RED summaries and timeseries, endpoint/database rankings, operation baselines, and saturation.
- **Infrastructure:** fleet hosts/pods/nodes, CPU/memory summaries, host/pod detail and metric series, node summaries, and node services.
- **Deployments:** list releases and compare traffic, errors, endpoints, and dependencies against a baseline.
- **LLM/AI:** overview, models, traces and span I/O, datasets/runs, evaluators, prompts, provider keys, playground completions, scores, sessions, and end-user analytics.
- **Saturation:** database systems/latency/ops/query explorer/query detail and Kafka throughput/groups/clients/topology.
- **Dashboards:** full page and widget CRUD, plus import/export.
- **Monitors & notifications:** monitor CRUD/actions/activity/series/timelines and notification integration/channel/policy/template management.

Run `optikk agent schema` for the authoritative machine-readable command and flag inventory. JSON-backed create/update commands accept `--file <path>` or `--file -` for stdin. Every destructive command requires `--yes`, including in agent mode.

## AI Agents

The CLI is built to be driven end-to-end by AI coding agents (Claude Code, Codex, …):

- `optikk agent setup` installs the agent guide into your project as a Claude Code skill (`.claude/skills/optikk/SKILL.md`); `--agents-md` maintains a marked section in `AGENTS.md`; `--print` dumps it. The same guide lives at [AGENTS.md](AGENTS.md) and the discovery entry point is [llms.txt](llms.txt).
- `--agent` (or `OPTIKK_AGENT=1`): JSON on stdout, a one-line JSON error envelope on stderr, no prompts.
- Exit codes: `0` ok · `1` error · `2` usage · `3` auth · `4` network unreachable · `5` API error.
- `optikk agent schema` emits the full command tree, exit codes, and example playbooks as JSON.

**Breaking changes vs. earlier builds:** `--agent` never auto-confirms destructive operations — pass `--yes`; and `signup`/`onboard` no longer prompt on a non-TTY stdin (pipe-fed answers) — pass all flags instead.
