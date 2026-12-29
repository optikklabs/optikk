# optikk

CLI for [Optikk](https://optikk.in) — query traces, logs, metrics, errors, infra, and LLM telemetry over gRPC/Protobuf (TLS 1.3) from your terminal or AI coding agent.

## v2.0.0 — gRPC-only transport

`optikk v2.0.0` communicates exclusively over gRPC/Protobuf with TLS 1.3 (`grpc.optikk.in:443`) and contains zero direct `net/http` imports.

- **Breaking flag/config changes:** `--api-url` / `OPTIKK_API_URL` / `api_url` are replaced by `--grpc-addr` / `OPTIKK_GRPC_ADDR` / `grpc_addr` (default `grpc.optikk.in:443`, accepts `host:port` or `grpcs://host:port`; plaintext schemes are rejected).
- **Live streaming:** `optikk logs tail`, `optikk traces tail`, and `optikk monitors watch`.
- **Auth:** RFC 8628 device authorization via gRPC (`AuthService.StartDeviceAuth` + `WatchDeviceAuth` stream).
- **Upgrades:** `optikk update` checks `MetaService.GetLatestCLIVersion` over gRPC and prints package-manager upgrade commands (`brew`, `install.sh`, `go install`).
- **Dashboards & monitors:** Dashboard updates use `FieldMask`; pass `--favorite=false`, `--tags=` or `--description=` to clear fields. List responses include `results` and `pageInfo`.

## Install

```sh
# Homebrew (macOS & Linux, includes shell completions)
brew tap optikklabs/tap
brew install optikklabs/tap/optikk

# curl (SHA-256 + keyless Cosign v3 verification)
curl -fsSL https://optikk.in/install.sh | sh

# Go 1.26+
go install github.com/optikklabs/optikk/v2@latest
```

Upgrade: `brew upgrade optikklabs/tap/optikk` or re-run `install.sh`. Run `optikk update --check` in CI (exits `10` when a newer version is available).

## Quick start

```sh
optikk signup              # create account, print API key + OTLP settings
optikk auth login          # device auth flow over gRPC (add --no-launch-browser for headless)
optikk verify --from 15m   # confirm telemetry is arriving
optikk services list --from 1h
optikk traces search -q "service:checkout status:error" --from 1h
optikk logs tail -q "severity_text:ERROR"
optikk monitors watch
```

## AI agents & scripting

- `--agent` (or `OPTIKK_AGENT=1`) emits JSON on stdout (NDJSON for streaming commands) and JSON errors on stderr.
- `--dry-run` previews mutations (`{dry_run, rpc, request}`); `--fields a,b` projects output; destructive commands require `--yes`.
- `optikk agent schema` prints the full command tree and exit codes (`0` ok · `1` err · `2` usage · `3` auth · `4` net · `5` api · `10` update).
- Run `optikk --help` or `optikk <cmd> --help` for flags. See [llms.txt](llms.txt) and [NOTICE](NOTICE).

## Releases

Tagged `v*.*.*` pushes run tests, Cosign v3 signing, GoReleaser, and update [optikklabs/homebrew-tap](https://github.com/optikklabs/homebrew-tap).
