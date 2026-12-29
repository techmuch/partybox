# Last Clue Standing — Rules, Adaptation & Architecture Specification

**Last Clue Standing** (`lastclue`) is PartyBox's 9th bundled living-room TV + Phone game—a 100% original, copyright-clean cooperative word-association party game inspired by the mechanics of *Just One* (2019 Spiel des Jahres winner).

---

## 1. Core Concept & Living-Room Upgrade

In tabletop play, *Just One* requires physical dry-erase easels, markers, and asking the active Guesser to close their eyes while everyone whispers and compares clues.

**PartyBox eliminates every bit of physical friction:**
- **The Guesser NEVER closes their eyes:** The secret Mystery Word is sent **only** to Clue-Givers' phones—never to the TV and never to the Guesser's phone.
- **Automated Collision Zapping + Group Review:** The authoritative Go server detects exact duplicates, singular/plural matches, common word-family stems, typos (edit distance `≤ 1` on 5+ letter words), and clues matching the Mystery Word itself—while letting Clue-Givers privately toggle subtle word-family or foreign-language strikes on their phones before the surviving clues slam onto the TV's game-show podiums!
- **Dramatic TV Reveal:** Cancelled podiums drop glowing crimson **`⚡ ZAPPED`** shutters during guessing, then flip face-up after the guess so the entire room can laugh at who accidentally collided!

---

## 2. Official Ruleset & Edge Cases

| Parameter | Rule |
| :--- | :--- |
| **Player Count** | **`3–10` players** (strictly cooperative team score) |
| **3-Player Variant** | Official rule: Each of the 2 Clue-Givers submits **2 distinct clues** (`4` total clues on the board before collisions!). At `4–10` players, each Clue-Giver submits **1 clue**. |
| **Deck Length** | **`13` cards** (Classic official deck), or configurable **`7` cards (Quick)** / **`5` cards (Sprint)** |
| **Word Bank** | **`400` 100% original Mystery Words** across 4 toggleable packs (`Everyday & Objects`, `Places & Nature`, `Culture & Stories`, `Food, People & Concepts`) |
| **Turn Rotation** | Active Guesser rotates clockwise (`seat 0 → 1 → 2…`) every card |

### Phase Loop per Mystery Card
1. **`write_clues` — Simultaneous Secret Clue Entry:**
   - Clue-Givers see the Mystery Word privately on their phones and submit `1` single word (or `2` words in 3-player mode).
   - Server enforces single-word, non-empty clues (no spaces; rejects submitting identical words in your own 2-clue 3p hand).
2. **`review_clues` — Private Collision Zap & Group Veto:**
   - Once all Clue-Givers submit, the server automatically zaps:
     - **Exact & Case-Insensitive Matches** (`beacon` / `BEACON`)
     - **Plural & Word-Family Stems** (`horse` / `horses`, `swim` / `swimming`, `light` / `lighting`, `bake` / `baker`)
     - **Near-Spelling / Typo Collisions** (Levenshtein distance `≤ 1` on words of length `≥ 5`)
     - **Invalid Target Matches** (any clue that matches or shares a stem with the Mystery Word itself!)
   - Clue-Givers see ALL submitted clues on their phones and may tap any clue to manually **Strike** or **Restore** (e.g., catching *Prince / Princess* or foreign-language variants like *Green / Vert*).
   - **Zero-Spoiler Guarantee:** During `review_clues`, neither the TV nor the Guesser's phone receives ANY clue text or the Mystery Word!
   - Any Clue-Giver (or the Host) taps **`SEND TO TV ▸`** to lock the review and launch the surviving clues onto the TV podiums.
3. **`guess` — Live TV Podium Reveal & Single Shot:**
   - Surviving clues appear in high-contrast 10-foot TV game-show podiums; cancelled/invalid clues display red **`⚡ ZAPPED`** blackout shutters (text hidden!).
   - If `0` clues survive (**Total Wipeout**), the Guesser may take a blind shot or safely **PASS**.
   - The Active Guesser submits **one guess** on their phone (matched with case/plural/typo-tolerant fuzzy matching) OR taps **`PASS (SAFE)`**.
4. **`round_result` — Full Reveal & Official Scoring:**
   - **Correct Guess (`+1`):** Card moves to the **Won Pile** (`score++`), streak increments!
   - **Pass (`0` Penalty):** Current card is discarded cleanly; remaining deck is untouched (`streak = 0`).
   - **Wrong Guess (`-2` Potential Penalty):** Current card is lost **AND** the top card of the remaining face-down deck is burned unplayed (`burned++`, exact official rule! On the very last card when `0` cards remain in the deck, only the current card is lost).
   - TV reveals the gold Mystery Word and flips all **`⚡ ZAPPED`** podiums face-up so everyone sees the hilarious collisions!
5. **`game_over` — Co-op Team Rating & Hall of Fame:**
   - Triggers when `deck_remaining == 0`.
   - Performance tiers (scaled proportionally for 7-card and 5-card games; exact official brackets for 13-card Classic):
     - `13/13` (100%): **🏆 PERFECT HARMONY**
     - `12/13` (92%+): **✨ LEGENDARY**
     - `11/13` (84%+): **🔥 IMPRESSIVE**
     - `9–10/13` (69%+): **👍 SOLID SIGNAL** *(Co-op Hall of Fame Win!)*
     - `7–8/13` (53%+): **📡 GOOD START**
     - `4–6/13` (30%+): **⚡ STATIC INTERFERENCE**
     - `0–3/13` (<30%): **💥 TOTAL BLACKOUT**

---

## 3. Zero-Secret-Leakage Projection Matrix

| Field | TV (`ViewerTV`) | Active Guesser Phone | Clue-Giver Phone |
| :--- | :---: | :---: | :---: |
| `mystery_word` | **Hidden** until `round_result`/`game_over` | **Hidden** until `round_result`/`game_over` | Visible in `write_clues` & `review_clues` |
| Submitted clue text (`write_clues`) | **Hidden** (ready count only) | **Hidden** | Own submitted clues only |
| All clue texts (`review_clues`) | **Hidden** (auto-zap count only) | **Hidden** | Visible for group veto/restore |
| Surviving clue texts (`guess`) | **Visible** on TV podiums | **Visible** | Visible |
| Zapped clue texts (`guess`) | **Hidden** (`⚡ ZAPPED` shutter) | **Hidden** | Visible to Clue-Givers |
| All clue texts + Mystery Word (`round_result`/`game_over`) | **Visible** (full room reveal!) | **Visible** | Visible |

---

## 4. Wire Protocol & CLI Parity

| Wire Command | CLI Command | Description |
| :--- | :--- | :--- |
| `GET /api/lastclue/packs` | `partybox lastclue packs` | List the 4 original 100-word Mystery Word packs (400 words) |
| `player.lc_submit_clues` | `partybox player lc-clues --session ALIAS <word1> [word2]` | Clue-Giver submits 1 clue (or 2 in 3-player mode) |
| `player.lc_toggle_clue` | `partybox player lc-toggle-clue --session ALIAS <clue_index>` | Clue-Giver manually strikes/restores a clue during Review |
| `player.lc_approve_review` | `partybox player lc-approve --session ALIAS` | Lock review and send surviving clues to TV podiums |
| `player.lc_guess` | `partybox player lc-guess --session ALIAS <word>` | Active Guesser submits their 1 guess (or `--pass` to pass safely) |
| `host.lc_approve_review` | `partybox host lc-approve --session ALIAS` | Host Remote override to send surviving clues to TV |
| `host.lc_pass_guess` | `partybox host lc-pass --session ALIAS` | Host Remote override to pass the active Guesser's turn |
| `host.set_options` | `partybox host set-options --deck-size 13 --lastclue-packs ...` | Configure deck size (`5`/`7`/`13`), packs, and Skip Intro |
| `host.next_round` | `partybox host next-round --session ALIAS` | Deal the next Mystery Card after `round_result` |
