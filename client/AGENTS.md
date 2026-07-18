# client/AGENTS.md — rules for the Bubble Tea TUI

Layers on top of the root `AGENTS.md`. The rules below apply whenever work happens
inside `client/`. The client may be substantially reworked — that is expected and OK.

## The TUI is the product

The server is a stable backend; the user's experience is decided here. UI quality is
the spec. When a trade-off exists between backend convenience and a cleaner TUI, the
TUI wins.

## Architecture (current — may evolve)

```
client/
├── cmd/main.go                 entry: tea.NewProgram(app.New(), WithAltScreen)
├── internal/
│   ├── app/app.go              top-level Model. routes global msgs + WindowSizeMsg.
│   ├── commands/               one file per tea.Msg constructor (ChangeState, LogIn, ...).
│   ├── config/config.go        reads ~/.config/clit/{clit.jwt,network.conf,styles.conf,clit.conf}
│   ├── logger/logger.go        writes ~/.config/clit/clit.log. no stdout.
│   └── user/userSession.go     global user.UserData (UserID/UserName). phase out if a better
│                               owner appears, do not proliferate new globals.
├── modules/ui/<screen>/        one folder per screen: {model,update,view}.go
│   ├── login/                  ssh-key challenge/response flow
│   ├── inbox/                  bubbles/list of conversations
│   └── chat/                   composes chat_view + input_box
├── styles/default.go           lipgloss Styles. colors from styles.conf.
└── types/                      client types + thin HTTP sub-clients over BaseClient.doRequest
```

## Bubble Tea rules (do not break)

- **Never block in `Update`.** All I/O is a `tea.Cmd` that returns a `*Msg`. Keep the
  existing `internal/commands/<msg>.go` pattern: one file, one msg constructor.
- **`View()` is pure.** No network, no file reads, no allocations beyond rendering.
  If you compute something expensive, cache it on the Model in `Update`.
- **`Update` returns `(Model, tea.Cmd)`** — make the new value, don't mutate in place
  beyond the receiver copy. Bubble Tea takes the returned model as the new truth.
- **One model per screen** in `modules/ui/<screen>/`. Composition (chat → chat_view +
  input_box) is fine; nested models receive the msgs they care about.
- **Global routing stays in `app.go`.** Add new top-level msgs to `internal/commands/`.

## Styling (lipgloss)

- All style lives in `styles/default.go` or a screen-local style var. No inline magic
  colors in `View()`.
- Colors are configurable via `styles.conf` (hex strings). Default theme is restrained:
  one accent + muted text + clean borders. No rainbow.
- Respect `tea.WindowSizeMsg` — never hardcode widths/heights. Account for border
  thickness when sizing child models (see `app.go` for the existing correction).
- Use `lipgloss.Place` for centering, `JoinVertical`/`JoinHorizontal` for layout,
  `Width`/`Height` for sizing. Prefer margin/padding over manual whitespace.

## Nvim-friendly keybindings (keep it consistent across screens)

- Modal where it makes sense: a screen may have an input mode and a normal mode.
- `Esc` exits an input / blurs a field / cancels a prompt.
- `q` quits a view (back to previous screen) when not in an input; `Ctrl+C` quits the app.
- `Enter` activates the focused item / sends a message.
- `/` focuses the filter on list screens; `j`/`k` (and arrows) navigate.
- `Tab` / `Shift+Tab` cycles focus between regions of a screen.
- No mouse-only flows. Mouse support is a bonus, not a requirement.
- Document any new binding in `client/AGENTS.md` "Keybindings" section when you add it.

## Performance feel

- Fast first paint: render something useful on `Init()` before the first network call
  returns (loading states are fine, blank screen is not).
- No flicker: avoid clearing/recreating the whole layout each frame; reuse sub-models.
- Debounce or batch rapid network calls (e.g. filter-as-you-type against the server).

## Known client gaps (tracked here, don't silently "fix")

- SSE stream not consumed — incoming messages never appear. (highest priority next feature)
- `login/doLogIn.go` hardcodes `"test_username"` after login.
- `ChatClient.GetChat` / `InboxClient.GetInbox` panic on network error — replace with a
  user-facing error message before shipping any UX that hits them.
- Contacts UI exists with contacts list, friend requests, and add-friend modal.
- `.env.example` in `client/` is vestigial; config is file-based. Do not reintroduce env loading.

## Keybindings (living list — update as you add)

| Screen | Key | Action |
|--------|-----|--------|
| global | `Ctrl+C` | quit app |
| login  | (auto) | ssh-key challenge flow on launch |
| inbox  | `Enter` | open selected conversation |
| inbox  | `/`     | focus filter (bubbles/list built-in) |
| inbox  | `c`     | open contacts screen |
| contacts | `Tab` | toggle between contacts and friend requests |
| contacts | `Enter` | start chat with contact / accept friend request |
| contacts | `f`     | add friend (paste SSH public key) |
| contacts | `n`     | start new chat with selected contact |
| contacts | `Esc`   | back to inbox |
| chat   | `Enter` | send message |
| chat   | `Esc`   | blur input / back to inbox |