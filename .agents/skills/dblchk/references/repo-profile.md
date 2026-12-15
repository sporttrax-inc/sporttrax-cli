# Repo Profile: `sporttrax-cli`

Stack: **Go (static binary) + Cobra + MCP server (`internal/mcp`) + Charmbracelet UI (`internal/ui`) + GoReleaser**.

## Stack-Specific Audit Checks

- **MCP Parity (Top Priority)**
  - Every data capability added or changed MUST register/update its sibling MCP tool in `internal/mcp` (clear AI-usable description, input schema, `{data, count, has_more}` verbatim list shape, updated `mcp` command help, and in-memory MCP client harness test).
- **CLI Standards (`gh` / `aws` / `stripe` Reference Set)**
  - Singular noun/verb commands, no colon aliases, no silent no-ops (`cobra.NoArgs` on list commands; reject unsupported flags/args explicitly).
  - Server enums live exclusively in `internal/api/enums.go` — never duplicated inline; enforce filter validation client-side on both CLI and MCP surfaces before making requests.
  - Exit codes are contract: `0` success, `1` error, `2` cancelled (Ctrl-C via `signal.NotifyContext`), `4` auth failure. Errors to stderr only.
  - Programmatic output: `--json` verbatim passthrough, `--csv` (RFC 4180 with header, mutually exclusive with `--json`, formula-injection sanitized), header-less TSV when piped; rendered terminal text sanitized through `internal/ui`.
  - Labels mechanically humanize JSON field names; fields excluded from rendered views are omitted from the typed rendering struct rather than skipped at render time.
- **Security & Networking**
  - All API calls go through `internal/api` `Client.Get` (headers, bounded 429 Retry-After, transient retries, maintenance detection).
  - Preserve **token egress rules**: `SPORTTRAX_API_TOKEN` never sent to arbitrary `--api-url`; HTTPS required except localhost; no embedded secrets; `hosts.json` stays `0600`.
- **Performance, Go Idioms & Generated Files**
  - Clean `context.Context` propagation, closed HTTP bodies/resources, no goroutine leaks, minimal allocations, clear error wrapping (`%w`), `//nolint` always carries an inline reason.
  - If Cobra commands/flags/help changed → regenerate `docs/` with `make docs` (never hand-edit `docs/`).
  - If `go.mod`/`go.sum` changed → regenerate `THIRD_PARTY_NOTICES.md` with `make notices`.

## Verification Commands

Run from the `sporttrax-cli` repo root:

- **Formatting & Vet:**
  `gofmt -l .` (fix with `gofmt -w` on touched files) and `go vet ./...`
- **Tests (with race detector when concurrency is touched):**
  `make test` (or `go test -race ./...`)
- **Linter:**
  `make lint` (`golangci-lint run ./...`)
- **Build:**
  `make build`
- **Generated Artifacts (conditional):**
  `make docs` (if commands/help changed), `make notices` (if `go.mod` changed), `make vuln` (if dependencies changed)
