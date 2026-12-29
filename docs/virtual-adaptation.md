# Virtual Adaptation & Game Design Blueprint: *Dead Drop*

This document maps every mechanic, role, component, player-count variant, and scoring rule from **The Chameleon** 1-to-1 into **Dead Drop**—an original, copyright-clean virtual party game designed for **TV + Phones** in a living room, following the same adaptation discipline used for **Secret AI** in `../secret-trump` and **Hollowline** in `../plasmaphobia`.

All core counts (`4×4` 16-word matrix, `1` impostor vs. `N - 1` insiders across `3–8` players), clockwise single-word clue cadence, dealer tie-breaking, `3p` double-guess & `7–8p` blackout balancing, and the `2 / 1 / 2` race to `5` points remain **100% mechanically faithful** to *The Chameleon*—enhanced for living-room TV + Phone play with **Live Countdown Voting** where players can shift votes in real time until the buzzer expires.

---

## 1. Originality Principle & Confirmed Theme

Game rules and mechanics are not copyrightable, whereas Big Potato Games' *The Chameleon* title/trademark, chameleon branding/artwork, rulebook prose, and verbatim printed Topic Card grids are protected expression. **Dead Drop** uses **100% original title, espionage noir theme, UI copy, soundscape, artwork, and freshly authored `4×4` word matrices**.

### Confirmed Theme: **Dead Drop** *(Espionage Briefing Noir)*
Inside a classified intelligence briefing room, a cell of **Operatives** shares an encrypted **Target** hidden inside a `4×4` **Cover Grid**. Each operative speaks a **single-word Signal** aloud around the table to verify their clearance—because one seat in the room has been compromised by **The Mole**, an infiltrator trying to blend in, survive the live burn vote, or decode the Target before extraction.

*(Note: Because the rules engine is theme-agnostic, the visual palette uses sleek mid-century/modern espionage noir—deep charcoal, emerald clearance highlights, and amber/crimson burn alerts—while keeping every mechanical label crisp and intuitive.)*

---

## 2. Complete 1-to-1 Mechanical & Terminology Mapping

### 2.1 Roles & Table Offices

| *The Chameleon* (Tabletop) | *Dead Drop* (Virtual TV + Phone) | Count (`3–8` Players) | Exact Mechanical Behavior |
| :--- | :--- | :---: | :--- |
| **Non-Chameleons / Detectives** | **Operatives** *(Insiders)* | `N - 1` (`2–7`) | Privately shown the highlighted **Target** inside the `4×4` Cover Grid on their phone. |
| **The Chameleon** | **The Mole** *(Infiltrator)* | `1` | Privately alerted `"YOU ARE THE MOLE"` on their phone; sees the `4×4` Cover Grid with **no cell highlighted**. |
| **The Dealer** | **Cell Lead** *(Handler)* | `1` *(rotates clockwise)* | Speaks **first** in the Signal Phase **and** resolves any **voting tie** among top suspects. |

### 2.2 Components & Digital Equivalents

| *The Chameleon* Component | *Dead Drop* Virtual Equivalent | How It Works Digitally |
| :--- | :--- | :--- |
| **Topic Card (`4×4`, `A1`–`D4`)** | **Cover Grid (`4×4`, `A1`–`D4`)** | Displayed large and high-contrast on the central **TV Stage** *and* mirrored inside every player's **Phone View** (eliminating eye-scan tells). |
| **Code Cards (`6×8`) + `d6` & `d8`** | **Encrypted Clearance Assignment** | Server selects `target_index ∈ [0..15]` via CSPRNG (`crypto/rand`) with uniform `1/16` (`6.25%`) probability and projects it **only** to Operatives' WebSockets. |
| **Blue & Green Cipher Decks** | **Zero-Leak Server RNG** | Eliminates coordinate misreads and cipher memorization automatically. |
| **Blank Dry-Wipe Card + Pen** | **Live Custom Grid Builder** | Optional pre-round phase where every player privately types `2–4` words on their phone under a chosen category to build a 16-word group board in ~20 seconds. |

### 2.3 Phases, Balance Variants & Scoring

| *The Chameleon* Rule | *Dead Drop* Rule | Mechanical Fidelity (`100%`) |
| :--- | :--- | :--- |
| **Clockwise One-Word Clues** | **Signal Transmission** | Starts with **Cell Lead** and steps clockwise; strictly **1 word** per player. |
| **7–8 Player Face-Down Card Flip** | **Grid Redaction / Blackout (`7–8p`)** | Immediately after the `7th`/`8th` Signal locks in, all 16 cells redact/flip face-down on TV & phones for Debate, Burn Vote, and Final Decode. |
| **Open Debate + `"3, 2, 1, Point!"`** | **Interrogation + Live Countdown Burn Vote** | Open living-room debate → countdown timer starts (`30s` default) with **live visible votes on the TV**; players freely switch their suspect on their phone until the timer hits `0` and locks all votes (cannot self-vote). *(Optional classic blind simultaneous vote toggle available.)* |
| **Dealer Breaks Voting Ties** | **Lead Tie-Breaker** | If `2+` players tie for most votes, Cell Lead's phone displays only the tied suspects and picks which `1` is burned. |
| **Wrong Accusation (`+1` escape + Decode)** | **Blown Operation (`+1` Mole + Final Decode)** | Burned player is an Operative → Mole earns **`+1` pt** for escaping and **still gets a Final Decode shot** for **`+1` more** (max **`+2`** total if they escape AND decode!). Any Operative who voted for the Mole still earns **`+1` pt**. |
| **Caught Chameleon Escape Guess** | **Final Decode (`1` Guess; `2` at `3p`)** | Whether escaped or caught, The Mole gets **`1` guess** at the Target (`2` guesses in a **3-player** match; typed from memory in a **7–8 player** redacted match). |
| **Correct Guess (`+1` pt)** | **Target Compromised (`+1` Mole)** | Caught Mole decodes the Target → Mole scores **`+1` pt**; any Operative who voted for the Mole still earns **`+1` pt**. |
| **Failed Guess (`+2` pts to all others)** | **Mole Contained (`+2` All Operatives)** | Mole misses → every Operative scores **`+2` points** (`0` to Mole). |
| **First to `5` Points Wins** | **First to `5` Clearance Points** | Match ends at round conclusion once a single leader holds `≥ 5` points; ties for highest score `≥ 5` enter a **Sudden-Death Overtime Round** (or optional Shared Win). |

---

## 3. Clue Delivery & Live Countdown Voting

### 3.1 Spoken-Out-Loud Signals *(Confirmed Living-Room Default — Zero Typing)*
In a living room, players sit together facing each other—so clues are **spoken out loud**, never slowed down by phone keyboards:
1. Starting with the **Cell Lead** and moving clockwise, the TV spotlights the active speaker (`"MAYA — SAY ONE WORD"`).
2. Maya says her single word **out loud** to the room, preserving full eye contact, vocal timing, and bluffing tells.
3. Maya taps a single large **`SIGNAL SPOKEN`** button on her phone (or the Host taps **Next** on the TV) to pass the spotlight clockwise to the next seat.
4. Once the final (`N`th) player finishes speaking, the server immediately transitions to **Interrogation**—and in **7–8 player games**, automatically flips the `4×4` Cover Grid face-down (`[ REDACTED ]`) at that exact instant.

#### Optional Remote / Recap Mode: Typed Signal Chips *(Off by Default)*
If a group plays remotely (e.g., over voice call) or explicitly enables **`Typed Signal Chips`** in Lobby Options, the active speaker types their 1-word clue on their phone so it pins beside their avatar on the TV.
- **Anti-Oracle Validation Rule (for Typed Mode only):** Single word only (no spaces), no duplicate clues within a round, and if grid-word blocking is active it must block **all 16 grid words equally**—never rejecting *only* the true Target word (which would leak the Target if a Mole probed the input box).

### 3.2 Live Countdown Burn Vote *(Confirmed Default)*
Replacing static blind pointing with a **live, real-time countdown vote** turns accusation into a high-energy living-room climax:
1. **Triggering the Vote:** After open Interrogation (or immediately when the Host taps **Start Burn Vote** / majority taps **Ready to Vote**), a prominent **countdown timer** begins on the TV and phones (default **`30` seconds**, host-configurable `15s–60s`).
2. **Live Visible Votes on the TV:**
   - The moment any player taps a suspect on their phone (self excluded), an **accusation beam / vote badge** appears immediately on the TV pointing from them to their chosen suspect, updating live tally counters under every avatar.
   - Players can **freely move their vote** to any other eligible suspect as many times as they like until the countdown hits `0`!
   - The final `5` seconds trigger an escalating heartbeat pulse on the TV and a visual warning on any phone that hasn't placed a vote yet.
3. **Lock-In & Edge Cases at `0.0s`:**
   - The server-authoritative clock locks every player's final active selection the instant the countdown expires.
   - **Unplaced Votes:** If a player never tapped anyone before `0`, they simply cast no vote and the tally resolves among all cast votes. If **zero** votes were cast by the entire room, the countdown automatically extends by `10` seconds so the round cannot deadlock.
   - **Early Lock (Host Override):** The Host can optionally press **Lock Votes Now** if everyone has voted and the room agrees early.
   - **Ties at the Buzzer:** If two or more suspects are tied for the most votes when time expires, the round immediately enters **Lead Tie-Breaker**, spotlighting the **Cell Lead** to pick `1` of the tied suspects.
   - **Optional Classic Mode:** Lobby Options also offer a **`Blind Simultaneous Vote`** toggle for groups that want hidden votes revealed all at once.

---

## 4. Digital UX for Player-Count Balance Variants

### 4.1 Three-Player Variant (`3` Players → `2` Final Decode Attempts)
- When the Mole is caught in a 3-player game:
  - The TV enters **Final Decode (`2 Attempts Remaining`)**.
  - The Mole's phone presents the `4×4` interactive Cover Grid.
  - If Attempt 1 is **correct**: dramatic green/amber lock-in (`"TARGET COMPROMISED — MOLE SCORES +1"`).
  - If Attempt 1 is **wrong**: the tapped cell marks **`MISS`** on both the TV and the Mole's phone, and the Mole immediately gets **Attempt 2** among the remaining `15` cells.

### 4.2 Seven- & Eight-Player Variant (`7–8` Players → Grid Blackout & Memory Decode)
- During Setup and the clockwise Signal Phase (`Signals 1..7` or `1..8`), the `4×4` Cover Grid is **fully visible** on the TV and on all phones (so the Mole can study the 16 candidates in real time while clues unfold).
- **The instant the final player submits their Signal:**
  - The TV plays a shutter-slam / classification stamp animation: all `16` cells flip **FACE-DOWN (`[ REDACTED ]`)**, leaving only the **Category Header** and the players' **Signal Chips** visible!
  - All players' phones simultaneously redact the `4×4` grid (and even Operatives' phones hide the Target text during debate so shoulder-surfing can't leak it).
- **If the Mole Is Caught at `7–8` Players (Memory Decode):**
  - **Strict Rulebook Mode (Default):** The `4×4` grid stays `[ REDACTED ]`. The Mole's phone displays a free-text **Memory Decode** input (`"Name the Target from memory"`).
  - **Smart Canonical Matcher:** Server normalizes case, punctuation, articles (`"the "`, `"a "`), singular/plural stems, and minor typos (Levenshtein distance `≤ 1` on words `≥ 5` chars, provided it uniquely matches `1` of the `16` grid items closer than all other `15` items). If ambiguous, it prompts *"Too ambiguous / typo — clarify"* or optionally lets the Host adjudicate borderline spelling!
  - **Optional Casual Host Toggle (`"Keep Grid Visible at 7–8p"`):** Can be toggled off in Lobby Options for groups who prefer tap-to-guess over memory recall.

---

## 5. Content System & Crowd-Sourced Custom Grids

### 5.1 Built-In Original Topic Packs (`shared/topics/` or Embedded JSON)
Ship with **`80+` original, handcrafted `4×4` Cover Grids** (`1,280+` entries) organized into toggleable packs:

```json
{
  "id": "pack_core_01_heist_movies",
  "pack": "cinema_and_culture",
  "category": "Heist & Caper Movies",
  "words": [
    "Ocean's Eleven", "Heat", "Inception", "Inside Man",
    "The Italian Job", "Baby Driver", "Reservoir Dogs", "Point Break",
    "The Town", "Now You See Me", "Snatch", "Fast Five",
    "National Treasure", "Mission: Impossible", "Fantastic Mr. Fox", "Rogue One"
  ]
}
```

- **Curated Pack Categories:**
  1. **Core Everyday** *(Foods, Animals, Jobs, Sports, Inventions, Weather, Instruments, Household Objects)*
  2. **Pop Culture & Media** *(Film Genres, Fictional Villains, Video Games, Board Games, Rock Bands, Mythical Creatures)*
  3. **World & Places** *(Landmarks, Countries, Tourist Traps, Haunted Locations, Space & Astronomy)*
  4. **Party & Inside-Joke Prompts** *(Things You Lie About, Bad First-Date Spots, Excuses for Being Late)*
- **No-Repeat Deck Tracking:** Each room shuffles the enabled Topic Pool and never repeats a Cover Grid within a session until the entire pool is exhausted.

### 5.2 Multiplayer Custom Grid Builder *(Digital Upgrade of the Wipe-Clean Card)*
When the Host enables **Custom Grid Round**:
1. The Host (or Cell Lead) enters a **Category Title** (e.g., `"People from College"` or `"Dishes at Mom's House"`).
2. Every player's phone immediately prompts them to submit **`⌈16 / N⌉` words** (`2`–`6` words per player depending on player count).
3. Server deduplicates case-insensitively, trims to `16` unique entries (letting the Host/players top up if duplicates collapsed the count below 16), shuffles their `A1`–`D4` coordinates, and launches the round!
4. **Why This Beats the Physical Dry-Erase Card:** In 20 seconds, everyone co-authors the grid simultaneously—and *no single player* wrote all 16 words.

---

## 6. Component & Asset Checklist (Virtual Edition)

- [ ] **8+ Operative Avatar Badges** — Stylized espionage character portraits so every seat on the TV ring has an unmistakable silhouette and color accent.
- [ ] **Role Dossier Cards (Phone Hold-to-Reveal)** — `OPERATIVE` clearance card (highlighting the secret Target cell inside the `4×4` mini-grid) and `THE MOLE` infiltrator dossier (warning emblem + unhighlighted `4×4` mini-grid).
- [ ] **Central `4×4` Cover Grid Board (TV Stage)** — Crisp 16-tile matrix (`A1`–`D4` subtle corner coordinates) with 3D flip-to-redacted animation (`7–8p`), wrong-guess strike state (`3p`), and final Target spotlight reveal.
- [ ] **80+ Original `4×4` Topic Matrices** — Verified for multi-axis semantic overlap, zero Big Potato verbatim grid copying, and `≤ 18`-character TV legibility.
- [ ] **Procedural Web Audio Cues (TV Only)** — Classified briefing chime, Signal lock-in thud, redaction shutter slam, heartbeat vote-lock riser, accusation beam stinger, and decode win/burn fanfare.

---

## 7. Confirmed Design Decisions

All foundational design decisions are locked for implementation:
1. **Title & Aesthetic Theme:** **Dead Drop** (*Espionage Briefing Noir*: **Operatives** vs. **The Mole**, **Cell Lead**, `4×4` **Cover Grid**, **Target**, **Signal**).
2. **Clue Delivery Default:** **Spoken-Out-Loud (Zero Typing)** — active speaker says one word aloud and taps **Signal Spoken** (or Host advances) to step clockwise; optional **Typed Signal Chips** mode remains available off-by-default for remote play.
3. **Voting Mechanic Default:** **Live Countdown Burn Vote** (`30s` default countdown, host-configurable) displaying **live votes on the TV** so players can move their votes around freely until the timer expires (with optional **Blind Simultaneous Vote** lobby toggle).
4. **End-of-Match `≥ 5` Point Ties:** **Sudden-Death Overtime Round** until one player holds the outright highest score (with Shared Win as an optional lobby setting).
