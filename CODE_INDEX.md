# CODE_INDEX.md — optikk CLI

Index of the `optikk` CLI (`github.com/optikklabs/optikk`, Go 1.26, Cobra). The `optikk` CLI is a pure query and API-client tool. Update this file after any structural change.

## Entry point

- `main.go` — `os.Exit(cmd.Execute())`. All error rendering and exit-code mapping lives in `cmd/execute.go`: prose + hint for humans, a one-line JSON envelope on stderr in agent mode, exit codes from the `internal/clierr` taxonomy (1 internal, 2 usage, 3 auth, 4 network, 5 api). `cmd.SilentExitError` still exits silently with its code (used by `update --check`).

## Agent mode

`--agent` (or `OPTIKK_AGENT=1`) makes every command machine-consumable: JSON documents on stdout (lifecycle commands render typed result structs through `writeResult` in `data_helpers.go`), the stderr error envelope above, and no prompts — non-interactive invocations fail with a usage error naming the missing flags instead of blocking. Agent mode never auto-confirms destructive commands; `--yes` is always required for deletes, member removal, key revocation, and self-update.

Agent-facing assets: `optikk agent schema` (command tree + exit codes + example playbooks), `optikk agent setup` (writes `.claude/skills/optikk/SKILL.md`, `--agents-md` maintains a marked AGENTS.md block, `--print` dumps the guide), repo-root `AGENTS.md` (generated — `make gen`; a test fails if stale) and `llms.txt` (served via optikk.in redirect, like install.sh). Single source: `internal/agentdocs`.

## `cmd/` — one file per command, wired onto a shared `*App` in `root.go`

`App` (in `root.go`) carries resolved config + agent-mode; commands depend on it, not globals.

**Root / wiring**
- `root.go` — `NewRootCmd`, persistent flags, `App.load` (config+env+flags → `App.Cfg`). Resolves the API base **once** per invocation; commands read it via `App.API()`, which returns the reason it is unusable rather than failing in `load` (so `config` can repair a bad context).
- `config.go` — context management (`optikk config init/show/get-contexts/current-context/set-context/use-context/set/unset/delete-context`).

**Account / onboarding** — `signup.go` (also owns the shared non-interactive guard: `allowPrompt`/`stdinIsTerminal`/`signupInput.missingFlags`), `login.go` (device flow; agent mode emits NDJSON approval handoff instead of opening a browser), `auth.go` + `auth_native.go` (login/session, email verification, password lifecycle, device approval), `onboard.go`, `keys.go` (rotation/revocation/OTLP endpoints), `users.go` (invite/list/role/remove), and `verify.go`.

> `auth login` defaults to OAuth 2.0 PKCE loopback (`internal/oauthloopback` on `127.0.0.1:0/callback` → web app `/cli-auth`); `--no-launch-browser` and `--agent` use RFC 8628 device authorization via server-returned `verificationUriComplete` (`/auth/device/code|token|lookup|approve|deny`). `optikk login` is an alias for `optikk auth login`.

**Self-service / status** — `update.go` (verified self-update), `status.go` (API reachability + session + update check), `whoami.go` (session identity; `printSession` is shared with `auth status`), `open.go` (web app), `links.go` (docs/support/feedback, declared as data).

**Native web-parity API surface** — the core files (`traces.go`, `logs.go`, `errors.go`, `metrics.go`, `services.go`, `infra.go`, `llm.go`, `saturation.go`, `dashboards.go`, `monitors.go`) own established commands. Their `*_native.go` companions add the complete web API surface without turning the root files into monoliths. `deployments.go`, `notifications.go`, `dashboard_widgets.go`, `suggestions.go`, and `json_helpers.go` cover cross-cutting or new domains. Complex write/query payloads use validated single-document JSON input; URL parameters go through `url.Values`; all output still goes through the shared agent-aware writer.

**Tests** — command behavior tests plus `web_parity_test.go`, which asserts parity command registration and `--yes` safeguards.

## `internal/` — packages (single responsibility)

- `config` — load/merge config file + `OPTIKK_*` env + flags.
- `endpoint` — the hosted service URLs (`APIURL`/`AppURL`/`SiteURL`/`DocsURL`) and `Resolve` (flag/env → context → default). **HTTPS-only: plaintext URLs are rejected, not downgraded.** `DocsURL` is a separate host — `optikk.in/docs` does not exist.
- `httpx` — the one place transport security is stated: TLS 1.2+, system roots, verification never disabled. Used by every outbound call.
- `selfupdate` — resolves, verifies, and installs releases. `release.go` (GitHub API + semver), `verify.go` (checksum over archive; fails closed), `install.go` (extract + atomic same-dir rename). **Trust model:** TLS authenticates the download (assets are GitHub's); the checksum only catches corruption, since the manifest shares the archive's origin. Releases are deliberately unsigned — see the `release.go` package doc for the reasoning and for where signing would slot in.
- `browser` — opens URLs (best-effort, non-fatal).
- `apiclient` — CLI PKCE/device/refresh/revoke/signup/onboarding client + single token store (`~/.optikk/config.json`, `0600` atomic writes; `SaveSession`/`LoadSession`/`ClearSession`/`EnsureAccessToken`/`DecodeJWTClaims`, plus `SetContextValue`/`UnsetContextValue`/`DeleteContext`/`CurrentContextName`). `Ping` hits the query service's root `/health` (outside the `/api` surface). `SignupRequest` carries `accepted_terms` (server requires it); `signup.go` confirms Terms/Privacy consent interactively or via `--accept-terms`.
- `queryclient` — typed query-API client, one file per domain (traces/logs/errors/metrics/services/infra/llm/saturation/dashboards/monitors/ingestion + `client.go`).
- `clierr` — leaf package: the error taxonomy (Kind → exit code), the agent-mode JSON envelope (`RenderJSON`), and the shared classifiers `FromAPI` (401/403 → Auth with re-login hint, else API with the server's `error.code`) and `Unreachable` (transport failure → Network with a config-check hint). Both API clients classify at the source, so every command inherits the taxonomy.
- `agentdocs` — the single source for agent guidance: `guide.md.tmpl` renders the skill file, the AGENTS.md section (`UpsertAgentsSection`, marker-idempotent), and the checked-in repo `AGENTS.md` (`gen/`, run via `make gen`); `Examples()`/`ExitCodes()` also feed `agent schema` so docs and schema cannot drift.
- `output` — table/json/yaml writer; `clitime` — `--from/--to` range parsing; `dsl` — query DSL.

## Releases

Tagging `v*` runs `.github/workflows/release.yml` → goreleaser. Nothing else triggers CI: pushing to `main` runs no workflow. Releases are unsigned; `optikk update` and `install.sh` both rely on HTTPS for authenticity and the checksum for integrity. Asset names are duplicated across `.goreleaser.yaml`, `install.sh`, and `selfupdate/release.go` — change them together.

`install.sh` has no staging: `optikk.in/install.sh` redirects to `raw.githubusercontent.com/.../main/install.sh`, so a push to `main` ships it to users immediately. The same applies to `llms.txt` and `AGENTS.md` once the optikk.in redirects for `/llms.txt` and `/agents.md` land (marketing repo).

## Other

- `Makefile` (`make build`, `make gen`), `scripts/` (`gen-release-key.sh` — the key ceremony), `install.sh`, `llms.txt` (agent discovery entry point), `AGENTS.md` (generated agent guide — edit `internal/agentdocs/guide.md.tmpl`, then `make gen`), `NOTICE`, `README.md`.
