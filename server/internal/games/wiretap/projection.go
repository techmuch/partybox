package wiretap

// Projection builds a strictly viewer-scoped snapshot for TV or a single Player.
//
// ZERO-SECRET-LEAKAGE INVARIANT:
//   - TV NEVER sees either station's 4 secret keywords before PhaseGameOver.
//   - TV NEVER sees any active transmission's secret 3-digit Code before PhaseRoundReveal/PhaseGameOver.
//   - Players on Amber Station ONLY see Amber's 4 keywords (NEVER Emerald's!).
//   - Players on Emerald Station ONLY see Emerald's 4 keywords (and in 3p Solo mode, the Wiretapper sees NONE!).
//   - Only this round's Encryptor receives Self.SecretCode during PhaseEncrypt/PhaseDecode!
func (e *Engine) Projection(role ViewerRole, playerID string) GameView {
	amberEncID, amberEncName := "", ""
	if e.amberTx != nil {
		amberEncID = e.amberTx.EncryptorID
		amberEncName = e.amberTx.EncryptorName
	}
	emEncID, emEncName := "", ""
	if e.emeraldTx != nil {
		emEncID = e.emeraldTx.EncryptorID
		emEncName = e.emeraldTx.EncryptorName
	}

	players := make([]PlayerPublicView, len(e.Players))
	for i, p := range e.Players {
		players[i] = PlayerPublicView{
			ID:          p.ID,
			Name:        p.Name,
			Avatar:      p.Avatar,
			Seat:        p.Seat,
			Team:        p.Team,
			Connected:   p.Connected,
			IsEncryptor: p.ID == amberEncID || p.ID == emEncID,
		}
	}

	effMode := e.EffectiveMode
	if e.Phase == PhaseLobby {
		effMode = e.effectiveMode()
	}

	amberBoard := StationScoreboard{
		Team:           TeamAmber,
		Intercepts:     e.amberIntercepts,
		Faults:         e.amberFaults,
		EncryptorID:    amberEncID,
		EncryptorName:  amberEncName,
		DossierColumns: cloneDossier(e.amberDossier),
	}
	emeraldBoard := StationScoreboard{
		Team:           TeamEmerald,
		Intercepts:     e.emeraldIntercepts,
		Faults:         e.emeraldFaults,
		EncryptorID:    emEncID,
		EncryptorName:  emEncName,
		DossierColumns: cloneDossier(e.emeraldDossier),
	}
	if e.Phase == PhaseGameOver {
		amberBoard.Keywords = append([]string(nil), e.amberKeywords[:]...)
		if effMode == ModeTeams {
			emeraldBoard.Keywords = append([]string(nil), e.emeraldKeywords[:]...)
		}
	}

	revealCodes := e.Phase == PhaseRoundReveal || e.Phase == PhaseKeywordTiebreak || e.Phase == PhaseGameOver
	revealClues := e.Phase != PhaseEncrypt

	redactTx := func(tx *Transmission) *Transmission {
		if tx == nil {
			return nil
		}
		out := &Transmission{
			Team:            tx.Team,
			EncryptorID:     tx.EncryptorID,
			EncryptorName:   tx.EncryptorName,
			Submitted:       tx.Submitted,
			DecodeLocked:    tx.DecodeLocked,
			InterceptLocked: tx.InterceptLocked,
		}
		if revealClues && tx.Clues != nil {
			out.Clues = append([]string(nil), tx.Clues...)
		}
		if revealCodes {
			out.Code = append([]int(nil), tx.Code...)
			out.DecodeGuess = append([]int(nil), tx.DecodeGuess...)
			out.DecodeCorrect = tx.DecodeCorrect
			out.InterceptGuess = append([]int(nil), tx.InterceptGuess...)
			out.InterceptRight = tx.InterceptRight
		}
		return out
	}

	maxR := e.MaxRounds
	if e.Phase == PhaseLobby {
		if effMode == ModeSolo {
			maxR = MaxRoundsSolo
		} else {
			maxR = MaxRoundsTeams
		}
	}

	view := GameView{
		RoomCode:           e.RoomCode,
		Phase:              e.Phase,
		Paused:             e.Paused,
		RoundNumber:        e.RoundNumber,
		MaxRounds:          maxR,
		IntroStage:         e.IntroStage,
		IntroTotalStages:   IntroTotalStages,
		Options:            e.Options,
		EffectiveMode:      effMode,
		Players:            players,
		Amber:              amberBoard,
		Emerald:            emeraldBoard,
		AmberTx:            redactTx(e.amberTx),
		EmeraldTx:          redactTx(e.emeraldTx),
		AmberTiebreakPts:   e.amberTiebreakPts,
		EmeraldTiebreakPts: e.emeraldTiebreakPts,
		WinnerTeam:         e.WinnerTeam,
		SharedVictory:      e.SharedVictory,
		WinReason:          e.WinReason,
	}
	if len(e.History) > 0 {
		view.History = append([]RoundRecord(nil), e.History...)
	}

	if role == ViewerPlayer && playerID != "" {
		if p := e.playerByID(playerID); p != nil {
			isEnc := p.ID == amberEncID || p.ID == emEncID
			sv := &SelfView{
				PlayerID:    p.ID,
				Name:        p.Name,
				Avatar:      p.Avatar,
				Seat:        p.Seat,
				Team:        p.Team,
				IsEncryptor: isEnc,
			}

			// Own station's 4 secret keywords (NEVER shown to opponents or 3p solo Wiretapper!)
			if e.Phase != PhaseLobby && e.Phase != PhaseIntro {
				if p.Team == TeamAmber {
					sv.OwnKeywords = append([]string(nil), e.amberKeywords[:]...)
				} else if p.Team == TeamEmerald && effMode == ModeTeams {
					sv.OwnKeywords = append([]string(nil), e.emeraldKeywords[:]...)
				}
			}

			// Active Encryptor's secret 3-digit code ONLY!
			if isEnc && (e.Phase == PhaseEncrypt || e.Phase == PhaseDecode) {
				if e.amberTx != nil && e.amberTx.EncryptorID == p.ID {
					sv.SecretCode = append([]int(nil), e.amberTx.Code...)
					sv.MyCluesSubmitted = e.amberTx.Submitted
				} else if e.emeraldTx != nil && e.emeraldTx.EncryptorID == p.ID {
					sv.SecretCode = append([]int(nil), e.emeraldTx.Code...)
					sv.MyCluesSubmitted = e.emeraldTx.Submitted
				}
			}

			sv.CanSubmitClues = e.Phase == PhaseEncrypt && !e.Paused && isEnc && !sv.MyCluesSubmitted

			if e.Phase == PhaseDecode && !e.Paused {
				if p.Team == TeamAmber {
					if e.amberTx != nil {
						sv.MyDecodeSubmitted = e.amberTx.DecodeLocked
						sv.CanSubmitDecode = !isEnc && !e.amberTx.DecodeLocked
					}
					if e.emeraldTx != nil && e.RoundNumber >= 2 {
						sv.MyInterceptSubmitted = e.emeraldTx.InterceptLocked
						sv.CanSubmitIntercept = !e.emeraldTx.InterceptLocked
					}
				} else {
					if e.emeraldTx != nil {
						sv.MyDecodeSubmitted = e.emeraldTx.DecodeLocked
						sv.CanSubmitDecode = !isEnc && !e.emeraldTx.DecodeLocked
					}
					if e.amberTx != nil && e.RoundNumber >= 2 {
						sv.MyInterceptSubmitted = e.amberTx.InterceptLocked
						sv.CanSubmitIntercept = !e.amberTx.InterceptLocked
					}
				}
			}

			if e.Phase == PhaseKeywordTiebreak && !e.Paused {
				if p.Team == TeamAmber {
					sv.MyTiebreakSubmitted = len(e.amberTiebreakGuess) > 0
				} else {
					sv.MyTiebreakSubmitted = len(e.emeraldTiebreakGuess) > 0
				}
				sv.CanSubmitTiebreak = !sv.MyTiebreakSubmitted
			}

			view.Self = sv
		}
	}

	return view
}

func cloneDossier(src [4][]string) [4][]string {
	var out [4][]string
	for i := 0; i < 4; i++ {
		if len(src[i]) > 0 {
			out[i] = append([]string(nil), src[i]...)
		}
	}
	return out
}
