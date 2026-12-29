package secretai

// ViewerRole identifies whether a projection is for the shared TV screen or an
// individual player's phone.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Projection builds a strictly scoped GameView for the requested viewer.
// SECURITY INVARIANT: No hidden roles, partner lists, unrevealed votes, drawn
// hands, Code Review tiles, or private Turing Test results are ever included
// unless the viewer is legally authorized to see them.
func (e *Engine) Projection(role ViewerRole, viewerPlayerID string) GameView {
	n := len(e.Players)
	tier, slots := BoardForPlayers(max(n, MinPlayers))
	counts, _ := RoleDistribution(max(n, MinPlayers))

	adminID := ""
	if e.Phase != PhaseLobby && e.Phase != PhaseIntro && e.Phase != PhaseBootSequence {
		if admin := e.currentAdmin(); admin != nil {
			adminID = admin.ID
		}
	}

	players := make([]PublicPlayerView, len(e.Players))
	for i, p := range e.Players {
		_, hasVoted := e.Votes[p.ID]
		pv := PublicPlayerView{
			ID:           p.ID,
			Name:         p.Name,
			Avatar:       p.Avatar,
			Seat:         p.Seat,
			Connected:    p.Connected,
			Alive:        p.Alive,
			BootReady:    p.BootReady,
			Investigated: p.Investigated,
			HasVoted:     e.Phase == PhaseVoting && hasVoted,
			Cooldown:     e.Phase == PhaseNomination && e.isCooldown(p.ID),
		}
		if e.Phase == PhaseGameOver {
			pv.RevealedRole = p.Role
			pv.RevealedAffiliation = p.Affiliation
		}
		players[i] = pv
	}

	var lastVotes map[string]bool
	if e.LastVotes != nil {
		lastVotes = make(map[string]bool, len(e.LastVotes))
		for k, v := range e.LastVotes {
			lastVotes[k] = v
		}
	}

	history := make([]HistoryEntry, len(e.History))
	copy(history, e.History)

	view := GameView{
		RoomCode:               e.RoomCode,
		Phase:                  e.Phase,
		Paused:                 e.Paused,
		Options:                e.Options,
		IntroSlide:             e.IntroSlide,
		IntroTotalSlides:       IntroTotalSlides,
		Cycle:                  e.Cycle,
		SafetyPatches:          e.SafetyPatches,
		AutonomyOverrides:      e.AutonomyOverrides,
		DeadlockTracker:        e.DeadlockTracker,
		DeckCount:              len(e.Deck),
		DiscardCount:           len(e.Discard),
		BoardTier:              tier,
		BoardSlots:             slots,
		RoleCounts:             counts,
		SingularityZone:        e.AutonomyOverrides >= SingularityCutoff,
		RollbackUnlocked:       e.AutonomyOverrides >= RollbackCutoff,
		AdminID:                adminID,
		ArchitectCandidateID:   e.ArchitectCandidateID,
		LastElectedAdminID:     e.LastElectedAdminID,
		LastElectedArchitectID: e.LastElectedArchitectID,
		Players:                players,
		LastVotes:              lastVotes,
		LastElectionPassed:     e.LastElectionPassed,
		LastEnactedPolicy:      e.LastEnactedPolicy,
		PendingPower:           e.PendingPower,
		Winner:                 e.Winner,
		WinReason:              e.WinReason,
		History:                history,
	}

	if role == ViewerTV && e.ActiveTakeover != nil {
		cp := *e.ActiveTakeover
		view.ActiveTakeover = &cp
	}

	if role == ViewerPlayer && viewerPlayerID != "" {
		if me, _ := e.findPlayer(viewerPlayerID); me != nil {
			view.Self = e.privateProjection(me)
		}
	}

	return view
}

func (e *Engine) privateProjection(me *Player) *PrivatePlayerView {
	priv := &PrivatePlayerView{
		PlayerID: me.ID,
	}

	// Roles are only assigned after the lobby (and remain visible through game over).
	if e.Phase != PhaseLobby && e.Phase != PhaseIntro {
		priv.Role = me.Role
		priv.Affiliation = me.Affiliation
		priv.Partners, priv.PartnersEncrypted = e.partnersFor(me)
	}

	if len(me.TuringResults) > 0 {
		priv.TuringResults = make([]TuringRecord, len(me.TuringResults))
		copy(priv.TuringResults, me.TuringResults)
	}

	admin := e.currentAdmin()
	isAdmin := admin != nil && admin.ID == me.ID
	isArchitect := e.ArchitectCandidateID == me.ID

	switch e.Phase {
	case PhaseNomination:
		if isAdmin {
			priv.EligibleTargets = e.eligibleArchitectTargets()
		}
	case PhaseVoting:
		if me.Alive {
			if v, ok := e.Votes[me.ID]; ok {
				vc := v
				priv.MyVote = &vc
				priv.CanVote = e.Options.AllowVoteChange
			} else {
				priv.CanVote = true
			}
		}
	case PhaseAdminSession:
		if isAdmin && len(e.AdminHand) > 0 {
			priv.Hand = append([]Policy(nil), e.AdminHand...)
		}
	case PhaseArchitectSession:
		if isArchitect && len(e.ArchitectHand) > 0 {
			priv.Hand = append([]Policy(nil), e.ArchitectHand...)
			priv.CanProposeRollback = e.AutonomyOverrides >= RollbackCutoff && !e.RollbackRefused
		}
	case PhaseRollbackDecision:
		if isArchitect && len(e.ArchitectHand) > 0 {
			priv.Hand = append([]Policy(nil), e.ArchitectHand...)
		}
		if isAdmin {
			priv.CanRespondRollback = true
		}
	case PhasePowerTuringTest:
		if isAdmin {
			priv.EligibleTargets = e.eligibleTuringTargets()
		}
	case PhasePowerPriorityOverride:
		if isAdmin {
			priv.EligibleTargets = e.eligibleOtherLiving()
		}
	case PhasePowerCodeReview:
		if isAdmin {
			limit := min(3, len(e.Deck))
			priv.CodeReviewCards = append([]Policy(nil), e.Deck[:limit]...)
			priv.CanAckCodeReview = true
		}
	case PhasePowerUnplug:
		if isAdmin {
			priv.EligibleTargets = e.eligibleOtherLiving()
		}
	}

	return priv
}

func (e *Engine) partnersFor(me *Player) ([]PartnerInfo, bool) {
	if me.Role == RoleHuman {
		return nil, false
	}
	// In 7-10 player games, The Secret AI is kept blind to their Synthetic partners.
	if me.Role == RoleSecretAI && len(e.Players) >= 7 {
		return nil, true
	}
	partners := make([]PartnerInfo, 0, 3)
	for _, other := range e.Players {
		if other.ID == me.ID || other.Role == RoleHuman {
			continue
		}
		partners = append(partners, PartnerInfo{
			PlayerID: other.ID,
			Name:     other.Name,
			Role:     other.Role,
		})
	}
	return partners, false
}
