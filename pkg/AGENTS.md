# pkg/AGENTS.md — shared, zero-dependency, no I/O

Layers on top of the root `AGENTS.md`. `pkg/` is the wire contract between client and
server. It must stay tiny, pure, and dependency-free.

## What lives here

- `types.go` — every struct that crosses the client↔server wire. Request/Response DTOs only.
- `constants.go` — wire-level constants (e.g. `MsgType`, `MsgPerPage`).
- `utils.go` — pure helpers shared by both sides (e.g. sha256 checksum). No I/O.

## Rules

- **Zero external dependencies.** Stdlib only. This module is the leanest in the repo.
- **No business logic, no I/O, no database, no HTTP.** Pure data + pure functions.
  If you're tempted to add logic here, it belongs in `server/` or `client/`.
- **Change a wire contract here once.** When you edit `types.go`, update both the client
  and server callers in the same change. Do not duplicate the struct on either side.
- **No comments unless explicitly asked.** (Same rule as everywhere — restated because
  DTOs especially tend to attract noisy field comments.)