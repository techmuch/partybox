package midnightswap

import "time"

// Projection builds a strictly viewer-scoped snapshot of Midnight Swap.
// ZERO-SECRET-LEAKAGE GUARANTEE:
// - TV NEVER sees any player's StartingRole, CurrentRole, CenterCards, NightReplay,
//   or individual Votes until PhaseReveal.
// - Each Player phone ONLY sees their own StartingRole, their own NightLog, and
//   their own MyVoteTargetID until PhaseReveal.
func (e *Engine) Projection(role ViewerRole, viewerPlayerID string) GameView {
	isReveal := e.Phase == PhaseReveal

	poolMeta := make([]RoleMeta, len(e.RolePool))
	for i, r := range e.RolePool {
		poolMeta[i] = RoleInfo(r)
	}
	if len(poolMeta) == 0 && len(e.Players) >= MinPlayers {
		preview := BuildRoleDeck(e.Options.Preset, len(e.Players))
		poolMeta = make([]RoleMeta, len(preview))
		for i, r := range preview {
			poolMeta[i] = RoleInfo(r)
		}
	}

	voteCounts := make(map[string]int, len(e.Players))
	if isReveal {
		for _, p := range e.Players {
			if p.VoteTargetID != "" {
				voteCounts[p.VoteTargetID]++
			}
		}
	}

	winSet := make(map[string]bool, len(e.WinnerIDs))
	for _, wid := range e.WinnerIDs {
		winSet[wid] = true
	}

	players := make([]PlayerPublicView, len(e.Players))
	for i, p := range e.Players {
		pv := PlayerPublicView{
			ID:         p.ID,
			Name:       p.Name,
			Avatar:     p.Avatar,
			Seat:       p.Seat,
			Connected:  p.Connected,
			ReadyNight: p.ReadyNight,
			ReadyVote:  p.ReadyVote,
			HasVoted:   p.VoteTargetID != "",
			Eliminated: p.Eliminated,
		}
		if isReveal {
			pv.StartingRole = p.StartingRole
			pv.CurrentRole = p.CurrentRole
			pv.Swapped = p.StartingRole != p.CurrentRole
			pv.VoteTargetID = p.VoteTargetID
			pv.VotesAgainst = voteCounts[p.ID]
			pv.Won = winSet[p.ID]
		}
		players[i] = pv
	}

	var activeNightRole Role
	var activeNightMeta *RoleMeta
	if e.Phase == PhaseNight && e.NightStepIdx >= 0 && e.NightStepIdx < len(e.NightSteps) {
		activeNightRole = e.NightSteps[e.NightStepIdx]
		m := RoleInfo(activeNightRole)
		activeNightMeta = &m
	}

	var debateEnds *time.Time
	var debateRemMs int64
	if e.Phase == PhaseDayDebate && e.Options.DebateTimerSec > 0 {
		if e.Paused {
			debateRemMs = e.DebatePausedMs
		} else if !e.DebateEndsAt.IsZero() {
			t := e.DebateEndsAt
			debateEnds = &t
			rem := time.Until(e.DebateEndsAt).Milliseconds()
			if rem < 0 {
				rem = 0
			}
			debateRemMs = rem
		}
	}

	view := GameView{
		RoomCode:          e.RoomCode,
		Phase:             e.Phase,
		Paused:            e.Paused,
		IntroStage:        e.IntroStage,
		IntroTotalStages:  IntroTotalStages,
		Options:           e.Options,
		RolePool:          poolMeta,
		NightStepIdx:      e.NightStepIdx,
		NightTotalSteps:   len(e.NightSteps),
		ActiveNightRole:   activeNightRole,
		ActiveNightMeta:   activeNightMeta,
		DebateEndsAt:      debateEnds,
		DebateRemainingMs: debateRemMs,
		Players:           players,
	}

	if isReveal {
		centerMeta := make([]RoleMeta, len(e.CenterCards))
		for i, r := range e.CenterCards {
			centerMeta[i] = RoleInfo(r)
		}
		view.CenterCards = centerMeta
		view.NightReplay = append([]NightReplayEntry(nil), e.NightReplay...)
		view.EliminatedIDs = append([]string(nil), e.EliminatedIDs...)
		view.WinningTeams = append([]Team(nil), e.WinningTeams...)
		view.WinnerIDs = append([]string(nil), e.WinnerIDs...)
		view.OutcomeTitle = e.OutcomeTitle
		view.OutcomeDetail = e.OutcomeDetail
	}

	if role == ViewerPlayer {
		if self := e.playerByID(viewerPlayerID); self != nil {
			isActive := e.Phase == PhaseNight && activeNightRole != "" && self.StartingRole == activeNightRole && !self.NightDone
			isLone := isActive && activeNightRole == RoleShadow && len(e.actorsForRole(RoleShadow)) == 1
			var logCopy []string
			if len(self.NightLog) > 0 {
				logCopy = append([]string(nil), self.NightLog...)
			}
			view.Self = &SelfView{
				PlayerID:       self.ID,
				Name:           self.Name,
				Avatar:         self.Avatar,
				Seat:           self.Seat,
				StartingRole:   self.StartingRole,
				StartingMeta:   RoleInfo(self.StartingRole),
				NightLog:       logCopy,
				IsActiveNight:  isActive,
				IsLoneShadow:   isLone,
				CanReadyNight:  e.Phase == PhaseDealPeek && !e.Paused && !self.ReadyNight,
				CanActNight:    isActive && !e.Paused,
				CanReadyVote:   e.Phase == PhaseDayDebate && !e.Paused && !self.ReadyVote,
				CanVote:        e.Phase == PhaseVote && !e.Paused,
				MyVoteTargetID: self.VoteTargetID,
			}
		}
	}

	return view
}
