package lastclue

// Projection builds a strictly viewer-scoped snapshot of Last Clue Standing.
// ZERO-SECRET-LEAKAGE GUARANTEE:
// - TV NEVER receives MysteryWord until PhaseRoundResult or PhaseGameOver.
// - TV NEVER receives any clue text during PhaseWriteClues or PhaseReviewClues.
// - During PhaseGuess, TV and the Active Guesser ONLY see surviving (non-zapped)
//   clue words; zapped/invalid clues have Word="" and Hidden=true.
// - Active Guesser's SelfView NEVER receives MysteryWord before PhaseRoundResult.
func (e *Engine) Projection(role ViewerRole, viewerPlayerID string) GameView {
	guesser := e.activeGuesser()
	var guesserID, guesserName string
	if guesser != nil {
		guesserID = guesser.ID
		guesserName = guesser.Name
	}

	isRevealPhase := e.Phase == PhaseRoundResult || e.Phase == PhaseGameOver
	isViewerClueGiver := role == ViewerPlayer && viewerPlayerID != "" && viewerPlayerID != guesserID && e.playerByID(viewerPlayerID) != nil

	players := make([]PlayerPublicView, len(e.Players))
	for i, p := range e.Players {
		_, sub := e.Submitted[p.ID]
		players[i] = PlayerPublicView{
			ID:           p.ID,
			Name:         p.Name,
			Avatar:       p.Avatar,
			Seat:         p.Seat,
			Connected:    p.Connected,
			IsGuesser:    p.ID == guesserID,
			HasSubmitted: sub,
		}
	}

	surv, zap := e.clueCounts()

	// Build viewer-scoped clue podiums:
	var clues []ClueSlotView
	if len(e.Clues) > 0 {
		clues = make([]ClueSlotView, len(e.Clues))
		for i, c := range e.Clues {
			zapped := c.Status != ClueValid
			showWord := false
			switch {
			case isRevealPhase:
				// Full living-room reveal after guess/pass!
				showWord = true
			case e.Phase == PhaseReviewClues:
				// ONLY Clue-Givers see clue words during Review (TV & Guesser see hidden slots!)
				showWord = isViewerClueGiver
			case e.Phase == PhaseGuess:
				// Surviving clues visible to everyone; zapped clues visible ONLY to Clue-Givers!
				showWord = !zapped || isViewerClueGiver
			}

			word := ""
			if showWord {
				word = c.Word
			}
			clues[i] = ClueSlotView{
				Index:      c.Index,
				PlayerID:   c.PlayerID,
				PlayerName: c.PlayerName,
				Slot:       c.Slot,
				Word:       word,
				Status:     c.Status,
				Zapped:     zapped,
				Hidden:     !showWord,
			}
		}
	}

	publicMystery := ""
	if isRevealPhase {
		publicMystery = e.CurrentWord
	}

	history := make([]RoundRecord, len(e.History))
	for i, h := range e.History {
		cc := make([]ClueEntry, len(h.Clues))
		copy(cc, h.Clues)
		h.Clues = cc
		history[i] = h
	}

	totalGivers := len(e.Players) - 1
	if totalGivers < 0 {
		totalGivers = 0
	}

	deckSize := len(e.Deck)
	if deckSize == 0 {
		deckSize = e.Options.DeckSize
	}

	view := GameView{
		RoomCode:         e.RoomCode,
		Phase:            e.Phase,
		Paused:           e.Paused,
		CardNumber:       e.CardNumber,
		DeckSize:         deckSize,
		DeckRemaining:    e.DeckRemaining(),
		Score:            e.Score,
		PassedCount:      e.PassedCount,
		WrongCount:       e.WrongCount,
		BurnedCount:      e.BurnedCount,
		Streak:           e.Streak,
		BestStreak:       e.BestStreak,
		CluesPerGiver:    e.CluesPerGiver(),
		IntroStage:       e.IntroStage,
		IntroTotalStages: IntroTotalStages,
		Options:          e.Options,
		PackLabel:        e.CurrentPack,
		GuesserID:        guesserID,
		GuesserName:      guesserName,
		MysteryWord:      publicMystery,
		SubmittedGivers:  len(e.Submitted),
		TotalGivers:      totalGivers,
		SurvivingCount:   surv,
		ZappedCount:      zap,
		Clues:            clues,
		LastOutcome:      e.LastOutcome,
		LastGuess:        e.LastGuess,
		LastBurnedExtra:  e.LastBurnedExtra,
		RatingTitle:      e.RatingTitle,
		RatingSubtitle:   e.RatingSubtitle,
		CoopWon:          e.CoopWon,
		Players:          players,
		History:          history,
	}

	if role == ViewerPlayer {
		if self := e.playerByID(viewerPlayerID); self != nil {
			isGuesser := self.ID == guesserID
			selfMystery := ""
			if isRevealPhase || (!isGuesser && (e.Phase == PhaseWriteClues || e.Phase == PhaseReviewClues || e.Phase == PhaseGuess)) {
				selfMystery = e.CurrentWord
			}
			var myClues []string
			if sub, ok := e.Submitted[self.ID]; ok {
				myClues = append([]string(nil), sub...)
			}
			view.Self = &SelfView{
				PlayerID:       self.ID,
				Name:           self.Name,
				Avatar:         self.Avatar,
				Seat:           self.Seat,
				IsGuesser:      isGuesser,
				MysteryWord:    selfMystery,
				MyClues:        myClues,
				CanSubmitClues: e.Phase == PhaseWriteClues && !e.Paused && !isGuesser,
				CanReviewClues: e.Phase == PhaseReviewClues && !e.Paused && !isGuesser,
				CanGuess:       e.Phase == PhaseGuess && !e.Paused && isGuesser,
			}
		}
	}

	return view
}
