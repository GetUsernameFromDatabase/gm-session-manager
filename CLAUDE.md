# gm-session-manager

A LAN-hosted helper for tabletop RPG game masters and their players. The GM's PC runs a single Go binary; players on the same network join by address or QR code. All data lives on the host in SQLite; app-wide settings live in `DATA_DIR/settings.json` (no migration for a switch).

Out of scope: accounts or email, hosting on the internet, S3, Docker (allowed only as the server install in `deploy/` and the Codespaces devcontainer in `.devcontainer/`), remote play, in-app dice rolling (physical dice only; the one exception is the GM's initiative roll in combat), maps beyond image attachments, device blocklists, offline mode (taking a character home is a file round trip, not offline mode or remote play). Ask before adding any of these.

## Stack

- Go, no CGO, gin; tools (`templ`, `shadcn-templ`) are `tool` deps in `go.mod`.
- SQLite (`modernc.org/sqlite`) through `sqlc`. Views: `templ` + [shadcn-templ](https://shadcn-templ.com/llms.txt) + Tailwind standalone CLI + `htmx` websocket extension. Notes: TipTap collab.
- Builds use the `nomsgpack` tag (gin without its msgpack codec, -6.5 MB): `GOFLAGS` in `Taskfile.yml` and `build-tags` in `.golangci.yml`, so a gin msgpack use fails the lint.
- **No node or npm.** Browser libraries are vendored by `cmd/vendorjs`; everything ships in one binary via `go:embed`.
- HTTPS only, self-signed certificate in `DATA_DIR/tls` (except the player app, `--player`, on loopback and, from phase 3, the one-time phone handoff).
- Layout: [README.md](README.md#project-layout).

## Rules that must not be broken

- **Visibility is enforced on the server.** Never send hidden data to a browser and hide it client-side. Unrevealed entity fields are stripped entirely (keys included). GM and admin queries never return `owner` note blocks; the one exception is the take-home zip the GM downloads for a player (it holds what the player would take home, and the dialog asks the GM to pass it on unopened). The campaign starter file holds only what any player of the campaign sees (its books and entries, no monsters, no player's own homebrew) and is offered to a visitor only while the campaign's open join is on. Permission tables: `internal/perm/CLAUDE.md`.
- **Websocket data is as small as possible:** changed values as JSON, never HTML; wholesale changes send a refetch order (`internal/web/CLAUDE.md`).
- **Commands, not saved sheets.** Clients send small delta commands (`hp -5`, `toggle prone`, one NPC field), never whole-object overwrites: several devices may hold one character or NPC. The server applies each in a transaction and publishes topics. A whole-page editor (images) posts the values it opened with (`was_*`); the server changes only what differs and refuses a value another device changed since. The one exception is accepting a bring-back: the GM reviews a three-way merge of the whole character (`internal/web/home_files.go`).
- **Session tokens:** 32 random bytes; store only the SHA-256 hash; cookie is `HttpOnly`, `SameSite=Lax`, `Secure` (the player app's cookie is `gsm_home`, not Secure: loopback HTTP).
- **Admin:** real `RemoteAddr` is loopback (never trust `X-Forwarded-For`), or login with `ADMIN_USERNAME`/`ADMIN_PASSWORD` from `.env` (refuse to start if missing, except `--player`, which needs none, listens on loopback only and has no admin at all (loopback is not admin there); constant-time compare; never hardcode).
- **Identity:** players have no passwords. One role per device; logging in while holding a session is refused. Logout and kick both delete the `sessions` row. Pending join requests live in memory only. A character may have several devices, each approved separately.
- **Naming:** the `sessions` table is the login/device token; game sessions are `game_sessions` everywhere. Never mix the two.
- **Attachments** are served only through the authorized handler, never as public static files.

## Code conventions

- DRY, a few well-named helpers; match the surrounding naming and comment density (one-line *why* comments).
- A comment that means a declaration names it as a link, so the editor jumps to it. Go, in any comment: `[Name]`, `[Type.Method]`, `[Type.Field]`, `[pkg.Name]` (std too), on the declaring type (`[core.App.Fail]`; a test func only from test files, which alone see it); a doc comment's own first word and plain-English uses stay plain. A block comment over several specs documents the group, so every name in it is a link; a sentence about one spec goes in that spec's own comment inside the block, starting with its name. JS: a comment documenting the declaration right below it (a function, class, helper, or module- or closure-level `const`/`let`/`var`) is a `/** */` block, so hover shows it, with `{@link name}` for other code. A section comment introducing a feature (state, functions and listeners together) and a *why* comment inside a function body stay `//`, above the step they explain.
- Constants for cookie, context, header and event keys. Validate structs with `go-playground/validator` tags.
- Values a SQL CHECK lists are typed in `internal/enum` and wired through sqlc `overrides`; goconst guards other repeated strings. A family of values (one list, map or switch domain, numbers too) is all constants or none.
- Table-driven tests for all permission and visibility logic. Positional test-table rows break when a field is added; add a separate loop instead.
- `task lint` (golangci-lint, `gopls check` on Go files changed against HEAD, then stale Tailwind classes via `tailwindcss canonicalize`) stays clean; `task lint -- --all` after upgrading golangci-lint, gopls or tailwindcss. Formatters always win: keep what `templ fmt` and `golangci-lint fmt` change, even in untouched files. golines wraps Go at 100 columns: put a `//nolint` on its own line above the statement, and wrap a long comment by hand at a clause boundary (`;`, `:`, `,`, sentence end), not by length.
- Never hand-edit `internal/web/components`, `internal/web/utils`, `*_templ.go` or `internal/db/sqlc`.
- Durable lessons go in the nearest folder's `CLAUDE.md`; workflows in a skill; `HANDOFF.md` holds only current state and open items.

## For the executor and every review

- Easy to miss: doc links in new or touched comments (`[pkg.Name]`), validator `oneof` tags, `internal/enum` values, a `normalizeVersion` bump when a compendium parser changes, `DownloadVersion` when a 5etools download changes, route constants instead of literals (`internal/web/CLAUDE.md`).
- Never run the built binary and never touch `data/dev` (the real DB and certificate; `data/test` is the browser-check instance, `data/player` the player app's); `curl` and other network calls are denied.
- Checks after a change: the Commands table below, then `go build ./...`, `go test ./...`, `task lint`, `graphify update .`.

## Game systems

D&D 5e (2024) is the only system, fenced in rather than abstracted:

- **5e:** `internal/dnd5e` (rules), `internal/web/sheet5e_*.go` (wizard, level-up, builder, sources, sheet commands) and the package `internal/web/views/sheet5e` (the sheet, wizard, builder, level-up, sources and compendium (`compendium`, `entry`, `homebrew`) templates, their `_view.go` files and `character_live.go`). It imports `views`, never the reverse; a helper both sides use lives in `views` and is exported only if `sheet5e` uses it. The exceptions in the depguard rule `neutral` are the full list.
- **Neutral:** everything else (combat, sessions, campaigns, notes, entities, images, files, hub, perm, export). It reaches `dnd5e` only through `internal/web/sheet5e.go` and `internal/web/views/sheet5e.go`, plain-typed functions. depguard (`.golangci.yml`, rule `neutral`) fails the lint on any other `dnd5e` import, generated `*_templ.go` included; a new 5e file outside `internal/web/views/sheet5e` must be added to the exceptions of both `neutral` and `compendium`.
- **Compendium rule:** neutral code does not import `internal/compendium` either (depguard rule `compendium`). The files that still import it, listed after the neutral exceptions in that rule, are the visible debt and the source of truth; the list must not grow without reason.
- **A second system** starts as its own `sheet<sys>_*.go` beside `sheet5e`; only then is the shared interface extracted from the two, and the 5e handlers move to a package `internal/web/sheet5e` (not before: neutral combat and home files call 5e helpers, the 5e handlers and tests use `web` internals, and that cycle breaks only through that interface). Existing hooks: `campaigns.system` and `characters.system`; `sheet5e_*.go` hold only 5e code, so each neutral call into them is a point the interface must cover.
- **Largest open question:** `internal/compendium` is 5e-shaped (statblocks, spells, classes; the `compendium_entries.kind` CHECK), and is exempt from the `dnd5e` fence; the `compendium` rule only keeps neutral code from importing it further.

## Commands

Dev commands are tasks in `Taskfile.yml` ([Task](https://taskfile.dev), installed with `go install github.com/go-task/task/v3/cmd/task@latest`; `task --list`). The player-app launchers (`Player app.bat`, `player-app.sh`) are written by `task build:release` into each archive. After cloning: `task setup` (`go run ./cmd/vendorjs`, `go tool shadcn-templ bundle` (both outputs gitignored) and `git config core.hooksPath .githooks`; pre-commit runs `task lint`, and git then ignores `.git/hooks`). After changing sources:

| Change | Command |
| --- | --- |
| migrations, queries | `go generate ./internal/db` (sqlc on PATH) |
| `*.templ`, Tailwind classes, shadcn-templ components (`go tool shadcn-templ add <name>`) | `go generate ./internal/web` |
| Go formatting | `golangci-lint fmt` |
| browser JS versions | `go run ./cmd/vendorjs -check`, edit `cmd/vendorjs/main.go`, `go run ./cmd/vendorjs -update`, commit `cmd/vendorjs/vendor.sum` (a plain run refuses changed files) |

Then `go build ./...`, `go test ./...`, `task lint`, `graphify update .`. Full build: `task build`; release archives: `task build:release` (Linux); release tag: `task release -- <version>`; run: `task run` (`run:player`, `run:test`, `run:test-player`, `seed`, `before`, `run:before`; the watcher loop is `scripts/run.sh`, the modes are the env of those tasks in `Taskfile.yml`).

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

Rules:
- When graphify-out/graph.json exists, run `graphify query "<question>"` before your first grep, search or source-file read for a codebase question, and put this rule in every subagent prompt that explores code. Read raw files only for lines the graph or an earlier read already located. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output. The graph does not cover `.templ` files: grep those.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
- A committed graphify-out/graph.json is rewritten whole on every build, so a large diff to it in a pull request is expected. Do not flag it as churn or suggest skipping the graph rebuild or its hooks.
