# server/AGENTS.md — rules for the HTTP/JSON + SSE API

Layers on top of the root `AGENTS.md`. The server is stable and the part we're happiest
with — evolve carefully, prefer additive changes, don't reformat files you don't touch.

## Architecture (stable)

```
server/
├── cmd/
│   ├── api/{main.go,api.go}        entry point + chi router wiring + DI
│   ├── migrate/{main.go,migrations/*.sql}  golang-migrate up/down
│   └── signature/main.go           dev helper: sign a nonce with an ssh key
├── db/{db.go,connectDb.go,txManager.go}  *sql.DB + TxManager (Begin/Commit/Rollback)
├── resources/<domain>/
│   ├── types.go        domain structs + <Domain>Repository interface
│   ├── storage.go     concrete *Store implementing the interface. WithTx(*sql.Tx) for tx-bound copy.
│   ├── service.go     Service struct: repos + TxManager, business logic, returns pkg DTOs
│   ├── handler.go     Handler: NewHandler(s), RegisterRoutes(r *chi.Mux), one method per endpoint
│   ├── <domain>_test.go
│   └── mocks_test.go  hand-rolled function-field mocks (no mockgen)
├── resources/middleware/{jwt.go,ssh.go}   JWT (HS256) + SSH signature verification
└── utils/utils.go     WriteJSON / WriteJSONError / WriteJsonMsg / RandomString / ctx keys
```

## How to add an endpoint (the recipe)

1. Add the request/response DTO to `pkg/types.go` (cross-wire contract — change once here).
2. Add the SQL to the existing `<Domain>Store` in `storage.go`; extend the interface in `types.go`
   only if a second implementer exists (it usually doesn't — see "no premature abstraction").
3. Add the business logic to `service.go`, returning `pkg.*` DTOs (never internal types).
4. Add the handler method in `handler.go`; register the route in `RegisterRoutes`.
5. Tests: add to `<domain>_test.go`; mock the repos in `mocks_test.go` (function-field style).
6. Build (`make run` dry check), run `make test`, run `golangci-lint run` from root.

## Wiring

- All wiring lives in `cmd/api/api.go`. Construct stores → service → handler → RegisterRoutes.
- The `chat.Broker` is constructed once and injected into `chat.Service` AND `chat.Handler`.
  Reuse the same broker; do not create a second one.
- `file.Service` is constructed with `conversationService` as a `chat.MessagePublisher` —
  this is the one intentional cross-domain dependency. Don't add more without a real reason.
- The chi `middleware.Timeout` is intentionally commented out (would kill SSE). If you add
  timeouts, scope them to non-streaming routes only.

## SSE reality check

`/conversations/{id}/stream` currently writes raw JSON objects (via `utils.WriteJSON`),
NOT true SSE `data:` frames. The client does not yet consume it. If you touch the stream,
either fix the framing to `data: <json>\n\n` (preferred, standard) OR keep raw JSON and
document the deviation loudly. Don't leave it half-and-half.

## Tests

- `make test` runs `go test ./... -race` (filtered to ok/FAIL lines).
- `make test-v` for verbose.
- Mocks are hand-rolled in `mocks_test.go`. `testify` is available (assert/require).
  Don't introduce a mock generator dep — the function-field style is enough.

## Server-side known gaps

- `chat/handler.go` DELETE conversation handler body is empty (intentional stub).
- `cmd/api/main.go` hardcodes `:8080` ("momentary"). Make it env/config driven when touched.
- `msg_type` enum in DB supports `image`; `pkg.MsgType` only declares `text`/`file`. Align
  if/when image support is actually built — don't pre-declare it in `pkg`.