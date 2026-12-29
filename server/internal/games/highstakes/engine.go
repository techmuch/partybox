package highstakes

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"
)

// Engine is the pure deterministic state machine for High Stakes.
type Engine struct {
	RoomCode   string
	Phase      Phase
	Paused     bool
	IntroStage int
	Options    Options

	Players []*Player
	Deck    []Question
	DeckPos int

	RoundNumber     int
	CurrentQuestion *Question
	Mat             []MatSlot
	WinningSlotIdx  int
	HasWinnerSlot   bool
	ClosestBonusIDs []string
	OutcomeHeadline string
	WinnerIDs       []string

	TimerEndsAt   time.Time
	TimerPausedMs int64

	rng *rand.Rand
}

func NewEngine(roomCode string, rng *rand.Rand) *Engine {
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return &Engine{
		RoomCode: roomCode,
		Phase:    PhaseLobby,
		Options:  DefaultOptions(),
		rng:      rng,
	}
}

// ComputeOdds returns the symmetric centered payout multiplier (2..6) for a mat slot.
// Slot 0 is always ALL TOO HIGH (6:1). Slots 1..uniqueCount are ascending unique guesses.
func ComputeOdds(uniqueCount, slotIndex int) int {
	if slotIndex <= 0 {
		return AllTooHighOdds
	}
	if uniqueCount <= 1 {
		return 2
	}
	var odds int
	if uniqueCount%2 == 1 {
		center := (uniqueCount + 1) / 2
		dist := slotIndex - center
		if dist < 0 {
			dist = -dist
		}
		odds = 2 + dist
	} else {
		leftCenter := uniqueCount / 2
		rightCenter := leftCenter + 1
		var dist int
		if slotIndex <= leftCenter {
			dist = leftCenter - slotIndex
		} else {
			dist = slotIndex - rightCenter
		}
		odds = 3 + dist
	}
	if odds > 6 {
		odds = 6
	}
	return odds
}

func (e *Engine) playerByID(id string) *Player {
	for _, p := range e.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// SyncPlayers mirrors room-level roster joins, disconnects, and seat order.
func (e *Engine) SyncPlayers(roster []RosterPlayer) {
	existing := make(map[string]*Player, len(e.Players))
	for _, p := range e.Players {
		existing[p.ID] = p
	}
	next := make([]*Player, 0, len(roster))
	for i, rp := range roster {
		if cur, ok := existing[rp.ID]; ok {
			cur.Name = rp.Name
			cur.Avatar = rp.Avatar
			cur.Seat = i
			cur.Connected = rp.Connected
			next = append(next, cur)
		} else {
			next = append(next, &Player{
				ID:        rp.ID,
				Name:      rp.Name,
				Avatar:    rp.Avatar,
				Seat:      i,
				Connected: rp.Connected,
			})
		}
	}
	e.Players = next
}

// SetOptions validates and applies lobby configuration updates.
func (e *Engine) SetOptions(opts Options) error {
	if e.Phase != PhaseLobby {
		return errors.New("options can only be changed in the lobby")
	}
	if opts.TotalRounds != 5 && opts.TotalRounds != 7 && opts.TotalRounds != 10 {
		opts.TotalRounds = DefaultTotalRounds
	}
	switch opts.GuessTimerSec {
	case 0, 25, 35, 50:
	default:
		opts.GuessTimerSec = DefaultGuessTimerSec
	}
	switch opts.WagerTimerSec {
	case 0, 30, 45, 60:
	default:
		opts.WagerTimerSec = DefaultWagerTimerSec
	}
	validPacks := map[string]bool{}
	for _, id := range AllPackIDs() {
		validPacks[id] = true
	}
	var clean []string
	seen := map[string]bool{}
	for _, p := range opts.Packs {
		if validPacks[p] && !seen[p] {
			seen[p] = true
			clean = append(clean, p)
		}
	}
	if len(clean) == 0 {
		clean = AllPackIDs()
	}
	opts.Packs = clean
	e.Options = opts
	return nil
}

// Start begins a new High Stakes match from the lobby.
func (e *Engine) Start(now time.Time) error {
	if e.Phase != PhaseLobby {
		return errors.New("game already in progress")
	}
	if len(e.Players) < MinPlayers {
		return fmt.Errorf("need at least %d players to start High Stakes", MinPlayers)
	}
	if len(e.Players) > MaxPlayers {
		return fmt.Errorf("High Stakes supports at most %d players", MaxPlayers)
	}

	e.Paused = false
	e.RoundNumber = 0
	e.WinnerIDs = nil
	e.OutcomeHeadline = ""
	e.ClosestBonusIDs = nil
	e.HasWinnerSlot = false
	e.Mat = nil
	e.CurrentQuestion = nil
	e.TimerEndsAt = time.Time{}
	e.TimerPausedMs = 0

	for _, p := range e.Players {
		p.Bankroll = 0
		p.ClosestGuesses = 0
		p.HasGuessed = false
		p.GuessValue = 0
		p.Bets = [BetsPerPlayer]Bet{}
		p.BetsLocked = false
		p.LastRoundNet = 0
		p.LastBonus = 0
		p.LastWonBetCnt = 0
	}

	pool := QuestionsForPacks(e.Options.Packs)
	e.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	e.Deck = pool
	e.DeckPos = 0

	if e.Options.SkipIntro {
		e.startNextRound(now)
		return nil
	}
	e.Phase = PhaseIntro
	e.IntroStage = 0
	return nil
}

// AdvanceIntro steps through the 4-card TV briefing.
func (e *Engine) AdvanceIntro(now time.Time) error {
	if e.Phase != PhaseIntro {
		return errors.New("not in intro phase")
	}
	if e.IntroStage+1 < IntroTotalStages {
		e.IntroStage++
		return nil
	}
	e.startNextRound(now)
	return nil
}

// SkipIntro jumps immediately into Question 1.
func (e *Engine) SkipIntro(now time.Time) error {
	if e.Phase != PhaseIntro {
		return errors.New("not in intro phase")
	}
	e.startNextRound(now)
	return nil
}

func (e *Engine) startNextRound(now time.Time) {
	e.RoundNumber++
	if e.DeckPos >= len(e.Deck) {
		pool := QuestionsForPacks(e.Options.Packs)
		e.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		e.Deck = pool
		e.DeckPos = 0
	}
	q := e.Deck[e.DeckPos]
	e.DeckPos++
	e.CurrentQuestion = &q

	e.Mat = nil
	e.WinningSlotIdx = 0
	e.HasWinnerSlot = false
	e.ClosestBonusIDs = nil
	e.OutcomeHeadline = ""

	for _, p := range e.Players {
		p.HasGuessed = false
		p.GuessValue = 0
		p.Bets = [BetsPerPlayer]Bet{}
		p.BetsLocked = false
		p.LastRoundNet = 0
		p.LastBonus = 0
		p.LastWonBetCnt = 0
	}

	e.Phase = PhaseGuess
	if e.Options.GuessTimerSec > 0 {
		e.TimerEndsAt = now.Add(time.Duration(e.Options.GuessTimerSec) * time.Second)
	} else {
		e.TimerEndsAt = time.Time{}
	}
	e.TimerPausedMs = 0
}

// SubmitGuess records a player's secret integer guess during PhaseGuess.
func (e *Engine) SubmitGuess(playerID string, value int, now time.Time) error {
	if e.Phase != PhaseGuess {
		return errors.New("guesses can only be submitted during the Guess phase")
	}
	if e.Paused {
		return errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return errors.New("player not found")
	}
	if value < 0 || value > MaxGuessValue {
		return fmt.Errorf("guess must be between 0 and %d", MaxGuessValue)
	}
	p.HasGuessed = true
	p.GuessValue = value

	if e.allActiveGuessed() {
		e.enterWagerPhase(now)
	}
	return nil
}

func (e *Engine) allActiveGuessed() bool {
	anyConnected := false
	for _, p := range e.Players {
		if p.Connected {
			anyConnected = true
			if !p.HasGuessed {
				return false
			}
		}
	}
	if !anyConnected {
		for _, p := range e.Players {
			if !p.HasGuessed {
				return false
			}
		}
	}
	return true
}

// LockGuesses allows Host / TV to advance early from Guess to the Casino Payout Mat.
func (e *Engine) LockGuesses(now time.Time) error {
	if e.Phase != PhaseGuess {
		return errors.New("not in Guess phase")
	}
	if e.Paused {
		return errors.New("game is paused")
	}
	e.enterWagerPhase(now)
	return nil
}

func (e *Engine) enterWagerPhase(now time.Time) {
	e.buildMat()
	e.Phase = PhaseWager
	if e.Options.WagerTimerSec > 0 {
		e.TimerEndsAt = now.Add(time.Duration(e.Options.WagerTimerSec) * time.Second)
	} else {
		e.TimerEndsAt = time.Time{}
	}
	e.TimerPausedMs = 0
}

func (e *Engine) buildMat() {
	type group struct {
		val         int
		playerIDs   []string
		playerNames []string
	}
	byVal := map[int]*group{}
	var vals []int
	for _, p := range e.Players {
		if !p.HasGuessed {
			continue
		}
		g, ok := byVal[p.GuessValue]
		if !ok {
			g = &group{val: p.GuessValue}
			byVal[p.GuessValue] = g
			vals = append(vals, p.GuessValue)
		}
		g.playerIDs = append(g.playerIDs, p.ID)
		g.playerNames = append(g.playerNames, p.Name)
	}
	sort.Ints(vals)

	slots := make([]MatSlot, 0, len(vals)+1)
	slots = append(slots, MatSlot{
		Index:     0,
		IsAllHigh: true,
		Odds:      AllTooHighOdds,
		Bets:      []MatBetChip{},
	})
	k := len(vals)
	for i, v := range vals {
		g := byVal[v]
		valCopy := v
		slotIdx := i + 1
		slots = append(slots, MatSlot{
			Index:       slotIdx,
			IsAllHigh:   false,
			GuessValue:  &valCopy,
			Odds:        ComputeOdds(k, slotIdx),
			PlayerIDs:   g.playerIDs,
			PlayerNames: g.playerNames,
			Bets:        []MatBetChip{},
		})
	}
	e.Mat = slots
}

// PlaceBet places, updates, or clears (slotIndex == -1) one of a player's 2 bets.
func (e *Engine) PlaceBet(playerID string, betIndex int, slotIndex int, extraChips int) error {
	if e.Phase != PhaseWager {
		return errors.New("bets can only be placed during the Wager phase")
	}
	if e.Paused {
		return errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return errors.New("player not found")
	}
	if p.BetsLocked {
		return errors.New("your bets are already locked for this round")
	}
	if betIndex < 0 || betIndex >= BetsPerPlayer {
		return errors.New("bet_index must be 0 or 1")
	}
	if slotIndex == -1 {
		p.Bets[betIndex] = Bet{}
		return nil
	}
	if slotIndex < 0 || slotIndex >= len(e.Mat) {
		return fmt.Errorf("invalid mat slot %d", slotIndex)
	}
	if extraChips < 0 {
		return errors.New("extra_chips cannot be negative")
	}
	otherIdx := 1 - betIndex
	otherRisk := 0
	if p.Bets[otherIdx].Placed {
		otherRisk = p.Bets[otherIdx].ExtraChips
	}
	if otherRisk+extraChips > p.Bankroll {
		return fmt.Errorf("insufficient bankroll (%d available to risk)", p.Bankroll-otherRisk)
	}
	p.Bets[betIndex] = Bet{
		Placed:     true,
		SlotIndex:  slotIndex,
		ExtraChips: extraChips,
	}
	return nil
}

// LockBets locks a player's bets; once all connected players lock, resolves the round!
func (e *Engine) LockBets(playerID string, now time.Time) error {
	if e.Phase != PhaseWager {
		return errors.New("bets can only be locked during the Wager phase")
	}
	if e.Paused {
		return errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return errors.New("player not found")
	}
	p.BetsLocked = true

	if e.allActiveLocked() {
		e.resolveRound()
	}
	return nil
}

func (e *Engine) allActiveLocked() bool {
	anyConnected := false
	for _, p := range e.Players {
		if p.Connected {
			anyConnected = true
			if !p.BetsLocked {
				return false
			}
		}
	}
	if !anyConnected {
		for _, p := range e.Players {
			if !p.BetsLocked {
				return false
			}
		}
	}
	return true
}

// LockWagers lets Host / TV immediately resolve the Wager phase and reveal the Answer.
func (e *Engine) LockWagers() error {
	if e.Phase != PhaseWager {
		return errors.New("not in Wager phase")
	}
	if e.Paused {
		return errors.New("game is paused")
	}
	e.resolveRound()
	return nil
}

// Tick advances authoritative guess/wager countdown timers. Returns true on state transition.
func (e *Engine) Tick(now time.Time) bool {
	if e.Paused || e.TimerEndsAt.IsZero() {
		return false
	}
	if !now.Before(e.TimerEndsAt) {
		e.TimerEndsAt = time.Time{}
		switch e.Phase {
		case PhaseGuess:
			e.enterWagerPhase(now)
			return true
		case PhaseWager:
			e.resolveRound()
			return true
		}
	}
	return false
}

func (e *Engine) resolveRound() {
	e.TimerEndsAt = time.Time{}
	e.TimerPausedMs = 0

	ans := 0
	if e.CurrentQuestion != nil {
		ans = e.CurrentQuestion.Answer
	}

	// Find highest guess slot with GuessValue <= Answer; otherwise Slot 0 (ALL TOO HIGH) wins.
	winSlot := 0
	for i := 1; i < len(e.Mat); i++ {
		if e.Mat[i].GuessValue != nil && *e.Mat[i].GuessValue <= ans {
			winSlot = i
		}
	}

	e.WinningSlotIdx = winSlot
	e.HasWinnerSlot = true
	for i := range e.Mat {
		e.Mat[i].IsWinner = (i == winSlot)
	}
	winOdds := e.Mat[winSlot].Odds

	// Closest-Guess Bonus (+3 chips) for every player in the winning guess slot.
	bonusSet := map[string]bool{}
	e.ClosestBonusIDs = nil
	if winSlot > 0 {
		for _, pid := range e.Mat[winSlot].PlayerIDs {
			bonusSet[pid] = true
			e.ClosestBonusIDs = append(e.ClosestBonusIDs, pid)
		}
	}

	// Settle every player's bets & bonus.
	for _, p := range e.Players {
		net := 0
		bonus := 0
		wonBets := 0
		if bonusSet[p.ID] {
			bonus = ClosestGuessBonus
			net += bonus
			p.ClosestGuesses++
		}
		for _, b := range p.Bets {
			if !b.Placed {
				continue
			}
			if b.SlotIndex == winSlot {
				// Free base chip (1) + risked extra chips both pay out at winOdds:1,
				// and the player keeps their risked stake!
				profit := (1 + b.ExtraChips) * winOdds
				net += profit
				wonBets++
			} else {
				// Risked bankroll chips are lost to the house; free base chip is never lost.
				net -= b.ExtraChips
			}
		}
		p.Bankroll += net
		if p.Bankroll < 0 {
			p.Bankroll = 0
		}
		p.LastRoundNet = net
		p.LastBonus = bonus
		p.LastWonBetCnt = wonBets
		p.BetsLocked = true
	}

	if winSlot == 0 {
		e.OutcomeHeadline = fmt.Sprintf("ALL TOO HIGH! 6:1 Longshot Hits!")
	} else {
		names := strings.Join(e.Mat[winSlot].PlayerNames, " & ")
		val := *e.Mat[winSlot].GuessValue
		if val == ans {
			e.OutcomeHeadline = fmt.Sprintf("EXACT HIT! %s nailed %s (%d:1)!", names, formatInt(val), winOdds)
		} else {
			e.OutcomeHeadline = fmt.Sprintf("%s wins closest without going over (%s · %d:1)!", names, formatInt(val), winOdds)
		}
	}

	e.Phase = PhaseRoundResult
}

// NextRound advances from round_result to the next Question or to game_over.
func (e *Engine) NextRound(now time.Time) error {
	if e.Phase != PhaseRoundResult {
		return errors.New("not in round result phase")
	}
	if e.RoundNumber >= e.Options.TotalRounds {
		e.finishGame()
		return nil
	}
	e.startNextRound(now)
	return nil
}

func (e *Engine) finishGame() {
	e.Phase = PhaseGameOver
	e.TimerEndsAt = time.Time{}
	e.TimerPausedMs = 0

	bestBankroll := -1
	bestClosest := -1
	for _, p := range e.Players {
		if p.Bankroll > bestBankroll || (p.Bankroll == bestBankroll && p.ClosestGuesses > bestClosest) {
			bestBankroll = p.Bankroll
			bestClosest = p.ClosestGuesses
		}
	}
	e.WinnerIDs = nil
	var winNames []string
	for _, p := range e.Players {
		if p.Bankroll == bestBankroll && p.ClosestGuesses == bestClosest {
			e.WinnerIDs = append(e.WinnerIDs, p.ID)
			winNames = append(winNames, p.Name)
		}
	}
	if len(winNames) == 1 {
		e.OutcomeHeadline = fmt.Sprintf("%s takes the High Stakes Crown with %s chips!", winNames[0], formatInt(bestBankroll))
	} else if len(winNames) > 1 {
		e.OutcomeHeadline = fmt.Sprintf("%s share the High Stakes Crown with %s chips!", strings.Join(winNames, " & "), formatInt(bestBankroll))
	}
}

func (e *Engine) Pause(now time.Time) error {
	if e.Paused {
		return nil
	}
	if e.Phase == PhaseLobby || e.Phase == PhaseGameOver {
		return errors.New("cannot pause outside an active round")
	}
	e.Paused = true
	if !e.TimerEndsAt.IsZero() {
		rem := e.TimerEndsAt.Sub(now).Milliseconds()
		if rem < 0 {
			rem = 0
		}
		e.TimerPausedMs = rem
		e.TimerEndsAt = time.Time{}
	}
	return nil
}

func (e *Engine) Resume(now time.Time) error {
	if !e.Paused {
		return nil
	}
	e.Paused = false
	if e.TimerPausedMs > 0 && (e.Phase == PhaseGuess || e.Phase == PhaseWager) {
		e.TimerEndsAt = now.Add(time.Duration(e.TimerPausedMs) * time.Millisecond)
		e.TimerPausedMs = 0
	}
	return nil
}

func (e *Engine) ResetToLobby() {
	e.Phase = PhaseLobby
	e.Paused = false
	e.IntroStage = 0
	e.RoundNumber = 0
	e.CurrentQuestion = nil
	e.Mat = nil
	e.HasWinnerSlot = false
	e.WinningSlotIdx = 0
	e.ClosestBonusIDs = nil
	e.OutcomeHeadline = ""
	e.WinnerIDs = nil
	e.TimerEndsAt = time.Time{}
	e.TimerPausedMs = 0
	for _, p := range e.Players {
		p.Bankroll = 0
		p.ClosestGuesses = 0
		p.HasGuessed = false
		p.GuessValue = 0
		p.Bets = [BetsPerPlayer]Bet{}
		p.BetsLocked = false
		p.LastRoundNet = 0
		p.LastBonus = 0
		p.LastWonBetCnt = 0
	}
}

func formatInt(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
		if len(s) > rem {
			out = append(out, ',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		out = append(out, s[i:i+3]...)
		if i+3 < len(s) {
			out = append(out, ',')
		}
	}
	return string(out)
}
