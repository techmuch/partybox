# The Chameleon: Components & Parts Inventory

This document catalogs every physical and logical component in the official *The Chameleon* retail box, exact quantities, the internal geometry of the two-stage coordinate cipher, how components scale across 3–8 players, and which physical artifacts exist solely to solve analog secrecy problems.

---

## 1. Master Component Inventory (Standard Retail Edition)

| Component | Qty | Breakdown / Details |
| :--- | :---: | :--- |
| **Topic Cards** | 40 *(double-sided)* | **80 distinct topics** total; each side displays a category banner and a `4×4` grid (`A1`–`D4`) of **16 related words** (`1,280` words total). |
| **Blue Code Cards** | 7 | Identical blue card backs; front displays the **Blue `6×8` coordinate cipher table** (`48` cells mapping dice rolls to `A1`–`D4`). |
| **Green Code Cards** | 7 | Identical green card backs; front displays the **Green `6×8` coordinate cipher table** (a different permutation from the Blue cipher). |
| **Chameleon Cards** | 2 | **1 Blue-backed** Chameleon Card + **1 Green-backed** Chameleon Card, matching the respective Code Card decks so roles are indistinguishable face-down. |
| **Yellow 6-Sided Die (`d6`)** | 1 | Custom yellow standard cube numbered `1`–`6`; selects the **column** (`1`–`6`) on a Code Card. |
| **Blue 8-Sided Die (`d8`)** | 1 | Custom blue octahedron numbered `1`–`8`; selects the **row** (`1`–`8`) on a Code Card. |
| **Dry-Wipe Custom Topic Card** | 1 | Blank `4×4` (`A1`–`D4`) laminated Topic Card with a write-on category header for custom group-created topics. |
| **Dry-Erase Marker** | 1 | Felt-tip erasable pen with cap eraser for filling in the Custom Topic Card. |
| **Rulebook** | 1 | Fold-out rules leaflet covering 4–6 standard play, 3-player and 7–8-player rules, and the optional 5-point scoring system. |

### Notable Official Editions & Spin-Offs
- **Travel Edition (Compact Tin):** Streamlined to **20 double-sided Topic Cards** (`40` topics), `1` color set of Code + Chameleon cards, and the two dice.
- **The Chameleon: Booster Pack:** Expansion pack adding **40 additional double-sided Topic Cards** (`80` new topics / `1,280` new words).
- **The Chameleon: Pictures:** Replaces word grids, dice, and Code Cards with `4×4` **Picture Cards** and physical **Magic Reveal Sleeves** (opaque slotted envelopes where `N - 1` sleeves unmask the target window and `1` Chameleon sleeve masks all windows).

---

## 2. Player-Count Distribution & Setup Table

In every round, **only one color deck** (either **Blue** *or* **Green**) is used, and the dealer constructs an exact **`N`-card packet** matching the active player count (`N`) so that **strictly 1 Chameleon is guaranteed in play every round**:

| Players (`N`) | Active Deck Color | Code Cards Used | Chameleon Cards Used | Unused Same-Color Code Cards *(Set Aside)* | Active Player-Count Rule Adjustments |
| :---: | :---: | :---: | :---: | :---: | :--- |
| **3** | Blue *or* Green | **2** | **1** | 5 | **Double-Guess Buff:** Caught Chameleon gets **2 guesses** at the secret word instead of 1. |
| **4** | Blue *or* Green | **3** | **1** | 4 | Standard rules (Topic Card stays face-up; 1 escape guess). |
| **5** | Blue *or* Green | **4** | **1** | 3 | Standard rules (Topic Card stays face-up; 1 escape guess). |
| **6** | Blue *or* Green | **5** | **1** | 2 | Standard rules (Topic Card stays face-up; 1 escape guess). |
| **7** | Blue *or* Green | **6** | **1** | 1 | **Memory Blackout:** Dealer flips Topic Card **face-down** immediately after the 7th clue (before debate, voting, and guessing). |
| **8** | Blue *or* Green | **7** | **1** | 0 | **Memory Blackout:** Dealer flips Topic Card **face-down** immediately after the 8th clue (before debate, voting, and guessing). |

> [!IMPORTANT]
> **Exact Packet Sizing Is Mandatory:** Unlike games such as *One Night Ultimate Werewolf* (which leave undealt center cards to create role-existence uncertainty), *The Chameleon* **never** leaves extra cards in the round packet. Every round has **exactly `1` Chameleon and `N - 1` Insiders (Detectives)**.

---

## 3. Detailed Anatomy of Each Element

### 3.1 Topic Cards (The Public `4×4` Word Matrix)

Every Topic Card sits face-up in the center of the table so **all players—including the Chameleon—can inspect all 16 candidate words**.

```text
+-------------------------------------------------------------------+
|                          CATEGORY: PHOBIAS                        |
+------+---------------+---------------+---------------+------------+
|      |       A       |       B       |       C       |     D      |
+------+---------------+---------------+---------------+------------+
|  1   |    Spiders    |    Heights    |   Darkness    |   Clowns   |
+------+---------------+---------------+---------------+------------+
|  2   |    Snakes     |    Flying     |    Germs      |   Blood    |
+------+---------------+---------------+---------------+------------+
|  3   |    Needles    |  Small Spaces |    Sharks     |   Ghosts   |
+------+---------------+---------------+---------------+------------+
|  4   |     Dogs      |     Fire      |    Crowds     |  Dentists  |
+------+---------------+---------------+---------------+------------+
```

- **Header Banner:** High-contrast category name (e.g., *Film Genres*, *Mythical Creatures*, *Zoo Animals*, *Inventions*, *Foods*, *Countries*, *Musical Instruments*, *Sports*).
- **Coordinate Axes:**
  - **Columns:** Labeled **`A`**, **`B`**, **`C`**, **`D`** across the top (`4` columns).
  - **Rows:** Labeled **`1`**, **`2`**, **`3`**, **`4`** down the left edge (`4` rows) *(or printed inline in each cell corner as `A1`..`D4` for fast scanning from any seat angle)*.
- **Double-Sided Economy:** Printing topics on both sides doubles content density (`40` cards = `80` topics). Dealers flip or draw from the bottom of the stack so the next topic isn't spoiled prematurely.

### 3.2 Code Cards (The Secret `6×8` Cipher Matrix)

The Code Card is the physical cryptographic key that lets `N - 1` players independently resolve the public dice roll to the same secret word without a moderator.

```text
+-------------------------------------------------------+
|                   CODE CARD (BLUE SET)                |
|             YELLOW DIE (1 - 6) -> COLUMNS             |
+--------+-------+-------+-------+-------+-------+------+
| BLUE v |   1   |   2   |   3   |   4   |   5   |  6   |
+--------+-------+-------+-------+-------+-------+------+
|   1    |  B3   |  D1   |  A4   |  C2   |  A1   |  D4  |
|   2    |  C1   |  A2   |  D3   |  B1   |  C4   |  B2  |
|   3    |  A3   |  C3   |  B4   |  D2   |  A2   |  C1  |
|   4    |  D4   |  B1   |  C2   |  A1   |  D3   |  B3  |
|   5    |  B2   |  D2   |  A1   |  C4   |  B4   |  A4  |
|   6    |  C3   |  A4   |  D1   |  B3   |  C2   |  D2  |
|   7    |  A2   |  C4   |  B2   |  D4   |  A3   |  B1  |
|   8    |  D1   |  B4   |  C1   |  A3   |  D3   |  C3  |
+--------+-------+-------+-------+-------+-------+------+
```
*(Illustrative balanced `6×8` permutation where each of the 16 coordinates `A1`–`D4` appears exactly 3 times.)*

- **Dimensions of the Lookup Table:**
  - **Horizontal Axis (Yellow Header):** Columns `1` through `6`, keyed to the **Yellow `d6`**.
  - **Vertical Axis (Blue Sidebar):** Rows `1` through `8`, keyed to the **Blue `d8`**.
  - **Total Cells:** `6 × 8 = 48` cells.
- **Exact Uniform Distribution (`48 / 16 = 3`):**
  - Every one of the 16 Topic Card coordinates (`A1`..`D4`) appears **exactly 3 times** across the 48 cells.
  - Because a fair `d6` (`1/6`) and fair `d8` (`1/8`) produce `48` equiprobable outcomes (`1/48` each), every word on the Topic Card has an exact **`3/48 = 1/16 = 6.25%`** selection probability.
- **Identical Within Color, Distinct Across Colors:**
  - All **7 Blue Code Cards** print the **exact same** `6×8` matrix so every Insider lands on the same coordinate.
  - All **7 Green Code Cards** share a **second, completely scrambled** `6×8` matrix.
- **Why Two Color Decks Exist (Blue vs. Green):**
  1. **Anti-Memorization:** If the same `(Yellow 4, Blue 1) → C2` roll appears later in the night when a sharp-memoried Insider is now the Chameleon, alternating between Blue and Green cipher decks prevents them from remembering what `(4, 1)` mapped to earlier.
  2. **Round-Over-Round Speed:** While Round `k` plays out with the Blue packet, the next dealer can pre-count and shuffle the `N`-card Green packet for Round `k + 1`.

### 3.3 The Chameleon Cards (2 Total: 1 Blue, 1 Green)

- **Back Design:** Indistinguishable from the corresponding color's Code Cards (full-bleed pattern to hide edge wear).
- **Front Design:** Displays a bold chameleon illustration and text (*"YOU ARE THE CHAMELEON"*), containing **zero coordinate table**.
- **Ergonomic Detail:** Often includes decoy visual framing / border weight similar to a Code Card from peripheral angles so neighbors cannot detect role differences via card-face brightness reflection.

### 3.4 Polyhedral Coordinate Dice (Yellow `d6` + Blue `d8`)

- **Why `d6 + d8` Instead of Two `d4`s or Two `d16` Spinners:**
  1. **Indirection Requirement:** If dice directly rolled `A–D` and `1–4`, the Chameleon would read the secret word directly off the dice! Even with numeric `1–4 × 1–4` (`16`-cell cipher), a `4×4` table has a `1-to-1` correspondence that players subconsciously memorize far more easily than a `48`-cell `3-to-1` homomorphic cipher.
  2. **Physical Rolling Feel:** Standard `d4` tetrahedrons roll poorly ("caltrops" that thud flat on tables), whereas a `d6` and `d8` tumble cleanly across a table and are color-coded (**Yellow** and **Blue**) to eliminate axis ambiguity (`"Is the 3 the row or the column?"`).

### 3.5 Dry-Wipe Custom Topic Card & Marker

- Same physical dimensions and `A1`–`D4` layout as standard Topic Cards, laminated with gloss dry-erase coating.
- Enables groups to invent hyper-local categories (*"Teachers at Our School"*, *"Movies We Watched Together"*, *"Startup Buzzwords"*, *"Dishes at Thanksgiving"*), dramatically increasing social comedy and replayability.

---

## 4. Physical Failure Modes vs. Digital Elimination

When translating *The Chameleon* into a virtual living-room game, understanding **which physical components are pure gameplay** versus **which are analog scaffolding** is critical:

| Physical Friction / Error Mode | How It Breaks a Tabletop Round | How Virtual Adaptation Solves It |
| :--- | :--- | :--- |
| **Axis Swap Error** *(when both `d6` and `d8` roll `≤ 6`, e.g., Yellow `5`, Blue `2` read as `(2, 5)`)* | One Insider reads the wrong secret word, gives a bizarre clue, gets voted out as the Chameleon, and ruins the round. | **100% Eliminated:** The authoritative server selects `secret_word_index ∈ [0..15]` directly and highlights the exact word on Insiders' phones. |
| **Eye-Gaze / Posture Betrayal** | Insiders glance once at `C2` and relax; the Chameleon scans all 16 cells back-and-forth on the center card, visibly outing themselves. | **Symmetrical Phone Grid:** Every player's phone renders the full `4×4` grid (highlighted for Insiders, unhighlighted for the Chameleon) so everyone exhibits identical reading posture. |
| **Mismatched Deck Backs** *(accidentally shuffling the Green Chameleon into Blue Code Cards)* | Everyone sees who received the odd-colored card back before the dice even roll. | **100% Eliminated:** Digital role assignment via private WebSocket projections. |
| **Packet Count Mistake** *(dealing from all 8 cards in a 5-player game)* | `3/8` (`37.5%`) of rounds accidentally have **no Chameleon at all**, causing total confusion during voting. | **100% Eliminated:** Server deterministically assigns `1` Chameleon and `N - 1` Insiders among connected active seats. |
| **Forgotten 7–8 Player Card Flip** | Dealer forgets to turn the Topic Card face-down after Clue 7/8, making the Chameleon's escape guess trivially easy. | **Automated Phase Transition:** Server automatically triggers the `7–8p` Grid Blackout state on TV and phones the instant the final clue locks in. |
| **Single-Marker Bottleneck on Custom Cards** | One person writes all 16 words while everyone waits 4 minutes—and the author knows the subtle nuances of every word. | **Parallel Phone Submission:** Each player privately submits `2–4` words on their phone in 20 seconds to assemble a crowd-sourced 16-word board. |
