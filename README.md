# optikk

CLI for [Optikk](https://optikk.in) — query traces, logs, metrics, errors, infra, and LLM telemetry from your terminal or AI coding agent.

## Dashboard and monitor compatibility

Deploy the matching query service before upgrading clients. Dashboard PATCH leaves omitted or null fields unchanged. Pass `--favorite=false`, `--tags=` or `--description=` to clear them. Older CLIs send `isFavorite: false` even on a rename, so upgrade them before editing dashboards.

**Breaking change** — JSON and YAML from `dashboards list` and `monitors list` now include `results` and `pageInfo`. Scripts that read an array should read `.results` and pass `.pageInfo.nextCursor` to `--cursor` while `.pageInfo.hasMore` is true. Dashboard imports use a single create request with widgets. Preview it with `optikk dashboards import -f dashboard.json --dry-run`. Acknowledging a firing monitor records ownership and pauses reminders until recovery.

## Install

```sh
# Homebrew (macOS & Linux, includes shell completions)
brew tap optikklabs/tap
brew install optikklabs/tap/optikk

# curl (SHA-256 + keyless Cosign v3 verification)
curl -fsSL https://optikk.in/install.sh | sh

# Go 1.26+
go install github.com/optikklabs/optikk@v1.3.0
```

Upgrade: `brew upgrade optikklabs/tap/optikk` or `optikk update`.

## Quick start

```sh
optikk signup              # create account, print API key + OTLP settings
optikk auth login          # existing account (add --no-launch-browser for headless)
optikk verify --from 15m   # confirm telemetry is arriving
optikk services list --from 1h
optikk traces search -q "service:checkout status:error" --from 1h
optikk logs search -q "severity_text:ERROR" --from 15m
```

## AI agents & scripting

- `--agent` (or `OPTIKK_AGENT=1`) emits JSON on stdout and JSON errors on stderr.
- `--dry-run` previews mutations; `--fields a,b` projects output; destructive commands require `--yes`.
- `optikk agent schema` prints the full command tree and exit codes (`0` ok · `1` err · `2` usage · `3` auth · `4` net · `5` api · `10` update).
- Run `optikk --help` or `optikk <cmd> --help` for flags. See [llms.txt](llms.txt) and [NOTICE](NOTICE).

## Releases

Tagged `v*.*.*` pushes run tests, Cosign v3 signing, GoReleaser, and update [optikklabs/homebrew-tap](https://github.com/optikklabs/homebrew-tap).
