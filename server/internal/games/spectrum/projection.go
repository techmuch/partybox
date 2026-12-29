package spectrum

// Projection builds a strictly viewer-scoped GameView for either the TV or a player phone.
//
// ZERO-SECRET-LEAKAGE INVARIANT:
//   - TargetPos is NEVER sent to TV or non-Psychic players before PhaseRoundReveal / PhaseGameOver.
//   - ONLY the active Broadcaster (PsychicID) receives Self.TargetPos during active turn phases.
func (e *Engine) Projection(role ViewerRole, viewerPlayerID string) GameView {
	isReveal := e.Phase == PhaseRoundReveal || e.Phase == PhaseGameOver
	effMode := e.EffectiveMode
	if e.Phase == PhaseLobby {
		effMode = e.effectiveMode()
	}

	players := make([]PlayerPublicView, len(e.Players))
	var psychicName string
	for i, p := range e.Players {
		if p.ID == e.PsychicID {
			psychicName = p.Name
		}
		players[i] = PlayerPublicView{
			ID:        p.ID,
			Name:      p.Name,
			Avatar:    p.Avatar,
			Seat:      p.Seat,
			Team:      p.Team,
			Connected: p.Connected,
			IsPsychic: p.ID == e.PsychicID && e.Phase != PhaseLobby && e.Phase != PhaseIntro,
		}
	}

	view := GameView{
		RoomCode:         e.RoomCode,
		Phase:            e.Phase,
		Paused:           e.Paused,
		RoundNumber:      e.RoundNumber,
		Overtime:         e.Overtime,
		IntroStage:       e.IntroStage,
		IntroTotalStages: IntroTotalStages,
		Options:          e.Options,
		EffectiveMode:    effMode,
		Players:          players,
		ActiveTeam:       e.ActiveTeam,
		PsychicID:        e.PsychicID,
		PsychicName:      psychicName,
		ClueText:         e.ClueText,
		DialPos:          e.DialPos,
		RivalBet:         e.RivalBet,
		LastPointsScored: e.LastPointsScored,
		LastRivalScored:  e.LastRivalScored,
		CatchUpTriggered: e.CatchUpTriggered,
		CoopBonusCard:    e.CoopBonusCard,
		SolarScore:       e.SolarScore,
		PulseScore:       e.PulseScore,
		CoopScore:        e.CoopScore,
		CoopCardsLeft:    e.CoopCardsLeft,
		WinnerTeam:       e.WinnerTeam,
		CoopWon:          e.CoopWon,
		History:          append([]RoundRecord(nil), e.History...),
	}
	view.Options.Packs = append([]string(nil), e.Options.Packs...)

	if e.Phase != PhaseLobby && e.Phase != PhaseIntro && e.Card.ID != "" {
		cp := e.Card
		view.Card = &cp
	}

	if len(e.LivePicks) > 0 {
		view.LiveDialPicks = make(map[string]float64, len(e.LivePicks))
		for k, v := range e.LivePicks {
			view.LiveDialPicks[k] = v
		}
	}
	if len(e.RivalVotes) > 0 {
		view.RivalBetVotes = make(map[string]BetSide, len(e.RivalVotes))
		for k, v := range e.RivalVotes {
			view.RivalBetVotes[k] = v
		}
	}

	if isReveal {
		t := e.TargetPos
		view.TargetPos = &t
		if effMode == ModeCoop {
			view.CoopRating = CoopRatingLabel(e.CoopScore)
		}
	}

	if role == ViewerPlayer && viewerPlayerID != "" {
		if pl := e.playerByID(viewerPlayerID); pl != nil {
			isPsychic := pl.ID == e.PsychicID && e.Phase != PhaseLobby && e.Phase != PhaseIntro
			self := &SelfView{
				PlayerID:  pl.ID,
				Name:      pl.Name,
				Avatar:    pl.Avatar,
				Seat:      pl.Seat,
				Team:      pl.Team,
				IsPsychic: isPsychic,
			}

			// Secret target ONLY to active Psychic (or everyone once shutter opens).
			if isPsychic && e.Phase != PhaseLobby && e.Phase != PhaseIntro {
				t := e.TargetPos
				self.TargetPos = &t
			}

			if !e.Paused {
				if e.Phase == PhasePsychicClue && isPsychic {
					self.CanSubmitClue = true
				}
				if e.Phase == PhaseDialTurn && e.canTuneDial(pl) {
					self.CanTuneDial = true
					self.CanLockDial = true
					if pos, ok := e.LivePicks[pl.ID]; ok {
						v := pos
						self.MyDialPos = &v
					}
				}
				if e.Phase == PhaseRivalBet && effMode == ModeTeams && pl.Team != e.ActiveTeam {
					self.CanBetSide = true
					self.MyBetSide = e.RivalVotes[pl.ID]
				}
			}

			view.Self = self
		}
	}

	return view
}
