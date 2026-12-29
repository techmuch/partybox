package highstakes

import (
	"sort"
	"time"
)

// Projection constructs a strictly viewer-scoped snapshot of High Stakes.
// ZERO-SECRET-LEAKAGE GUARANTEE:
// - Question.Answer and Question.Factoid are NEVER sent to TV or ANY player until PhaseRoundResult.
// - During PhaseGuess, other players' guesses are NEVER sent to TV or other phones.
func (e *Engine) Projection(role ViewerRole, viewerPlayerID string, now time.Time) GameView {
	isReveal := e.Phase == PhaseRoundResult || e.Phase == PhaseGameOver
	showMat := e.Phase == PhaseWager || e.Phase == PhaseRoundResult

	winSet := map[string]bool{}
	for _, id := range e.WinnerIDs {
		winSet[id] = true
	}

	// Compute display rankings by Bankroll desc, ClosestGuesses desc.
	ranks := map[string]int{}
	if len(e.Players) > 0 {
		sorted := make([]*Player, len(e.Players))
		copy(sorted, e.Players)
		sort.SliceStable(sorted, func(i, j int) bool {
			if sorted[i].Bankroll != sorted[j].Bankroll {
				return sorted[i].Bankroll > sorted[j].Bankroll
			}
			return sorted[i].ClosestGuesses > sorted[j].ClosestGuesses
		})
		curRank := 1
		for i, p := range sorted {
			if i > 0 && (p.Bankroll != sorted[i-1].Bankroll || p.ClosestGuesses != sorted[i-1].ClosestGuesses) {
				curRank = i + 1
			}
			ranks[p.ID] = curRank
		}
	}

	players := make([]PlayerPublicView, len(e.Players))
	for i, p := range e.Players {
		placed := 0
		for _, b := range p.Bets {
			if b.Placed {
				placed++
			}
		}
		players[i] = PlayerPublicView{
			ID:             p.ID,
			Name:           p.Name,
			Avatar:         p.Avatar,
			Seat:           p.Seat,
			Connected:      p.Connected,
			Bankroll:       p.Bankroll,
			ClosestGuesses: p.ClosestGuesses,
			HasGuessed:     p.HasGuessed,
			BetsPlaced:     placed,
			BetsLocked:     p.BetsLocked,
			LastRoundNet:   p.LastRoundNet,
			LastBonus:      p.LastBonus,
			LastWonBetCnt:  p.LastWonBetCnt,
			Rank:           ranks[p.ID],
			Won:            winSet[p.ID],
		}
	}

	var qView *QuestionPublicView
	if e.CurrentQuestion != nil {
		qv := &QuestionPublicView{
			ID:     e.CurrentQuestion.ID,
			Pack:   e.CurrentQuestion.Pack,
			Prompt: e.CurrentQuestion.Prompt,
			Unit:   e.CurrentQuestion.Unit,
		}
		if e.Phase == PhaseRoundResult {
			ans := e.CurrentQuestion.Answer
			qv.Answer = &ans
			qv.Factoid = e.CurrentQuestion.Factoid
		}
		qView = qv
	}

	// Build live mat view with current player bet chips populated per slot.
	var matView []MatSlot
	if showMat && len(e.Mat) > 0 {
		matView = make([]MatSlot, len(e.Mat))
		for i, s := range e.Mat {
			slotCopy := MatSlot{
				Index:       s.Index,
				IsAllHigh:   s.IsAllHigh,
				Odds:        s.Odds,
				PlayerIDs:   append([]string(nil), s.PlayerIDs...),
				PlayerNames: append([]string(nil), s.PlayerNames...),
				Bets:        []MatBetChip{},
				IsWinner:    isReveal && s.IsWinner,
			}
			if s.GuessValue != nil {
				v := *s.GuessValue
				slotCopy.GuessValue = &v
			}
			matView[i] = slotCopy
		}
		for _, p := range e.Players {
			for bi, b := range p.Bets {
				if !b.Placed || b.SlotIndex < 0 || b.SlotIndex >= len(matView) {
					continue
				}
				matView[b.SlotIndex].Bets = append(matView[b.SlotIndex].Bets, MatBetChip{
					PlayerID:   p.ID,
					PlayerName: p.Name,
					Avatar:     p.Avatar,
					BetIndex:   bi,
					ExtraChips: b.ExtraChips,
					TotalStake: 1 + b.ExtraChips,
					Locked:     p.BetsLocked,
				})
			}
		}
	}

	var timerEnds *time.Time
	var timerRemMs int64
	if e.Phase == PhaseGuess || e.Phase == PhaseWager {
		if e.Paused {
			timerRemMs = e.TimerPausedMs
		} else if !e.TimerEndsAt.IsZero() {
			t := e.TimerEndsAt
			timerEnds = &t
			rem := e.TimerEndsAt.Sub(now).Milliseconds()
			if rem < 0 {
				rem = 0
			}
			timerRemMs = rem
		}
	}

	view := GameView{
		RoomCode:         e.RoomCode,
		Phase:            e.Phase,
		Paused:           e.Paused,
		IntroStage:       e.IntroStage,
		IntroTotalStages: IntroTotalStages,
		Options:          e.Options,
		AvailablePacks:   AvailablePacks(),
		RoundNumber:      e.RoundNumber,
		TotalRounds:      e.Options.TotalRounds,
		IsFinalRound:     e.RoundNumber > 0 && e.RoundNumber == e.Options.TotalRounds,
		Question:         qView,
		Mat:              matView,
		OutcomeHeadline:  e.OutcomeHeadline,
		TimerEndsAt:      timerEnds,
		TimerRemainingMs: timerRemMs,
		Players:          players,
	}

	if e.Phase == PhaseRoundResult && e.HasWinnerSlot {
		idx := e.WinningSlotIdx
		view.WinningSlotIndex = &idx
		view.ClosestBonusIDs = append([]string(nil), e.ClosestBonusIDs...)
	}
	if e.Phase == PhaseGameOver {
		view.WinnerIDs = append([]string(nil), e.WinnerIDs...)
	}

	if role == ViewerPlayer {
		if self := e.playerByID(viewerPlayerID); self != nil {
			risked := 0
			for _, b := range self.Bets {
				if b.Placed {
					risked += b.ExtraChips
				}
			}
			avail := self.Bankroll - risked
			if avail < 0 {
				avail = 0
			}
			sv := &SelfView{
				PlayerID:        self.ID,
				Name:            self.Name,
				Avatar:          self.Avatar,
				Seat:            self.Seat,
				Bankroll:        self.Bankroll,
				AvailableToRisk: avail,
				HasGuessed:      self.HasGuessed,
				MyBets:          self.Bets,
				BetsLocked:      self.BetsLocked,
				CanGuess:        e.Phase == PhaseGuess && !e.Paused,
				CanWager:        e.Phase == PhaseWager && !e.Paused && !self.BetsLocked,
				CanLockBets:     e.Phase == PhaseWager && !e.Paused && !self.BetsLocked,
			}
			if self.HasGuessed {
				g := self.GuessValue
				sv.MyGuess = &g
			}
			view.Self = sv
		}
	}

	return view
}
