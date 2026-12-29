package xline

import (
	"crypto/rand"
	"errors"
	"fmt"
	mrand "math/rand"
	"sort"
	"strings"
)

// Engine is the pure, deterministic rules engine for X-Line (Take a Number / X nimmt!).
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	Players     []*Player
	RoundNumber int
	TurnNumber  int
	IntroStage  int

	Rows            [NumCenterRows][]Card
	PendingPicks    map[string]int
	ResolvingQueue  []PendingPlay
	ResolveIndex    int
	CurrentAction   *TurnAction
	TurnActions     []TurnAction
	LastTurnActions []TurnAction

	WinnerIDs []string
	History   []RoundRecord
	rng       *mrand.Rand
}

// NewEngine creates a fresh X-Line lobby engine.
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
		PendingPicks: make(map[string]int),
		rng:          rng,
	}
}

func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only add players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("X-Line supports up to %d players", MaxPlayers)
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
	TotalRounds *int
	SkipIntro   *bool
}

func (e *Engine) SetOptions(patch OptionsPatch) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in lobby")
	}
	if patch.TotalRounds != nil {
		v := *patch.TotalRounds
		if v < 1 {
			v = 1
		}
		if v > 4 {
			v = 4
		}
		e.Options.TotalRounds = v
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
		return nil, fmt.Errorf("X-Line requires %d to %d players (currently %d)", MinPlayers, MaxPlayers, len(e.Players))
	}

	e.Paused = false
	e.RoundNumber = 0
	e.TurnNumber = 0
	e.WinnerIDs = nil
	e.History = nil
	e.LastTurnActions = nil
	for _, p := range e.Players {
		p.TotalBolts = 0
		p.RoundBolts = 0
		p.Hand = nil
		p.XRow = nil
		p.DoublePile = nil
	}

	if !e.Options.SkipIntro {
		e.Phase = PhaseIntro
		e.IntroStage = 0
		return []Event{{Kind: "intro_started"}}, nil
	}
	return e.dealNewRound(), nil
}

func (e *Engine) AdvanceIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	e.IntroStage++
	if e.IntroStage >= IntroTotalStages {
		return e.dealNewRound(), nil
	}
	return []Event{{Kind: "intro_advanced", Data: map[string]any{"stage": e.IntroStage}}}, nil
}

func (e *Engine) SkipIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	return e.dealNewRound(), nil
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
	e.RoundNumber = 0
	e.TurnNumber = 0
	e.WinnerIDs = nil
	e.History = nil
	e.LastTurnActions = nil
	e.PendingPicks = make(map[string]int)
	e.ResolvingQueue = nil
	e.CurrentAction = nil
	for _, p := range e.Players {
		p.TotalBolts = 0
		p.RoundBolts = 0
		p.Hand = nil
		p.XRow = nil
		p.DoublePile = nil
	}
	if !keepSeats {
		e.rng.Shuffle(len(e.Players), func(i, j int) { e.Players[i], e.Players[j] = e.Players[j], e.Players[i] })
		for i, p := range e.Players {
			p.Seat = i
		}
	}
	return []Event{{Kind: "returned_to_lobby"}}, nil
}

func (e *Engine) dealNewRound() []Event {
	e.RoundNumber++
	e.TurnNumber = 1
	e.PendingPicks = make(map[string]int)
	e.ResolvingQueue = nil
	e.ResolveIndex = 0
	e.CurrentAction = nil
	e.TurnActions = nil
	e.LastTurnActions = nil

	deck := make([]Card, DeckSize)
	for i := 0; i < DeckSize; i++ {
		num := i + 1
		deck[i] = Card{Number: num, Bolts: CardBolts(num)}
	}
	e.rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })

	cursor := 0
	starters := append([]Card(nil), deck[cursor:cursor+NumCenterRows]...)
	cursor += NumCenterRows
	sort.Slice(starters, func(i, j int) bool { return starters[i].Number < starters[j].Number })
	for r := 0; r < NumCenterRows; r++ {
		e.Rows[r] = []Card{starters[r]}
	}

	for _, p := range e.Players {
		p.RoundBolts = 0
		p.XRow = nil
		p.DoublePile = nil
		hand := append([]Card(nil), deck[cursor:cursor+InitialHandSize]...)
		cursor += InitialHandSize
		sortHand(hand)
		p.Hand = hand
	}

	e.Phase = PhasePickCard
	return []Event{{Kind: "xline_round_dealt", Data: map[string]any{"round": e.RoundNumber}}}
}

// PlayCard records a player's secret card selection from their hand.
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
		Kind: "xline_card_picked",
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
	sort.Slice(queue, func(i, j int) bool { return queue[i].Card.Number < queue[j].Card.Number })

	e.PendingPicks = make(map[string]int)
	e.ResolvingQueue = queue
	e.ResolveIndex = 0
	e.CurrentAction = nil
	e.TurnActions = nil

	return e.continueResolution()
}

// FindTargetRow returns the center row index (0..2) with the highest rightmost card
// strictly smaller than cardNumber, or -1 if cardNumber is lower than all 3 rows.
func (e *Engine) FindTargetRow(cardNumber int) int {
	bestRow := -1
	bestEnd := -1
	for r := 0; r < NumCenterRows; r++ {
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
			e.Phase = PhaseChooseRow
			evs = append(evs, Event{
				Kind: "xline_choose_row",
				Data: map[string]any{"player_id": play.PlayerID, "card": play.Card.Number},
			})
			return evs
		}

		// Check if center row is at capacity (3, 4, or 5)
		if len(e.Rows[rowIdx]) >= CenterRowCaps[rowIdx] {
			evs = append(evs, e.absorbCenterRowIntoHand(play, rowIdx)...)
			return evs // pauses in PhaseFeedXRow so player feeds 1 card into their personal X-Line!
		}

		// Safe placement!
		e.Rows[rowIdx] = append(e.Rows[rowIdx], play.Card)
		act := TurnAction{
			PlayerID:   play.PlayerID,
			PlayerName: play.PlayerName,
			Card:       play.Card,
			RowIndex:   rowIdx,
			TookRow:    false,
		}
		e.TurnActions = append(e.TurnActions, act)
		play.Resolved = true
		e.ResolveIndex++
		evs = append(evs, Event{
			Kind: "xline_card_placed",
			Data: map[string]any{"player_id": act.PlayerID, "card": act.Card.Number, "row": rowIdx},
		})
	}

	// All players' cards for this turn have resolved!
	e.LastTurnActions = append([]TurnAction(nil), e.TurnActions...)
	e.ResolvingQueue = nil
	e.ResolveIndex = 0
	e.CurrentAction = nil

	// Official X nimmt! / Take a Number rule: Round ends when ANY player has 0 cards left in hand!
	someoneEmpty := false
	for _, p := range e.Players {
		if len(p.Hand) == 0 {
			someoneEmpty = true
			break
		}
	}
	if someoneEmpty {
		return append(evs, e.finishRound()...)
	}

	e.TurnNumber++
	e.Phase = PhasePickCard
	evs = append(evs, Event{Kind: "xline_turn_ready", Data: map[string]any{"turn": e.TurnNumber}})
	return evs
}

func (e *Engine) absorbCenterRowIntoHand(play *PendingPlay, rowIdx int) []Event {
	p := e.playerByID(play.PlayerID)
	taken := append([]Card(nil), e.Rows[rowIdx]...)
	if p != nil {
		p.Hand = append(p.Hand, taken...)
		sortHand(p.Hand)
	}
	e.Rows[rowIdx] = []Card{play.Card}
	e.CurrentAction = &TurnAction{
		PlayerID:   play.PlayerID,
		PlayerName: play.PlayerName,
		Card:       play.Card,
		RowIndex:   rowIdx,
		TookRow:    true,
	}
	e.Phase = PhaseFeedXRow
	return []Event{{
		Kind: "xline_took_row",
		Data: map[string]any{
			"player_id":   play.PlayerID,
			"card":        play.Card.Number,
			"row":         rowIdx,
			"taken_count": len(taken),
		},
	}}
}

// ChooseRow handles the Too-Low penalty, taking the chosen center row into the player's hand
// and immediately entering PhaseFeedXRow.
func (e *Engine) ChooseRow(playerID string, rowIndex int, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseChooseRow {
		return nil, errors.New("not waiting for a center row choice")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if rowIndex < 0 || rowIndex >= NumCenterRows {
		return nil, fmt.Errorf("row index must be 0..%d", NumCenterRows-1)
	}
	play := &e.ResolvingQueue[e.ResolveIndex]
	if !isHostOverride && play.PlayerID != playerID {
		return nil, errors.New("only the player with the low card may choose a row")
	}
	return e.absorbCenterRowIntoHand(play, rowIndex), nil
}

// FeedXRow places 1 card from the active player's hand into their personal X-Line.
// If lower than the rightmost card in their X-Line, the existing X-Line breaks into
// their Double-Penalty (2x) Surge Pile!
func (e *Engine) FeedXRow(playerID string, cardNumber int, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseFeedXRow {
		return nil, errors.New("not waiting for an X-Line card")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	play := &e.ResolvingQueue[e.ResolveIndex]
	if !isHostOverride && play.PlayerID != playerID {
		return nil, errors.New("only the active player may feed their X-Line")
	}
	p := e.playerByID(play.PlayerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if !hasCard(p.Hand, cardNumber) {
		return nil, fmt.Errorf("card %d is not in %s's hand", cardNumber, p.Name)
	}

	card := removeCard(&p.Hand, cardNumber)
	broken := false
	if len(p.XRow) > 0 && card.Number < p.XRow[len(p.XRow)-1].Number {
		// BREAKS ASCENDING ORDER -> Existing X-Line sweeps into 2x Double-Penalty Surge Pile!
		broken = true
		p.DoublePile = append(p.DoublePile, p.XRow...)
		p.XRow = []Card{card}
	} else {
		p.XRow = append(p.XRow, card)
	}

	if e.CurrentAction != nil {
		e.CurrentAction.XCardNumber = card.Number
		e.CurrentAction.XRowBroken = broken
		e.TurnActions = append(e.TurnActions, *e.CurrentAction)
		e.CurrentAction = nil
	}
	play.Resolved = true
	e.ResolveIndex++

	evs := []Event{{
		Kind: "xline_fed_xrow",
		Data: map[string]any{
			"player_id": play.PlayerID,
			"card":      card.Number,
			"broken":    broken,
		},
	}}
	evs = append(evs, e.continueResolution()...)
	return evs, nil
}

func (e *Engine) finishRound() []Event {
	roundMap := make(map[string]int, len(e.Players))
	totalMap := make(map[string]int, len(e.Players))
	for _, p := range e.Players {
		pts := 0
		for _, c := range p.Hand {
			pts += c.Bolts // 1x leftover hand cards
		}
		for _, c := range p.XRow {
			pts += c.Bolts // 1x active X-Line cards
		}
		for _, c := range p.DoublePile {
			pts += c.Bolts * 2 // 2x DOUBLE PENALTY broken X-Line cards!
		}
		p.RoundBolts = pts
		p.TotalBolts += pts
		roundMap[p.ID] = pts
		totalMap[p.ID] = p.TotalBolts
	}
	e.History = append(e.History, RoundRecord{
		RoundNumber: e.RoundNumber,
		RoundBolts:  roundMap,
		TotalBolts:  totalMap,
	})

	if e.RoundNumber >= e.Options.TotalRounds {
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

	e.Phase = PhaseRoundSummary
	return []Event{{Kind: "xline_round_finished", Data: map[string]any{"round": e.RoundNumber}}}
}

func (e *Engine) NextRound() ([]Event, error) {
	if e.Phase != PhaseRoundSummary {
		return nil, errors.New("not in round summary phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	return e.dealNewRound(), nil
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

func sortHand(h []Card) {
	sort.Slice(h, func(i, j int) bool { return h[i].Number < h[j].Number })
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
