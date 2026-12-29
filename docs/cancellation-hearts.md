# Cancellation Hearts — PartyBox Living-Room TV + Phone Edition

**Cancellation Hearts** is PartyBox's living-room TV + Phone implementation of the beloved large-group double-deck trick-taking game (*Pagat.com* standard ruleset).

---

## 1. Core Setup & Double-Deck Deal (`4–10` Players)

- **Double Deck (`104` cards):** Two standard 52-card decks shuffled together (every rank & suit exists twice: `26` Hearts worth `1 pt` each + `2` Queens of Spades worth `13 pts` each = **`52` total penalty points**).
- **Deal & Kitty:**
  - **5–10 Players:** All 104 cards are dealt evenly (`20, 17, 14, 13, 11, 10` cards each). Any leftover cards (`104 % N`) sit face-down in the center as **The Kitty** and are automatically awarded to the winner of the **first won trick**!
  - **4 Players:** Each player is dealt `13` cards from the shuffled 104-card double deck (keeping hands crisp while preserving duplicate-card cancellations!).
- **Passing Rotation (3 Cards per Hand):**
  - Hand 1: **Pass 3 Left** → Hand 2: **Pass 3 Right** → Hand 3: **Pass 3 Across** → Hand 4: **Hold (No Pass)** (repeating).

---

## 2. Trick-Taking & The Cancellation Mechanic

1. **Following Suit & Hearts Rules:**
   - Lead rotates clockwise each hand; thereafter the previous trick's winner leads.
   - Players MUST follow the led suit if able; otherwise they may discard any legal card.
   - **No Blood on Trick 1:** Hearts and `Q♠` cannot be played on Trick 1 unless holding only penalty cards.
   - **Breaking Hearts:** Hearts cannot be led until a Heart has been played/discarded on a previous trick (or the leader holds only Hearts).
2. **Exact Cancellation:**
   - Whenever **two identical cards** (exact same Suit & Rank — e.g. both `A♠` or both `Q♠`) are played in the same trick, **they CANCEL each other out** (`✕ CANCELLED`)!
   - Neither cancelled card can win the trick — the **highest uncancelled card of the led suit** wins!
   - **Penalty points STILL count:** Cancelled Hearts and cancelled Queens of Spades still score full penalty points (`1` / `13`) for whoever wins the trick!
3. **Total Cancellation → Carry-Over Pot:**
   - If **every card of the led suit cancels out in pairs**, NO ONE wins the trick!
   - All cards (and penalty points!) roll over into the **Carry-Over Pot** on the TV, and the **SAME leader** leads the next trick. The winner of the next uncancelled trick sweeps the entire pot!
   - If the **very last trick** of a hand cancels completely, the pot is awarded to the winner of the previous trick (per Pagat.com).

---

## 3. Scoring, Shoot the Moon & Match End

- **Card Penalties:** Every `♥` = `1 pt`, each `Q♠` = `13 pts`.
- **Shoot the Moon:** Collecting ALL penalty cards in the hand flips the shooter's hand score to `0` and deals `+26` (Quick 50) or `+52` (Classic 100) to every opponent!
- **Match Threshold:** Configurable **Classic (`100 pts`)**, **Quick (`50 pts`)**, or **1-Hand Blitz (`0`)** — **LOWEST total score wins!**
