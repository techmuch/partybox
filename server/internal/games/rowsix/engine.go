package rowsix

import (
	"crypto/rand"
	"errors"
	"fmt"
	mrand "math/rand"
	"sort"
	"strings"
)

// Engine is the pure, deterministic rules engine for Row Six (Take 5 / 6 nimmt!).
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	Players    []*Player
	HandNumber int
	TurnNumber int
	IntroStage int
	DeckSize   int

	Rows             [NumRows][]Card
	PendingPicks     map[string]int // playerID -> card number (hidden during pick_card)
	ResolvingQueue   []PendingPlay
	ResolveIndex     int
	TurnActions      []TurnAction // actions accumulated during current resolution
	LastTurnActions  []TurnAction // completed recap shown on TV

	WinnerIDs []string
	History   []HandRecord
	rng       *mrand.Rand
}

// NewEngine creates a fresh Row Six lobby engine.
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
		RoomCode:     roomCode,
		Phase:        PhaseLobby,
		Options:      DefaultOptions(),
		DeckSize:     104,
		PendingPicks: make(map[string]int),
		rng:          rng,
	}
}

func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only add players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("Row Six supports up to %d players", MaxPlayers)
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
	TargetBolts  *int
	TacticalDeck *bool
	SkipIntro    *bool
}

func (e *Engine) SetOptions(patch OptionsPatch) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in lobby")
	}
	if patch.TargetBolts != nil {
		v := *patch.TargetBolts
		if v < 0 {
			v = 0
		}
		if v > 200 {
			v = 200
		}
		e.Options.TargetBolts = v
	}
	if patch.TacticalDeck != nil {
		e.Options.TacticalDeck = *patch.TacticalDeck
	}
	if patch.SkipIntro != nil {
		e.Options.SkipIntro = *patch.SkipIntro
	}
	return []Event{{Kind: "options_updated"}}, nil
}

// StartGame resets match scores and begins Intro or Hand 1.
func (e *Engine) StartGame() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("game can only be started from lobby")
	}
	if len(e.Players) < MinPlayers || len(e.Players) > MaxPlayers {
		return nil, fmt.Errorf("Row Six requires %d to %d players (currently %d)", MinPlayers, MaxPlayers, len(e.Players))
	}

	e.Paused = false
	e.HandNumber = 0
	e.TurnNumber = 0
	e.WinnerIDs = nil
	e.History = nil
	e.LastTurnActions = nil
	for _, p := range e.Players {
		p.TotalBolts = 0
		p.HandBolts = 0
		p.Hand = nil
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
	e.TurnNumber = 0
	e.WinnerIDs = nil
	e.History = nil
	e.LastTurnActions = nil
	e.PendingPicks = make(map[string]int)
	e.ResolvingQueue = nil
	for _, p := range e.Players {
		p.TotalBolts = 0
		p.HandBolts = 0
		p.Hand = nil
	}
	if !keepSeats {
		e.rng.Shuffle(len(e.Players), func(i, j int) { e.Players[i], e.Players[j] = e.Players[j], e.Players[i] })
		for i, p := range e.Players {
			p.Seat = i
		}
	}
	return []Event{{Kind: "returned_to_lobby"}}, nil
}

func (e *Engine) dealNewHand() []Event {
	e.HandNumber++
	e.TurnNumber = 1
	e.PendingPicks = make(map[string]int)
	e.ResolvingQueue = nil
	e.ResolveIndex = 0
	e.TurnActions = nil
	e.LastTurnActions = nil

	deckMax := 104
	if e.Options.TacticalDeck {
		deckMax = len(e.Players)*HandSize + NumRows
		if deckMax > 104 {
			deckMax = 104
		}
	}
	e.DeckSize = deckMax

	deck := make([]Card, deckMax)
	for i := 0; i < deckMax; i++ {
		num := i + 1
		deck[i] = Card{Number: num, Bolts: CardBolts(num)}
	}
	e.rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })

	cursor := 0
	// Deal 4 starting cards sorted ascending top-to-bottom for crisp readability!
	starters := append([]Card(nil), deck[cursor:cursor+NumRows]...)
	cursor += NumRows
	sort.Slice(starters, func(i, j int) bool { return starters[i].Number < starters[j].Number })
	for r := 0; r < NumRows; r++ {
		e.Rows[r] = []Card{starters[r]}
	}

	// Deal 10 sorted cards to each player.
	for _, p := range e.Players {
		p.HandBolts = 0
		hand := append([]Card(nil), deck[cursor:cursor+HandSize]...)
		cursor += HandSize
		sort.Slice(hand, func(i, j int) bool { return hand[i].Number < hand[j].Number })
		p.Hand = hand
	}

	e.Phase = PhasePickCard
	return []Event{{
		Kind: "rowsix_hand_dealt",
		Data: map[string]any{"hand": e.HandNumber, "deck_size": e.DeckSize},
	}}
}

// PlayCard records a player's secret card choice for the current turn.
// Players may change their pick until the final player submits!
func (e *Engine) PlayCard(playerID string, cardNumber int) ([]Event, error) {
	if e.Phase != PhasePickCard {
		return nil, errors.New("not in card selection phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if !hasCard(p.Hand, cardNumber) {
		return nil, fmt.Errorf("card %d is not in your hand", cardNumber)
	}

	e.PendingPicks[playerID] = cardNumber
	evs := []Event{{
		Kind: "rowsix_card_picked",
		Data: map[string]any{"player_id": playerID, "picked_count": len(e.PendingPicks)},
	}}

	if len(e.PendingPicks) == len(e.Players) {
		evs = append(evs, e.beginResolution()...)
	}
	return evs, nil
}

func (e *Engine) beginResolution() []Event {
	queue := make([]PendingPlay, 0, len(e.Players))
	for _, p := range e.Players {
		num := e.PendingPicks[p.ID]
		card := removeCard(&p.Hand, num)
		queue = append(queue, PendingPlay{
			PlayerID:   p.ID,
			PlayerName: p.Name,
			Card:       card,
		})
	}
	// Official 6 nimmt! rule: resolve strictly from lowest card number to highest!
	sort.Slice(queue, func(i, j int) bool { return queue[i].Card.Number < queue[j].Card.Number })

	e.PendingPicks = make(map[string]int)
	e.ResolvingQueue = queue
	e.ResolveIndex = 0
	e.TurnActions = nil

	return e.continueResolution()
}

// FindTargetRow returns the index (0..3) of the row with the highest rightmost card
// strictly smaller than cardNumber, or -1 if cardNumber is lower than ALL 4 rows.
func (e *Engine) FindTargetRow(cardNumber int) int {
	bestRow := -1
	bestEnd := -1
	for r := 0; r < NumRows; r++ {
		endNum := e.Rows[r][len(e.Rows[r])-1].Number
		if endNum < cardNumber && endNum > bestEnd {
			bestEnd = endNum
			bestRow = r
		}
	}
	return bestRow
}

func (e *Engine) continueResolution() []Event {
	var evs []Event
	for e.ResolveIndex < len(e.ResolvingQueue) {
		play := &e.ResolvingQueue[e.ResolveIndex]
		rowIdx := e.FindTargetRow(play.Card.Number)
		if rowIdx < 0 {
			// Card is lower than all 4 rows -> pause for player to choose which row to take!
			e.Phase = PhaseChooseRow
			evs = append(evs, Event{
				Kind: "rowsix_choose_row",
				Data: map[string]any{
					"player_id":   play.PlayerID,
					"player_name": play.PlayerName,
					"card":        play.Card.Number,
				},
			})
			return evs
		}

		act := e.placeCardOnRow(play, rowIdx, false)
		e.TurnActions = append(e.TurnActions, act)
		play.Resolved = true
		e.ResolveIndex++
		evs = append(evs, Event{
			Kind: "rowsix_card_placed",
			Data: map[string]any{
				"player_id":   act.PlayerID,
				"card":        act.Card.Number,
				"row":         act.RowIndex,
				"overload":    act.Overload,
				"bolts_taken": act.BoltsTaken,
			},
		})
	}

	// All players' cards for this turn have resolved!
	e.LastTurnActions = append([]TurnAction(nil), e.TurnActions...)
	e.ResolvingQueue = nil
	e.ResolveIndex = 0

	if e.TurnNumber >= HandSize {
		return append(evs, e.finishHand()...)
	}

	e.TurnNumber++
	e.Phase = PhasePickCard
	evs = append(evs, Event{Kind: "rowsix_turn_ready", Data: map[string]any{"turn": e.TurnNumber}})
	return evs
}

// ChooseRow resolves the "Too Low" penalty when a player's card is smaller than all 4 rows.
func (e *Engine) ChooseRow(playerID string, rowIndex int, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseChooseRow {
		return nil, errors.New("not waiting for a row choice")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if rowIndex < 0 || rowIndex >= NumRows {
		return nil, fmt.Errorf("row index must be 0..%d", NumRows-1)
	}
	play := &e.ResolvingQueue[e.ResolveIndex]
	if !isHostOverride && play.PlayerID != playerID {
		return nil, errors.New("only the player with the low card may choose a row")
	}

	act := e.placeCardOnRow(play, rowIndex, true)
	e.TurnActions = append(e.TurnActions, act)
	play.Resolved = true
	e.ResolveIndex++

	evs := []Event{{
		Kind: "rowsix_card_placed",
		Data: map[string]any{
			"player_id":    act.PlayerID,
			"card":         act.Card.Number,
			"row":          act.RowIndex,
			"overload":     true,
			"was_low_card": true,
			"bolts_taken":  act.BoltsTaken,
		},
	}}
	evs = append(evs, e.continueResolution()...)
	return evs, nil
}

func (e *Engine) placeCardOnRow(play *PendingPlay, rowIdx int, forcedTake bool) TurnAction {
	row := e.Rows[rowIdx]
	isOverload := forcedTake || len(row) >= MaxCardsPerRow
	boltsTaken := 0

	if isOverload {
		for _, c := range row {
			boltsTaken += c.Bolts
		}
		if p := e.playerByID(play.PlayerID); p != nil {
			p.HandBolts += boltsTaken
			p.TotalBolts += boltsTaken
		}
		e.Rows[rowIdx] = []Card{play.Card}
	} else {
		e.Rows[rowIdx] = append(row, play.Card)
	}

	return TurnAction{
		PlayerID:   play.PlayerID,
		PlayerName: play.PlayerName,
		Card:       play.Card,
		RowIndex:   rowIdx,
		Overload:   isOverload,
		WasLowCard: forcedTake,
		BoltsTaken: boltsTaken,
	}
}

func (e *Engine) finishHand() []Event {
	handMap := make(map[string]int, len(e.Players))
	totalMap := make(map[string]int, len(e.Players))
	maxTotal := 0
	for _, p := range e.Players {
		handMap[p.ID] = p.HandBolts
		totalMap[p.ID] = p.TotalBolts
		if p.TotalBolts > maxTotal {
			maxTotal = p.TotalBolts
		}
	}
	e.History = append(e.History, HandRecord{
		HandNumber: e.HandNumber,
		HandBolts:  handMap,
		TotalBolts: totalMap,
	})

	// Match ends if TargetBolts == 0 (1-Hand Blitz) OR any player reached >= TargetBolts!
	if e.Options.TargetBolts == 0 || maxTotal >= e.Options.TargetBolts {
		minTotal := -1
		for _, p := range e.Players {
			if minTotal < 0 || p.TotalBolts < minTotal {
				minTotal = p.TotalBolts
			}
		}
		var winners []string
		for _, p := range e.Players {
			if p.TotalBolts == minTotal {
				winners = append(winners, p.ID)
			}
		}
		e.WinnerIDs = winners
		e.Phase = PhaseGameOver
		return []Event{{Kind: "game_over", Data: map[string]any{"winner_ids": winners, "lowest_bolts": minTotal}}}
	}

	e.Phase = PhaseHandSummary
	return []Event{{Kind: "rowsix_hand_finished", Data: map[string]any{"hand": e.HandNumber}}}
}

// NextHand deals a fresh 10-card hand after PhaseHandSummary.
func (e *Engine) NextHand() ([]Event, error) {
	if e.Phase != PhaseHandSummary {
		return nil, errors.New("not in hand summary phase")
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

func hasCard(hand []Card, num int) bool {
	for _, c := range hand {
		if c.Number == num {
			return true
		}
	}
	return false
}

func removeCard(hand *[]Card, num int) Card {
	h := *hand
	for i, c := range h {
		if c.Number == num {
			*hand = append(h[:i], h[i+1:]...)
			return c
		}
	}
	return Card{Number: num, Bolts: CardBolts(num)}
}
