# Spectrum Dial: Complete Rules, Math & Virtual Adaptation Specification

**Spectrum Dial** is PartyBox's original, copyright-clean TV + Phone adaptation inspired by the mechanics of *Wavelength* (Wolfgang Warsch, Alex Hague, Justin Vickers — CMYK). It supports **`2–10` players**, works 100% from the **Zero-Keyboard Phone Host Remote**, and persists Hall of Fame stats automatically.

---

## 1. Premise & Aesthetic Direction
Inside a warm retro-analog **Frequency Lab**, a glowing **180° Brass & Neon Oscilloscope Dial** displays opposing concepts on its left and right poles (e.g., *Underrated ↔ Overrated*, *Harmless ↔ Lethal*). One player—the **Broadcaster**—privately sees the hidden target frequency on their phone and gives a single clue to guide their team's needle onto the bullseye before the privacy shutter slides open.

---

## 2. Game Modes

### Mode A: Team Clash *(Default for 4–10 Players)*
Players split into **Team Solar (Amber)** vs. **Team Pulse (Cyan)**. Teams alternate turns trying to reach **`10` points** first (configurable `7 / 10 / 12`).
1. **Broadcaster Clue (`psychic_clue`):** Rotating Broadcaster on the active team presses & holds their phone shield to see the hidden Target frequency (`0–100`), gives a clue out loud (or optional typed clue), and taps **`SIGNAL SENT`**.
2. **Live Team Tuning (`dial_turn`):** Active teammates (excluding the Broadcaster) drag a smooth dial slider on their phones—each teammate's live suggestion ghost and the team's glowing brass needle sweep across the TV in real time while everyone debates aloud. When settled, any active teammate taps **`LOCK DIAL`**.
3. **Rival Left/Right Bet (`rival_bet`):** Before the shutter opens, the opposing team debates whether the hidden Bullseye center lies **LEFT** or **RIGHT** of the locked needle and locks **`LEFT`** or **`RIGHT`**.
4. **Shutter Reveal & Scoring (`round_reveal`):** The mechanical privacy shutter slides open on the TV, revealing the color-coded scoring zones (`2 / 3 / 4 / 3 / 2`):
   - **Bullseye (`|dial - target| ≤ 2.5`):** **`4` points**
   - **Inner Ring (`|dial - target| ≤ 7.5`):** **`3` points**
   - **Outer Ring (`|dial - target| ≤ 12.5`):** **`2` points**
   - **Miss (`> 12.5`):** **`0` points**
   - **Rival Left/Right Bonus:** Opposing team scores **`+1` point** if their Left/Right prediction matches the side of the bullseye center **AND** the active team did *not* score a 4-point Bullseye.
   - **Catch-Up Rule:** If the active team scores **`4` points** AND is **still trailing** the opposing team after adding those 4 points, they immediately take a **Bonus Turn** with their next Broadcaster!
   - **Victory & Overtime:** First team to `≥ target_score` with the outright lead wins; tied leads at `≥ target_score` trigger **Sudden-Death Overtime**.

### Mode B: Co-op Hive-Mind *(Auto-Selected for 2–3 Players; Toggleable Anytime)*
All players work together as one shared team over a **`7`-card deck**:
- No Rival Left/Right Bet phase.
- Scoring awards `4 / 3 / 2 / 0`, and **every 4-point Bullseye adds `+1` Bonus Card** to the deck!
- When cards reach `0`, the team earns a **Hive-Mind Rating** (`≥ 18` points counts as a Co-op Victory in the PartyBox Hall of Fame!).

---

## 3. Security & Zero-Leakage Invariants
- `target_pos` is **never** sent to the TV or to any non-Broadcaster phone prior to `round_reveal` / `game_over` (even if a non-Broadcaster holds the Party Host Remote!).
- All dial locks, Left/Right bets, Catch-Up checks, and scoring are strictly server-authoritative inside `server/internal/games/spectrum`.

---

## 4. Content Library
Ships with **120 original binary Spectrum Cards** across 4 toggleable packs (`Everyday & Vibes`, `Pop Culture & Media`, `Spicy Debates`, `Weird & Hypothetical`), tracked per match with zero repeats until exhausted.
