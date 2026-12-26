# AGENTS.md — Labview

Instructions for AI agents and humans working in this repository. This file projects the [lab4t-framework STANDARD](https://github.com/lindblombr/lab4t-framework) onto Labview; where they disagree, the standard wins.

## What this project is

Labview is a read-only home-lab network inventory with a card UI, directed dependency graph, persistent backend, and periodic discovery. See `SPEC.md` for the normative requirements.

## The rules (from the framework standard)

1. **Spec first.** Material behavior, architecture, or requirement changes update `SPEC.md` in the same change set. Code that contradicts the SPEC is a bug.
2. **Issue-driven.** Work starts with a GitHub issue describing the problem, approach, and acceptance criteria. Branches reference the issue; PRs close it with `Closes #<n>`.
3. **Humans merge.** Prepare branches and PR content and stop at *ready for review*. Never self-merge without explicit approval.
4. **Verify before claiming done.** Run the test gates below and report real output, not expected results.
5. **Product-facing changes complete the loop:** update the product page and releases page with grounded claims, then distribution if the build shape changed, then deploy only after showing exact commands and receiving explicit confirmation.
6. **Push to origin is the final step** after verification: confirm remote reachability, fast-forward or surface divergence, and check that no sensitive material is in the history.
7. **Live systems are read-only until approved.** Show the exact planned action and obtain prior approval for any state change. Live discovery also requires approved targets and commands.
8. **Secrets never ride along.** Never commit, echo, or write secrets to files. Never commit session or agent artifacts.

## Project-specific commands

Requires Go 1.27.5 or newer. PostgreSQL integration tests start a disposable embedded PostgreSQL instance; the first run may download its binaries.

```bash
# Build:
go build ./cmd/labview

# Test gates (run all before claiming done):
go test -count=1 ./...

# Lint/format:
gofmt -w cmd/labview/*.go internal/domain/*.go internal/persistence/*.go
go vet ./...

# Run locally:
go run ./cmd/labview /path/to/labview.db
```

## Selected stack

- Backend: Go, with SQLite for simple use cases and testing and PostgreSQL for larger deployments.
- UI: React + TypeScript.
- Deployment: containerized.

## Repo map

| Path | What's there |
|---|---|
| `SPEC.md` | Normative specification, requirements, milestones, decisions, and open questions |
| `AGENTS.md` | This agent instruction file |
| `cmd/labview/` | Go CLI entrypoint for migrations and entity inspection |
| `internal/domain/` | Domain models and MAC normalization |
| `internal/persistence/` | Versioned SQLite/PostgreSQL store and repositories |
| `ui/` | Planned React + TypeScript browser UI; not implemented |
| `site/` | Planned product page and releases page; not implemented |

## Known pitfalls

- “Read-only” applies to discovered network systems. Labview's own metadata database is writable; do not confuse the two.
- Test persistence on both SQLite and PostgreSQL; do not assume engine-specific SQL is portable.
- Known entities use normalized MAC address as identity. Hold MAC-less responders as pending observations until a MAC is known; never assign a temporary IP-based or placeholder-MAC identity.
- After five failed service retries, record the `down`/`unverified` transition timestamp. That timestamp starts a one-week window; any successful clearing during the window terminates it. If the state is not cleared and the week elapses, remove the service.
- Agent-supplied enrichment metadata is separate from user-managed metadata and requires review before overwriting user fields.
- No live scan or deploy without showing exact commands/targets and receiving approval.

## Distribution

None yet. Build from source only; no binaries are distributed. A Homebrew formula or other distribution channel may be added later when the build shape is real and confirmed.
