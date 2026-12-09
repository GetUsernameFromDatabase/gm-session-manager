<!-- omit in toc -->
# gm-session-manager

A LAN host for a tabletop RPG table. The GM's PC runs one binary; players
join from phones on the same network by address or QR code. All data stays
on the host in SQLite. GMs manage campaigns, combat, NPCs and the
compendium; players manage their characters; everyone shares real-time
collaborative notes.

[![Open in GitHub Codespaces](https://github.com/codespaces/badge.svg)](https://codespaces.new/GetUsernameFromDatabase/gm-session-manager?quickstart=1)

Opens the GM tab, and offers a Player tab, with a sample campaign.

<details>
<summary>Using the Codespace</summary>

- Open the tabs from the Ports panel (globe icon next to the port), if the browser does not open
  them on its own.
- The GM tab (port 8443) is the app as the GM, with a sample campaign.
- The Player tab (port 8444) is the same app as a player on the network sees it.
- Keep both ports private: a public player port would be remote play.
- The player app (a character taken home) starts on demand: `task run:player` in the terminal opens
  port 8042. Download a take-home file in the GM tab, open it in the player app, then bring it back
  in the GM tab. The phone handoff needs a shared network, so it does not work in a Codespace.

</details>

<!-- omit in toc -->
## Contents

- [Quick start (from a release)](#quick-start-from-a-release)
  - [First visit on each device](#first-visit-on-each-device)
  - [Windows firewall](#windows-firewall)
  - [Other systems](#other-systems)
  - [Player app](#player-app)
  - [GM on another device](#gm-on-another-device)
- [Configuration](#configuration)
- [Compendium (2024 SRD)](#compendium-2024-srd)
- [Development](#development)
  - [Prerequisites](#prerequisites)
  - [Run from source](#run-from-source)
  - [Project layout](#project-layout)
  - [Game systems](#game-systems)
  - [After changing sources](#after-changing-sources)
  - [Knowledge graph (graphify)](#knowledge-graph-graphify)
- [Releasing on GitHub](#releasing-on-github)
  - [Each release](#each-release)
  - [Manual fallback](#manual-fallback)

## Quick start (from a release)

1. Download the archive for your system from the
   [Releases](../../releases) page and unpack it into its own folder.
2. Copy `.env.example` to `.env` in that folder and set `ADMIN_USERNAME`
   and `ADMIN_PASSWORD` (the server refuses to start without them).
3. Run `gm-session-manager` (`gm-session-manager.exe` on Windows) from that
   folder. `.env` and `data/` are looked up in the current directory.
4. Open `https://localhost:8080` on the host PC. Localhost is always the GM.
   The page shows the join address and a QR code for players.

To run on an always-on Debian server in Docker instead, see [deploy/README.md](deploy/README.md).

### First visit on each device

Each browser shows a certificate warning once per certificate: choose
"Advanced" and continue.

<details>
<summary>Renewal and fingerprint</summary>

The host uses a self-signed certificate (in `DATA_DIR/tls`, renewed when a
network address changes or it nears expiry). The GM page shows the
certificate's SHA-256 fingerprint if you want to compare it with what the
browser shows.

</details>

### Windows firewall

The first time the host listens, Windows asks whether to allow
`gm-session-manager.exe` on networks. Allow **Private networks** (your home
Wi-Fi).

<details>
<summary>If you dismissed the prompt</summary>

Players cannot connect: open
"Windows Defender Firewall → Allow an app through firewall" and tick
Private for gm-session-manager, or run once as administrator:

```bat
netsh advfirewall firewall add rule name="gm-session-manager" dir=in action=allow protocol=TCP localport=8080 profile=private
```

`go run` builds a new temporary executable each time, so Windows may ask
again; a built binary keeps its permission.

</details>

### Other systems

Releases ship for Windows and Linux on x86-64. On macOS or ARM, build from
source (see [Development](#development)): `task build` builds for the
machine it runs on.

### Player app

`gm-session-manager --player` runs the player app for one person. The
archive ships `Player app.bat` (Windows) or `player-app.sh` (Linux) to start it
with a double-click.

<details>
<summary>Flags and limits</summary>

It listens on `127.0.0.1` only over plain HTTP, needs no login, reads no `.env`
(only the flags `--port`, default 8042, `--data`, default `data-player/`, and
`--no-browser`, none valid without `--player`) and opens the browser itself
unless given `--no-browser`.

</details>

### GM on another device

Log in at `/admin/login` with the `.env` credentials. A device holds one
role: to switch between player and GM, log out and log in again.

## Configuration

Settings come from `.env` in the working directory; real environment
variables override it.

| Variable | Default | Notes |
| --- | --- | --- |
| `ADMIN_USERNAME` | — | required |
| `ADMIN_PASSWORD` | — | required |
| `PORT` | `8080` | HTTPS port |
| `DATA_DIR` | `data` | everything the app stores |

Back up `DATA_DIR` to keep your campaigns; stop the server first, or copy the
`-wal` and `-shm` files with the database.

<details>
<summary>What <code>DATA_DIR</code> holds</summary>

`DATA_DIR` holds the database (`gm-session-manager.db`), the certificate
(`tls/`), uploaded files (`attachments/`) and compendium sources
(`compendium/`), and unfinished image CSV imports (`imports/`, kept 3 days
so a restart does not lose them).

The server also hands out the files in `DATA_DIR/downloads/` to the GM and
players (`/downloads/<name>`). The update job runs `task build:release` and
copies `dist/*` there (the release build needs [Task](https://taskfile.dev) and `zip`, on Debian too).

App-wide settings changed in the app (not per campaign) are kept in `DATA_DIR/settings.json`.

</details>

## Compendium (2024 SRD)

While the compendium is empty, the GM's Browse tab offers a few starting sets
to import in one click. Homebrew is written in the Compendium page and is
shared by all campaigns.

<details>
<summary>2024 SRD (Open5e)</summary>

The importer reads data folders from `DATA_DIR/compendium/<source>/`. For
the 2024 SRD, download the JSON files of
[open5e-api `data/v2/wizards-of-the-coast/srd-2024`](https://github.com/open5e/open5e-api/tree/staging/data/v2/wizards-of-the-coast/srd-2024)
into `data/compendium/srd-2024/`. They are imported at start-up and from the
Compendium page ("Import now"); unchanged folders are skipped. The SRD 5.2
is licensed CC-BY-4.0 and every entry shows its attribution.

</details>

<details>
<summary>5etools books</summary>

The GM can also fill the compendium from the 5etools data: the Import >
5etools tab lists the books (core, supplements, adventures, Unearthed Arcana,
third party), downloads the checked ones from the 5etools GitHub mirror into
`DATA_DIR/compendium/5etools-<id>/` (that folder is the cache) and imports
them; "Remove" deletes a book and its entries. Where several sources hold the
same entry, the Source priority list beside the import tabs decides which copy
is shown and linked; the others are listed as "Also in" on the entry page.
Each source in that list shows how many of its entries are shown among the
sources the campaign allows; one that shares entries with another source links
to them, and each opens every copy side by side.
This content is for private use at your own table and is not redistributed
with the app.

</details>

## Development

Architecture, rules and conventions: [CLAUDE.md](CLAUDE.md).

### Prerequisites

[Go](https://go.dev/dl/) at the version in `go.mod` and
[Task](https://taskfile.dev/docs/installation#build-from-source); run
`task setup` once after cloning.

<details>
<summary>What each tool is for</summary>

- [Go](https://go.dev/dl/) at the version in `go.mod`. That is all you need
  to build and run: generated code and built assets are committed, except the
  browser libraries and the component script bundle: run
  `go run ./cmd/vendorjs` and `go tool shadcn-templ bundle` once after cloning.
- [Task](https://taskfile.dev/docs/installation#build-from-source) for the dev
  commands (`go install github.com/go-task/task/v3/cmd/task@latest`).
  `task setup` runs the two commands above and sets
  `git config core.hooksPath .githooks`, so every commit is linted
  (`.githooks/pre-commit` runs `task lint`, which needs the tools below).
- Only for changing sources:
  - [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html) on PATH
    (migrations and queries),
  - the [Tailwind standalone CLI](https://tailwindcss.com/blog/standalone-cli)
    on PATH as `tailwindcss` (templates and classes),
  - [golangci-lint](https://golangci-lint.run/welcome/install/),
  - [gopls](https://go.dev/gopls/) on PATH (`go install golang.org/x/tools/gopls@latest`;
    VS Code's Go extension installs it).
  - `templ` and `shadcn-templ` are Go tool dependencies (`go tool …`), no
    install needed.
- No node or npm. Browser libraries are vendored by `cmd/vendorjs`.

</details>

### Run from source

```sh
cp .env.example .env    # then set ADMIN_USERNAME and ADMIN_PASSWORD
task run                # or: go run ./cmd/gm-session-manager
```

`task run` rebuilds and restarts when sources change (a failed build keeps the
old server). A changed migration pauses reloading until `touch build/restart`;
`touch build/stop` quits. `task --list` lists the other tasks (`run:player`,
`run:test`, `seed`, `before`, `run:before`, `lint`, `build`, `release`).

<details>
<summary>In a Codespace</summary>

The Codespace starts a prebuilt server that does not watch the code, to save the 2-core machine's
compute. After editing code, run `task run:test`: it stops that server, rebuilds and serves the
GM tab again. It does not watch either, so run it again after each change, or use
`WATCH=1 task run:test` to rebuild and restart on every save (compute you opt into). A rebuild takes
about 2 minutes on the 2-core machine; the old server keeps serving until the new one is up.

</details>

### Project layout

One Go module: the binaries are in `cmd/`, every package in `internal/`.

<details>
<summary>Folder map</summary>

```md
cmd/gm-session-manager/   main: config, DB, hub, HTTPS server
cmd/vendorjs/             downloads pinned browser JS into internal/web/assets/vendor
Taskfile.yml              dev, lint, build and release tasks (task --list); the run modes are env there
deploy/                   the Debian server install: Docker, backup and update scripts, systemd timer (deploy/README.md)
scripts/                  the longer tasks (run loop, fmt, lint, build, release tag), run in Task's shell
internal/                 every package below; not importable outside this module
  config/                 .env loading and fail-fast validation
  enum/                   typed values of every SQL CHECK list (wired through sqlc overrides)
  db/                     migrations/, queries/ (sqlc input), sqlc/ (generated), Open, Migrate, Store.InTx
  auth/                   session tokens, cookie, middleware, admin and loopback checks
  perm/                   every permission and visibility rule (characters, combatants, note blocks, entities)
  hub/                    websocket hub: (epoch, seq) events, catch-up ring, live-view patches, pending join requests
  dnd5e/                  5e sheet, commands (Parse/Apply), slots, level-up
  compendium/             importers (Open5e, 5etools, AideDD, Wikidot, web pages), search, homebrew
  export/                 campaign zip (notes as Markdown, characters as JSON)
  join/                   LAN addresses, TLS certificate, HTTP→HTTPS redirect on the same port, QR code
  web/                    router, *_handlers.go, render.go (view models), live.go (live views, /live); sheet5e*.go is 5e
  web/core/               App (deps, hub) and the request/response helpers every handler uses; no game feature
  web/views/              neutral templ pages and components; live.go holds live-view keys and binds; sheet5e.go is the door to 5e
  web/views/sheet5e/      the 5e views (sheet, wizard, builder, level-up, sources, compendium); imports views, never the reverse
  web/components/, utils/ shadcn-templ CLI output: never edit by hand
  web/assets/             js/ (app.js, live.js, notes.js, fields.js, wikilink.js), css/ (globals.css → output.css), vendor/
data/                     local instances, not code: dev (task run), test (browser checks), player (task run:player)
```

</details>

### Game systems

D&D 5e (2024) is the only system; the fence that keeps it in its own files is in [CLAUDE.md](CLAUDE.md#game-systems).

<details>
<summary>Plan for a second system</summary>

- **A second system** starts as its own `sheet<sys>_*.go` beside `sheet5e`; only then is the shared interface extracted from the two, and the 5e handlers move to a package `internal/web/sheet5e` (not before: neutral combat and home files call 5e helpers, the 5e handlers and tests use `web` internals, and that cycle breaks only through that interface). Existing hooks: `campaigns.system` and `characters.system`; `sheet5e_*.go` hold only 5e code, so each neutral call into them is a point the interface must cover.
- **Largest open question:** `internal/compendium` is 5e-shaped (statblocks, spells, classes; the `compendium_entries.kind` CHECK), and is exempt from the `dnd5e` fence; the `compendium` rule only keeps neutral code from importing it further.

</details>

### After changing sources

Regenerate with the commands in [CLAUDE.md → Commands](CLAUDE.md#commands), then
run `go build ./...`, `go test ./...` and `task lint`.

To check the importer against a real data download (the path must be absolute:
`go test` runs in the package folder, and a relative path passes with nothing imported):

```sh
GSM_COMPENDIUM_DIR="$(pwd)/data/dev/compendium" go test ./internal/compendium -run TestRealSource -v
```

### Knowledge graph (graphify)

Claude Code uses [graphify](https://github.com/Graphify-Labs/graphify) to
query the codebase (see `CLAUDE.md`). The graph is committed
(`graphify-out/graph.json`, `GRAPH_REPORT.md`, `graph.html`); the rest of
`graphify-out/` is a local cache. Optional; not needed to build or run.

<details>
<summary>Install and update</summary>

1. Install [uv](https://docs.astral.sh/uv/), then graphify at the version in
   `.claude/skills/graphify/.graphify_version`:

   ```sh
   uv tool install graphifyy==<version>   # e.g. graphifyy==0.9.95
   ```

2. After changing code, refresh the graph and commit it with your change
   (AST only, no API cost):

   ```sh
   graphify update .
   ```

3. For a full rebuild (including the Markdown docs), run `/graphify .` in
   Claude Code.

To update graphify:

1. Upgrade the tool: `uv tool upgrade graphifyy`.
2. Refresh the project's skill, `CLAUDE.md` section and hooks:

   ```sh
   graphify claude install --project
   ```

3. Review `git diff`: it rewrites `.claude/skills/graphify/` (including
   `.graphify_version`), the `## graphify` section of `CLAUDE.md` and the
   hooks in `.claude/settings.json`. A locally edited `SKILL.md` is kept as
   `SKILL.md.bak`; delete it once reviewed.
4. Rebuild the graph with the new version (`graphify update .`) and commit
   everything together.

</details>

See the [graphify README](https://github.com/Graphify-Labs/graphify) for
everything else (queries, hooks, exports).

## Releasing on GitHub

`task release -- <version>` tags and pushes; the tag's CI run builds the
archives and publishes the release.

<details>
<summary>How the build works</summary>

The `build` and `build:release` tasks in `Taskfile.yml` are the one build process, for you and CI. They fetch the vendored
JS, build the shadcn-templ script bundle (both are gitignored), run
`task lint` (`build` only) and the tests and stamp the version
(`git describe`, or `$VERSION`) into the binary:

```sh
task build           # this machine → dist/gm-session-manager[.exe]
task build:release   # every target → dist/ archives + SHA256SUMS (Linux; needs zip)
```

Pushing a `v*` tag runs `.github/workflows/release.yml`: it runs
`golangci-lint`, then `task build:release` (Windows and Linux x86-64 binaries,
no CGO, so every target builds from one runner, each packed with
`README.md`, `.env.example` and a player-app launcher), and publishes a GitHub release with
generated notes. `.env` and `data/` are git-ignored and never shipped.

</details>

### Each release

1. If sources changed, regenerate (`go generate ./internal/db ./internal/web`) and commit.
2. Check: `go build ./...`, `go test ./...`, `task lint`.
3. Tag and push (from a clean, pushed `main`; it refuses a version that
   isn't newer than the latest tag unless you add `--force`):

   ```sh
   task release -- 0.2.0
   ```

4. Watch the run on the repository's Actions tab (`gh run watch`); the
   release appears under Releases when it finishes.

### Manual fallback

Build and upload it yourself:

```sh
VERSION=v0.1.0 task build:release
gh release create v0.1.0 dist/* --generate-notes
```
