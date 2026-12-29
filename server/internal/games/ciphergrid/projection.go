package ciphergrid

// Projection builds a strictly viewer-scoped snapshot for TV or a single Player.
//
// ZERO-SECRET-LEAKAGE INVARIANT:
//   - Unrevealed tile colors are ALWAYS ColorHidden on TV and on Field Agent phones
//     (even if a Field Agent is the Party Host!).
//   - ONLY active team Handlers (Role == RoleHandler) receive Self.KeyColors
//     during active play.
//   - On PhaseGameOver, the full 25-tile key matrix is revealed publicly on TV.
func (e *Engine) Projection(role ViewerRole, playerID string) GameView {
	players := make([]PlayerPublicView, len(e.Players))
	for i, p := range e.Players {
		players[i] = PlayerPublicView{
			ID:        p.ID,
			Name:      p.Name,
			Avatar:    p.Avatar,
			Seat:      p.Seat,
			Team:      p.Team,
			Role:      p.Role,
			Connected: p.Connected,
		}
	}

	effMode := e.EffectiveMode
	if e.Phase == PhaseLobby {
		effMode = e.effectiveMode()
	}

	// Build tile-index -> marked-by player IDs map.
	marksByTile := make(map[int][]string)
	if e.Phase == PhaseGuessTurn {
		for _, p := range e.Players {
			if idx, ok := e.MarkedTiles[p.ID]; ok {
				marksByTile[idx] = append(marksByTile[idx], p.ID)
			}
		}
	}

	revealAllColors := e.Phase == PhaseGameOver
	var tileViews []TileView
	if len(e.Tiles) > 0 {
		tileViews = make([]TileView, len(e.Tiles))
		for i, t := range e.Tiles {
			col := ColorHidden
			if t.Revealed || revealAllColors {
				col = t.Color
			}
			tileViews[i] = TileView{
				Index:      t.Index,
				Word:       t.Word,
				Revealed:   t.Revealed,
				Color:      col,
				RevealedBy: t.RevealedBy,
				MarkedBy:   marksByTile[t.Index],
			}
		}
	}

	crimLeft, cobLeft := e.remainingCounts()
	crimTotal, cobTotal := 8, 9
	if e.StartingTeam == TeamCrimson || e.StartingTeam == "" {
		crimTotal, cobTotal = 9, 8
	}

	activeHandler := e.teamHandler(e.ActiveTeam)
	handlerID, handlerName := "", ""
	if activeHandler != nil {
		handlerID = activeHandler.ID
		handlerName = activeHandler.Name
	}

	view := GameView{
		RoomCode:          e.RoomCode,
		Phase:             e.Phase,
		Paused:            e.Paused,
		TurnNumber:        e.TurnNumber,
		IntroStage:        e.IntroStage,
		IntroTotalStages:  IntroTotalStages,
		Options:           e.Options,
		EffectiveMode:     effMode,
		Players:           players,
		StartingTeam:      e.StartingTeam,
		ActiveTeam:        e.ActiveTeam,
		ActiveHandlerID:   handlerID,
		ActiveHandlerName: handlerName,
		Tiles:             tileViews,
		CrimsonRemaining:  crimLeft,
		CobaltRemaining:   cobLeft,
		CrimsonTotal:      crimTotal,
		CobaltTotal:       cobTotal,
		CurrentClueWord:   e.CurrentClueWord,
		CurrentClueCount:  e.CurrentClueCount,
		GuessesMade:       e.GuessesMade,
		GuessesAllowed:    e.GuessesAllowed,
		WinnerTeam:        e.WinnerTeam,
		WinReason:         e.WinReason,
		CoopWon:           e.CoopWon,
	}

	if e.LastReveal != nil {
		cp := *e.LastReveal
		view.LastReveal = &cp
	}
	if e.Phase == PhaseGameOver && effMode == ModeCoop {
		view.CoopRating = e.coopRating(cobLeft)
	}
	if len(e.History) > 0 {
		view.History = append([]ClueRecord(nil), e.History...)
	}

	if role == ViewerPlayer && playerID != "" {
		if p := e.playerByID(playerID); p != nil {
			sv := &SelfView{
				PlayerID:      p.ID,
				Name:          p.Name,
				Avatar:        p.Avatar,
				Seat:          p.Seat,
				Team:          p.Team,
				Role:          p.Role,
				CanSubmitClue: e.Phase == PhaseClueTurn && !e.Paused && p.Team == e.ActiveTeam && p.Role == RoleHandler,
				CanMarkTile:   e.Phase == PhaseGuessTurn && !e.Paused && e.canGuess(p),
				CanRevealTile: e.Phase == PhaseGuessTurn && !e.Paused && e.canGuess(p),
				CanPassTurn:   e.Phase == PhaseGuessTurn && !e.Paused && e.canGuess(p) && e.GuessesMade >= 1,
			}
			if idx, ok := e.MarkedTiles[p.ID]; ok {
				v := idx
				sv.MyMarkedTile = &v
			}
			// STRICT HANDLER-ONLY KEY MATRIX:
			if p.Role == RoleHandler && len(e.Tiles) == BoardSize && e.Phase != PhaseLobby && e.Phase != PhaseIntro {
				keys := make([]TileColor, BoardSize)
				for i, t := range e.Tiles {
					keys[i] = t.Color
				}
				sv.KeyColors = keys
			}
			view.Self = sv
		}
	}

	return view
}
