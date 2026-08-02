# optikk

The `optikk` CLI is a query and API-client tool for the Optikk observability stack. It hits the query API directly for data commands and handles onboarding/authentication.

## Install

macOS and Linux (amd64/arm64), installs to `/usr/local/bin`:
```bash
curl -fsSL https://optikk.in/install.sh | sh
```

The script ([install.sh](install.sh)) downloads the latest [GitHub Release](https://github.com/optikklabs/optikk/releases) tarball for your platform over HTTPS and verifies its checksum. Use `OPTIKK_VERSION=v<x.y.z>` to pin a version and `OPTIKK_INSTALL_DIR` to change the destination — or grab a release tarball manually.

Once installed, `optikk update` keeps itself current.

## Releases

Every push to `main` that passes tests and `go vet` is tagged and published automatically. Conventional commit messages select the SemVer bump: `fix:` creates a patch release, `feat:` creates a minor release, and a `BREAKING CHANGE:` footer creates a major release. Commits without a recognized prefix default to a patch release.

## Quick Start

```bash
optikk signup
optikk status
```
Log into the web UI (`optikk open`) using the created account. Point your OpenTelemetry SDK at the endpoint and use the printed `api_key` for `OTEL_EXPORTER_OTLP_HEADERS=x-api-key=<key>`.

Optikk is a hosted service: the CLI talks to `https://api.optikk.in` by default, and **only over HTTPS** — a plaintext `--api-url` is rejected rather than silently downgraded.

## Global Flags

- `--api-url` / `OPTIKK_API_URL` (default: `https://api.optikk.in`, https only)
- `--tenant-id` / `OPTIKK_TENANT_ID`
- `-o/--output` (format: `table|json|yaml`)
- `--from` / `--to` (e.g., `15m`, `1h`, `7d`, `now`)
- `-q/--query` (e.g., `service:api status:error`)

## Core Commands

### Account & Config
- `optikk config init` - Initialize a new context interactively.
- `optikk config show` - Print merged config.
- `optikk config set <key> <value>` / `unset <key>` - Change one field (`api_url`, `tenant_id`) on the active context.
- `optikk config current-context` / `use-context` / `get-contexts` / `delete-context` - Manage contexts.
- `optikk signup` / `onboard` - Create account & tenant, print ingest api_key + OTLP env pair.
- `optikk verify` - Confirm telemetry is arriving (exits non-zero when the window is empty).
- `optikk users add|list|set-role|remove` - Invite and manage tenant members.
- `optikk login` - Browser device-authorization login.
- `optikk auth login|status|logout` - Password login / check session / logout. Password reset, email verification, password changes, and device approval are also native commands.
- `optikk whoami` - Show the account, tenant, and API of the current session.
- `optikk keys rotate|revoke|endpoints` - Manage the ingest key and print OTLP endpoints.

### Getting Around
- `optikk status` - Is the API reachable, am I signed in, is there an update?
- `optikk update` - Update to the latest release (`--check` to only report; exits non-zero when an update exists).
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
