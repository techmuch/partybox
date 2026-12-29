# Midnight Swap — Rules, Role Roster & Architecture Specification

**Midnight Swap** (`midnightswap`) is PartyBox's **10th bundled living-room TV + Phone game**—a 100% original, copyright-clean Gothic lantern-noir rapid social deduction game for **`3–10` players**, inspired by the mechanics of *One Night Ultimate Werewolf*.

---

## 1. Core Concept & Living-Room Upgrade

In tabletop play, *One Night Ultimate Werewolf* forces everyone to keep their eyes squeezed shut while players reach across the table—constantly creating accidental elbow-bumps, card-rustling tells, and misremembered swap orders.

**PartyBox turns it into a seamless 5-minute living-room thriller:**
- **Zero eyes-closed tells:** Everyone keeps their eyes open looking at their own phone during the silent **Night Phase**.
- **Anti-Oracle Timing Shield:** When a wake role is sitting unassigned in the 3 Center cards, the authoritative Go server automatically holds that night step for a realistic `4.5s` timer before advancing—so players can NEVER deduce which roles are in the Center from pacing!
- **Animated Night Swap Replay:** At Day's end, the TV reveals every player's **Starting Role → Final Role**, flips the **3 Center Cards**, and prints the complete step-by-step **Night Action Replay** so the whole room sees exactly who swapped whom!

---

## 2. Role Roster & Canonical Night Wake Order (11 Roles)

Every game deals **`N + 3` role cards**: `1` face-down card to each of the `N` players, plus **`3` Center cards** (`Center 1`, `Center 2`, `Center 3`).

> **Golden Rule:** Your winning team is determined strictly by the **FINAL card** in front of you at Vote Resolution—even if you never knew your card was swapped during the night!

| Wake Order | Role | Team | Night Action |
| :---: | :--- | :--- | :--- |
| **1** | **Shadow** *(×2)* | Shadow | Sees fellow Shadow(s). If **Lone Shadow** (other Shadow is in the Center), may peek at **1 Center card**. |
| **2** | **Acolyte** *(×1)* | Shadow | Privately learns who the Shadows are (Shadows do NOT know the Acolyte!). |
| **3** | **Lantern Twin** *(×2)* | Town | Privately sees the other Lantern Twin (or learns the other Twin is in the Center). |
| **4** | **Oracle** *(×1)* | Town | Inspects **1 other player's card** OR **2 Center cards**. |
| **5** | **Pickpocket** *(×1)* | Town* | May swap cards with **1 other player** and **peek at their new card** (joining that new role's team!). |
| **6** | **Trickster** *(×1)* | Town | May swap **two OTHER players' cards** blindly (without seeing either card). |
| **7** | **Sleepwalker** *(×1)* | Town* | Must swap their own card blindly with **1 Center card** without looking! |
| **8** | **Night Owl** *(×1)* | Town | Wakes **last** and peeks at **their own current card** to see if they were swapped! |
| *Passive* | **Vigilante** *(×1)* | Town | Does not wake. If eliminated by vote, whoever the Vigilante voted for is **also eliminated immediately**. |
| *Passive* | **Jester** *(×1)* | Solo | Does not wake. Wins if **eliminated by the Day Vote**! |
| *Passive* | **Townsfolk** *(×1–3)* | Town | Pure deduction—no night power. |

### Built-In Presets (Auto-Sized to `N + 3` Cards for `3–10` Players)
- **`classic` (Classic Chaos — Default):** `2 Shadows`, `Oracle`, `Pickpocket`, `Trickster`, `Sleepwalker`, `Night Owl`, plus `Lantern Twins` / `Townsfolk` as player count scales.
- **`full_moon` (Full Moon Intrigue):** Adds `Acolyte`, `Jester`, and `Vigilante` alongside core swap chaos!
- **`twilight` (Paranoia Express):** Heavy swap deck (`Pickpocket`, `Trickster`, `Sleepwalker`, `Night Owl`, `Jester`, `2 Shadows`) with minimal info!

---

## 3. Exact Elimination & Win Conditions

1. **Vote Resolution:**
   - Every player secretly locks in **1 other player** to eliminate (no self-votes).
   - If **every player receives ≤ 1 vote** (e.g., a clockwise circle vote), **NO ONE dies**.
   - Otherwise, **every player tied for the highest vote count dies**.
   - **Vigilante Chain:** If any eliminated player holds the **Vigilante** as their **final role**, their vote target is **also eliminated**.
2. **Team Victory (Evaluated on Final Roles):**
   - **Jester Wins (Solo):** If a player whose final role is **Jester** dies, the Jester wins! *(If a Shadow ALSO died, both the Jester AND Town win; if ONLY the Jester died, ONLY the Jester wins.)*
   - **≥ 1 Shadow among players:**
     - ≥ 1 Shadow dies → **Town Wins!**
     - 0 Shadows die (and Jester did not win alone) → **Shadows Win!** (includes Acolyte)
   - **0 Shadows among players (all Shadows are in the Center!):**
     - **0 players die** → **Town Wins!** (*Peaceful Village Victory!*)
     - Someone dies & **Acolyte** is in play and **survived** (and a non-Jester Town player died) → **Acolyte (Shadow Team) Wins!**
     - Otherwise → **Nobody Wins!** (Innocent executed with no Shadows in Town.)

---

## 4. Zero-Secret-Leakage Projection Matrix

| Field | TV (`ViewerTV`) | Player Phone (`ViewerPlayer`) |
| :--- | :---: | :---: |
| `starting_role` / `current_role` | **Hidden** until `reveal` | Own `starting_role` only; `current_role` ONLY revealed at `reveal` (or via Pickpocket/Night Owl private night log) |
| `center_cards` | **Hidden** until `reveal` | **Hidden** until `reveal` (only specific peeked indices appear in private `night_log`) |
| `night_replay` | **Hidden** until `reveal` | **Hidden** until `reveal` |
| `votes` | **Hidden** until `reveal` (only `has_voted` count during `vote`) | Own `my_vote_target_id` only until `reveal` |

---

## 5. Wire Protocol & CLI Parity

| Wire Command | CLI Command | Description |
| :--- | :--- | :--- |
| `player.ms_night_action` | `partybox player ms-night --session ALIAS ...` | Submit active Night Role action (peek, swap, lone-wolf peek, or ack) |
| `player.ms_ready_vote` | `partybox player ms-ready-vote --session ALIAS` | Signal ready to end Day Debate and start the Final Vote |
| `player.ms_vote` | `partybox player ms-vote --session ALIAS <target_id>` | Cast secret elimination vote during `vote` phase |
| `host.ms_advance_night` | `partybox host ms-advance-night --session ALIAS` | Advance/skip current Night step from TV/Host Remote |
| `host.ms_start_vote` | `partybox host ms-start-vote --session ALIAS` | End Day Debate timer early and launch Final Vote |
| `host.set_options` | `partybox host set-options --ms-preset ... --debate-sec ...` | Configure preset (`classic`/`full_moon`/`twilight`), debate timer, Skip Intro |
