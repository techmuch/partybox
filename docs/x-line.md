# X-Line — PartyBox Living-Room TV + Phone Adaptation of *Take a Number (X nimmt!)*

**X-Line** is PartyBox's 100% original, copyright-clean living-room adaptation inspired by Wolfgang Kramer & Reinhard Staupe's strategic card game *X nimmt!* (*Take a Number*, published by AMIGO).

---

## 1. Core Theme & Terminology

| Classic Concept | X-Line Original Equivalent |
| :--- | :--- |
| Deck `1..100` | **100 Numbered Power Cells (`1..100`)** with Hazard Bolts (`1 / 2 / 3 / 5 / 7 ⚡`) |
| 3 Variable Center Rows (`3, 4, 5`) | **3 Tiered Bus Lanes (`CAP 3`, `CAP 4`, `CAP 5`)** |
| Personal "X Row" | **Personal `X-LINE` Buffer** (face-up ascending row in front of each player) |
| Set-Aside Double-Penalty Pile | **`2×` Surge Pile** (broken `X-LINE` cards score **DOUBLE Hazard Bolts**!) |

---

## 2. Official Mechanics Implemented Faithfully

### 2.1 Setup (`2–4` Players)
- Deck of **100 cards (`1..100`)**: `#55 = 7 ⚡`, multiples of `11 = 5 ⚡`, multiples of `10 = 3 ⚡`, endings in `5 = 2 ⚡`, all others `1 ⚡`.
- **3 Center Lanes** with strict capacities **`3`, `4`, and `5`** (1 starting card face-up in each lane, sorted ascending top-to-bottom).
- Each player receives **8 hidden hand cards** on their phone and an empty personal **`X-LINE`** displayed publicly on the TV.

### 2.2 Turn Flow (`pick_card` → Ascending Resolution → `choose_row` / `feed_xrow`)
1. **Simultaneous Pick (`pick_card`):** Every player secretly picks 1 card from their hand (`player.play_card`).
2. **Ascending Resolution (`lowest → highest`):**
   - Each card places onto the center lane with the highest rightmost card strictly lower than it.
   - **Row Overflow (`len == capacity`):** If the lane already holds `3`, `4`, or `5` cards respectively, the player **takes all cards from that lane INTO THEIR HAND**, and their played card starts the fresh lane.
   - **Too Low (`choose_row`):** If the card is lower than ALL 3 lane ends, resolution pauses so that player chooses which of the 3 lanes to take into their hand; their low card starts the fresh lane.
3. **Feeding the Personal `X-LINE` (`feed_xrow`):**
   - Immediately after taking any center lane into their hand, that player MUST select **1 card from their hand** (`player.feed_xrow`) to place face-up into their personal **`X-LINE`**.
   - **Ascending Order:** If empty or higher than the rightmost card in their `X-LINE`, it appends cleanly.
   - **Breaking the `X-LINE` (`2×` Double Penalty!):** If the chosen card is *lower* than the rightmost card in their `X-LINE`, all cards currently in their `X-LINE` are swept into their **`2×` Surge Pile** (worth **DOUBLE** Hazard Bolts at round end!), and the new card starts a fresh `X-LINE`!

### 2.3 Round End & Scoring
- A round ends immediately after a turn in which **any player empties their hand (`0` cards left)**!
- Round Penalty = `1× ⚡` (leftover hand cards) + `1× ⚡` (active `X-LINE` cards) + **`2× ⚡`** (broken `X-LINE` Surge Pile cards).
- Standard match runs **2 Rounds** (configurable `1`, `2`, or `3` rounds in lobby). **Lowest total Hazard Bolts wins!**
