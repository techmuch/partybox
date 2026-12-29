# Wiretap — PartyBox Living-Room TV + Phone Adaptation of *Decrypto*

**Wiretap** is PartyBox's 100% original, copyright-clean Cold-War analog-terminal adaptation inspired by the team cryptology mechanics of *Decrypto* (Thomas Dagenais-Lespérance / Le Scorpion Masqué).

---

## 1. Core Theme & Terminology

| Classic Concept | Wiretap Original Equivalent |
| :--- | :--- |
| White Team / Black Team | **Amber Station** (`amber`, `#f59e0b`) vs. **Emerald Station** (`emerald`, `#10b981`) |
| Encryptor | **Encryptor** (rotates each round; privately views the 3-digit Code Card & submits 3 clues) |
| Interception Token (White) | **Intercept Token** (earn `2` to WIN!) |
| Miscommunication Token (Black) | **Static Fault / Miscommunication Token** (take `2` to LOSE!) |
| Paper Clue Sheet (`1–4` Columns) | **Live TV 4-Column Dossier Wall** (automatically files every resolved clue into `#1`, `#2`, `#3`, `#4`) |
| 3-Player Solo Interceptor | **Solo Wiretapper Mode** (auto-enabled at 3 players: 2-player Amber Station vs. 1 solo Wiretapper over 5 rounds) |

---

## 2. Official Mechanics Implemented Faithfully

### 2.1 Setup & 4 Secret Keywords
- In **4–8 Player Dual-Station Mode**, both Amber Station and Emerald Station receive **4 distinct secret Keywords** numbered `#1`, `#2`, `#3`, `#4`.
- Each station's keywords are visible ONLY to members of that station (shielded behind Press-and-Hold on their phones) and NEVER shown on the TV or to opponents until `game_over`.
- In **3-Player Solo Wiretapper Mode**, Amber Station (2 players) receives 4 secret Keywords; the solo Wiretapper (1 player) receives no keywords and attempts to crack Amber's codes.

### 2.2 Simultaneous Round Loop (Up to 8 Rounds in 4–8p / 5 Rounds in 3p)
1. **Encrypt Phase (`encrypt`):**
   - Each station's rotating Encryptor privately receives a random **3-digit Code** of 3 distinct digits from `{1, 2, 3, 4}` (e.g., `4 · 1 · 3` — 24 possible permutations).
   - Both Encryptors compose and transmit **3 Clues** simultaneously (one clue per digit in exact order). Clues cannot match any of their own 4 keywords.
2. **Decode & Intercept Phase (`decode`):**
   - **Round 1 Restriction (Official Rule):** No Interception attempts on Round 1! Each station's non-Encryptor teammates submit their 3-digit **Decode** guess for their own Encryptor's clues.
   - **Round 2+:** Opposing station submits an **Intercept** 3-digit guess on the rival's clues (using the TV's growing `#1–#4` Dossier Wall!), while each station's teammates simultaneously submit their **Decode** guess on their own Encryptor's clues.
3. **Round Reveal (`round_reveal`):**
   - The true 3-digit codes are unveiled on the TV!
   - **Correct Intercept** → `+1 Intercept Token`.
   - **Failed Own Decode** → `+1 Static Fault (Miscommunication)` in 4–8p, OR `+1 Intercept Token` directly to the solo Wiretapper in 3p (official 3p rule!).
   - Every clue is permanently archived into its exact `#1`, `#2`, `#3`, or `#4` column on the TV's Dual-Station Dossier Wall!

### 2.3 Win, Loss & Official Tiebreaker Chain
- **4–8 Players:**
  - Reach **2 Intercept Tokens** → WIN!
  - Reach **2 Static Faults (Miscommunications)** → LOSS!
  - If **both** teams trigger a win/loss condition on the same round, OR **Round 8** completes without a winner:
    1. **Net Score (`Intercepts - Faults`)**: Higher score wins.
    2. **Keyword Crack Tiebreaker (`keyword_tiebreak`)**: If net scores are tied, each station submits their best guesses for the opponent's 4 secret Keywords (`#1..#4`, case-insensitive & punctuation-tolerant). Most keywords cracked wins; still tied = **Shared Victory**!
- **3 Players:**
  - Solo Wiretapper reaches **2 Intercept Tokens** within 5 rounds → **Wiretapper Wins!**
  - Amber Station completes **Round 5** with `< 2` Intercepts → **Amber Station Wins!**

---

## 3. Zero-Secret-Leakage & Zero-Keyboard Raspberry Pi Standards

- **Strict Projection Isolation:**
  - TV NEVER receives `keywords` before `game_over`, and NEVER receives active `code` before `round_reveal`.
  - Amber players NEVER see Emerald's keywords; Emerald players NEVER see Amber's keywords; non-Encryptor teammates NEVER see the active round's `code` before `round_reveal`.
- **Zero-Keyboard Host Phone Remote:**
  - Team swap, Balance Teams, Word Packs (`400` original keywords across 4 packs), Skip Intro, Launch, Advance/Next Round, Pause, Log, Takeover QR, Play Again, and PartyBox Home all operate 100% from the Host's phone.
