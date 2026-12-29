package rowsix

// Projection builds a strictly viewer-scoped snapshot for TV or a single Player.
//
// ZERO-SECRET-LEAKAGE INVARIANT:
//   - TV NEVER receives any player's private Hand or unrevealed PendingPicks during PhasePickCard!
//   - Each player ONLY receives their own Self.Hand and Self.MyPickedCard.
//   - Even if a player is the Party Host, their phone strictly receives ViewerPlayer projection!
func (e *Engine) Projection(role ViewerRole, playerID string) GameView {
	chooserID := ""
	chooserName := ""
	var chooserCard *Card
	if e.Phase == PhaseChooseRow && e.ResolveIndex < len(e.ResolvingQueue) {
		play := e.ResolvingQueue[e.ResolveIndex]
		chooserID = play.PlayerID
		chooserName = play.PlayerName
		cp := play.Card
		chooserCard = &cp
	}

	players := make([]PlayerPublicView, len(e.Players))
	for i, p := range e.Players {
		_, picked := e.PendingPicks[p.ID]
		players[i] = PlayerPublicView{
			ID:         p.ID,
			Name:       p.Name,
			Avatar:     p.Avatar,
			Seat:       p.Seat,
			Connected:  p.Connected,
			TotalBolts: p.TotalBolts,
			HandBolts:  p.HandBolts,
			HasPicked:  picked,
			IsChooser:  p.ID == chooserID,
			CardsLeft:  len(p.Hand),
		}
	}

	var rows []RowView
	if e.Phase != PhaseLobby && e.Phase != PhaseIntro {
		rows = make([]RowView, NumRows)
		for r := 0; r < NumRows; r++ {
			bolts := 0
			for _, c := range e.Rows[r] {
				bolts += c.Bolts
			}
			rows[r] = RowView{
				Index:      r,
				Cards:      append([]Card(nil), e.Rows[r]...),
				TotalBolts: bolts,
			}
		}
	}

	view := GameView{
		RoomCode:         e.RoomCode,
		Phase:            e.Phase,
		Paused:           e.Paused,
		HandNumber:       e.HandNumber,
		TurnNumber:       e.TurnNumber,
		IntroStage:       e.IntroStage,
		IntroTotalStages: IntroTotalStages,
		Options:          e.Options,
		DeckSize:         e.DeckSize,
		Players:          players,
		Rows:             rows,
		ChooserID:        chooserID,
		ChooserName:      chooserName,
		ChooserCard:      chooserCard,
	}

	if e.Phase == PhaseChooseRow && len(e.ResolvingQueue) > 0 {
		view.ResolvingQueue = append([]PendingPlay(nil), e.ResolvingQueue...)
	}
	if len(e.LastTurnActions) > 0 {
		view.LastTurnActions = append([]TurnAction(nil), e.LastTurnActions...)
	}
	if len(e.WinnerIDs) > 0 {
		view.WinnerIDs = append([]string(nil), e.WinnerIDs...)
	}
	if len(e.History) > 0 {
		view.History = append([]HandRecord(nil), e.History...)
	}

	if role == ViewerPlayer && playerID != "" {
		if p := e.playerByID(playerID); p != nil {
			sv := &SelfView{
				PlayerID:     p.ID,
				Name:         p.Name,
				Avatar:       p.Avatar,
				Seat:         p.Seat,
				TotalBolts:   p.TotalBolts,
				HandBolts:    p.HandBolts,
				Hand:         append([]Card(nil), p.Hand...),
				CanPickCard:  e.Phase == PhasePickCard && !e.Paused && len(p.Hand) > 0,
				CanChooseRow: e.Phase == PhaseChooseRow && !e.Paused && p.ID == chooserID,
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
