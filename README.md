# optikk

Command-line interface for the [Optikk](https://optikk.in) observability platform — query traces, logs, metrics, errors, services, infrastructure, deployments, saturation, and LLM telemetry, manage dashboards/monitors/notifications, and onboard teams or AI coding agents from your terminal.

- **Platforms:** macOS & Linux (`amd64`, `arm64`), static `CGO_ENABLED=0` binaries.
- **Transport:** HTTPS-only (defaults to `https://api.optikk.in`; plaintext `http://` URLs are rejected).
- **License:** Apache-2.0 (see [NOTICE](NOTICE)).

---

## Install

### Option 1 — Installer Script (Recommended on macOS & Linux)

```sh
curl -fsSL https://optikk.in/install.sh | sh
```

[install.sh](install.sh) downloads the latest [GitHub Release](https://github.com/optikklabs/optikk/releases) tarball over HTTPS, verifies its SHA-256 checksum, and verifies the keyless **Cosign v3** signature bundle (`.sigstore.json`) whenever `cosign` is installed. Because it downloads via `curl`, it does **not** trigger macOS Gatekeeper quarantine warnings.

Environment overrides:

| Variable | Default | Purpose |
|---|---|---|
| `OPTIKK_VERSION` | latest | Pin a specific release tag (e.g. `v1.2.0`) |
| `OPTIKK_INSTALL_DIR` | `/usr/local/bin` | Destination directory |
| `OPTIKK_VERIFY_COSIGN` | `auto` | Set to `required` to fail if `cosign` is not installed |

Example:

```sh
OPTIKK_VERSION=v1.2.0 OPTIKK_INSTALL_DIR="$HOME/.local/bin" \
  sh -c "$(curl -fsSL https://optikk.in/install.sh)"
```

### Option 2 — Homebrew Cask (macOS & Linux)

Installs the binary **and** `bash`, `zsh`, and `fish` completions automatically from [optikklabs/homebrew-tap](https://github.com/optikklabs/homebrew-tap):

```sh
brew install --cask optikklabs/tap/optikk
```

> **macOS Gatekeeper note:** Release binaries are not yet Apple Developer ID signed/notarized, and Homebrew Casks preserve `com.apple.quarantine` on downloaded archives. Until notarization is enabled, macOS may block execution with *"Apple could not verify 'optikk' is free of malware."* You can clear the quarantine tag after installing:
> ```sh
> xattr -d com.apple.quarantine "$(readlink -f "$(which optikk)")"
> ```
> (Or use **Option 1 — Installer Script** above to avoid the prompt entirely.)

### Option 3 — Manual Tarball + Verification

Download the archive, checksum manifest, and Sigstore bundle from [GitHub Releases](https://github.com/optikklabs/optikk/releases) using `curl` (browser downloads add `com.apple.quarantine` on macOS):

```sh
VERSION=1.2.0
OS=darwin   # darwin | linux
ARCH=arm64  # arm64 | amd64
BASE="https://github.com/optikklabs/optikk/releases/download/v${VERSION}"

curl -fsSLO "${BASE}/optikk_${VERSION}_${OS}_${ARCH}.tar.gz"
curl -fsSLO "${BASE}/optikk_${VERSION}_checksums.txt"
curl -fsSLO "${BASE}/optikk_${VERSION}_checksums.txt.sigstore.json"

# Verify keyless Cosign signature
cosign verify-blob \
  --bundle "optikk_${VERSION}_checksums.txt.sigstore.json" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
  --certificate-identity-regexp '^https://github\.com/optikklabs/optikk/\.github/workflows/release\.yml@refs/tags/v[0-9]' \
  "optikk_${VERSION}_checksums.txt"

# Verify SHA-256 checksum
grep " optikk_${VERSION}_${OS}_${ARCH}.tar.gz\$" "optikk_${VERSION}_checksums.txt" | shasum -a 256 -c -

# Extract and install
tar -xzf "optikk_${VERSION}_${OS}_${ARCH}.tar.gz" optikk
install -m 755 optikk /usr/local/bin/optikk
```

### Option 4 — Build from Source with Go

Requires Go 1.26+:

```sh
go install github.com/optikklabs/optikk@v1.2.0
```

Source installs avoid macOS Gatekeeper quarantine, though `optikk version` reports `0.1.0-dev` unless built with release `-ldflags`.

### Updating

```sh
optikk update           # download, verify checksum, and atomically replace binary
optikk update --check   # check only (exits 10 when a newer release exists)
optikk update --version v1.2.0
```

When installed via Homebrew, `optikk update` leaves the binary untouched and tells you to run:

```sh
brew upgrade --cask optikklabs/tap/optikk
```

### Shell Completions

Homebrew Cask installs completions automatically. For script, tarball, or source installs:

```sh
# bash
optikk completion bash > /etc/bash_completion.d/optikk   # or source from ~/.bashrc

# zsh
optikk completion zsh > "${fpath[1]}/_optikk"

# fish
optikk completion fish > ~/.config/fish/completions/optikk.fish

# powershell
optikk completion powershell | Out-String | Invoke-Expression
```

---

## Quick Start

### 1. Create an Account & Instrument

```sh
optikk signup
```

This creates your account and tenant, saves your session, and prints your ingest API key plus the OpenTelemetry exporter settings (`OTEL_EXPORTER_OTLP_ENDPOINT` and `OTEL_EXPORTER_OTLP_HEADERS=x-api-key=<key>`).

Once your app emits telemetry, verify ingestion and inspect your environment:

```sh
optikk verify --from 15m
optikk status
optikk whoami
```

### 2. Sign In on an Existing Account

```sh
optikk auth login                      # browser PKCE loopback flow (`optikk login` alias)
optikk auth login --no-launch-browser  # device-code flow (SSH, containers, CI)
```

### 3. Run Your First Queries

```sh
# Fleet RED metrics & error groups
optikk services list --from 1h
optikk errors list --service checkout-api --from 1h

# Search traces with the Optikk DSL
optikk traces search -q "service:checkout-api status:error @env:*" --from 1h --limit 20
optikk traces critical-path <trace-id>

# Correlated logs and metrics
optikk logs search -q "severity_text:ERROR" --from 15m
optikk logs trace <trace-id>
optikk metrics list --from 1h
```

Open the web UI at any time:

```sh
optikk open            # home
optikk open traces     # specific page (traces, logs, dashboards, ...)
```

---

## Authentication, Contexts & Storage

- **OS keyring (`CGO_ENABLED=0`):** Session tokens are stored in the OS keyring under service `optikk-cli` (macOS Keychain via `security -i` over `stdin`; Linux Secret Service via pure-Go D-Bus).
- **No silent downgrade:** If a keyring-backed session is locked or unreachable, `optikk` fails with exit code `3` and an unlock hint rather than silently falling back to plaintext.
- **Headless / CI environments:** Either set `OPTIKK_TOKEN=<jwt>` for stateless execution, or set `OPTIKK_NO_KEYRING=1` to store sessions in mode `0600` JSON on disk.
- **XDG config path:** Non-secret context metadata (`api_url`, `team_id`, `email`, `refresh_expires_at`) lives at `$XDG_CONFIG_HOME/optikk/config.json` (default `~/.config/optikk/config.json`). Existing `~/.optikk/config.json` files continue to be read and written in place to avoid split-brain state.
- **Origin & CWD safety:** Cached session tokens are bound to their API origin and are never sent to a different `--api-url`. Working-directory `./optikk.yaml` files are ignored so untrusted repositories cannot redirect API traffic — pass `--config <path>` explicitly when needed.

Manage multiple environments/accounts:

```sh
optikk config set-context prod --api-url https://api.optikk.in
optikk config use-context prod
optikk config set tenant_id 42
optikk config get-contexts
optikk config show
optikk auth list
optikk auth switch prod
optikk auth print-access-token
optikk auth logout
```

---

## Global Flags & Environment Variables

Precedence: **CLI flags > environment variables > config file > defaults**.

| Flag | Env Var | Default | Description |
|---|---|---|---|
| `--api-url` | `OPTIKK_API_URL` | `https://api.optikk.in` | Query API base URL (**HTTPS only**) |
| `--tenant-id` | `OPTIKK_TENANT_ID` | context | Tenant ID for `X-Tenant-Id` |
| `-o`, `--output` | `OPTIKK_OUTPUT` | auto (TTY → `table`, pipe → `json`) | Output format: `table\|json\|yaml` |
| `--color` | `NO_COLOR`, `FORCE_COLOR`, `TERM` | `auto` | Color mode: `auto\|always\|never` |
| `--fields` | — | — | Comma-separated JSON/YAML field projection (supports dot paths, preserves `int64` precision) |
| `--agent` | `OPTIKK_AGENT` | `false` | Agent mode: JSON on `stdout`, JSON errors on `stderr`, no prompts |
| `--config` | — | `~/.config/optikk/config` | Explicit config file path |
| `-v`, `--verbose` | `OPTIKK_VERBOSE` | `false` | Verbose output |
| — | `OPTIKK_TOKEN` | — | Stateless bearer JWT (bypasses keyring/session file) |
| — | `OPTIKK_NO_KEYRING` | `false` | Disable OS keyring and use `0600` file storage |

Data commands commonly accept `--from` / `--to` (e.g. `15m`, `1h`, `7d`, `now`, ISO8601, epoch-ms) and `-q` / `--query` (Optikk search DSL). Mutating commands accept `--dry-run` to validate inputs and print the planned request without sending it; destructive commands always require `--yes`.

### Streams & Output Shaping

- **`stdout`** carries data only (valid JSON/YAML when piped or with `-o json|yaml`).
- **`stderr`** carries errors, warnings, progress output, and status messages.
- **Color** honors `--color=always|never`, `NO_COLOR` (non-empty disables), `FORCE_COLOR`, `TERM=dumb`, and TTY detection.

```sh
# Project only needed fields (works on arrays and paginated { results, pageInfo } envelopes)
optikk traces search -q "service:api" --from 1h -o json --fields traceId,durationMs,rootService

# Preview a mutating or destructive call without touching the API
optikk dashboards delete 42 --dry-run --agent
optikk notifications channels create -f channel.json --dry-run
```

### Exit Codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Internal / unclassified error |
| `2` | Usage error (bad/missing flags, invalid `--fields` / `--color`, missing `--yes`) |
| `3` | Authentication error (missing/expired/revoked session, locked keyring, origin mismatch) |
| `4` | Network unreachable |
| `5` | API rejected request (see `api_code` in agent JSON error envelope) |
| `10` | Update available (`optikk update --check` only) |

---

## Command Overview

Run `optikk --help`, `optikk <command> --help`, or `optikk agent schema` for the full authoritative flag inventory.

| Area | Commands |
|---|---|
| **Account & auth** | `signup`, `onboard`, `login`, `auth` (`login`, `list`, `switch`, `status`, `print-access-token`, `logout`, `forgot-password`, `reset-password`, `change-password`, `verify-email`, `approve-device`), `whoami`, `users` (`add`, `list`, `set-role`, `remove`), `keys` (`rotate`, `revoke`, `endpoints`), `verify` |
| **Config & CLI** | `config` (`init`, `show`, `set`, `unset`, `current-context`, `use-context`, `get-contexts`, `delete-context`), `status`, `version`, `update`, `completion`, `agent` (`setup`, `schema`), `open`, `docs`, `support`, `feedback` |
| **Traces** | `traces` (`search`, `get`, `trend`, `facets`, `suggest`, `related`, `critical-path`, `error-path`, `service-map`, `errors`, `span-events`, `span-attributes`, `compare`) |
| **Logs** | `logs` (`search`, `get`, `trace`, `facets`, `summary`, `trend`, `suggest`) |
| **Errors** | `errors` (`list`, `get`, `traces`, `timeseries`, `latest`, `facets`, `group-facets`, `overview`, `hotspots`, `service-rate`) |
| **Metrics & ingestion** | `metrics` (`list`, `tags`, `query`, `query-file`), `ingestion` |
| **Services & deployments** | `services` (`list`, `summary`, `fleet-overview`, `topology`, `errors`, `top-endpoints`, `top-db-queries`, `request-rate`, `request-error-rate`, `status-timeseries`, `latency-timeseries`, `endpoint-timeseries`, `saturation-timeseries`, `operation-baseline`), `deployments` (`list`, `compare`, `traffic`, `errors`, `endpoints`, `dependencies`) |
| **Infrastructure** | `infra` (`hosts`, `host`, `host-series`, `nodes`, `node-summary`, `node-services`, `pods`, `pod`, `pod-series`, `cpu-average`, `memory-average`) |
| **Saturation** | `saturation` (`db-systems`, `db-latency`, `db-slow-queries`, `db-queries`, `db-query-catalogue`, `db-query-series`, `db-query-summary`, `db-query-timeseries`, `db-query-executions`, `kafka-topology`, `kafka-throughput`, `kafka-groups`, `kafka-clients`) |
| **LLM / AI** | `llm` (`overview`, `models`, `traces`, `trace`, `span-io`, `scores`) |
| **Dashboards** | `dashboards` (`list`, `get`, `create`, `update`, `delete`, `export`, `import`, `url`, `widgets`) |
| **Monitors & alerts** | `monitors` (`list`, `get`, `create`, `update`, `delete`, `mute`, `unmute`, `ack`, `test`, `events`, `series`, `status-timeline`, `activity`), `notifications` (`integrations`, `channels`, `policies`, `templates`) |

JSON-backed create/update commands accept `--file <path>` or `--file -` for `stdin`.

### Optikk DSL Quick Reference

`traces search`, `logs search`, and `errors` accept `-q`:

- Exact match / negation: `service:api`, `-status:OK`
- Attribute filters: `@env:prod`, `-@env:dev`
- Attribute presence: `@env:*` (`exists`), `-@env:*` (`not_exists`)
- Substring & regex: `@route:*checkout*`, `@route:/^\/api/` (escape literal `/` inside `/.../` as `\/`)
- Numeric comparisons: `duration_ms:>250`, `@latency:>=100`

Unsupported attribute operators (such as `in`, `not_in`, `not_contains`) are rejected at parse time to match the query API contract.

---

## AI Agents

`optikk` is designed to be driven end-to-end by AI coding agents (Claude Code, Codex, etc.):

- Install the guide into your project:
  ```sh
  optikk agent setup             # writes .claude/skills/optikk/SKILL.md
  optikk agent setup --agents-md # maintains a marked block in AGENTS.md
  optikk agent setup --print     # prints the guide to stdout
  ```
- See [AGENTS.md](AGENTS.md) and [llms.txt](llms.txt).
- Always pass `--agent` (or set `OPTIKK_AGENT=1`): `stdout` emits one JSON document; failures emit one JSON line on `stderr`:
  ```json
  {"error":"...","code":"auth","api_code":"UNAUTHORIZED","exit_code":3,"hint":"run: optikk auth login (or set OPTIKK_TOKEN)"}
  ```
- Destructive commands always require `--yes`, even in agent mode. Use `--dry-run` to preview mutating calls and `--fields` to keep responses compact.
- `optikk agent schema` prints the full machine-readable command tree, flags, exit codes, and playbooks.

---

## Cursor pagination

Trace and log searches, error group listings and error trace listings return a page with `results` and `pageInfo` in JSON and YAML. Read `pageInfo.nextCursor` while `pageInfo.hasMore` is true. Repeat the same filters and absolute `--from` and `--to` with `--cursor`. The `--fields` option projects each result and preserves page metadata. Interactive tables print the next cursor on stderr.

## Releases & Security

- Releases trigger on semver tags (`v*.*.*`) in [.github/workflows/release.yml](.github/workflows/release.yml) with GitHub Actions pinned to full commit SHAs.
- CI runs `go test -race ./...`, `go vet ./...`, `goreleaser check`, builds reproducible `CGO_ENABLED=0` archives (`-trimpath -buildvcs=false -buildid=`, `mod_timestamp`) with pre-generated shell completions, signs `checksums.txt` via **keyless Cosign v3** (`checksums.txt.sigstore.json`), publishes the GitHub Release, and updates [optikklabs/homebrew-tap](https://github.com/optikklabs/homebrew-tap) via `TAP_GITHUB_TOKEN`.
- Contract tests ([contract_test.go](internal/queryclient/contract_test.go)) verify every `/v1/...` route and `@attr` operator emitted by the CLI matches the `query` API snapshot ([contract.json](internal/queryclient/testdata/contract.json)).
