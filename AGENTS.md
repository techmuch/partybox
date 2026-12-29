# Dead Drop — Web-Based TV + Phone Social Deduction Game

**Dead Drop** is an original 3–8 player local/LAN social deduction and word-association party game inspired by the mechanics of *The Chameleon*: Operatives share a secret Target inside a `4×4` Cover Grid and give one-word spoken Signals clockwise around the room, while one hidden **Mole** bluffs to blend in, survive a **Live Countdown Burn Vote**, or decode the Target before extraction.

Designed for living-room play: run **one self-contained Go binary** (`./deaddrop`) on a laptop projected onto a **TV**, and let players scan the on-screen **QR code** to join on their **phones**.

## Originality Rule
*Dead Drop* uses 100% original espionage-noir theme, terminology, rules prose, `4×4` topic matrices, UI, procedural Web Audio, and bespoke artwork. Do not copy copyrighted text, printed topic cards, or artwork from *The Chameleon* or any other game.

## Engineering Standards
- **Strictly authoritative Go server:** Each room runs in its own goroutine (`internal/room`) driving a pure, deterministic state machine (`internal/game`). Clients send intents only; the server validates every action, enforces countdown timers authoritatively, and broadcasts **viewer-scoped projections**.
- **Zero secret leakage:** Never transmit the Mole's identity or the secret Target to the TV or unauthorized players before round resolution. Never transmit the Target to the Mole's socket, and strip `grid_words` from all projections during `7–8` player Grid Redaction phases. Enforce this in unit tests.
- **Anti-oracle validation:** In optional typed-clue mode, never validate clues differently against the true Target word than against the other 15 grid words.
- **Full Web-API / CLI parity:** Every HTTP endpoint and every WebSocket command MUST have a matching `deaddrop` CLI command. `TestEveryCommandHasCLI` and `TestEveryHTTPEndpointHasCLI` enforce parity automatically.
- **Vertical-slice milestones:** Do not start the next milestone until the current one compiles, runs, and passes all tests (`make test`). No placeholder `TODO` stubs for core mechanics.

## Repository Layout
```text
docs/                   Rules research, Dead Drop adaptation blueprint, architecture plan
server/                 Go module (cmd/deaddrop = single binary, internal/...)
  internal/topics/      80+ original 4x4 topic matrices & custom grid builder
  internal/game/        Pure deterministic rules engine, fuzzy matcher & viewer projections
  internal/protocol/    Typed JSON envelopes & command registry (source of truth)
  internal/room/        Per-room actor goroutine, vote-timer tick & WebSocket hub
  internal/lobby/       Room manager (create/join/reap)
  internal/netutil/     LAN IPv4 detection, free-port listener, local SVG QR, browser open
  internal/transport/   HTTP + WebSocket handlers + SPA static fallback
  internal/assets/      embed.FS holding built client/dist
  internal/cli/         CLI client, detached Unix-socket sessions, parity & e2e tests
client/                 Vite + React + TypeScript web client (TV + Phone views + art + audio)
scripts/                Live multi-player CLI match simulator
```

## Commands (Makefile)
```bash
make dev      # Go server (auto free port) + Vite dev server with WS/API proxy
make test     # go vet + go test -race ./... + tsc --noEmit + vitest run
make build    # Build client into server/internal/assets/embed/dist & compile ./deaddrop
make simulate # Run a full live match via the compiled ./deaddrop CLI
```

## Key Reference Docs
- [docs/rules-and-gameplay.md](./docs/rules-and-gameplay.md) — Exact authoritative tabletop ruleset & edge cases
- [docs/virtual-adaptation.md](./docs/virtual-adaptation.md) — Confirmed Dead Drop adaptation, voice-first clues & live countdown voting
- [docs/architecture-and-plan.md](./docs/architecture-and-plan.md) — Wire protocol, CLI catalog, dual-screen UX, and milestones (M1–M4)
