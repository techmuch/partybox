# PartyBox Expansion Backlog: Remaining TV + Phone Game Ideas

This document tracks the remaining **4 unbuilt tabletop party game concepts** suited for conversion into original, copyright-clean **PartyBox** modules (shared living-room TV stage + personal phone controllers, navigable 100% from the Host Phone Remote with zero keyboard/mouse on a Raspberry Pi).

*(Previously listed ideas that have already been built and shipped in PartyBox—Wavelength → **Spectrum Dial**, Codenames → **Cipher Grid**, Decrypto → **Wiretap**, Just One → **Last Clue Standing**, One Night Ultimate Werewolf → **Midnight Swap**, and Wits & Wagers → **High Stakes**—have been removed from this backlog.)*

---

## Quick Comparison Matrix

| # | Mechanical Inspiration | Working Concept Idea | Players | Playtime | Genre | Killer TV + Phone Upgrade |
| :-: | :--- | :--- | :---: | :---: | :--- | :--- |
| 1 | **A Fake Artist Goes to New York** | *Fake Stroke* | 4–10 | 15m | Drawing Deduction | Single-stroke touchscreen drawing streamed live onto TV canvas |
| 2 | **Deception: Murder in Hong Kong** | *Crime Board* | 4–12 | 20–30m | Forensics Deduction | Zoomable noir CSI TV board + silent Forensic Scientist phone tiles |
| 3 | **Insider / Werewords** | *Twenty Whispers* | 4–10 | 10–15m | 20 Questions + Mole | Giant Master `YES/NO/CLOSE` phone taps + live countdown Burn Vote |
| 4 | **Skull** | *Bluff Stack* | 3–6+ | 15–20m | Push-Your-Luck Bluff | Ornate 3D stacked coasters + dramatic slow-motion flip reveals |

---

## Detailed Game Concepts

### 1. A Fake Artist Goes to New York *(Working Idea: **Fake Stroke**)*
- **Players & Vibe:** `4–10` players · Collaborative Drawing Deduction · `~15 min`
- **Core Mechanic:** Everyone receives the same secret drawing prompt except one Fake Artist (who only sees the broad category). Going around the circle for two rounds, each player adds **one single continuous brushstroke** to a shared canvas before voting out the impostor—who can still steal the round by naming the prompt.
- **Why TV + Phones Upgrades It:** Replaces passing a tiny pad and colored markers across the couch. Each phone provides a clean touchscreen canvas locked to **1 stroke per turn** that streams stroke-by-stroke onto the big TV in each player's signature ink color, followed by PartyBox's Live Countdown Burn Vote.
- **AAA Polish:** Gallery-easel TV stage, painterly ink-brush rendering, stroke replay timelapses at round end.

### 2. Deception: Murder in Hong Kong *(Working Idea: **Crime Board**)*
- **Players & Vibe:** `4–12` players · Forensics Deduction · `~20–30 min`
- **Core Mechanic:** Every investigator displays 4 *Means* and 4 *Clue* cards; the hidden Murderer secretly selects 1 Mean + 1 Clue, and the silent **Forensic Scientist** places markers onto scene tiles (*Cause of Death, Location, Trace Evidence, Mood*) to guide investigators to the exact pair before the Murderer frames someone else.
- **Why TV + Phones Upgrades It:** Physical play struggles with 40+ tiny cards scattered across a table that nobody across the room can read. The TV renders a moody noir CSI evidence board with spotlight zoom, while the Forensic Scientist moves markers silently on their phone and optional *Accomplice* / *Witness* roles remain 100% airtight.
- **AAA Polish:** Rain-streaked noir precinct board, red-string pins, illustrated Means & Clue cards, procedural thriller noir score.

### 3. Insider / Werewords *(Working Idea: **Twenty Whispers**)*
- **Players & Vibe:** `4–10` players · 20 Questions + Hidden Saboteur/Guide · `~10–15 min`
- **Core Mechanic:** Players race a 4-minute clock asking yes/no questions to discover a secret word—except one hidden player **already knows the word** and must steer the table subtly (helping them succeed without getting caught in *Insider*, or quietly sabotaging them in *Werewords*).
- **Why TV + Phones Upgrades It:** The Master taps giant `YES` / `NO` / `SO CLOSE` / `WAY OFF` buttons on their phone that slam onto the TV's live question counter & countdown ring, seamlessly transitioning into PartyBox's Live Countdown Burn Vote once the word is found (or time runs out).
- **AAA Polish:** Dramatic ticking hourglass/radar clock, instant Master response stamps, supports both *Insider* and *Werewords* rule variants via a 1-tap Lobby toggle.

### 4. Skull *(Working Idea: **Bluff Stack**)*
- **Players & Vibe:** `3–6+` players · Pure Push-Your-Luck Bluffing · `~15–20 min`
- **Core Mechanic:** Each player holds 3 safe coasters and 1 trap coaster, secretly stacking discs face-down in front of them. On your turn, either add another disc or **bid** how many total discs you can flip without hitting a trap—winning the bid forces you to reveal discs one-by-one (starting with your own stack), and hitting a single trap permanently destroys one of your discs.
- **Why TV + Phones Upgrades It:** Ultra-tense parlor/poker-table atmosphere on the TV showing ornate stacked coasters with live bid counters, dramatic slow-motion flip animations with heartbeat audio when the bidder taps which player's stack to reveal, and zero worn/marked cardboard tells.
- **AAA Polish:** Ornate illustrated coasters, felt table lighting, crisp bid-escalation chimes.

---

## Top Recommended Next Builds for PartyBox

1. **Best Zero-Learning-Curve Party Laughs:** **Fake Stroke** (*A Fake Artist Goes to New York*)
2. **Best High-Craft TV Spectacle:** **Crime Board** (*Deception: Murder in Hong Kong*)
3. **Fastest Build Reusing Existing PartyBox Primitives:** **Twenty Whispers** (*Insider / Werewords*) or **Bluff Stack** (*Skull*)

---

## PartyBox Module Integration Checklist

Every new game drops cleanly into the existing **PartyBox** architecture:
- [ ] **Originality Check:** 100% original title, theme, terminology, rules prose, content packs, UI, audio, and art.
- [ ] **Go Engine (`server/internal/games/<id>/`):** Pure deterministic state machine, persistent PartyBox roster sync, zero-secret-leakage `Projection(role, playerID)`, and unit tests.
- [ ] **Catalog & Room Wiring:** Register metadata in `server/internal/games/catalog.go`, wire `party.select_game` & stats recording in `server/internal/room/room.go`, add commands to `server/internal/protocol/protocol.go` & `server/internal/cli/cli.go` (auto-verified by `TestEveryCommandHasCLI` & `TestEveryHTTPEndpointHasCLI`).
- [ ] **Zero-Keyboard Phone Remote:** Ensure every lobby option, intro slide, and host phase trigger works cleanly from `HostRemoteDrawer.tsx` without touching the TV.
- [ ] **AAA Client Assets:** Add bespoke `16:10` `cover-<id>.svg` box art, hero backdrop, TV & Phone views under `client/src/games/<id>/`, and TV-only procedural Web Audio cues.
