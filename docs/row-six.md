# Row Six — PartyBox Living-Room TV + Phone Adaptation of *Take 5 / 6 nimmt!*

**Row Six** is PartyBox's 100% original, copyright-clean high-voltage card adaptation inspired by Wolfgang Kramer's classic simultaneous-play game *6 nimmt!* (*Take 5!*).

---

## 1. Core Theme & Terminology

| Classic Concept | Row Six Original Equivalent |
| :--- | :--- |
| Deck `1..104` | **104 Numbered Power Cells (`1..104`)** |
| Bullheads (Penalty Points) | **Hazard Bolts (`⚡`)** — lowest total Hazard Bolts wins! |
| 4 Table Rows (`max 5 cards`) | **4 Live Bus Rows (`ROW 1`–`ROW 4`)** with glowing 6th-slot `⚡ OVERLOAD` alarm |
| 6th Card Penalty (*6 nimmt!*) | **6th-Slot Overload** — take all 5 cards in that row; your card starts the fresh row |
| Tactical Deck Variant | **Tactical Deck (`1 .. 10N+4`)** — restricts the deck cleanly to exact player count for card counting |

---

## 2. Exact Hazard Bolt (`⚡`) Scoring Table

Every card `n` in `1..104` has deterministic Hazard Bolt value:

| Card Number | Hazard Bolts (`⚡`) | Visual Tier |
| :--- | :---: | :--- |
| `55` | **7 ⚡** | Molten Magenta Super-Hazard |
| Multiples of `11` (`11, 22, 33, 44, 66, 77, 88, 99`) | **5 ⚡** | Crimson High-Voltage |
| Multiples of `10` (`10, 20, 30, 40, 50, 60, 70, 80, 90, 100`) | **3 ⚡** | Amber Surge |
| Multiples of `5` ending in `5` (except `55`) | **2 ⚡** | Cyan Charge |
| All other numbers | **1 ⚡** | Slate Standard |

---

## 3. Official Gameplay & Turn Resolution

1. **Setup (`2–10` Players):**
   - Standard deck uses `1..104`; optional **Tactical Deck** uses `1 .. (10 × players + 4)`.
   - Deal `10` cards privately to each player's phone and place `4` starting cards face-up (sorted ascending top-to-bottom across `ROW 1`–`ROW 4`) on the TV.
2. **Simultaneous Card Pick (`pick_card`):**
   - All players secretly select 1 card from their hand on their phone (changeable until the last player picks).
3. **Ascending Resolution (`lowest → highest`):**
   - **Ascending Rule:** Card must go onto a row whose rightmost card is lower than the played card.
   - **Smallest Difference Rule:** Among valid rows, it MUST go onto the row with the highest rightmost card (smallest positive difference).
   - **6th-Slot Overload ("Take 5!"):** If the target row already holds **5 cards**, the player takes all 5 cards into their penalty total and their played card becomes the new 1st card of that row.
   - **Too Low (`choose_row`):** If the played card is lower than the rightmost card of ALL 4 rows, resolution pauses so that player chooses which of the 4 rows to absorb into their penalty total; their low card starts the fresh row, and the remaining played cards immediately finish resolving in ascending order!
4. **Hand Summary & Match Victory:**
   - After all 10 cards are played, the TV displays the **Hand Summary** (`hand_summary`).
   - Configurable match threshold: **`66 ⚡` Classic** (default), **`33 ⚡` Quick**, or **`1 Hand` Blitz** (`target_bolts: 0`).
   - As soon as any player reaches or exceeds the threshold at the end of a hand (or after Hand 1 in Blitz), the game ends and the player(s) with the **LOWEST total Hazard Bolts** win!

---

## 4. Zero-Secret-Leakage & Zero-Keyboard Raspberry Pi Standards

- **Zero-Secret-Leakage:** TV NEVER receives players' private hands or unrevealed pending picks during `pick_card`. Players ONLY receive their own `self.hand` and `self.my_picked_card`.
- **Zero-Keyboard Host Phone Remote:** Match length (`66⚡` / `33⚡` / `1-Hand Blitz`), Tactical Deck toggle, Skip Intro, Start Match, Next Hand, Pause, Log, Takeover QR, Play Again, and PartyBox Home all operate 100% from the Host's phone.
