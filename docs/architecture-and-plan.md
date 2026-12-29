# Technical Architecture & Implementation Plan

This document defines the software architecture, zero-leakage state projection model, typed JSON wire protocol, full-parity CLI catalog, dual-screen UX (TV + phones), visual/audio pipeline, and vertical-slice milestones for **Dead Drop** (our virtual adaptation of *The Chameleon*, compiled to `./deaddrop`), following the single-binary engineering pattern established in `../secret-trump` and `../plasmaphobia`.

---

## 1. High-Level Architecture

The application compiles into a **single self-contained Go binary** with the production Vite + React + TypeScript web client and original Topic Packs embedded via `embed.FS`.

```mermaid
flowchart LR
    subgraph Laptop["Host Laptop (Single Binary)"]
        Server["Go Authoritative Server<br/>HTTP + WebSocket (Typed JSON)"]
        Assets["embed.FS<br/>Built Vite + React UI + Topic Packs"]
        QR["Local SVG QR Generator<br/>+ LAN IPv4 Auto-Detect"]
        TV["TV Browser Window<br/>(Projected / Fullscreen)"]
        CLI["CLI Client & Sessions<br/>(100% API Parity)"]
    end

    subgraph Phones["Players' Phones (Same Wi-Fi LAN)"]
        P1["Phone 1 (Operative)"]
        P2["Phone 2 (The Mole)"]
        PN["Phone N (3–8 Players)"]
    end

    TV <-->|"WS (role=tv)<br/>Public Grid + Clues + Stage Cues"| Server
    P1 <-->|"WS (role=player)<br/>Operative View (Target Highlighted)"| Server
    P2 <-->|"WS (role=player)<br/>Mole View (Target Stripped!)"| Server
    PN <-->|"WS (role=player)<br/>Viewer-Scoped Projection"| Server
    CLI <-->|"HTTP + WS (Unix Socket Sessions)"| Server
    Assets --> Server
    QR --> Server
```

### Core Architectural Invariants
1. **Strictly Authoritative Go Server:**
   - Each room runs inside its own isolated goroutine (`internal/room`) driving a pure, deterministic state machine (`internal/game`). Clients submit intents only; the server enforces turn order, single-word validation, anti-oracle grid-word blocking, voting rules, tie-breaker authority, `3p`/`7–8p` variant transitions, and scoring.
2. **Zero Secret Leakage (Airtight Viewer Projections):**
   - Raw `GameState` is **never** serialized onto a socket. Every connected client receives a dedicated projection built by `game.ProjectForViewer(state, viewer)`:
     - **TV Socket (`role=tv`):** Never receives `mole_player_id` or `target_index` until `round_summary`! And in `7–8` player games, the TV projection **strips `grid_words`** during `debate`, `vote`, `tie_break`, and `mole_guess` so even inspecting TV DOM/memory cannot reveal the face-down words!
     - **Mole's Phone Socket:** Receives `my_role: "mole"` and `target_index: null` (`target_word: ""`). Even in browser DevTools Network tab, the secret word simply does not exist on the Mole's device.
     - **Operative's Phone Socket:** Receives `my_role: "operative"` and `target_index: 0..15` (`target_word`), **without** knowing which other seat is the Mole. During `7–8p` blackout phases, `grid_words` and `target_word` are also redacted on Operatives' phones to prevent over-the-shoulder leaks during debate.
3. **Zero-Friction LAN Onboarding:**
   - Binds `0.0.0.0:<port>` (auto-selecting a free port if `:8080` is occupied), auto-detects active Wi-Fi LAN IPv4 interfaces, renders a crisp SVG QR code locally (zero external internet calls), serves plain HTTP for instant zero-warning QR scan join, and auto-opens the TV window (`-open=true`).
4. **100% Web-API / CLI Parity:**
   - Every REST endpoint and every WebSocket command is declared once in `server/internal/protocol` and automatically tested via `TestEveryCommandHasCLI` and `TestEveryHTTPEndpointHasCLI`.
5. **Reconnect & Party-Night Resilience:**
   - Phones store `reconnect_token` in `localStorage` to survive iOS/Android lock screens smoothly, paired with a Host **Seat Takeover QR** generator if a phone battery dies mid-match.

---

## 2. Repository Layout

```text
chameleon/
├── AGENTS.md                        # Engineering standards, commands, originality & security invariants
├── Makefile                         # dev, test, build, lint
├── docs/                            # Complete game research, adaptation blueprint, and architecture plan
├── server/                          # Go module
│   ├── cmd/deaddrop/main.go         # Single binary entrypoint (serve + full-parity CLI)
│   ├── internal/
│   │   ├── assets/                  # embed.FS for built client/dist + embedded topic packs
│   │   ├── cli/                     # CLI commands, detached Unix-socket sessions, parity & e2e tests
│   │   ├── game/                    # Pure deterministic rules engine, word matcher, viewer projections
│   │   ├── lobby/                   # Room registry, 4-letter room codes, idle reaping
│   │   ├── netutil/                 # Free-port listener, LAN IPv4 detect, browser open, local SVG QR
│   │   ├── protocol/                # Typed JSON envelopes & unified command registry
│   │   ├── room/                    # Per-room goroutine, WS hub, timers, event broadcast
│   │   ├── topics/                  # Embedded 80+ original 4x4 topic packs + custom grid assembler
│   │   └── transport/               # HTTP mux, REST handlers, WebSocket upgrade
│   └── go.mod
└── client/                          # Vite + React + TypeScript web client
    ├── public/art/                  # Bespoke operative portraits, dossiers, backdrop
    ├── src/
    │   ├── audio/                   # TV-only procedural Web Audio API soundscape
    │   ├── components/              # CoverGrid4x4, SeatRing, ClueChip, ScoreTrack
    │   ├── net/                     # Typed WS + REST client & auto-reconnect state hook
    │   ├── tv/                      # Lobby, 4-Stage Intro, Active Stage, Vote Beams, Decode Climax
    │   ├── phone/                   # Join, Hold-to-Reveal Grid Dossier, Clue Input, Ballot, Escape Guess
    │   └── styles/                  # Design tokens, animations, TV 1080p/4K + mobile responsive CSS
    └── package.json
```

---

## 3. Zero-Leakage Viewer Projection Matrix

| State Field | TV View (`role=tv`) | Operative Phone | Mole Phone | Post-Round (`round_summary` / `game_over`) |
| :--- | :---: | :---: | :---: | :---: |
| `category` | Visible | Visible | Visible | Visible |
| `grid_words[16]` *(3–6p)* | Visible | Visible | Visible | Visible |
| `grid_words[16]` *(7–8p during Setup & Clues)* | Visible | Visible | Visible | — |
| `grid_words[16]` *(7–8p during Debate/Vote/Guess)* | **`null` (Redacted)** | **`null` (Redacted)** | **`null` (Redacted)** | Visible |
| `my_role` | `null` | `"operative"` | `"mole"` | Revealed for all seats |
| `target_index` / `target_word` | **`null`** | **Visible** *(hidden during 7–8p blackout)* | **`null`** | **Visible** |
| `mole_player_id` | **`null`** | **`null`** | Self (`my_id`) | **Visible** |
| `clues[]` *(turn progress; words only in optional typed mode)* | Visible | Visible | Visible | Visible |
| `votes` & `vote_ends_at` *(during `vote` phase — **Live Countdown default**)* | **Live `voter → suspect` map + countdown** *(or `has_voted` only if `vote_mode=blind`)* | **Live map + own selection + countdown** | **Live map + own selection + countdown** | Final locked `voter → suspect` map |
| `mole_guesses[]` *(during `3p` 2-guess phase)* | Visible live (`Attempt 1 MISS`) | Visible live | Visible live | Full guess history |

---

## 4. Typed JSON Wire Protocol & Full-Parity CLI

### 4.1 HTTP REST Endpoints

| Endpoint | Purpose | Matching CLI Command |
| :--- | :--- | :--- |
| `GET /healthz` | Liveness probe | `deaddrop health` |
| `GET /api/version` | Binary, build, and protocol version | `deaddrop version` |
| `GET /api/network` | Active LAN IPv4s, port, base join URL | `deaddrop network` |
| `GET /api/topics` | List built-in Topic Packs & grid counts | `deaddrop topics list` |
| `POST /api/rooms` | Create room → `{ room_code, host_token, join_url }` | `deaddrop room create` |
| `GET /api/rooms/{code}` | Public lobby summary (seats, phase, options) | `deaddrop room info <code>` |
| `GET /api/rooms/{code}/qr.svg` | Local SVG QR code for instant phone join | `deaddrop room qr <code>` |
| `GET /ws` | WebSocket upgrade (`?role=tv\|player&code=...&token=...`) | `deaddrop session open ...` |

### 4.2 Round & Match State Machine Phases

```text
lobby
  └─► intro                 (4-stage TV briefing tailored to active 3..8 player count; skippable)
        └─► custom_grid     (ONLY if custom-grid round enabled: parallel phone word submission)
              └─► role_reveal     (Hold-to-Reveal secret dossier + 4x4 grid lookup; ready checkmarks)
                    └─► clue_turn       (Clockwise starting at Cell Lead; 1 word per seat)
                          └─► debate          (7–8p auto-redacts grid on entry; open living-room discussion)
                                └─► vote            (Live countdown timer [default 30s]; live TV votes; free vote switching until 0s)
                                      ├─► tie_break       (ONLY on top-vote tie at buzzer: Cell Lead picks 1 tied suspect)
                                      ├─► mole_guess      (ONLY if burned suspect == Mole: 1 guess, 2 at 3p, text recall at 7–8p)
                                      └─► round_summary   (Animated reveal, +2/+1/+2 score update, next-round trigger)
                                            └─► game_over       (Single leader >= 5 pts, or Shared Win if sudden_death=false)
```

### 4.3 WebSocket Command Registry & CLI Mapping

#### Host / TV Commands (`--session tv`)
| Wire Command | Payload | CLI Command |
| :--- | :--- | :--- |
| `host.set_seat_order` | `{ "player_ids": ["p1", ...] }` | `deaddrop host set-seat-order <ids...>` |
| `host.randomize_seats` | `{}` | `deaddrop host randomize-seats` |
| `host.set_options` | `{ "clue_mode"?: "voice"\|"typed", "vote_mode"?: "live"\|"blind", "vote_timer_sec"?: 30, "target_score"?: 5, "topic_packs"?: [...], "custom_round"?: bool, "strict_blackout_7_8p"?: bool, "sudden_death_ties"?: bool, "debate_timer_sec"?: int, "skip_intro"?: bool }` | `deaddrop host set-options ...` |
| `host.kick_player` | `{ "player_id": "p4" }` | `deaddrop host kick-player <player_id>` |
| `host.create_takeover` | `{ "player_id": "p4" }` | `deaddrop host create-takeover <player_id>` |
| `host.start_game` | `{}` | `deaddrop host start-game` |
| `host.advance_intro` | `{}` | `deaddrop host advance-intro` |
| `host.skip_intro` | `{}` | `deaddrop host skip-intro` |
| `host.advance_clue` | `{}` *(steps clockwise in voice mode if active speaker didn't tap)* | `deaddrop host advance-clue` |
| `host.start_vote` | `{}` *(starts the live burn-vote countdown)* | `deaddrop host start-vote` |
| `host.lock_vote` | `{}` *(optional early lock before countdown hits 0)* | `deaddrop host lock-vote` |
| `host.next_round` | `{}` | `deaddrop host next-round` |
| `host.pause` / `host.resume` | `{}` | `deaddrop host pause` / `deaddrop host resume` |
| `host.play_again` | `{ "keep_seats": bool, "reset_scores": bool }` | `deaddrop host play-again [--keep-seats]` |

#### Player / Phone Commands (`--session p1`)
| Wire Command | Payload | CLI Command |
| :--- | :--- | :--- |
| `player.join` | `{ "name": "Maya", "avatar"?: "op-1", "reconnect_token"?: "...", "takeover_token"?: "..." }` | `deaddrop player join --name Maya` |
| `player.update_profile` | `{ "name"?: "Maya", "avatar"?: "op-2" }` | `deaddrop player update-profile ...` |
| `player.submit_custom_words` | `{ "category"?: "...", "words": ["...", "..."] }` | `deaddrop player submit-custom-words <w1> <w2>...` |
| `player.ready_role` | `{}` | `deaddrop player ready-role` |
| `player.submit_clue` | `{ "word"?: "Spielberg" }` *(word omitted in default `voice` mode; required only in optional `typed` mode)* | `deaddrop player submit-clue [word]` |
| `player.ready_vote` | `{}` | `deaddrop player ready-vote` |
| `player.cast_vote` | `{ "suspect_id": "p3" }` *(repeatable/changeable live until `vote_ends_at` expires)* | `deaddrop player cast-vote <suspect_id>` |
| `player.break_tie` | `{ "suspect_id": "p3" }` | `deaddrop player break-tie <suspect_id>` |
| `player.guess_word` | `{ "word_index"?: 10, "word_text"?: "Sharks" }` | `deaddrop player guess-word [--index N \| --text "..."]` |

#### Session & Automation CLI Commands
- `deaddrop serve [-addr :8080] [-host-ip <ip>] [-open=true] [-static <dir>] [-port-file <path>]`
- `deaddrop session open --name <alias> --code <code> --role <tv|player> [--player <name>]`
- `deaddrop session list` / `info` / `close`
- `deaddrop state --session <alias>` — prints current viewer-scoped JSON snapshot
- `deaddrop events [--since <seq>] --session <alias>` — streams discrete stage cues
- `deaddrop wait --phase <phase> [--timeout 10s] --session <alias>` — deterministic synchronization for multi-agent CLI tests

---

## 5. Dual-Screen Experience Design

### 5.1 TV Screen (Shared Living-Room Stage)
1. **Lobby & Clockwise Couch Ring (`3–8` Seats):**
   - Giant SVG QR code + 4-letter Room Code + LAN URL + active Topic Pack pills.
   - Interactive **Clockwise Seating Ring** so the Host matches screen order to real-life couch seating in seconds (ensuring clockwise Signal turns feel natural in the room!).
2. **Dynamic 4-Stage "How to Play" Briefing (`intro`):**
   - Automatically customizes to the exact joined seat count:
     1. *The Cell:* Shows tonight's split (`1 Mole` vs. `N - 1 Operatives`).
     2. *The Cover Grid & Signal Rule:* Explains the `4×4` matrix and the Goldilocks **One-Word Signal** tension (not too obvious, not too vague).
     3. *Interrogation, Live Burn Vote & Lead Tie-Breaker:* Explains the live countdown vote where everyone's vote is visible on the TV and can be shifted until the timer hits `0` + Cell Lead tie-break badge (**plus** calls out tonight's special `3-Player Double Decode` or `7–8 Player Grid Blackout` rule *only* when playing at those counts!).
     4. *Scoring Race to 5:* Visualizes `+2` Undetected, `+1` Caught + Decoded, `+2` All Operatives.
3. **Active Briefing Table (`role_reveal` → `clue_turn` → `debate`):**
   - **Centerpiece:** Tactile `4×4` **Cover Grid** with crisp category banner, subtle `A1`–`D4` corner indices, and large 10-foot-readable typography.
   - **Perimeter:** Clockwise Player Ring with **CELL LEAD** badge (first speaker + tie-breaker reminder), live score pips (`0..5`), active speaker spotlight (`"MAYA — SAY ONE WORD"`), and spoken-turn checkmarks *(plus optional Signal Speech Chips if `clue_mode=typed` is enabled)*.
   - **7–8 Player Redaction Moment:** The instant the final speaker taps **Signal Spoken**, all 16 grid tiles mechanically flip to `[ CLASSIFIED ]` with a crisp shutter sound cue before Interrogation begins.
4. **Live Countdown Burn Vote & Climax Sequence (`vote` → `tie_break` → `mole_guess` → `round_summary`):**
   - **Live Vote Countdown (`30s` default):** A bold countdown ring ticks down at the center/top of the TV while **live accusation beams and vote counters** animate in real time every time a player taps or switches suspects on their phone! Heartbeat audio accelerates during the final `5` seconds; at `0.0s`, the buzzer locks all beams in place (auto-extending `10s` if `0` votes were cast).
   - If tied at the buzzer: spotlight swings to **Cell Lead** (`"TIE VOTE — LEAD DECIDES WHO IS BURNED"`).
   - Card flip reveal on the accused seat:
     - **Operative Flipped:** Alarm flash → real Mole emerges from the shadows (`+2` points!).
     - **Mole Caught:** Stage shifts to **FINAL DECODE**! Everyone watches the TV in silence as the caught Mole taps (or types at `7–8p`) their final shot at the Target (`2` shots at `3p`), culminating in either a narrow `+1` heist stinger or a `+2` Operative sweep celebration.

### 5.2 Phone Screen (Private Player Controller)
1. **Symmetrical Press-and-Hold Dossier (`role_reveal` & Anytime Mid-Round):**
   - Holding the thumb shield reveals **both** your role banner (`OPERATIVE` vs. `THE MOLE`) **and** a compact `4×4` copy of the Cover Grid (with the Target glowing emerald for Operatives, or all 16 cells neutral amber for The Mole).
   - Because *every* player reads the `4×4` grid on their phone at round start, **nobody can spot the Mole by watching whose eyes dart across the TV!**
2. **Focused Turn & Live Ballot Screens:**
   - **Signal Turn (Default Voice Mode):** Giant, unmistakable **`SIGNAL SPOKEN — NEXT`** button (`"Say your 1-word clue aloud, then tap"`). *(If optional `typed` mode is enabled, renders a validated single-word input box.)*
   - **Debate Screen:** Clean `"Ready to Vote"` toggle + persistent Hold-to-Peek Dossier button (redacted if `7–8p`).
   - **Live Burn Ballot:** Shows the synchronized countdown bar + tap-to-switch suspect portrait cards (self excluded). Tapping a new suspect immediately moves your live vote on the TV with instant haptic/visual confirmation—no extra submit modal slowing down last-second switches!
   - **Lead Tie-Breaker / Mole Final Decode:** Dedicated zero-clutter spotlight controls when selected.
   - **Persistent `? Rules` Drawer:** Instant reference tailored to active player count (`3p` / `4–6p` / `7–8p`) and scoring table.

---

## 6. Vertical-Slice Milestones

Each milestone must compile, run, and pass all automated tests (`make test`) before advancing to the next.

| Milestone | Scope | Verification Gate |
| :--- | :--- | :--- |
| **M1: Authoritative Engine, Topic Packs, Server & Full-Parity CLI** | `internal/game` (complete 3–8p ruleset, voice-first + optional anti-oracle typed clues, server-authoritative live countdown voting with real-time vote switching & zero-vote auto-extend, fuzzy memory matcher for 7–8p, dealer tie-break, 3p 2-guess, `First to 5` + sudden-death overtime, zero-leakage viewer projections), `internal/topics` (`80+` original `4×4` grids + custom grid builder), `internal/protocol`, `internal/room`, `internal/lobby`, `internal/netutil`, `internal/transport`, `cmd/deaddrop` + `internal/cli`. | `go test -race ./...` including `TestEveryCommandHasCLI`, `TestEveryHTTPEndpointHasCLI`, zero-secret-leak projection unit tests (verifying Mole & TV never see Target, and `7–8p` blackout strips `grid_words`), live vote-switching + timer expiry tests, and automated full-match CLI simulations at **3, 5, and 8 players** covering all scoring outcomes, dealer tie-breaks, and overtime ties. |
| **M2: Dual-Screen Web Client & Single-Binary Build** | Vite + React + TS client (`TV` + `Phone` views), QR lobby, clockwise couch seating ring, symmetrical Hold-to-Reveal `4×4` phone dossier, voice-first Signal turn spotlight (+ optional typed toggle), **Live Countdown Burn Vote** with real-time moving TV accusation beams, Lead tie-breaker UI, `3p` tap-grid & `7–8p` memory-decode escape flows, `localStorage` reconnect, `make build` single binary via `embed.FS`. | `make test` (`go test -race` + `tsc --noEmit` + `vitest`), `make build`, and multi-client browser/CLI end-to-end match verification. |
| **M3: Player-Count-Aware TV Intro, Custom Grid Mode & Party Polish** | 4-stage dynamic TV "How to Play" briefing customized to `3p` / `4–6p` / `7–8p`, multiplayer phone-submitted Custom `4×4` Grid Builder, Seat Takeover QR flow, Round History drawer, optional debate timer, pause overlay, 1-click Play Again. | End-to-end tests + visual verification of intro variants, crowd-sourced 16-word custom round, mid-game phone takeover, and multi-match Play Again loop. |
| **M4: Bespoke Art Assets, Tactical Motion & TV Procedural Audio** | Cohesive illustrated operative portraits, dossier emblems, and briefing-room backdrop; reactive TV canvas atmosphere; 3D `4×4` tile-redaction flips, accusation beams, and decode lock-in animations; TV-only procedural Web Audio soundscape. | Visual QA across 1080p/4K TV viewports and mobile portrait viewports (iPhone SE through Pro Max), 60fps animation smoothness check, full `make test && make build`. |
