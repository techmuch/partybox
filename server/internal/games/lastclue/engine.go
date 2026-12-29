package lastclue

import (
	"crypto/rand"
	"errors"
	"fmt"
	mrand "math/rand"
	"strings"
	"unicode"
)

// Engine is the pure, deterministic state machine for Last Clue Standing.
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	Players     []*Player
	IntroStage  int
	Deck        []deckWord
	DeckCursor  int
	CardNumber  int
	GuesserIdx  int

	CurrentWord  string
	CurrentPack  string
	Submitted    map[string][]string // playerID -> submitted clues for this card
	Clues        []ClueEntry         // populated on PhaseReviewClues onward

	Score           int
	PassedCount     int
	WrongCount      int
	BurnedCount     int
	Streak          int
	BestStreak      int
	LastOutcome     RoundOutcome
	LastGuess       string
	LastBurnedExtra bool
	RatingTitle     string
	RatingSubtitle  string
	CoopWon         bool

	History []RoundRecord
	rng     *mrand.Rand
}

// NewEngine creates a fresh Last Clue Standing lobby engine.
func NewEngine(roomCode string, rng *mrand.Rand) *Engine {
	if rng == nil {
		var b [8]byte
		_, _ = rand.Read(b[:])
		var seed int64
		for _, v := range b {
			seed = (seed << 8) | int64(v)
		}
		rng = mrand.New(mrand.NewSource(seed))
	}
	return &Engine{
		RoomCode:  roomCode,
		Phase:     PhaseLobby,
		Options:   DefaultOptions(),
		Submitted: make(map[string][]string),
		rng:       rng,
	}
}

func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only add players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("Last Clue Standing supports up to %d players", MaxPlayers)
	}
	e.Players = append(e.Players, &Player{
		ID:             id,
		Name:           name,
		Avatar:         avatar,
		Seat:           len(e.Players),
		Connected:      connected,
		ReconnectToken: reconnectToken,
	})
	return nil
}

func (e *Engine) SetConnected(playerID string, connected bool) {
	if p := e.playerByID(playerID); p != nil {
		p.Connected = connected
	}
}

func (e *Engine) UpdateProfile(playerID, name, avatar string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("profile can only be updated in lobby")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if strings.TrimSpace(name) != "" {
		p.Name = strings.TrimSpace(name)
	}
	if avatar != "" {
		p.Avatar = avatar
	}
	return []Event{{Kind: "profile_updated"}}, nil
}

func (e *Engine) SetSeatOrder(playerIDs []string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("seats can only be reordered in lobby")
	}
	if len(playerIDs) != len(e.Players) {
		return nil, fmt.Errorf("expected %d player IDs, got %d", len(e.Players), len(playerIDs))
	}
	byID := make(map[string]*Player, len(e.Players))
	for _, p := range e.Players {
		byID[p.ID] = p
	}
	out := make([]*Player, 0, len(e.Players))
	seen := make(map[string]bool)
	for i, id := range playerIDs {
		p, ok := byID[id]
		if !ok || seen[id] {
			return nil, fmt.Errorf("invalid player ID %q", id)
		}
		seen[id] = true
		p.Seat = i
		out = append(out, p)
	}
	e.Players = out
	return []Event{{Kind: "seats_updated"}}, nil
}

func (e *Engine) KickPlayer(playerID string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("players can only be kicked in lobby")
	}
	for i, p := range e.Players {
		if p.ID == playerID {
			e.Players = append(e.Players[:i], e.Players[i+1:]...)
			for idx, pl := range e.Players {
				pl.Seat = idx
			}
			return []Event{{Kind: "player_kicked"}}, nil
		}
	}
	return nil, errors.New("player not found")
}

// OptionsPatch allows partial option updates via host.set_options.
type OptionsPatch struct {
	DeckSize  *int
	HasPacks  bool
	Packs     []string
	SkipIntro *bool
}

func (e *Engine) SetOptions(patch OptionsPatch) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in lobby")
	}
	if patch.DeckSize != nil {
		v := *patch.DeckSize
		if v != 5 && v != 7 && v != 13 {
			if v < 3 {
				v = 3
			}
			if v > 20 {
				v = 20
			}
		}
		e.Options.DeckSize = v
	}
	if patch.HasPacks {
		if len(patch.Packs) == 0 {
			return nil, errors.New("at least one word pack must be enabled")
		}
		e.Options.Packs = append([]string(nil), patch.Packs...)
	}
	if patch.SkipIntro != nil {
		e.Options.SkipIntro = *patch.SkipIntro
	}
	return []Event{{Kind: "options_updated"}}, nil
}

// CluesPerGiver returns 2 in 3-player mode (official 2-easel rule) and 1 for 4-10p.
func (e *Engine) CluesPerGiver() int {
	if len(e.Players) == 3 {
		return 2
	}
	return 1
}

func (e *Engine) DeckRemaining() int {
	rem := len(e.Deck) - e.DeckCursor
	if rem < 0 {
		return 0
	}
	return rem
}

func (e *Engine) StartGame() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("game can only be started from lobby")
	}
	if len(e.Players) < MinPlayers || len(e.Players) > MaxPlayers {
		return nil, fmt.Errorf("Last Clue Standing requires %d to %d players (currently %d)", MinPlayers, MaxPlayers, len(e.Players))
	}

	pool := wordsForPacks(e.Options.Packs)
	e.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	deckSize := e.Options.DeckSize
	if deckSize > len(pool) {
		deckSize = len(pool)
	}
	e.Deck = append([]deckWord(nil), pool[:deckSize]...)
	e.DeckCursor = 0
	e.CardNumber = 0
	e.GuesserIdx = 0
	e.Score = 0
	e.PassedCount = 0
	e.WrongCount = 0
	e.BurnedCount = 0
	e.Streak = 0
	e.BestStreak = 0
	e.History = nil
	e.Paused = false
	e.RatingTitle = ""
	e.RatingSubtitle = ""
	e.CoopWon = false

	if !e.Options.SkipIntro {
		e.Phase = PhaseIntro
		e.IntroStage = 0
		return []Event{{Kind: "intro_started"}}, nil
	}
	return e.dealNextCard(), nil
}

func (e *Engine) AdvanceIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	e.IntroStage++
	if e.IntroStage >= IntroTotalStages {
		return e.dealNextCard(), nil
	}
	return []Event{{Kind: "intro_advanced", Data: map[string]any{"stage": e.IntroStage}}}, nil
}

func (e *Engine) SkipIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	return e.dealNextCard(), nil
}

func (e *Engine) SetPaused(paused bool) ([]Event, error) {
	if e.Phase == PhaseLobby || e.Phase == PhaseGameOver {
		return nil, errors.New("cannot pause in lobby or game over")
	}
	e.Paused = paused
	if paused {
		return []Event{{Kind: "game_paused"}}, nil
	}
	return []Event{{Kind: "game_resumed"}}, nil
}

func (e *Engine) PlayAgain(keepSeats bool) ([]Event, error) {
	e.Phase = PhaseLobby
	e.Paused = false
	e.Deck = nil
	e.DeckCursor = 0
	e.CardNumber = 0
	e.CurrentWord = ""
	e.CurrentPack = ""
	e.Submitted = make(map[string][]string)
	e.Clues = nil
	e.History = nil
	if !keepSeats {
		e.rng.Shuffle(len(e.Players), func(i, j int) { e.Players[i], e.Players[j] = e.Players[j], e.Players[i] })
		for i, p := range e.Players {
			p.Seat = i
		}
	}
	return []Event{{Kind: "returned_to_lobby"}}, nil
}

func (e *Engine) dealNextCard() []Event {
	if e.DeckCursor >= len(e.Deck) {
		return e.finishGame()
	}
	dw := e.Deck[e.DeckCursor]
	e.DeckCursor++
	e.CardNumber++
	if e.CardNumber > 1 {
		e.GuesserIdx = (e.GuesserIdx + 1) % len(e.Players)
	}
	e.CurrentWord = dw.Word
	e.CurrentPack = dw.PackLabel
	e.Submitted = make(map[string][]string)
	e.Clues = nil
	e.LastOutcome = ""
	e.LastGuess = ""
	e.LastBurnedExtra = false
	e.Phase = PhaseWriteClues

	return []Event{{
		Kind: "lastclue_card_dealt",
		Data: map[string]any{
			"card_number":    e.CardNumber,
			"guesser_id":     e.activeGuesser().ID,
			"guesser_name":   e.activeGuesser().Name,
			"deck_remaining": e.DeckRemaining(),
		},
	}}
}

func (e *Engine) activeGuesser() *Player {
	if len(e.Players) == 0 {
		return nil
	}
	return e.Players[e.GuesserIdx%len(e.Players)]
}

// SubmitClues lets a Clue-Giver lock in their 1 clue (or 2 clues in 3p mode).
func (e *Engine) SubmitClues(playerID string, words []string) ([]Event, error) {
	if e.Phase != PhaseWriteClues {
		return nil, errors.New("not in clue-writing phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if g := e.activeGuesser(); g != nil && g.ID == playerID {
		return nil, errors.New("the active Guesser does not submit clues")
	}

	need := e.CluesPerGiver()
	if len(words) != need {
		return nil, fmt.Errorf("must submit exactly %d clue word(s)", need)
	}

	cleaned := make([]string, need)
	for i, raw := range words {
		w, err := cleanSingleWord(raw)
		if err != nil {
			return nil, fmt.Errorf("clue %d: %w", i+1, err)
		}
		cleaned[i] = w
	}
	if need == 2 && wordsCollide(cleaned[0], cleaned[1]) {
		return nil, errors.New("your two clues in 3-player mode cannot be duplicates of each other")
	}

	e.Submitted[playerID] = cleaned
	evs := []Event{{
		Kind: "lastclue_clue_submitted",
		Data: map[string]any{
			"player_id":       playerID,
			"submitted_count": len(e.Submitted),
			"total_givers":    len(e.Players) - 1,
		},
	}}

	// Once all Clue-Givers have submitted, run automatic collision zapping!
	if len(e.Submitted) == len(e.Players)-1 {
		e.buildAndAnalyzeClues()
		e.Phase = PhaseReviewClues
		surv, zap := e.clueCounts()
		evs = append(evs, Event{
			Kind: "lastclue_review_started",
			Data: map[string]any{"surviving": surv, "zapped": zap},
		})
	}
	return evs, nil
}

func (e *Engine) buildAndAnalyzeClues() {
	var entries []ClueEntry
	idx := 0
	for _, p := range e.Players {
		if p.ID == e.activeGuesser().ID {
			continue
		}
		for slot, w := range e.Submitted[p.ID] {
			entries = append(entries, ClueEntry{
				Index:      idx,
				PlayerID:   p.ID,
				PlayerName: p.Name,
				Slot:       slot,
				Word:       w,
				Status:     ClueValid,
				AutoStatus: ClueValid,
			})
			idx++
		}
	}

	// 1. Flag clues matching/stemming from the Mystery Word itself as invalid!
	for i := range entries {
		if wordsCollide(entries[i].Word, e.CurrentWord) {
			entries[i].Status = ClueInvalidWord
			entries[i].AutoStatus = ClueInvalidWord
		}
	}

	// 2. Pairwise duplicate / stem / near-spelling collision zapping!
	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			if wordsCollide(entries[i].Word, entries[j].Word) {
				if entries[i].Status == ClueValid {
					entries[i].Status = ClueDuplicate
					entries[i].AutoStatus = ClueDuplicate
				}
				if entries[j].Status == ClueValid {
					entries[j].Status = ClueDuplicate
					entries[j].AutoStatus = ClueDuplicate
				}
			}
		}
	}

	e.Clues = entries
}

// ToggleClue allows Clue-Givers during PhaseReviewClues to manually strike a
// word-family/foreign-language duplicate or restore a false-positive auto-zap.
func (e *Engine) ToggleClue(playerID string, clueIdx int) ([]Event, error) {
	if e.Phase != PhaseReviewClues {
		return nil, errors.New("clues can only be toggled during review")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if g := e.activeGuesser(); g != nil && g.ID == playerID {
		return nil, errors.New("the active Guesser cannot review clues")
	}
	if clueIdx < 0 || clueIdx >= len(e.Clues) {
		return nil, fmt.Errorf("invalid clue index %d", clueIdx)
	}

	c := &e.Clues[clueIdx]
	if c.Status == ClueValid {
		c.Status = ClueManualZap
	} else {
		c.Status = ClueValid
	}
	surv, zap := e.clueCounts()
	return []Event{{
		Kind: "lastclue_clue_toggled",
		Data: map[string]any{"index": clueIdx, "status": c.Status, "surviving": surv, "zapped": zap},
	}}, nil
}

// ApproveReview locks in the surviving clues and sends them live onto the TV podiums!
func (e *Engine) ApproveReview(playerID string, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseReviewClues {
		return nil, errors.New("not in clue review phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if !isHostOverride {
		if g := e.activeGuesser(); g != nil && g.ID == playerID {
			return nil, errors.New("only Clue-Givers or the Host can approve the review")
		}
	}

	e.Phase = PhaseGuess
	surv, zap := e.clueCounts()
	return []Event{{
		Kind: "lastclue_clues_revealed",
		Data: map[string]any{"surviving": surv, "zapped": zap},
	}}, nil
}

// SubmitGuess resolves the Active Guesser's single guess (or safe PASS).
func (e *Engine) SubmitGuess(playerID string, guessText string, pass bool, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseGuess {
		return nil, errors.New("not in guessing phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	guesser := e.activeGuesser()
	if guesser == nil {
		return nil, errors.New("no active guesser")
	}
	if !isHostOverride && guesser.ID != playerID {
		return nil, fmt.Errorf("waiting for %s to guess", guesser.Name)
	}

	surv, zap := e.clueCounts()
	var outcome RoundOutcome
	burnedExtra := false
	cleanGuess := strings.TrimSpace(guessText)

	if pass || cleanGuess == "" {
		if !pass {
			return nil, errors.New("enter a guess word or tap PASS")
		}
		outcome = OutcomePassed
		e.PassedCount++
		e.Streak = 0
		cleanGuess = ""
	} else if wordsCollide(cleanGuess, e.CurrentWord) {
		outcome = OutcomeCorrect
		e.Score++
		e.Streak++
		if e.Streak > e.BestStreak {
			e.BestStreak = e.Streak
		}
	} else {
		outcome = OutcomeWrong
		e.WrongCount++
		e.Streak = 0
		// Official Just One penalty: discard the top card of the remaining deck!
		if e.DeckCursor < len(e.Deck) {
			e.DeckCursor++
			e.BurnedCount++
			burnedExtra = true
		}
	}

	e.LastOutcome = outcome
	e.LastGuess = cleanGuess
	e.LastBurnedExtra = burnedExtra

	cluesCopy := make([]ClueEntry, len(e.Clues))
	copy(cluesCopy, e.Clues)
	e.History = append(e.History, RoundRecord{
		CardNumber:     e.CardNumber,
		MysteryWord:    e.CurrentWord,
		PackLabel:      e.CurrentPack,
		GuesserID:      guesser.ID,
		GuesserName:    guesser.Name,
		Outcome:        outcome,
		GuessText:      cleanGuess,
		SurvivingCount: surv,
		ZappedCount:    zap,
		BurnedExtra:    burnedExtra,
		Clues:          cluesCopy,
	})

	e.Phase = PhaseRoundResult
	return []Event{{
		Kind: "lastclue_round_resolved",
		Data: map[string]any{
			"outcome":        outcome,
			"mystery_word":   e.CurrentWord,
			"guess":          cleanGuess,
			"burned_extra":   burnedExtra,
			"score":          e.Score,
			"deck_remaining": e.DeckRemaining(),
		},
	}}, nil
}

// NextRound advances from PhaseRoundResult to the next Mystery Card (or GameOver).
func (e *Engine) NextRound() ([]Event, error) {
	if e.Phase != PhaseRoundResult {
		return nil, errors.New("not in round result phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.DeckCursor >= len(e.Deck) {
		return e.finishGame(), nil
	}
	return e.dealNextCard(), nil
}

func (e *Engine) finishGame() []Event {
	e.Phase = PhaseGameOver
	total := len(e.Deck)
	if total == 0 {
		total = DefaultDeckSize
	}
	pct := (e.Score * 100) / total
	e.CoopWon = pct >= 69 // 9/13 (69%), 5/7 (71%), 4/5 (80%)

	switch {
	case e.Score == total:
		e.RatingTitle = "🏆 PERFECT HARMONY"
		e.RatingSubtitle = "Flawless 100% score—pure telepathic hive-mind!"
	case pct >= 92:
		e.RatingTitle = "✨ LEGENDARY"
		e.RatingSubtitle = "Almost perfect! Every wavelength locked in."
	case pct >= 84:
		e.RatingTitle = "🔥 IMPRESSIVE"
		e.RatingSubtitle = "Sharp clues, minimal collisions—you should be proud!"
	case pct >= 69:
		e.RatingTitle = "👍 SOLID SIGNAL"
		e.RatingSubtitle = "Strong teamwork—claimed a Co-op victory for the Hall of Fame!"
	case pct >= 53:
		e.RatingTitle = "📡 GOOD START"
		e.RatingSubtitle = "Solid groove—try bold lateral clues to dodge more zaps!"
	case pct >= 30:
		e.RatingTitle = "⚡ STATIC INTERFERENCE"
		e.RatingSubtitle = "Too many colliding minds! Think outside the obvious."
	default:
		e.RatingTitle = "💥 TOTAL BLACKOUT"
		e.RatingSubtitle = "Oof—what happened?! Shake it off and deal another deck!"
	}

	return []Event{{
		Kind: "game_over",
		Data: map[string]any{
			"score":    e.Score,
			"deck":     total,
			"coop_won": e.CoopWon,
			"rating":   e.RatingTitle,
		},
	}}
}

// --- Helpers & Smart Collision Normalization ---

func (e *Engine) playerByID(id string) *Player {
	for _, p := range e.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (e *Engine) clueCounts() (surviving, zapped int) {
	for _, c := range e.Clues {
		if c.Status == ClueValid {
			surviving++
		} else {
			zapped++
		}
	}
	return
}

func cleanSingleWord(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("clue cannot be empty")
	}
	if strings.ContainsAny(s, " \t\n\r") {
		return "", errors.New("clue must be ONE single word (no spaces)")
	}
	if len([]rune(s)) > 26 {
		return "", errors.New("clue word is too long (max 26 characters)")
	}
	hasAlphaNum := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			hasAlphaNum = true
			break
		}
	}
	if !hasAlphaNum {
		return "", errors.New("clue must contain letters or numbers")
	}
	return strings.ToUpper(s), nil
}

func normalizeToken(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func stemWord(tok string) string {
	n := len(tok)
	switch {
	case n > 5 && strings.HasSuffix(tok, "ies"):
		return tok[:n-3] + "y"
	case n > 5 && strings.HasSuffix(tok, "ing"):
		return tok[:n-3]
	case n > 4 && strings.HasSuffix(tok, "es"):
		return tok[:n-2]
	case n > 4 && strings.HasSuffix(tok, "ed"):
		return tok[:n-2]
	case n > 4 && strings.HasSuffix(tok, "er"):
		return tok[:n-2]
	case n > 3 && strings.HasSuffix(tok, "s") && !strings.HasSuffix(tok, "ss"):
		return tok[:n-1]
	}
	return tok
}

// wordsCollide detects exact duplicates, singular/plural/stem family matches,
// and 1-character spelling typos on words >= 5 chars.
func wordsCollide(a, b string) bool {
	na := normalizeToken(a)
	nb := normalizeToken(b)
	if na == "" || nb == "" {
		return false
	}
	if na == nb {
		return true
	}
	sa := stemWord(na)
	sb := stemWord(nb)
	if sa == sb && len(sa) >= 3 {
		return true
	}
	// Typo / close spelling collision for words >= 5 characters
	if len(na) >= 5 && len(nb) >= 5 && levenshtein(na, nb) <= 1 {
		return true
	}
	return false
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	prev := make([]int, lb+1)
	cur := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		cur[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := cur[j-1] + 1
			sub := prev[j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			cur[j] = m
		}
		prev, cur = cur, prev
	}
	return prev[lb]
}
