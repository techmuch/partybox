package cancelhearts

import (
	"crypto/rand"
	"errors"
	"fmt"
	mrand "math/rand"
	"sort"
	"strings"
)

// Engine is the pure, deterministic rules engine for Cancellation Hearts.
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	Players     []*Player
	HandNumber  int
	TrickNumber int
	TotalTricks int
	IntroStage  int

	PassDir       PassDir
	PendingPasses map[string][]int // playerID -> 3 card IDs
	HeartsBroken  bool

	Kitty            []Card
	KittyClaimed     bool
	PotCards         []Card
	HandTotalPenalty int // exact penalty points in play this hand (52 for 5-10p)

	LeaderIdx         int
	TurnOffset        int
	CurrentTrick      []PlayedCard
	LastTrickWinnerID string

	LastTrickWinnerName string
	LastTrickCancelled  bool
	LastTrickPoints     int
	LastTrickTookKitty  bool
	LastTrickKittyPts   int
	LastMoonShooter     string

	WinnerIDs []string
	History   []HandRecord
	rng       *mrand.Rand
}

// NewEngine creates a fresh Cancellation Hearts lobby engine.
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
		RoomCode:      roomCode,
		Phase:         PhaseLobby,
		Options:       DefaultOptions(),
		PendingPasses: make(map[string][]int),
		rng:           rng,
	}
}

func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only add players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("Cancellation Hearts supports up to %d players", MaxPlayers)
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

// OptionsPatch allows partial option updates from host.set_options.
type OptionsPatch struct {
	TargetScore *int
	SkipIntro   *bool
}

func (e *Engine) SetOptions(patch OptionsPatch) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in lobby")
	}
	if patch.TargetScore != nil {
		v := *patch.TargetScore
		if v < 0 {
			v = 0
		}
		if v > 300 {
			v = 300
		}
		e.Options.TargetScore = v
	}
	if patch.SkipIntro != nil {
		e.Options.SkipIntro = *patch.SkipIntro
	}
	return []Event{{Kind: "options_updated"}}, nil
}

func (e *Engine) StartGame() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("game can only be started from lobby")
	}
	if len(e.Players) < MinPlayers || len(e.Players) > MaxPlayers {
		return nil, fmt.Errorf("Cancellation Hearts requires %d to %d players (currently %d)", MinPlayers, MaxPlayers, len(e.Players))
	}

	e.Paused = false
	e.HandNumber = 0
	e.WinnerIDs = nil
	e.History = nil
	e.LastMoonShooter = ""
	for _, p := range e.Players {
		p.TotalScore = 0
		p.HandPoints = 0
		p.TricksWon = 0
		p.Hand = nil
		p.PassedInIDs = nil
	}

	if !e.Options.SkipIntro {
		e.Phase = PhaseIntro
		e.IntroStage = 0
		return []Event{{Kind: "intro_started"}}, nil
	}
	return e.dealNewHand(), nil
}

func (e *Engine) AdvanceIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	e.IntroStage++
	if e.IntroStage >= IntroTotalStages {
		return e.dealNewHand(), nil
	}
	return []Event{{Kind: "intro_advanced", Data: map[string]any{"stage": e.IntroStage}}}, nil
}

func (e *Engine) SkipIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	return e.dealNewHand(), nil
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
	e.HandNumber = 0
	e.TrickNumber = 0
	e.WinnerIDs = nil
	e.History = nil
	e.CurrentTrick = nil
	e.PotCards = nil
	e.Kitty = nil
	e.PendingPasses = make(map[string][]int)
	for _, p := range e.Players {
		p.TotalScore = 0
		p.HandPoints = 0
		p.TricksWon = 0
		p.Hand = nil
		p.PassedInIDs = nil
	}
	if !keepSeats {
		e.rng.Shuffle(len(e.Players), func(i, j int) { e.Players[i], e.Players[j] = e.Players[j], e.Players[i] })
		for i, p := range e.Players {
			p.Seat = i
		}
	}
	return []Event{{Kind: "returned_to_lobby"}}, nil
}

func buildDoubleDeck() []Card {
	suits := []Suit{SuitClubs, SuitDiamonds, SuitSpades, SuitHearts}
	deck := make([]Card, 0, 104)
	id := 0
	for copyIdx := 0; copyIdx < 2; copyIdx++ {
		for _, s := range suits {
			for rank := 2; rank <= 14; rank++ {
				deck = append(deck, Card{ID: id, Suit: s, Rank: rank, Copy: copyIdx})
				id++
			}
		}
	}
	return deck
}

func (e *Engine) dealNewHand() []Event {
	e.HandNumber++
	e.TrickNumber = 1
	e.HeartsBroken = false
	e.PendingPasses = make(map[string][]int)
	e.PotCards = nil
	e.CurrentTrick = nil
	e.LastTrickWinnerID = ""
	e.LastTrickWinnerName = ""
	e.LastTrickCancelled = false
	e.LastTrickPoints = 0
	e.LastTrickTookKitty = false
	e.LastTrickKittyPts = 0
	e.LastMoonShooter = ""

	deck := buildDoubleDeck()
	e.rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })

	n := len(e.Players)
	cardsPerPlayer := 104 / n
	kittySize := 104 % n
	if n == 4 {
		// Snappy 13-card double-deck hands for 4 players (still packed with duplicate cancellations!).
		cardsPerPlayer = 13
		kittySize = 0
	}
	e.TotalTricks = cardsPerPlayer

	cursor := 0
	inPlayPenalty := 0
	for _, p := range e.Players {
		p.HandPoints = 0
		p.TricksWon = 0
		p.PassedInIDs = nil
		hand := append([]Card(nil), deck[cursor:cursor+cardsPerPlayer]...)
		cursor += cardsPerPlayer
		for _, c := range hand {
			inPlayPenalty += c.PenaltyPoints()
		}
		sortCards(hand)
		p.Hand = hand
	}

	e.Kitty = append([]Card(nil), deck[cursor:cursor+kittySize]...)
	e.KittyClaimed = len(e.Kitty) == 0
	for _, c := range e.Kitty {
		inPlayPenalty += c.PenaltyPoints()
	}
	e.HandTotalPenalty = inPlayPenalty

	// Rotate Trick 1 leader clockwise each hand.
	e.LeaderIdx = (e.HandNumber - 1) % n
	e.TurnOffset = 0

	dirs := []PassDir{PassLeft, PassRight, PassAcross, PassHold}
	e.PassDir = dirs[(e.HandNumber-1)%len(dirs)]

	if e.PassDir == PassHold {
		e.Phase = PhasePlayTrick
	} else {
		e.Phase = PhasePass
	}

	return []Event{{
		Kind: "hearts_hand_dealt",
		Data: map[string]any{
			"hand":       e.HandNumber,
			"pass_dir":   e.PassDir,
			"kitty_size": len(e.Kitty),
		},
	}}
}

// PassCards submits a player's 3 cards to pass (left/right/across).
func (e *Engine) PassCards(playerID string, cardIDs []int) ([]Event, error) {
	if e.Phase != PhasePass {
		return nil, errors.New("not in card passing phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if len(cardIDs) != PassCount {
		return nil, fmt.Errorf("must select exactly %d cards to pass", PassCount)
	}
	seen := make(map[int]bool, PassCount)
	for _, cid := range cardIDs {
		if seen[cid] {
			return nil, errors.New("cannot pass duplicate card ID")
		}
		if !hasCardID(p.Hand, cid) {
			return nil, fmt.Errorf("card ID %d is not in your hand", cid)
		}
		seen[cid] = true
	}

	e.PendingPasses[playerID] = append([]int(nil), cardIDs...)
	evs := []Event{{
		Kind: "hearts_pass_submitted",
		Data: map[string]any{"player_id": playerID, "ready_count": len(e.PendingPasses)},
	}}

	if len(e.PendingPasses) == len(e.Players) {
		e.executePass()
		e.Phase = PhasePlayTrick
		evs = append(evs, Event{Kind: "hearts_pass_completed", Data: map[string]any{"pass_dir": e.PassDir}})
	}
	return evs, nil
}

func (e *Engine) executePass() {
	n := len(e.Players)
	offset := 1 // PassLeft = clockwise (+1)
	switch e.PassDir {
	case PassRight:
		offset = n - 1
	case PassAcross:
		offset = n / 2
	}

	incoming := make([][]Card, n)
	for i, p := range e.Players {
		ids := e.PendingPasses[p.ID]
		dest := (i + offset) % n
		for _, cid := range ids {
			c := removeCardID(&p.Hand, cid)
			incoming[dest] = append(incoming[dest], c)
		}
	}
	for i, p := range e.Players {
		p.PassedInIDs = make([]int, len(incoming[i]))
		for j, c := range incoming[i] {
			p.PassedInIDs[j] = c.ID
		}
		p.Hand = append(p.Hand, incoming[i]...)
		sortCards(p.Hand)
	}
	e.PendingPasses = make(map[string][]int)
}

func (e *Engine) activePlayer() *Player {
	if len(e.Players) == 0 {
		return nil
	}
	return e.Players[(e.LeaderIdx+e.TurnOffset)%len(e.Players)]
}

// LegalCardIDs returns the exact card IDs `p` is legally permitted to play right now.
func (e *Engine) LegalCardIDs(p *Player) []int {
	if p == nil || len(p.Hand) == 0 {
		return nil
	}
	isLead := len(e.CurrentTrick) == 0
	isFirstTrick := e.TrickNumber == 1

	var legal []int
	if isLead {
		// Cannot lead Hearts unless broken (or holding ONLY Hearts).
		for _, c := range p.Hand {
			if c.Suit == SuitHearts && !e.HeartsBroken {
				continue
			}
			if isFirstTrick && c.PenaltyPoints() > 0 {
				continue
			}
			legal = append(legal, c.ID)
		}
	} else {
		ledSuit := e.CurrentTrick[0].Card.Suit
		var follow []int
		for _, c := range p.Hand {
			if c.Suit == ledSuit {
				if isFirstTrick && c.PenaltyPoints() > 0 {
					continue
				}
				follow = append(follow, c.ID)
			}
		}
		if len(follow) > 0 {
			return follow
		}
		// If holding led suit ONLY as penalty cards on Trick 1, allow led suit:
		for _, c := range p.Hand {
			if c.Suit == ledSuit {
				follow = append(follow, c.ID)
			}
		}
		if len(follow) > 0 {
			return follow
		}
		// Void in led suit: may discard any non-penalty on Trick 1, or any card after Trick 1.
		for _, c := range p.Hand {
			if isFirstTrick && c.PenaltyPoints() > 0 {
				continue
			}
			legal = append(legal, c.ID)
		}
	}

	// Fallback: if every card in hand was filtered (e.g., all penalty cards), all cards are legal!
	if len(legal) == 0 {
		for _, c := range p.Hand {
			legal = append(legal, c.ID)
		}
	}
	return legal
}

// PlayCard plays one legal card from the active player's hand onto the trick table.
func (e *Engine) PlayCard(playerID string, cardID int, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhasePlayTrick {
		return nil, errors.New("not in trick play phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	ap := e.activePlayer()
	if ap == nil {
		return nil, errors.New("no active player")
	}
	if !isHostOverride && ap.ID != playerID {
		return nil, fmt.Errorf("waiting for %s to play", ap.Name)
	}

	legal := e.LegalCardIDs(ap)
	if !containsInt(legal, cardID) {
		return nil, errors.New("that card is not a legal play for this trick")
	}

	card := removeCardID(&ap.Hand, cardID)
	if card.Suit == SuitHearts {
		e.HeartsBroken = true
	}

	e.CurrentTrick = append(e.CurrentTrick, PlayedCard{
		PlayerID:   ap.ID,
		PlayerName: ap.Name,
		Card:       card,
	})
	e.TurnOffset++

	evs := []Event{{
		Kind: "hearts_card_played",
		Data: map[string]any{
			"player_id": ap.ID,
			"card":      card.Label(),
			"suit":      card.Suit,
			"rank":      card.Rank,
		},
	}}

	if len(e.CurrentTrick) == len(e.Players) {
		evs = append(evs, e.resolveTrick()...)
	}
	return evs, nil
}

// resolveTrick applies the signature Cancellation Hearts rule:
// any matching pair of identical (Suit, Rank) cards in the trick cancels out!
func (e *Engine) resolveTrick() []Event {
	type cardKey struct {
		suit Suit
		rank int
	}
	counts := make(map[cardKey]int, len(e.CurrentTrick))
	for _, pc := range e.CurrentTrick {
		counts[cardKey{pc.Card.Suit, pc.Card.Rank}]++
	}

	ledSuit := e.CurrentTrick[0].Card.Suit
	cancelledPairs := 0
	bestIdx := -1
	bestRank := -1

	for i := range e.CurrentTrick {
		pc := &e.CurrentTrick[i]
		if counts[cardKey{pc.Card.Suit, pc.Card.Rank}] >= 2 {
			pc.Cancelled = true
			cancelledPairs++
			continue
		}
		if pc.Card.Suit == ledSuit && pc.Card.Rank > bestRank {
			bestRank = pc.Card.Rank
			bestIdx = i
		}
	}

	trickCards := make([]Card, len(e.CurrentTrick))
	trickPts := 0
	for i, pc := range e.CurrentTrick {
		trickCards[i] = pc.Card
		trickPts += pc.Card.PenaltyPoints()
	}

	isLastTrick := e.TrickNumber >= e.TotalTricks
	e.LastTrickTookKitty = false
	e.LastTrickKittyPts = 0

	if bestIdx < 0 {
		// EVERY card of the led suit cancelled out!!
		e.PotCards = append(e.PotCards, trickCards...)
		if !isLastTrick {
			// Roll over into the Carry-Over Pot; SAME leader leads next trick!
			e.LastTrickCancelled = true
			e.LastTrickWinnerName = ""
			e.LastTrickPoints = trickPts
			e.Phase = PhaseTrickResult
			return []Event{{
				Kind: "hearts_trick_cancelled",
				Data: map[string]any{
					"pot_cards":  len(e.PotCards),
					"pot_points": sumPenalty(e.PotCards),
				},
			}}
		}
		// Official Pagat rule for last trick total cancellation: awarded to previous trick winner!
		if prev := e.playerByID(e.LastTrickWinnerID); prev != nil {
			potPts := sumPenalty(e.PotCards)
			prev.HandPoints += potPts
			prev.TricksWon++
			e.LastTrickCancelled = true
			e.LastTrickWinnerName = prev.Name
			e.LastTrickPoints = potPts
			e.PotCards = nil
		} else {
			e.LastTrickCancelled = true
			e.LastTrickWinnerName = ""
			e.LastTrickPoints = 0
			e.PotCards = nil
		}
		e.Phase = PhaseTrickResult
		return []Event{{Kind: "hearts_trick_cancelled", Data: map[string]any{"last_trick": true}}}
	}

	// Normal trick win!
	e.CurrentTrick[bestIdx].Winner = true
	winnerID := e.CurrentTrick[bestIdx].PlayerID
	winner := e.playerByID(winnerID)

	totalAwarded := trickPts + sumPenalty(e.PotCards)
	e.PotCards = nil

	// First trick won claims the face-down Kitty!
	if !e.KittyClaimed && len(e.Kitty) > 0 {
		kittyPts := sumPenalty(e.Kitty)
		totalAwarded += kittyPts
		e.KittyClaimed = true
		e.LastTrickTookKitty = true
		e.LastTrickKittyPts = kittyPts
	}

	if winner != nil {
		winner.HandPoints += totalAwarded
		winner.TricksWon++
		e.LastTrickWinnerID = winner.ID
		e.LastTrickWinnerName = winner.Name
		e.LeaderIdx = winner.Seat
	}
	e.LastTrickCancelled = false
	e.LastTrickPoints = totalAwarded
	e.Phase = PhaseTrickResult

	return []Event{{
		Kind: "hearts_trick_won",
		Data: map[string]any{
			"winner_id":       winnerID,
			"winner_name":     e.LastTrickWinnerName,
			"points":          totalAwarded,
			"cancelled_cards": cancelledPairs,
			"took_kitty":      e.LastTrickTookKitty,
		},
	}}
}

// NextTrick clears the resolved trick table and either starts the next trick or scores the hand!
func (e *Engine) NextTrick() ([]Event, error) {
	if e.Phase != PhaseTrickResult {
		return nil, errors.New("not in trick result phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}

	e.CurrentTrick = nil
	e.TurnOffset = 0

	if e.TrickNumber >= e.TotalTricks {
		return e.finishHand(), nil
	}
	e.TrickNumber++
	e.Phase = PhasePlayTrick
	return []Event{{Kind: "hearts_trick_started", Data: map[string]any{"trick": e.TrickNumber}}}, nil
}

func (e *Engine) finishHand() []Event {
	// Check Shoot the Moon: did one player collect ALL penalty points in play this hand?
	moonShooter := ""
	if e.HandTotalPenalty > 0 {
		for _, p := range e.Players {
			if p.HandPoints == e.HandTotalPenalty {
				moonShooter = p.Name
				moonPenalty := 26
				if e.Options.TargetScore >= 100 {
					moonPenalty = 52
				}
				for _, other := range e.Players {
					if other.ID == p.ID {
						other.HandPoints = 0
					} else {
						other.HandPoints = moonPenalty
					}
				}
				break
			}
		}
	}
	e.LastMoonShooter = moonShooter

	handMap := make(map[string]int, len(e.Players))
	totalMap := make(map[string]int, len(e.Players))
	maxScore := 0
	for _, p := range e.Players {
		p.TotalScore += p.HandPoints
		handMap[p.ID] = p.HandPoints
		totalMap[p.ID] = p.TotalScore
		if p.TotalScore > maxScore {
			maxScore = p.TotalScore
		}
	}

	e.History = append(e.History, HandRecord{
		HandNumber: e.HandNumber,
		HandPoints: handMap,
		TotalScore: totalMap,
		MoonPlayer: moonShooter,
	})

	if e.Options.TargetScore == 0 || maxScore >= e.Options.TargetScore {
		minScore := -1
		for _, p := range e.Players {
			if minScore < 0 || p.TotalScore < minScore {
				minScore = p.TotalScore
			}
		}
		var winners []string
		for _, p := range e.Players {
			if p.TotalScore == minScore {
				winners = append(winners, p.ID)
			}
		}
		e.WinnerIDs = winners
		e.Phase = PhaseGameOver
		return []Event{{Kind: "game_over", Data: map[string]any{"winner_ids": winners, "lowest_score": minScore}}}
	}

	e.Phase = PhaseHandSummary
	return []Event{{Kind: "hearts_hand_finished", Data: map[string]any{"hand": e.HandNumber, "moon": moonShooter}}}
}

// NextHand deals a fresh double-deck hand after PhaseHandSummary (or advances PhaseTrickResult!).
func (e *Engine) NextRound() ([]Event, error) {
	if e.Phase == PhaseTrickResult {
		return e.NextTrick()
	}
	if e.Phase != PhaseHandSummary {
		return nil, errors.New("not in trick result or hand summary phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	return e.dealNewHand(), nil
}

// --- Helpers ---

func (e *Engine) playerByID(id string) *Player {
	for _, p := range e.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func sortCards(cards []Card) {
	suitOrder := map[Suit]int{SuitClubs: 0, SuitDiamonds: 1, SuitSpades: 2, SuitHearts: 3}
	sort.Slice(cards, func(i, j int) bool {
		if suitOrder[cards[i].Suit] != suitOrder[cards[j].Suit] {
			return suitOrder[cards[i].Suit] < suitOrder[cards[j].Suit]
		}
		if cards[i].Rank != cards[j].Rank {
			return cards[i].Rank < cards[j].Rank
		}
		return cards[i].ID < cards[j].ID
	})
}

func hasCardID(hand []Card, id int) bool {
	for _, c := range hand {
		if c.ID == id {
			return true
		}
	}
	return false
}

func removeCardID(hand *[]Card, id int) Card {
	h := *hand
	for i, c := range h {
		if c.ID == id {
			*hand = append(h[:i], h[i+1:]...)
			return c
		}
	}
	return Card{ID: id}
}

func containsInt(list []int, target int) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func sumPenalty(cards []Card) int {
	sum := 0
	for _, c := range cards {
		sum += c.PenaltyPoints()
	}
	return sum
}
