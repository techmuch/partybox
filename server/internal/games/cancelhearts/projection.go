package cancelhearts

// Projection builds a strictly viewer-scoped snapshot of the game.
// ZERO-SECRET-LEAKAGE GUARANTEE:
// - ViewerTV NEVER receives any player's private Hand, PassedInIDs, PendingPassIDs,
//   or the face-down Kitty cards (only KittyCount).
// - ViewerPlayer ONLY receives their own Hand, PassedInIDs, PendingPassIDs, and
//   LegalCardIDs; never another player's cards or the face-down Kitty.
func (e *Engine) Projection(role ViewerRole, viewerPlayerID string) GameView {
	var ledSuit Suit
	if len(e.CurrentTrick) > 0 {
		ledSuit = e.CurrentTrick[0].Card.Suit
	}

	var leaderID, activeID, activeName string
	if len(e.Players) > 0 && e.LeaderIdx >= 0 && e.LeaderIdx < len(e.Players) {
		leaderID = e.Players[e.LeaderIdx].ID
	}
	if e.Phase == PhasePlayTrick {
		if ap := e.activePlayer(); ap != nil {
			activeID = ap.ID
			activeName = ap.Name
		}
	}

	players := make([]PlayerPublicView, len(e.Players))
	for i, p := range e.Players {
		_, hasPassed := e.PendingPasses[p.ID]
		players[i] = PlayerPublicView{
			ID:         p.ID,
			Name:       p.Name,
			Avatar:     p.Avatar,
			Seat:       p.Seat,
			Connected:  p.Connected,
			CardsLeft:  len(p.Hand),
			HandPoints: p.HandPoints,
			TotalScore: p.TotalScore,
			TricksWon:  p.TricksWon,
			HasPassed:  hasPassed,
			IsTurn:     e.Phase == PhasePlayTrick && p.ID == activeID,
			IsLeader:   p.ID == leaderID,
		}
	}

	kittyCount := 0
	if !e.KittyClaimed {
		kittyCount = len(e.Kitty)
	}

	currentTrick := make([]PlayedCard, len(e.CurrentTrick))
	copy(currentTrick, e.CurrentTrick)

	history := make([]HandRecord, len(e.History))
	for i, h := range e.History {
		hp := make(map[string]int, len(h.HandPoints))
		for k, v := range h.HandPoints {
			hp[k] = v
		}
		ts := make(map[string]int, len(h.TotalScore))
		for k, v := range h.TotalScore {
			ts[k] = v
		}
		history[i] = HandRecord{
			HandNumber: h.HandNumber,
			HandPoints: hp,
			TotalScore: ts,
			MoonPlayer: h.MoonPlayer,
		}
	}

	var winners []string
	if len(e.WinnerIDs) > 0 {
		winners = append([]string(nil), e.WinnerIDs...)
	}

	view := GameView{
		RoomCode:            e.RoomCode,
		Phase:               e.Phase,
		Paused:              e.Paused,
		HandNumber:          e.HandNumber,
		TrickNumber:         e.TrickNumber,
		TotalTricks:         e.TotalTricks,
		IntroStage:          e.IntroStage,
		IntroTotalStages:    IntroTotalStages,
		Options:             e.Options,
		PassDir:             e.PassDir,
		HeartsBroken:        e.HeartsBroken,
		KittyCount:          kittyCount,
		PotCardsCount:       len(e.PotCards),
		PotPoints:           sumPenalty(e.PotCards),
		LedSuit:             ledSuit,
		LeaderID:            leaderID,
		ActivePlayerID:      activeID,
		ActivePlayerName:    activeName,
		CurrentTrick:        currentTrick,
		LastTrickWinnerID:   e.LastTrickWinnerID,
		LastTrickWinnerName: e.LastTrickWinnerName,
		LastTrickCancelled:  e.LastTrickCancelled,
		LastTrickPoints:     e.LastTrickPoints,
		LastTrickTookKitty:  e.LastTrickTookKitty,
		LastTrickKittyPts:   e.LastTrickKittyPts,
		LastMoonShooter:     e.LastMoonShooter,
		Players:             players,
		WinnerIDs:           winners,
		History:             history,
	}

	if role == ViewerPlayer {
		if self := e.playerByID(viewerPlayerID); self != nil {
			handCopy := make([]Card, len(self.Hand))
			copy(handCopy, self.Hand)
			var passedIn []int
			if len(self.PassedInIDs) > 0 {
				passedIn = append([]int(nil), self.PassedInIDs...)
			}
			var pendingPass []int
			if ids, ok := e.PendingPasses[self.ID]; ok && len(ids) > 0 {
				pendingPass = append([]int(nil), ids...)
			}

			canPass := e.Phase == PhasePass && !e.Paused
			canPlay := e.Phase == PhasePlayTrick && !e.Paused && self.ID == activeID
			var legalIDs []int
			if canPlay {
				legalIDs = e.LegalCardIDs(self)
			}

			view.Self = &SelfView{
				PlayerID:       self.ID,
				Name:           self.Name,
				Avatar:         self.Avatar,
				Seat:           self.Seat,
				Hand:           handCopy,
				PassedInIDs:    passedIn,
				PendingPassIDs: pendingPass,
				LegalCardIDs:   legalIDs,
				CanPass:        canPass,
				CanPlayCard:    canPlay,
			}
		}
	}

	return view
}
