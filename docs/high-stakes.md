# HIGH STAKES — Virtual Adaptation Specification (*Wits & Wagers*)

**High Stakes** (`highstakes`) is PartyBox's 100% original living-room TV + Phone trivia-wagering party game inspired by the mechanics of *Wits & Wagers* (designed by Dominic Crapuchettes). Everyone secretly guesses a numeric trivia answer on their phone—you don't need to know the answer, you just need to **bet on who got closest without going over** on a live Monte Carlo Casino Payout Mat!

---

## 1. Core Loop & Match Structure

- **Players:** `3–10` players (individual bankrolls; scales cleanly with zero downtime)
- **Playtime:** ~15–20 minutes
- **Match Length Presets (`total_rounds`):**
  - **Quick (`5` Questions)** — fast warm-up
  - **Classic (`7` Questions, default)** — official 7-question arc with a climactic Final Question
  - **Marathon (`10` Questions)** — extended high-roller night
- **Bankroll & Chips:**
  - Every player starts at **`$0` Bankroll** (or starts with 2 permanent **Free Base Tokens**, worth `1` chip each, returned at the start of every round and never lost!).
  - Wait — to make Round 1 extra exciting, every player starts with **`2` Bankroll Chips** PLUS their **2 Permanent Free Base Tokens** (so players can already risk 1–2 extra chips in Round 1, or play it safe with their 2 Free Base Tokens!). Wait: let's verify official Wits & Wagers Deluxe vs Party:
    - Official *Wits & Wagers*: everyone starts with `0` bankroll chips in Round 1 (playing purely with their 2 reusable betting tokens, worth 1 each), then from Round 2 onward they can press their luck by wagering earned bankroll chips on top of their 2 betting tokens!
    - Starting at **`0` Bankroll Chips** with **2 Permanent Free Base Tokens (`1` each)** is 100% faithful to official *Wits & Wagers* AND guarantees Round 1 is super fast & approachable (tap 2 slots, hit Lock Bets!), while Rounds 2–7 escalate dramatically as bankrolls snowball into triple digits!

---

## 2. Phases & State Machine

```mermaid
stateDiagram-v2
    [*] --> lobby
    lobby --> intro : host.start_game (unless skip_intro)
    lobby --> guess : host.start_game (skip_intro)
    intro --> guess : host.advance_intro / host.skip_intro
    guess --> wager : all players submit guess OR timer expires OR host.hs_lock_guesses
    wager --> round_result : all players lock bets OR timer expires OR host.hs_lock_wagers
    round_result --> guess : host.next_round (round < total_rounds)
    round_result --> game_over : host.next_round (round == total_rounds)
    game_over --> lobby : host.play_again
```

### Phase 1: Secret Numeric Guess (`guess`)
- TV displays the current **Question** (`Q1 of 7`), category pack badge, unit badge (e.g., `YEAR`, `FEET`, `MILES`, `%`, `COUNT`), optional countdown timer (`35s` default; configurable `0s / 25s / 35s / 50s`), and player lock-in checkmarks.
- Each phone shows the question, unit hint, and a large tactile **Numeric Keypad / Number Input** (accepts non-negative integers `0` to `999,999,999`).
- **Zero-Secret-Leakage:** Neither the TV nor any phone sees other players' guesses until `wager`, and **no client ever receives `answer` or `factoid` until `round_result`**.
- **Auto-Advance:** Advances immediately to `wager` as soon as all connected players submit a guess (or when the timer expires / Host taps **Lock Guesses**). If a player misses the timer without guessing, they simply have no card on the mat that round, but still get to place both wagers in `wager`!

### Phase 2: The Casino Payout Mat (`wager`)
- The server sorts all submitted guesses **ascending** (`lowest → highest`) and merges **identical guesses into a single stacked slot**!
- **Slot 0 (Far Left) is always `ALL TOO HIGH` (`6:1`)**: represents *"the true answer is strictly LOWER than every player's guess"*.
- **Symmetric Centered Odds Pyramid (`1..K` unique guess slots):**
  - Let `K` be the count of unique guess slots (`indices 1..K`), centered around `mid = (K + 1) / 2.0`:
  - **Odd `K`:**
    - Distance `d = |i - center|` (`0, 1, 2, ...`):
    - `d = 0` → **`2:1`**
    - `d = 1` → **`3:1`**
    - `d = 2` → **`4:1`**
    - `d = 3` → **`5:1`**
    - `d >= 4` → **`6:1`**
  - **Even `K`:**
    - Distance from center pair (`0, 1, 2, ...`, where the two middle slots have `d = 0`):
    - `d = 0` → **`3:1`**
    - `d = 1` → **`4:1`**
    - `d = 2` → **`5:1`**
    - `d >= 3` → **`6:1`**
  - Examples:
    - `K = 1`: `[ALL TOO HIGH 6:1] [2:1]`
    - `K = 2`: `[ALL TOO HIGH 6:1] [3:1] [3:1]`
    - `K = 3`: `[ALL TOO HIGH 6:1] [3:1] [2:1] [3:1]`
    - `K = 4`: `[ALL TOO HIGH 6:1] [4:1] [3:1] [3:1] [4:1]`
    - `K = 5`: `[ALL TOO HIGH 6:1] [4:1] [3:1] [2:1] [3:1] [4:1]`
    - `K = 6`: `[ALL TOO HIGH 6:1] [5:1] [4:1] [3:1] [3:1] [4:1] [5:1]`
    - `K = 7`: `[ALL TOO HIGH 6:1] [5:1] [4:1] [3:1] [2:1] [3:1] [4:1] [5:1]`
    - `K = 8`: `[ALL TOO HIGH 6:1] [6:1] [5:1] [4:1] [3:1] [3:1] [4:1] [5:1] [6:1]`
    - `K = 9`: `[ALL TOO HIGH 6:1] [6:1] [5:1] [4:1] [3:1] [2:1] [3:1] [4:1] [5:1] [6:1]`
    - `K = 10`: `[ALL TOO HIGH 6:1] [6:1] [5:1] [4:1] [3:1] [3:1] [4:1] [5:1] [6:1] [6:1]`
- **Live Wagering (`player.hs_place_bet` & `player.hs_lock_bets`):**
  - Each player has **2 Bet Slots** (`Bet 0` and `Bet 1`).
  - For each bet, the player chooses:
    - `slot_index` (`0` = `ALL TOO HIGH`, or `1..K` = any guess slot; both bets CAN be on the same slot!)
    - `extra_chips` (`0..bankroll`, with `bet[0].extra_chips + bet[1].extra_chips <= player.bankroll`).
  - **Live TV Felt Mat:** As players place or adjust their bets before locking (or before the countdown timer expires), colored poker-chip stacks appear live on the TV's emerald Casino Payout Mat—sparking instant table talk, bluffing, and last-second shifts!
  - Players tap **LOCK BETS** when ready; when all connected players lock (or timer hits `0` / Host taps **Reveal Answer**), the round resolves! *(If a player forgot to place a bet before timeout, unplaced bets simply remain off the table with `0` risk.)*

### Phase 3: Answer Reveal & Chip Payout (`round_result`)
1. **Determine Winning Slot:**
   - Find the highest unique guess `g <= answer`.
   - If such a guess exists, its slot index (`1..K`) is the **Winning Slot**!
   - Otherwise (every submitted guess is strictly `> answer`, or no guesses were submitted), Slot `0` (**`ALL TOO HIGH 6:1`**) is the **Winning Slot**!
2. **Award Closest-Guess Bonus (`+3` Chips):**
   - If the Winning Slot is `1..K`, every player whose guess is in that slot receives **`+3` Chips** (and increments `closest_guesses`).
   - If `ALL TOO HIGH` (`0`) wins, no Closest-Guess Bonus is awarded.
3. **Settle Each Placed Bet (`b` in `{0, 1}`):**
   - Let `odds` be the winning slot's payout multiplier (`2..6`), `free = 1`, `extra = b.extra_chips`.
   - **If `b.slot_index == winning_slot` (WIN!):**
     - Payout profit = `(free + extra) * odds`
     - Player keeps their risked `extra` stake AND adds `(1 + extra) * odds` to their Bankroll!
   - **If `b.slot_index != winning_slot` (LOSS):**
     - Player loses `extra` from their Bankroll (`-extra`). The permanent Free Base Token (`1`) is never lost.
   - Bankroll is clamped `>= 0` (invariant already holds since `extra0 + extra1 <= bankroll`).
4. TV displays the dramatic **TRUE ANSWER**, the 1-sentence **Did You Know?** factoid, the illuminated Winning Slot on the Casino Felt Mat, and every player's **Round Delta (`+18`, `-4`, `+3 Closest!`)** and updated **Bankroll Leaderboard**.

### Phase 4: Match Complete (`game_over`)
- After Question `total_rounds`, players are ranked by:
  1. Highest **Bankroll (`$`)**
  2. Most **Closest-Guess Bonuses**
  3. Shared victory if still tied.
- Match result is recorded into `leaderboard.yaml` Hall of Fame (`game_id: "highstakes"`, tracking `wins`, `games_played`, `closest_guesses`, `high_roller` badge if final bankroll `>= 50`).

---

## 3. Question Bank (120 Original Questions across 4 Toggleable Packs)

| Pack ID | Display Name | Count | Topics |
| :--- | :--- | :---: | :--- |
| `world` | **World, History & Landmarks** | 30 | Monuments, bridges, dates, geography, oceans, cities |
| `science` | **Science, Space & Nature** | 30 | Planets, animals, human body, inventions, speeds, depths |
| `pop_culture` | **Movies, Music & Games** | 30 | Cinema, video games, music, books, sports, records |
| `everyday` | **Food, Quirks & Everyday Numbers** | 30 | Kitchen math, everyday objects, transit, quirky facts |

Every question includes:
- `id` (unique string)
- `pack` (`world` | `science` | `pop_culture` | `everyday`)
- `prompt` (clear, unambiguous phrasing specifying exact units)
- `unit` (short uppercase badge shown on TV & Phone keypad, e.g., `FEET`, `YEAR`, `MILES`, `KEYS`, `MINUTES`)
- `answer` (exact verifiable non-negative integer)
- `factoid` (engaging 1-sentence reveal note shown only during `round_result`)

---

## 4. Wire Protocol & Full CLI Parity

### WebSocket Commands (`ProtocolVersion = 11`)
- `host.set_options` — supports `total_rounds` (`5|7|10`), `hs_packs` (`[]string`), `hs_guess_timer_sec` (`0|25|35|50`), `hs_wager_timer_sec` (`0|30|45|60`), `skip_intro` (`bool`).
- `host.hs_lock_guesses` — Host Phone / TV override to end `guess` early and deal the Payout Mat (`partybox host hs-lock-guesses`).
- `host.hs_lock_wagers` — Host Phone / TV override to end `wager` early and reveal the Answer (`partybox host hs-lock-wagers`).
- `host.next_round` — shared command advancing `round_result → guess` or `game_over`.
- `player.hs_submit_guess` — submits secret integer guess (`partybox player hs-guess --value N`).
- `player.hs_place_bet` — sets Bet 0 or Bet 1 target slot + optional risked bankroll chips (`partybox player hs-bet --bet 0 --slot 2 --extra 5`).
- `player.hs_lock_bets` — locks the player's bets for the round (`partybox player hs-lock-bets`).
