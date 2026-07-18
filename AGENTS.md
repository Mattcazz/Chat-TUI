# AGENTS.md — Chat-TUI (a.k.a. "CLIt")

This file is automatically loaded by opencode on every session from the repo root.
Per-module `AGENTS.md` files (in `client/`, `server/`, `pkg/`) layer additional rules
on top of this one when work happens inside those folders.

---

## Mission

A terminal-native chat application that feels **lightweight, super fast, and not bloated**.
This is the prime directive. Every design decision is judged against these three words.
When in conflict with any other guideline below, "lightweight, fast, not bloated" wins.

## Design principles (do not violate)

1. **Simplicity over cleverness.** Least code, least complexity, easiest to understand.
   If a feature can be expressed in 30 lines instead of 90 by dropping an abstraction,
   drop the abstraction. The objective is to make it as human readable as possible.
2. **Prefer the standard library.** Add external dependencies only when clearly justified
   and when they keep the binary lean. (See "Dependency policy" below.)
3. **No comments unless explicitly asked.** Code should explain itself through naming
   and structure. Comments are debt.
4. **No premature abstraction.** One concrete implementation is fine until a second one
   actually arrives. Don't pre-build interfaces nobody needs.
5. **Nvim-friendly TUI.** Keyboard-driven, predictable, modal where it makes sense,
   no mouse-only flows, no hidden keybindings.
6. **High-end TUI feel** (claudecode / opencode class): clean borders, restrained color,
   fast first paint, no flicker, consistent spacing, no visual noise.
7. **Never commit unless the user explicitly asks.** Stage nothing, push nothing, open
   no PRs on your own initiative.
8. Do not delete data from the database unless permission is given (can't migrate down without permission).

## Dependency policy (pragmatic)

- Default to stdlib.
- Existing deps are trusted: `bubbletea` / `lipgloss` / `bubbles` (client),
  `chi/v5` / `pq` / `golang-migrate` / `godotenv` / `golang-jwt` / `x/crypto` (server),
  zero deps in `pkg`.
- A new dependency is acceptable when it clearly serves the UX or removes meaningful
  custom code, AND keeps the binary lean. State the justification in the PR / message.
- Reject any dep that pulls in a large transitive tree for marginal benefit.

## Architecture

Four independent Go modules linked by `replace` directives (NOT a go workspace):

```
Chat-TUI/
├── pkg/        shared DTOs + pure helpers. zero external deps. no I/O, no business logic.
├── client/     Bubble Tea TUI. may be substantially reworked (see client/AGENTS.md).
├── server/     HTTP/JSON + SSE API over PostgreSQL. stable; evolve carefully.
└── mockClient/ standalone `go run` test programs. no go.mod. ignore unless debugging.
```

- `client/go.mod` and `server/go.mod` both `replace github.com/Mattcazz/Chat-TUI/pkg => ../pkg`.
- Transport: HTTP/1.1 + JSON for everything; SSE stream at `/conversations/{id}/stream`
  for real-time messages. SSE currently writes raw JSON, NOT true `data:` frames — flag
  this if touching the stream.
- Auth: SSH-key challenge/response (nonce signed with private key) → HS256 JWT
  (7-day expiry), stored at `~/.config/clit/clit.jwt`, sent as raw `Authorization` header.
- Server DB: PostgreSQL 15. Migrations under `server/cmd/migrate/migrations/`.
- Shared cross-wire structs live ONLY in `pkg/types.go`. Change a wire contract here once.

## Build / test / lint commands

Always run the relevant ones before declaring a task done. If you discover a canonical
command not listed here, add it to this section.

| Task                 | Command                          | Where  |
|----------------------|----------------------------------|--------|
| Run client           | `make run`                       | client/|
| Build client         | `make`                           | client/|
| go mod tidy client   | `make update`                    | client/|
| Run server (api)     | `make run`                       | server/|
| Run migrations up    | `make migrate-up`                | server/|
| Run migrations down  | `make migrate-down`              | server/|
| Server tests         | `make test`                      | server/|
| Server verbose tests | `make test-v`                    | server/|
| Lint (all modules)   | `golangci-lint run`              | root   |
| Build everything     | (no root Makefile yet)           | —      |

There is currently no root Makefile and no lint config. `.golangci.yml` at the repo root
is intended (see that file). Add a root `Makefile` only if it removes repeated typing.

## Current state snapshot (what's done vs not)

DONE / working:

- Server: user/auth (login/register/inbox/delete/contacts CRUD with accept/block),
  chat (get-or-create DM, fetch history, post message, SSE broker), file chunked
  upload/download. Tests via hand-rolled mocks (`mocks_test.go`).
- Client: SSH-key login flow, inbox list (bubbles/list with fuzzy filter), a basic
  chat view + input box, config files at `~/.config/clit/`.

STUBBED / known gaps (don't "fix" these silently — they're tracked here):

- **Client does not consume the SSE stream.** Messages sent from the other party never
  appear in the TUI. Real-time is the next major feature.
- **`login/doLogIn.go` hardcodes `"test_username"`** as the logged-in username. The
  server does not return the username on login; fetch it explicitly or derive from
  inbox payload (currently relies on the latter via `user.UserData`).
- **`chat/handler.go` DELETE conversation handler body is empty.**
- **Client `.env.example` (`SERVER_HOST/PORT`) is vestigial** — config is file-based
  via `~/.config/clit/network.conf`. Don't reintroduce env loading by mistake.
- **`/conversations/{id}/stream`** writes raw JSON without SSE `data:` framing.
- **Client panics on network error** in `ChatClient.GetChat` / `InboxClient.GetInbox`.
  Replace panic with a user-facing error msg before shipping any UX work there.

## Conventions observed (keep them)

- Server feature folders: `server/resources/<domain>/{types,storage,service,handler}.go`
  - `<domain>_test.go` and `mocks_test.go`. Handler exposes `NewHandler(s)` and
  `RegisterRoutes(r *chi.Mux)`. Stores take `*sql.DB`, have `WithTx(*sql.Tx)` for tx-bound copy.
- Wiring lives in `server/cmd/api/api.go`. Broker is constructed once and injected.
- Client bubbletea: one model per screen in `client/modules/ui/<screen>/{model,update,view}.go`.
  Async I/O is a `tea.Cmd` returning a `*Msg` in `client/internal/commands/` (one file per msg).
- Top-level model `client/internal/app/app.go` routes global msgs and `tea.WindowSizeMsg`.
- Styling via `client/styles/default.go` (lipgloss). Colors configurable in `styles.conf`.
- Logging: `client/internal/logger` writes `~/.config/clit/clit.log`. No stdout noise.

## Working in this repo (opencode guidance)

- Read the relevant per-module `AGENTS.md` before editing (opencode does this automatically).
- Don't reformat files you don't touch. Don't reorder imports in untouched files.
- When you finish a change: build the affected module, run its tests, run `golangci-lint run`
  on the changed module. Report what you ran and the result.
- When you change a wire contract: change `pkg/types.go` once, update both client and server
  callers in the same change.
- Keep `git status` clean of unrelated churn. Stage only what the task required.

