# The Chameleon: Complete Rules & Gameplay Specification

This document specifies the authoritative rules of *The Chameleon* (Big Potato Games), including round setup, the clockwise one-word clue loop, simultaneous voting, dealer tie-breaking, final-guess resolution, competitive 5-point scoring, official player-count variants (`3` and `7–8` players), and edge-case rulings. It is written to serve both as a complete rules reference and as a deterministic state-machine specification for virtual implementation.

---

## 1. Objective & Asymmetric Role Goals

Every round divides `N` players (`3 ≤ N ≤ 8`) into two asymmetric sides:

1. **The Insiders / Non-Chameleons (`N - 1` players):**
   - All know the exact **Secret Word** selected from the `16` words on the public **Topic Card**.
   - **Goal:** Prove to fellow Insiders that you know the Secret Word without giving away enough information for the Chameleon to deduce it, then **identify and vote out the Chameleon**.
2. **The Chameleon (`1` player):**
   - Knows the **Topic Category** and sees all `16` candidate words on the Topic Card (except after clues end in `7–8` player games), **but does not know which of the 16 words is the Secret Word**.
   - **Goal:** Blend in by giving a plausible one-word clue, deflect suspicion so another player is voted out (**Undetected Escape: `2` points**), *or*—if caught—correctly **guess the Secret Word** from the clues you heard (**Escape Guess: `1` point**).

### Match Victory Condition
- **Competitive Scoring Mode (Official Standard):** Play multiple rounds, passing the Dealer role clockwise each round. The **first player to reach `5` or more points** wins the game.
- **Casual Party Mode:** Each round stands alone as a self-contained win/loss without tracking cumulative points.

---

## 2. Round Setup

1. **Assign the Dealer:**
   - Choose a starting **Dealer** for Round 1 (randomly or by house convention). In every subsequent round, the Dealer role passes **clockwise** to the next player.
2. **Prepare the Exact Role Packet (`N` Cards):**
   - Choose either the **Blue** deck or the **Green** deck for this round.
   - Take **`1` Chameleon Card** and **`N - 1` Code Cards** of that same color (where `N` is the number of players).
   - Place all remaining unused Code Cards (and the entire other color deck) face-down out of play without looking at them.
3. **Deal Secret Cards:**
   - The Dealer shuffles the `N`-card packet thoroughly and deals **`1` card face-down** to each player (including themselves).
   - Every player privately checks their card (`Code Card` = Insider; `Chameleon Card` = The Chameleon) and places it face-down in front of them.
4. **Reveal the Topic Card:**
   - Place **`1` Topic Card face-up** in the center of the table so all `16` words (`A1`–`D4`) are clearly readable by everyone.
5. **Roll the Coordinate Dice & Locate the Secret Word:**
   - The Dealer rolls both the **Yellow `d6`** (`1`–`6`) and the **Blue `d8`** (`1`–`8`) openly in the middle of the table.
   - **Insiders** privately cross-reference `(Yellow Column 1–6, Blue Row 1–8)` on their Code Card to find the target coordinate (`A1`–`D4`), then quietly locate that word on the central Topic Card.
   - **The Chameleon** pretends to consult their card and scan the Topic Card at the same cadence so their body language matches the Insiders.

---

## 3. Turn & Match Loop State Diagram

```mermaid
flowchart TD
    Start["Start Round: Select / Rotate Dealer Clockwise"] --> Setup["Deal 1 Chameleon + (N-1) Code Cards<br/>Reveal 4x4 Topic Card & Roll d6 + d8"]
    Setup --> Lookup["Secret Lookup Window<br/>(Insiders learn Secret Word; Chameleon bluffs)"]
    Lookup --> ClueStart["Clue Phase: Active Speaker = Dealer"]

    ClueStart --> SpeakClue["Active Speaker Gives Exactly ONE Word"]
    SpeakClue --> MoreSpeakers{"All N players<br/>have spoken?"}
    MoreSpeakers -- "No" --> NextClockwise["Advance Active Speaker Clockwise"] --> SpeakClue

    MoreSpeakers -- "Yes" --> PlayerCountCheck{"7 or 8<br/>Players?"}
    PlayerCountCheck -- "Yes (7-8p Rule)" --> FlipCard["Dealer Flips Topic Card FACE-DOWN<br/>(Grid Hidden for Debate, Vote & Guess)"]
    PlayerCountCheck -- "No (3-6p)" --> Debate
    FlipCard --> Debate

    Debate["Open Discussion & Interrogation"] --> Vote["Simultaneous Vote:<br/>All Players Point at 1 Suspect"]
    Vote --> TieCheck{"Tie for<br/>Most Votes?"}
    TieCheck -- "Yes" --> DealerBreak["Dealer Chooses 1 Accused Player<br/>from Among the Tied Suspects"]
    TieCheck -- "No (Clear Plurality)" --> RevealCard
    DealerBreak --> RevealCard

    RevealCard["Accused Player Flips Secret Card Face-Up"] --> IsChameleon{"Is Accused Player<br/>The Chameleon?"}

    IsChameleon -- "No (Code Card Flipped)" --> WrongAccusation["Chameleon Escapes Undetected!<br/>Real Chameleon Reveals & Scores +2 Pts<br/>(All Others +0)"]
    WrongAccusation --> ScoreCheck

    IsChameleon -- "Yes (Chameleon Caught!)" --> GuessAllowance{"3-Player<br/>Game?"}
    GuessAllowance -- "Yes (2 Guesses)" --> TwoGuesses["Chameleon Makes Up to 2 Guesses<br/>at the Secret Word"]
    GuessAllowance -- "No (1 Guess)" --> OneGuess["Chameleon Makes 1 Final Guess<br/>at the Secret Word (From Memory if 7-8p)"]

    TwoGuesses --> GuessCorrect{"Guessed Secret<br/>Word Correctly?"}
    OneGuess --> GuessCorrect

    GuessCorrect -- "Yes" --> EscapeWin["Chameleon Narrowly Escapes!<br/>Chameleon Scores +1 Pt (All Others +0)"]
    GuessCorrect -- "No" --> DetectivesWin["Insiders Win the Round!<br/>Every Non-Chameleon Scores +2 Pts<br/>(Chameleon +0)"]

    EscapeWin --> ScoreCheck
    DetectivesWin --> ScoreCheck

    ScoreCheck{"Any Player<br/>at >= 5 Points?"}
    ScoreCheck -- "No" --> Start
    ScoreCheck -- "Yes (Single Leader)" --> GameOver["Match Over: Highest Score (>= 5) Wins"]
    ScoreCheck -- "Yes (Tied for Highest >= 5)" --> TiePolicy{"Match Tie Policy"}
    TiePolicy -- "Sudden-Death Round" --> Start
    TiePolicy -- "Shared Victory" --> CoWinners["Match Over: Tied Leaders Share Win"]
```

---

## 4. Phase-by-Phase Rules Specification

### 4.1 Phase 1: Secret Word Lookup Etiquette
- Give the table ~10–15 seconds of quiet lookup time after the dice settle.
- No player may speak, react aloud (*"Ooh, hard one!"*), or point physically at the Topic Card during lookup.
- Players place their secret card face-down on the table once they have checked it (though Insiders may discreetly re-peek at their Code Card if they double-check a coordinate before clues begin).

### 4.2 Phase 2: Clue-Giving (Clockwise Single-Word Loop)
1. **Turn Order:** The **Dealer always speaks first**. Play then proceeds strictly **clockwise** around the table until every player has given exactly one clue.
2. **The Strict One-Word Rule:**
   - On your turn, you must state **one single word** aloud that relates to the Secret Word.
   - **Forbidden Delivery:** No multi-word phrases, no sound effects, no charades/hand gestures, no pointing with eyes or fingers, no spelling out letters, and no explanatory commentary (*"Okay, don't judge me, my word is..."*).
3. **Word Validity & Standard Rulings:**
   - **Single Dictionary Words:** Standard nouns, verbs, adjectives, or adverbs (`"Ocean"`, `"Frozen"`, `"Sinking"`).
   - **Proper Nouns:** Single-word proper nouns (`"Spielberg"`, `"France"`, `"Picasso"`) are legal **one-word** clues; two-word proper names (`"Steven Spielberg"`, `"New York"`) violate the strict one-word count unless a table agrees in advance on hyphenated/compound proper names (in digital play, enforcing **no spaces** eliminates 100% of disputes).
   - **Hyphenated Words:** Standard dictionary hyphenates (`"X-ray"`, `"Sci-fi"`, `"Well-known"`) are generally treated as single lexical words if they exist as established dictionary entries, whereas invented hyphen chains (`"guy-who-fought-a-shark"`) are illegal.
   - **Saying Another Word From the Grid:** Saying one of the *other* 15 words on the Topic Card is technically legal unless house-ruled out, though rarely optimal; saying the **exact Secret Word itself** (or a direct inflection/stem of a multi-word Secret Phrase, e.g., `"York"` for `"New York"`) ruins the Chameleon's deduction puzzle and should be blocked in digital validation.
   - **Duplicate Clues:** You **should not** repeat a clue word already spoken earlier in the same round. If someone before you "steals" the word you planned to say, you must think of a new word on the spot. *(In tabletop play, accidental repetition either forces an immediate replacement word or draws extreme suspicion; in digital play, rejecting already-used round clues cleanly forces a distinct word.)*

### 4.3 Phase 3: Pre-Debate Adjustment & Open Discussion
1. **7–8 Player Blackout Rule (Mandatory at `7` or `8` Players):**
   - **The instant the final player (`7th` or `8th`) finishes saying their clue word**, the Dealer immediately turns the **Topic Card face-down** before any discussion begins.
   - The Topic Card remains face-down through the entire discussion, the vote, **and** the Chameleon's final escape guess.
2. **Open Debate:**
   - All players freely debate, question each other's clues, defend hesitant or abstract associations—without accidentally explaining *too* much and handing the Secret Word to the Chameleon!
   - Remember: even during debate, **the Chameleon is listening**. If an Insider blurts out, *"Why did you say 'Ice'? That has nothing to do with Titanic!"*, they just guaranteed the Chameleon `1` point even if caught.
   - There is no hard rulebook timer in tabletop play (typically `1–2 minutes` until the group is ready to call a vote; digital play benefits from an optional soft countdown + `"Ready to Vote"` consensus trigger).

### 4.4 Phase 4: Simultaneous Accusation Vote & Tie-Breaker
1. **Calling the Vote:**
   - Once debate concludes, the Dealer counts down (`"3, 2, 1, Vote!"`) and **every player simultaneously points a finger** at the one player they accuse of being the Chameleon.
2. **Voting Rules:**
   - **Every player must vote** (no abstentions).
   - **No self-voting:** Players must accuse another player at the table.
   - **Plurality Accuses:** The player receiving the **most votes** (strict plurality—a `> 50%` majority is *not* required; e.g., `3–2–1` in a 6-player game accuses the player with `3` votes) is officially accused.
3. **Official Tie-Breaker Rule:**
   - **If two or more players tie for the highest number of votes** (e.g., `2–2` in a 4-player game, or `3–3` in a 6-player game, or `2–2–2` in a 6-player game):
   - **The round's Dealer** *(who is also the player who gave the first clue)* **makes the final decision**, choosing **one** player from among the tied top suspects to be the officially accused player.
   - *(Note: Even if the Dealer themselves is one of the tied suspects, the Dealer still breaks the tie—and will naturally choose one of the other tied players!)*

### 4.5 Phase 5: Identity Reveal & The Chameleon's Escape Guess
The single accused player flips their face-down secret card face-up for everyone to see:

#### Outcome A: Wrong Accusation (Accused Flips a Code Card)
- The table accused an **Innocent Insider**!
- The round ends **immediately**:
  - The real Chameleon reveals their Chameleon Card.
  - The Chameleon does **not** need to guess the Secret Word.
  - **Scoring:** The Chameleon scores **`2` points**; all other players score **`0` points**.

#### Outcome B: Caught! (Accused Flips the Chameleon Card)
- The Insiders caught the Chameleon—**but the Chameleon gets one final chance to escape**:
  - **Standard (`4–8` Players):** The Chameleon gets **`1` final guess** at the exact Secret Word.
  - **3-Player Variant (`3` Players):** The Chameleon gets **`2` final guesses** at the exact Secret Word (if the first guess is wrong, the table announces `"Wrong"` and the Chameleon makes a second guess).
  - **7–8 Player Variant (`7–8` Players):** The Topic Card stays **face-down** during the guess; the Chameleon must name the Secret Word **from memory**.
- **Resolving the Guess:**
  - **If the Chameleon guesses the Secret Word correctly:** The Chameleon salvages an escape! **The Chameleon scores `1` point**; all Insiders score **`0` points**.
  - **If the Chameleon guesses incorrectly** *(or misses both guesses in a 3-player game)*: The Insiders win cleanly! **Every non-Chameleon player scores `2` points each**; the Chameleon scores **`0` points**.

---

## 5. Scoring System & Match Victory (`First to 5 Points`)

| Round Outcome | Chameleon Points | Each Insider's Points | Table Dynamic |
| :--- | :---: | :---: | :--- |
| **Chameleon Escapes Undetected** *(Innocent voted out)* | **`+2`** | `+0` | Full bluffing triumph; punishes false accusations & overly vague clues. |
| **Chameleon Caught, Guesses Word Correctly** | **`+1`** | `+0` | Partial salvage; punishes Insiders who gave overly obvious clues. |
| **Chameleon Caught, Fails Word Guess** | `+0` | **`+2` each** | Clean Insider sweep; rewards tight clues + accurate deduction. |

### Match Completion & End-of-Game Ties
1. After scoring the round, check if any player has reached **`5` or more points** (note that a player at `4` points who earns `+2` finishes at `6` points).
2. **Single Leader `≥ 5`:** If one player holds the strictly highest score at `≥ 5` points (e.g., one player is at `6` while two others hit `5`), the **highest score wins**.
3. **Multiple Players Tied for Highest Score `≥ 5`:** Because all `N - 1` Insiders score `+2` simultaneously when a caught Chameleon misses their guess, it is common for two or more players to cross `5` points together (e.g., tied at `5–5` or `6–6`).
   - **Competitive / Digital Default (Sudden-Death Overtime Round):** Play one overtime round (rotating the Dealer clockwise as normal) until a single player holds the undisputed highest score—*or* in casual settings, allow a host option for **Shared Victory**.

---

## 6. Summary of Player-Count Scaling Rules

| Player Count | Role Split | Clue Count Heard Before Debate | Topic Card During Debate & Guess | Chameleon Escape Guesses | Why the Rule Exists |
| :---: | :---: | :---: | :--- | :---: | :--- |
| **3 Players** | `1` Chameleon vs. `2` Insiders | `3` (`2` genuine) | **Face-Up** | **`2` Guesses** | With only 2 Insiders, an Insider immediately knows `50/50` who the Chameleon is (`1` of the other `2` seats!), and the Chameleon hears at most `2` genuine clues. A 2nd guess doubles escape equity (`1/16 → 2/16` baseline, or `50%` when narrowed to 4 words). |
| **4–6 Players** | `1` Chameleon vs. `3–5` Insiders | `4–6` (`3–5` genuine) | **Face-Up** | **`1` Guess** | Core balanced experience; enough social noise for bluffing without saturating clues. |
| **7–8 Players** | `1` Chameleon vs. `6–7` Insiders | `7–8` (`6–7` genuine) | **Face-Down** *(flipped right after last clue)* | **`1` Guess (From Memory)** | Hearing `6–7` genuine clues while staring at 16 visible words lets an attentive Chameleon triangulate the word almost deterministically. Removing the grid forces real-time tracking during clues and recall under pressure. |

---

## 7. Edge Cases & Table Etiquette Rulings

1. **The Chameleon Is the Dealer (Seat 1):**
   - Perfectly legal and happens `1/N` of the time. The Chameleon must speak **first** with zero prior clues (relying purely on a broad category-level word that plausibly connects to multiple clusters on the `4×4` card), **and** holds the **tie-breaker power** during voting.
2. **Accidental Blurting of the Secret Word During Debate:**
   - In tabletop play, if an Insider accidentally says the actual Secret Word aloud during debate *before* the Chameleon's guess, the Chameleon learns it for free (and if caught, automatically claims the `+1` escape guess). Good table discipline requires arguing about clues *abstractly* (*"How does 'Metal' fit better than 'Water'?"*).
3. **No Showing Secret Cards Mid-Round:**
   - No player may ever flash or reveal their Code Card or claim *"Tell me what coordinate `B3` says on my Blue card!"* to meta-verify Insider status. Discussing Code Card grid coordinates or card colors is strictly illegal meta-gaming.
4. **Misread Coordinate (Tabletop Only):**
   - If an Insider misreads `(d6, d8)` on tabletop and plays for the wrong word, the round still resolves normally if voted—though in digital play, server-side word assignment makes this error physically impossible.
