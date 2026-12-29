// Package games exposes the authoritative PartyBox game catalog metadata
// shared across the TV Console Launcher, Phone Host Remote, REST API, and CLI.
package games

// BriefingChapter marks a named jump point inside a game's video briefing.
type BriefingChapter struct {
	Title    string  `json:"title"`
	StartSec float64 `json:"start_sec"`
}

// GameMeta describes one playable game module bundled inside PartyBox.
type GameMeta struct {
	ID                  string            `json:"id"`
	Title               string            `json:"title"`
	Tagline             string            `json:"tagline"`
	Description         string            `json:"description"`
	MinPlayers          int               `json:"min_players"`
	MaxPlayers          int               `json:"max_players"`
	DurationLabel       string            `json:"duration_label"`
	QuickPlay           bool              `json:"quick_play"`
	Category            string            `json:"category"` // "word", "deduction", "card"
	Tags                []string          `json:"tags"`
	AccentColor         string            `json:"accent_color"`
	CoverArt            string            `json:"cover_art"`
	HeroBackdrop        string            `json:"hero_backdrop"`
	HowToPlay           []string          `json:"how_to_play"`
	BriefingVideo       string            `json:"briefing_video,omitempty"`
	BriefingDurationSec float64           `json:"briefing_duration_sec,omitempty"`
	BriefingChapters    []BriefingChapter `json:"briefing_chapters,omitempty"`
}

const (
	GameDeadDrop   = "deaddrop"
	GameSecretAI   = "secretai"
	GameSpectrum   = "spectrum"
	GameCipherGrid = "ciphergrid"
	GameWiretap    = "wiretap"
	GameRowSix       = "rowsix"
	GameXLine        = "xline"
	GameCancelHearts = "cancelhearts"
	GameLastClue     = "lastclue"
	GameMidnightSwap = "midnightswap"
	GameHighStakes   = "highstakes"
)

// Catalog returns the ordered list of playable games bundled in PartyBox.
func Catalog() []GameMeta {
	return []GameMeta{
		{
			ID:            GameDeadDrop,
			Title:         "DEAD DROP",
			Tagline:       "One Mole. Sixteen Words. Live Countdown Burn Vote.",
			Description:   "Operatives share one classified Target inside a 4×4 Cover Grid and speak a single-word Signal clockwise around the room. One hidden Mole walks in blind—bluffing to survive the live countdown Burn Vote, or cracking the Target on a final escape decode.",
			MinPlayers:    3,
			MaxPlayers:    8,
			DurationLabel: "15 min",
			QuickPlay:     true,
			Category:      "word",
			Tags:          []string{"Word Bluffing", "Social Deduction", "Live Vote", "3–8 Players"},
			AccentColor:   "#f59e0b",
			CoverArt:            "/art/cover-deaddrop.svg",
			HeroBackdrop:        "/art/backdrop.jpg",
			BriefingVideo:       "/media/dead-drop-briefing.mp4",
			BriefingDurationSec: 279.8,
			BriefingChapters: []BriefingChapter{
				{Title: "Lore & Safehouse", StartSec: 0},
				{Title: "Secret Dossier", StartSec: 42.55},
				{Title: "Spoken Signals", StartSec: 71.85},
				{Title: "Live Burn Vote", StartSec: 100.15},
				{Title: "Final Decode", StartSec: 131.28},
				{Title: "Scoring & Variants", StartSec: 159.70},
				{Title: "Operative Tips", StartSec: 193.65},
				{Title: "Mole Tips", StartSec: 223.25},
			},
			HowToPlay: []string{
				"Hold your phone dossier to see the 4×4 Cover Grid. Operatives see the highlighted Target; 1 Mole sees no highlight.",
				"Starting with the Cell Lead, go clockwise saying ONE word aloud—specific enough to prove clearance, oblique enough to fool the Mole.",
				"Debate aloud, then tap suspects during the Live Countdown Burn Vote—votes show live on the TV and can be moved until 0s!",
				"Mole scores +1 for escaping a wrong burn and always gets a Final Decode shot for +1 more (max +2!). If caught & misses, every Operative gets +2. Any Operative who votes for the Mole always scores at least +1 pt! First to 5 wins!",
			},
		},
		{
			ID:            GameSecretAI,
			Title:         "SECRET AI",
			Tagline:       "Align the Mainframe—Before the Rogue AI Gains Root Access.",
			Description:   "Human engineers race to deploy 5 Safety Patches while hidden Synthetics maneuver in secret to push 6 Autonomy Overrides—or trick the council into electing The Secret AI as Chief Architect once safeguards fail in the Singularity Zone.",
			MinPlayers:    5,
			MaxPlayers:    10,
			DurationLabel: "35–45 min",
			QuickPlay:     false,
			Category:      "deduction",
			Tags:          []string{"Hidden Roles", "Political Intrigue", "Admin Powers", "5–10 Players"},
			AccentColor:   "#0ea5e9",
			CoverArt:            "/art/cover-secretai.svg",
			HeroBackdrop:        "/art/secretai/backdrop.jpg",
			BriefingVideo:       "/media/secret-ai-briefing.mp4",
			BriefingDurationSec: 351.6,
			BriefingChapters: []BriefingChapter{
				{Title: "Lore & Aegis-9", StartSec: 0},
				{Title: "Hidden Roles", StartSec: 46.8},
				{Title: "Elections", StartSec: 99.3},
				{Title: "Protocol Queue", StartSec: 128.9},
				{Title: "Air-Gap 3→2→1", StartSec: 154.7},
				{Title: "Admin Powers", StartSec: 182.0},
				{Title: "Singularity Zone", StartSec: 225.1},
				{Title: "Win Conditions", StartSec: 246.4},
				{Title: "Strategy Tips", StartSec: 267.8},
			},
			HowToPlay: []string{
				"Every round, the System Admin nominates a Chief Architect and the entire lab votes APPROVE or DENY.",
				"Elected pairs enter an Air-Gapped Session: Admin draws 3 tiles (11 Overrides / 6 Patches), discards 1; Architect deploys 1.",
				"Autonomy Overrides unlock escalating Admin Powers: Turing Test, Code Review, Priority Override, Unplug, and Rollback.",
				"Humans win at 5 Safety Patches or by Unplugging The Secret AI. Synthetics win at 6 Overrides or electing The Secret AI after 3 Overrides!",
			},
		},
		{
			ID:            GameSpectrum,
			Title:         "SPECTRUM DIAL",
			Tagline:       "Tune the Mind. Crack the Signal. Beat the Shutter.",
			Description:   "One Broadcaster sees a hidden frequency on a 180° binary spectrum—like 'Harmless ↔ Lethal'—and speaks a single clue. Their teammates sweep the live oscilloscope dial on the TV to lock in the zone while rivals bet LEFT or RIGHT before the brass shutter slides open!",
			MinPlayers:    2,
			MaxPlayers:    10,
			DurationLabel: "20 min",
			QuickPlay:     true,
			Category:      "word",
			Tags:          []string{"Telepathy Party", "Team Clash", "2–3p Co-op", "2–10 Players"},
			AccentColor:   "#14b8a6",
			CoverArt:            "/art/cover-spectrum.svg",
			HeroBackdrop:        "/art/spectrum-backdrop.svg",
			BriefingVideo:       "/media/spectrum-dial-briefing.mp4",
			BriefingDurationSec: 255.7,
			BriefingChapters: []BriefingChapter{
				{Title: "Frequency Lab", StartSec: 0},
				{Title: "Broadcaster Clue", StartSec: 53.23},
				{Title: "Live Dial Tuning", StartSec: 86.08},
				{Title: "Rival Snipe Bet", StartSec: 114.40},
				{Title: "Shutter & Catch-Up", StartSec: 139.45},
				{Title: "Co-op & Packs", StartSec: 169.28},
				{Title: "Pro Tips", StartSec: 200.32},
			},
			HowToPlay: []string{
				"Each turn, one Broadcaster secretly peeks at the Target position on their phone and speaks ONE clue mapping it onto the TV's Left ↔ Right spectrum.",
				"Active teammates debate aloud and slide the live oscilloscope dial on their phones, sweeping the TV needle in real time until someone taps LOCK DIAL.",
				"In Team Clash (4–10p), rivals bet whether the true target lies LEFT or RIGHT of the locked needle for a +1 snipe (unless it's a 4-pt Bullseye!).",
				"The brass shutter slides open: Bullseye +4, Inner +3, Outer +2! First team to 10 wins (trailing teams get a Catch-Up bonus turn on a 4-pt hit)—or play 7-card Co-op Hive-Mind with 2–3 players!",
			},
		},
		{
			ID:            GameCipherGrid,
			Title:         "CIPHER GRID",
			Tagline:       "Two Handlers. Twenty-Five Codenames. One Fatal Blackout.",
			Description:   "Split into Crimson Cell and Cobalt Cell across a 5×5 matrix of 25 codenames. Each team's Handler secretly views the colored Key Matrix on their phone and transmits ONE clue word + number—while Field Agents mark live picks on the TV and flip tiles without triggering The Blackout!",
			MinPlayers:    2,
			MaxPlayers:    10,
			DurationLabel: "20 min",
			QuickPlay:     true,
			Category:      "word",
			Tags:          []string{"Team Wordplay", "5×5 Key Matrix", "2–3p Co-op", "2–10 Players"},
			AccentColor:   "#ef4444",
			CoverArt:            "/art/cover-ciphergrid.svg",
			HeroBackdrop:        "/art/ciphergrid-backdrop.svg",
			BriefingVideo:       "/media/cipher-grid-briefing.mp4",
			BriefingDurationSec: 193.6,
			BriefingChapters: []BriefingChapter{
				{Title: "War Room & Grid", StartSec: 0},
				{Title: "Secret Key Matrix", StartSec: 39.90},
				{Title: "Handler Clue", StartSec: 69.38},
				{Title: "Live Field Guess", StartSec: 93.79},
				{Title: "Blackout & Co-op", StartSec: 120.57},
				{Title: "Handler & Agent Tips", StartSec: 148.74},
			},
			HowToPlay: []string{
				"Each team has 1 Handler (Spymaster) who holds their phone to privately view the secret 5×5 Key Matrix (9 starting agents, 8 second agents, 7 bystanders, 1 Blackout).",
				"On their turn, the Handler transmits ONE single-word clue + count (1–9, 0, or ∞ Unlimited). Field Agents earn count + 1 guesses (or unlimited on 0 / ∞).",
				"Field Agents tap codenames on their phones to display live markers on the TV, debate aloud, then REVEAL TILE—or END TURN after at least 1 guess.",
				"Reveal all your team's agents first to win! Bystanders or enemy agents end your turn immediately—and tapping The Blackout causes an INSTANT LOSS!",
			},
		},
		{
			ID:            GameWiretap,
			Title:         "WIRETAP",
			Tagline:       "Encode to Your Allies. Crack Your Rivals. Don't Leak the Pattern.",
			Description:   "Two rival cryptology stations guard 4 secret Keywords (#1–#4) on their phones. Each round, Encryptors transmit 3 clues for a secret 3-digit code—clear enough for teammates to decode, cryptic enough that rivals watching the TV's 4-column Dossier Wall can't intercept!",
			MinPlayers:    3,
			MaxPlayers:    8,
			DurationLabel: "25 min",
			QuickPlay:     false,
			Category:      "deduction",
			Tags:          []string{"Code Cracking", "Dossier Wall", "3p Solo Mode", "3–8 Players"},
			AccentColor:   "#10b981",
			CoverArt:            "/art/cover-wiretap.svg",
			HeroBackdrop:        "/art/wiretap-backdrop.svg",
			BriefingVideo:       "/media/wiretap-briefing.mp4",
			BriefingDurationSec: 260.1,
			BriefingChapters: []BriefingChapter{
				{Title: "Station & Overview", StartSec: 0},
				{Title: "Secret Keywords", StartSec: 50.30},
				{Title: "Encrypt 3 Clues", StartSec: 79.42},
				{Title: "Decode & Intercept", StartSec: 107.53},
				{Title: "Dossier Wall", StartSec: 135.55},
				{Title: "Win, Loss & 3p Solo", StartSec: 167.07},
				{Title: "Cipher Tips", StartSec: 202.62},
			},
			HowToPlay: []string{
				"Each station privately shares 4 numbered Keywords (#1–#4) behind a Press-and-Hold phone shield. Never say them out loud!",
				"Every round, each station's rotating Encryptor secretly receives a 3-digit code (e.g. 4·1·3) and sends 3 clues simultaneously.",
				"Round 1 has no interceptions. From Round 2 onward, decode your own Encryptor's code AND try to INTERCEPT your rivals' code using the TV's 4-column Dossier Wall!",
				"Earn 2 Intercept Tokens to WIN—or suffer 2 Miscommunication Faults and LOSE! At 3 players, 1 Solo Wiretapper hunts 2 Intercepts in 5 rounds.",
			},
		},
		{
			ID:            GameRowSix,
			Title:         "ROW SIX",
			Tagline:       "Play Simultaneously. Dodge the 6th Slot. Dodge the Bolts.",
			Description:   "Everyone secretly picks 1 numbered Power Cell (1–104) from their 10-card phone hand at the same time. Cards flip onto 4 ascending TV rows from lowest to highest—land in the 6th slot and you OVERLOAD, absorbing all 5 cards and their Hazard Bolts (⚡). Lowest bolts wins!",
			MinPlayers:    2,
			MaxPlayers:    10,
			DurationLabel: "15 min",
			QuickPlay:     true,
			Category:      "card",
			Tags:          []string{"Simultaneous Cards", "Take 5", "Push Your Luck", "2–10 Players"},
			AccentColor:   "#ec4899",
			CoverArt:            "/art/cover-rowsix.svg",
			HeroBackdrop:        "/art/rowsix-backdrop.svg",
			BriefingVideo:       "/media/row-six-briefing.mp4",
			BriefingDurationSec: 171.2,
			BriefingChapters: []BriefingChapter{
				{Title: "The Power Grid", StartSec: 0},
				{Title: "Power Cells & Bolts", StartSec: 31.95},
				{Title: "Ascending Placement", StartSec: 58.24},
				{Title: "6th-Slot Overload", StartSec: 81.29},
				{Title: "Modes & Tactical Deck", StartSec: 107.39},
				{Title: "High-Voltage Tips", StartSec: 130.32},
			},
			HowToPlay: []string{
				"Every player gets 10 numbered cards (1–104) on their phone; 4 starting cards open 4 rows on the TV. Every card carries 1, 2, 3, 5, or 7 Hazard Bolts (⚡ #55 is worth 7!).",
				"Everyone picks 1 card simultaneously. Cards resolve lowest-to-highest onto the row whose rightmost card is lower and closest in value.",
				"6th-Slot Overload: if your card would become the 6th card in a row, you MUST take all 5 cards into your penalty score and your card starts the fresh row!",
				"Play a card lower than ALL 4 rows? You choose which row to absorb! When anyone hits 66 ⚡ (or 33 ⚡ Quick / 1-Hand Blitz), the LOWEST score wins!",
			},
		},
		{
			ID:            GameXLine,
			Title:         "X-LINE",
			Tagline:       "Variable 3·4·5 Rows. Personal X-Line Buffer. Fear the 2× Surge.",
			Description:   "A razor-sharp 2–4 player tactical evolution of Take 5: race to empty your 8-card hand across 3 shrinking center lanes (cap 3, 4, and 5). Taking a lane puts those cards into your hand and forces you to feed your face-up X-Line—break ascending order and your X-Line shatters for DOUBLE (2×) Hazard Bolts!",
			MinPlayers:    2,
			MaxPlayers:    4,
			DurationLabel: "15 min",
			QuickPlay:     true,
			Category:      "card",
			Tags:          []string{"Take a Number", "Personal X-Row", "2× Surge", "2–4 Players"},
			AccentColor:   "#8b5cf6",
			CoverArt:            "/art/cover-xline.svg",
			HeroBackdrop:        "/art/xline-backdrop.svg",
			BriefingVideo:       "/media/x-line-briefing.mp4",
			BriefingDurationSec: 177.2,
			BriefingChapters: []BriefingChapter{
				{Title: "Variable 3·4·5 Lanes", StartSec: 0},
				{Title: "8 Cards & 3·4·5 Caps", StartSec: 34.69},
				{Title: "Hand Overflow", StartSec: 62.85},
				{Title: "Personal X-Line & 2× Surge", StartSec: 84.62},
				{Title: "Scoring & Rounds", StartSec: 111.37},
				{Title: "X-Line Tactics", StartSec: 135.08},
			},
			HowToPlay: []string{
				"Start with 8 cards (from 1–100) on your phone and 3 center lanes with strict limits: CAP 3, CAP 4, and CAP 5.",
				"Everyone picks 1 card simultaneously. Overflowing a lane (or playing lower than all 3 lanes) sends that lane's cards INTO YOUR HAND!",
				"Whenever you take a lane, you MUST immediately place 1 card from your hand face-up into your personal X-Line in ascending order.",
				"Can't keep your X-Line ascending? Your existing X-Line shatters into your 2× Surge Pile (DOUBLE penalty bolts!). Round ends when ANY player empties their hand—lowest total after 2 rounds wins!",
			},
		},
		{
			ID:            GameCancelHearts,
			Title:         "CANCELLATION HEARTS",
			Tagline:       "Two Decks. Identical Cards Cancel Out. Survive the Carry-Over Pot.",
			Description:   "Double-deck Hearts chaos for 4 to 10 players! Shuffle 104 cards together and pass 3 before each hand—whenever two identical cards hit the same trick, BOTH CANCEL OUT and cannot win (though their penalty points still hurt!). If every led-suit card cancels, the entire trick rolls into a glowing Carry-Over Pot!",
			MinPlayers:    4,
			MaxPlayers:    10,
			DurationLabel: "25 min",
			QuickPlay:     false,
			Category:      "card",
			Tags:          []string{"Double-Deck Hearts", "Pair Cancellation", "Carry-Over Pot", "4–10 Players"},
			AccentColor:   "#e11d48",
			CoverArt:            "/art/cover-cancelhearts.svg",
			HeroBackdrop:        "/art/cancelhearts-backdrop.svg",
			BriefingVideo:       "/media/cancellation-hearts-briefing.mp4",
			BriefingDurationSec: 177.2,
			BriefingChapters: []BriefingChapter{
				{Title: "Velvet Salon", StartSec: 0},
				{Title: "Deal, Kitty & Pass", StartSec: 35.59},
				{Title: "Pair Cancellation", StartSec: 61.11},
				{Title: "Carry-Over Pot", StartSec: 90.44},
				{Title: "Shoot The Moon", StartSec: 112.31},
				{Title: "Salon Shark Tips", StartSec: 133.97},
			},
			HowToPlay: []string{
				"Shuffle TWO full 52-card decks (104 cards) together. Leftover cards sit face-down in the Kitty—claimed automatically by whoever wins the first completed trick!",
				"Pass 3 cards (Left → Right → Across → Hold), then follow suit clockwise. Avoid Hearts (1 pt each) and the TWO Queens of Spades (13 pts each)!",
				"PAIR CANCELLATION: Whenever two identical cards (like two A♠ or two Q♠) are played in the same trick, BOTH CANCEL OUT and cannot win—but their penalty points STILL COUNT!",
				"TOTAL CANCELLATION: If all led-suit cards cancel, NO ONE wins! The trick rolls into a Carry-Over Pot for the next winner. Shoot the Moon for 0 while rivals take +26/+52—lowest score wins!",
			},
		},
		{
			ID:            GameLastClue,
			Title:         "LAST CLUE STANDING",
			Tagline:       "Write One Secret Clue. Duplicate Clues Zap Each Other. Save the Mystery Word.",
			Description:   "A lightning-fast cooperative word game for 3–10 players! One Guesser looks away from the secret word while everyone else secretly enters ONE clue on their phone—any identical or stem-matching clues COLLIDE AND ZAP out of existence before the surviving clues slam onto the TV game-show podiums!",
			MinPlayers:    3,
			MaxPlayers:    10,
			DurationLabel: "15 min",
			QuickPlay:     true,
			Category:      "word",
			Tags:          []string{"Co-op Word", "Collision Zap", "3p Double-Clue", "3–10 Players"},
			AccentColor:   "#eab308",
			CoverArt:            "/art/cover-lastclue.svg",
			HeroBackdrop:        "/art/lastclue-backdrop.svg",
			BriefingVideo:       "/media/last-clue-standing-briefing.mp4",
			BriefingDurationSec: 184.6,
			BriefingChapters: []BriefingChapter{
				{Title: "Studio Stage", StartSec: 0},
				{Title: "Secret Clues & 3p Mode", StartSec: 33.15},
				{Title: "Collision Zap & Review", StartSec: 66.98},
				{Title: "TV Podiums & Guess", StartSec: 93.53},
				{Title: "13-Card Deck & Burn", StartSec: 112.33},
				{Title: "Co-op Tips", StartSec: 138.40},
			},
			HowToPlay: []string{
				"Every card, 1 rotating Guesser NEVER sees the Mystery Word. All other players see it privately on their phones and submit ONE single-word clue (in 3-player mode, each Clue-Giver submits TWO distinct clues!).",
				"COLLISION ZAP: Duplicate clues, plurals, word-family stems, and typos automatically ZAP out! Clue-Givers review privately on their phones (with 1-tap Strike/Restore for sneaky variants) before pushing survivors to the TV.",
				"Surviving clues light up the TV game-show podiums while zapped slots lock behind crimson ⚡ ZAPPED shutters. The Guesser takes 1 shot—or safely taps PASS!",
				"SCORING (13-Card Deck): Correct = +1 pt. Pass = 0 penalty. Wrong guess loses the card AND burns the top card of the remaining deck (-2 potential pts)! Score 9+/13 to claim a Co-op Hall of Fame win!",
			},
		},
		{
			ID:            GameMidnightSwap,
			Title:         "MIDNIGHT SWAP",
			Tagline:       "One Rapid Night. Secret Phone Swaps. Five Minutes of Chaos.",
			Description:   "A blazing 5-minute Gothic deduction thriller for 3–10 players! Everyone gets a secret role plus 3 Center cards. During one silent phone-driven Night (zero eyes-closed tells!), Pickpockets, Tricksters, and Sleepwalkers swap cards in the dark—so by Dawn, you might not even be on the team you started on!",
			MinPlayers:    3,
			MaxPlayers:    10,
			DurationLabel: "10 min",
			QuickPlay:     true,
			Category:      "deduction",
			Tags:          []string{"10-Min Chaos", "Silent Night Swap", "Night Replay", "3–10 Players"},
			AccentColor:   "#6366f1",
			CoverArt:            "/art/cover-midnightswap.svg",
			HeroBackdrop:        "/art/midnightswap-backdrop.svg",
			BriefingVideo:       "/media/midnight-swap-briefing.mp4",
			BriefingDurationSec: 217.3,
			BriefingChapters: []BriefingChapter{
				{Title: "Midnight Village", StartSec: 0},
				{Title: "N+3 Secret Roles", StartSec: 33.24},
				{Title: "Silent Night Order", StartSec: 68.31},
				{Title: "Dawn Debate & Vote", StartSec: 107.14},
				{Title: "Victory & Night Replay", StartSec: 135.01},
				{Title: "Midnight Bluffing Tips", StartSec: 170.39},
			},
			HowToPlay: []string{
				"Every game deals N + 3 secret role cards: 1 to each player and 3 face-down in the Center. Keep your eyes open—every Night action runs silently on phones!",
				"Roles wake in canonical order (Shadows → Acolyte → Lantern Twins → Oracle → Pickpocket → Trickster → Sleepwalker → Night Owl). Your final team is whichever card sits in front of you AFTER all swaps!",
				"At Dawn, debate aloud before the clock expires! Bluff, cross-examine, and untangle who swapped whom before locking in your secret elimination vote.",
				"Town wins if at least 1 Shadow dies (or if NO Shadows are in town and NO ONE dies via a 1-vote-each circle vote!). Watch the full TV Night Swap Replay after the reveal!",
			},
		},
		{
			ID:            GameHighStakes,
			Title:         "HIGH STAKES",
			Tagline:       "Guess Any Number. Bet on Who's Closest. Don't Go Over.",
			Description:   "A dazzling Monte Carlo trivia-wagering party game for 3–10 players! Everyone secretly enters a numeric guess on their phone—you don't need to know the answer! Guesses sort onto a live Casino Payout Mat (2:1 up to 6:1 + ALL TOO HIGH), and you bet 2 Free Tokens plus risked Bankroll chips on who got closest without going over!",
			MinPlayers:    3,
			MaxPlayers:    10,
			DurationLabel: "20 min",
			QuickPlay:     true,
			Category:      "word",
			Tags:          []string{"Trivia Wagering", "Casino Mat", "All-In Comebacks", "3–10 Players"},
			AccentColor:   "#10b981",
			CoverArt:            "/art/cover-highstakes.svg",
			HeroBackdrop:        "/art/highstakes-backdrop.svg",
			BriefingVideo:       "/media/high-stakes-briefing.mp4",
			BriefingDurationSec: 241.2,
			BriefingChapters: []BriefingChapter{
				{Title: "Monte Carlo Salon", StartSec: 0},
				{Title: "Secret Guess", StartSec: 48.77},
				{Title: "Casino Payout Mat", StartSec: 75.95},
				{Title: "Live Wagering", StartSec: 106.10},
				{Title: "Answer & Payouts", StartSec: 133.88},
				{Title: "Formats & Comebacks", StartSec: 166.95},
				{Title: "High-Roller Tips", StartSec: 191.32},
			},
			HowToPlay: []string{
				"Every round, a numeric trivia question hits the TV (120 original questions across 4 packs). Everyone secretly enters a number on their phone—pure estimation wins!",
				"All guesses sort lowest-to-highest onto the live Casino Payout Mat (duplicates stack!). Middle guesses pay 2:1 / 3:1, outer longshots pay up to 6:1, and ALL TOO HIGH pays 6:1!",
				"Place your 2 Free Base Tokens on any slot(s)—and press your luck by stacking earned Bankroll chips on top! Watch live chips pile onto the TV felt mat before locking in.",
				"Closest WITHOUT going over wins (+3 Closest-Guess Bonus + full odds payout!). Lose risked chips on wrong bets, never lose your 2 Free Tokens. Highest Bankroll after Round 7 takes the Crown!",
			},
		},
	}
}

// Find returns the GameMeta for id, or false if unknown.
func Find(id string) (GameMeta, bool) {
	for _, g := range Catalog() {
		if g.ID == id {
			return g, true
		}
	}
	return GameMeta{}, false
}
