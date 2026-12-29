package xline

// Projection builds a strictly viewer-scoped snapshot for TV or a single Player.
//
// ZERO-SECRET-LEAKAGE INVARIANT:
//   - TV NEVER receives any player's private Hand or unrevealed PendingPicks during PhasePickCard!
//   - TV publicly displays face-up personal X-Line cards and 2x Surge Pile totals.
//   - Each player ONLY receives their own Self.Hand and Self.MyPickedCard.
func (e *Engine) Projection(role ViewerRole, playerID string) GameView {
	promptID := ""
	promptName := ""
	var promptCard *Card
	if (e.Phase == PhaseChooseRow || e.Phase == PhaseFeedXRow) && e.ResolveIndex < len(e.ResolvingQueue) {
		play := e.ResolvingQueue[e.ResolveIndex]
		promptID = play.PlayerID
		promptName = play.PlayerName
		cp := play.Card
		promptCard = &cp
	}

	players := make([]PlayerPublicView, len(e.Players))
	for i, p := range e.Players {
		_, picked := e.PendingPicks[p.ID]
		xBolts := 0
		for _, c := range p.XRow {
			xBolts += c.Bolts
		}
		dBolts := 0
		for _, c := range p.DoublePile {
			dBolts += c.Bolts * 2
		}
		players[i] = PlayerPublicView{
			ID:             p.ID,
			Name:           p.Name,
			Avatar:         p.Avatar,
			Seat:           p.Seat,
			Connected:      p.Connected,
			CardsLeft:      len(p.Hand),
			XRow:           append([]Card(nil), p.XRow...),
			XRowBolts:      xBolts,
			DoubleBolts:    dBolts,
			DoubleCards:    len(p.DoublePile),
			RoundBolts:     p.RoundBolts,
			TotalBolts:     p.TotalBolts,
			HasPicked:      picked,
			IsActivePrompt: p.ID == promptID,
		}
	}

	var rows []CenterRowView
	if e.Phase != PhaseLobby && e.Phase != PhaseIntro {
		rows = make([]CenterRowView, NumCenterRows)
		for r := 0; r < NumCenterRows; r++ {
			bolts := 0
			for _, c := range e.Rows[r] {
				bolts += c.Bolts
			}
			rows[r] = CenterRowView{
				Index:      r,
				Capacity:   CenterRowCaps[r],
				Cards:      append([]Card(nil), e.Rows[r]...),
				TotalBolts: bolts,
			}
		}
	}

	view := GameView{
		RoomCode:         e.RoomCode,
		Phase:            e.Phase,
		Paused:           e.Paused,
		RoundNumber:      e.RoundNumber,
		TurnNumber:       e.TurnNumber,
		IntroStage:       e.IntroStage,
		IntroTotalStages: IntroTotalStages,
		Options:          e.Options,
		Players:          players,
		Rows:             rows,
		PromptPlayerID:   promptID,
		PromptPlayerName: promptName,
		PromptCard:       promptCard,
	}

	if (e.Phase == PhaseChooseRow || e.Phase == PhaseFeedXRow) && len(e.ResolvingQueue) > 0 {
		view.ResolvingQueue = append([]PendingPlay(nil), e.ResolvingQueue...)
	}
	if len(e.LastTurnActions) > 0 {
		view.LastTurnActions = append([]TurnAction(nil), e.LastTurnActions...)
	}
	if len(e.WinnerIDs) > 0 {
		view.WinnerIDs = append([]string(nil), e.WinnerIDs...)
	}
	if len(e.History) > 0 {
		view.History = append([]RoundRecord(nil), e.History...)
	}

	if role == ViewerPlayer && playerID != "" {
		if p := e.playerByID(playerID); p != nil {
			sv := &SelfView{
				PlayerID:     p.ID,
				Name:         p.Name,
				Avatar:       p.Avatar,
				Seat:         p.Seat,
				Hand:         append([]Card(nil), p.Hand...),
				XRow:         append([]Card(nil), p.XRow...),
				CanPickCard:  e.Phase == PhasePickCard && !e.Paused && len(p.Hand) > 0,
				CanChooseRow: e.Phase == PhaseChooseRow && !e.Paused && p.ID == promptID,
				CanFeedXRow:  e.Phase == PhaseFeedXRow && !e.Paused && p.ID == promptID && len(p.Hand) > 0,
			}
			if num, ok := e.PendingPicks[p.ID]; ok {
				v := num
				sv.MyPickedCard = &v
			}
			view.Self = sv
		}
	}

	return view
}
