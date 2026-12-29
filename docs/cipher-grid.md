# Cipher Grid — PartyBox Living-Room TV + Phone Adaptation of *Codenames*

**Cipher Grid** is PartyBox's 100% original, copyright-clean TV + Phone adaptation inspired by the classic word-deduction mechanics of *Codenames* (Vlaada Chvátil / Czech Games Edition).

---

## 1. Core Theme & Terminology

| Classic Concept | Cipher Grid Original Equivalent |
| :--- | :--- |
| Red Team / Blue Team | **Crimson Cell** (`crimson`, `#ef4444`) vs. **Cobalt Cell** (`cobalt`, `#38bdf8`) |
| Spymaster | **Handler** (1 per team; views the secret `5×5` Key Matrix on their phone via Press-and-Hold shield) |
| Field Operatives | **Field Agents** (tap live suggestions on the `5×5` board & confirm reveals) |
| Innocent Bystander | **Bystander** (`7` neutral amber-slate tiles — ends turn immediately) |
| The Assassin | **The Blackout** (`1` obsidian skull tile — instant loss if revealed!) |
| Starting Team Advantage | **9 vs. 8 Agents** — starting team randomly chosen each match goes first and must uncover `9` agents; second team uncovers `8` |

---

## 2. Official Mechanics Implemented Faithfully

### 2.1 `5×5` Matrix Distribution (`25` Words)
- **9 Starting Team Agents** (Crimson or Cobalt, randomized at game start)
- **8 Second Team Agents**
- **7 Bystanders** (neutral)
- **1 Blackout** (instant loss)

### 2.2 Handler Clue Rules (Single Word + Number / `0` / `∞`)
- Active Handler enters **one single word** (no spaces; rejected uniformly if it matches or contains/is contained by any *unrevealed* word on the `5×5` board — strictly **anti-oracle** because all 25 unrevealed tiles are checked identically) plus a count:
  - **`1`–`9` (Standard):** Field Agents earn **`N + 1` guesses** (the official *Plus One* bonus guess rule to catch up on earlier clues).
  - **`0` (Zero Clue):** Signals zero relation to own agents (typically to steer away from The Blackout). Grants **unlimited guesses** (`-1`) until miss or pass; at least `1` guess is still mandatory.
  - **`∞` / `-1` (Unlimited Clue):** Signals an open backlog catch-up turn with **unlimited guesses** until miss or pass; at least `1` guess is still mandatory.

### 2.3 Live Field Agent Consensus & Tile Flip Resolution
- During `guess_turn`, active Field Agents can tap any unrevealed tile on their phones to **mark/suggest** it (`player.mark_tile`). Live agent initials appear directly on the TV's `5×5` tiles so teammates can debate across the couch before committing.
- Tapping **REVEAL TILE** (`player.reveal_tile`) flips the card dramatically on the TV:
  - **Own Team Agent:** Tile reveals in team color. If `remaining == 0` → **Instant Team Victory!** Otherwise `guesses_made++`; if a finite limit was reached (`guesses_made >= clue_count + 1`), the turn automatically ends.
  - **Bystander:** Tile reveals neutral → **Turn ends immediately.**
  - **Opposing Team Agent:** Tile reveals in opponent's color! If that was the opponent's *last* agent → **Opposing Team Wins Immediately!** Otherwise turn ends immediately.
  - **The Blackout:** Tile reveals crimson-obsidian alarm → **Guessing Team Loses Immediately** (opposing team wins!).
- **Pass / End Turn (`player.pass_turn`):** Available once at least **1 guess** has been made on the current clue.

### 2.4 Official 2–3 Player Mode (**Co-op Black Ops**)
- Automatically selected for **2–3 players** (and optionally selectable for 2–10p in the lobby).
- 1 **Handler** + 1–2 **Field Agents** play as **Crimson Cell** (`9` agents) against an automated **Cobalt Cell** (`8` agents).
- Every time Crimson's turn ends (pass, bystander, max guesses, or hitting Cobalt), the automated Cobalt Cell uncovers **1 random unrevealed Cobalt agent** (unless Crimson already uncovered a Cobalt agent to end that turn).
- **Win Condition:** Reveal all `9` Crimson agents before all `8` Cobalt agents are uncovered (and without hitting The Blackout). Final rating scales with how many Cobalt agents remained hidden!

---

## 3. Zero-Secret-Leakage & Zero-Keyboard Raspberry Pi Standards

- **Strict Projection Isolation:**
  - `TV` and all **Field Agents** (even when a Field Agent is the **👑 Party Host**) NEVER receive `key_colors` for unrevealed tiles.
  - Only the designated **Handlers** receive `self.key_colors` (`[25]TileColor`) — hidden behind a **Press-and-Hold Privacy Shield** on their phone.
  - Once `phase == "game_over"`, the full `25`-tile Key Matrix is revealed on the TV for post-game discussion.
- **Zero-Keyboard Host Phone Remote:**
  - Team swap, Balance Teams, Designate Handler per team (or Randomize Handlers), Word Packs (`400` original words across 4 packs), Mode (`Teams` / `Co-op`), Skip Intro, Launch, End Turn override, Pause, Log, Takeover QR, Play Again, and PartyBox Home all work 100% from the Host's phone.
