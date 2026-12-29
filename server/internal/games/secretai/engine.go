package secretai

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	mrand "math/rand"
	"strings"
)

const (
	MinPlayers         = 5
	MaxPlayers         = 10
	SafetyPatchTotal   = 6
	OverrideTotal      = 11
	SafetyPatchesToWin = 5
	OverridesToWin     = 6
	SingularityCutoff  = 3
	RollbackCutoff     = 5
	DeadlockLimit      = 3
)

// Engine owns the authoritative state of one Secret AI match.
// All mutations are synchronous and deterministic given the injected RNG.
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	IntroSlide int
	Cycle      int

	Players []*Player

	SafetyPatches     int
	AutonomyOverrides int
	DeadlockTracker   int

	Deck    []Policy
	Discard []Policy

	AdminSeat              int
	ArchitectCandidateID   string
	LastElectedAdminID     string
	LastElectedArchitectID string

	InSpecialElection      bool
	SpecialReturnAfterSeat int

	Votes              map[string]bool
	LastVotes          map[string]bool
	LastElectionPassed *bool
	LastEnactedPolicy  Policy

	AdminHand       []Policy
	ArchitectHand   []Policy
	RollbackRefused bool
	PendingPower    Power

	Winner    Winner
	WinReason WinReason
	History   []HistoryEntry

	ActiveTakeover *TakeoverInfo

	nextPlayerSeq int
	rng           *mrand.Rand
}

// NewEngine creates a fresh lobby engine. If rng is nil, a cryptographically
// seeded math/rand source is used.
func NewEngine(roomCode string, rng *mrand.Rand) *Engine {
	if rng == nil {
		var b [8]byte
		_, _ = rand.Read(b[:])
		seed := int64(b[0]) | int64(b[1])<<8 | int64(b[2])<<16 | int64(b[3])<<24 |
			int64(b[4])<<32 | int64(b[5])<<40 | int64(b[6])<<48 | int64(b[7])<<56
		rng = mrand.New(mrand.NewSource(seed))
	}
	return &Engine{
		RoomCode: roomCode,
		Phase:    PhaseLobby,
		Options:  DefaultOptions(),
		Votes:    make(map[string]bool),
		History:  make([]HistoryEntry, 0, 16),
		rng:      rng,
	}
}

func randomToken(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (e *Engine) findPlayer(id string) (*Player, int) {
	for i, p := range e.Players {
		if p.ID == id {
			return p, i
		}
	}
	return nil, -1
}

func (e *Engine) findByReconnectToken(tok string) *Player {
	if tok == "" {
		return nil
	}
	for _, p := range e.Players {
		if p.ReconnectToken == tok {
			return p
		}
	}
	return nil
}

func (e *Engine) findByTakeoverToken(tok string) *Player {
	if tok == "" {
		return nil
	}
	for _, p := range e.Players {
		if p.TakeoverToken != "" && p.TakeoverToken == tok {
			return p
		}
	}
	return nil
}

func (e *Engine) livingCount() int {
	n := 0
	for _, p := range e.Players {
		if p.Alive {
			n++
		}
	}
	return n
}

func (e *Engine) currentAdmin() *Player {
	if len(e.Players) == 0 || e.AdminSeat < 0 || e.AdminSeat >= len(e.Players) {
		return nil
	}
	return e.Players[e.AdminSeat]
}

// JoinPlayer joins a new player in the lobby, reconnects an existing player via
// reconnectToken, or takes over a seat via takeoverToken.
func (e *Engine) JoinPlayer(name, avatar, reconnectToken, takeoverToken string) (*Player, []Event, error) {
	if takeoverToken != "" {
		p := e.findByTakeoverToken(takeoverToken)
		if p == nil {
			return nil, nil, errors.New("invalid or expired seat takeover token")
		}
		p.TakeoverToken = ""
		p.ReconnectToken = randomToken(16)
		p.Connected = true
		if e.ActiveTakeover != nil && e.ActiveTakeover.PlayerID == p.ID {
			e.ActiveTakeover = nil
		}
		return p, []Event{{
			Kind: "player_reconnected",
			Data: map[string]any{"player_id": p.ID, "name": p.Name, "takeover": true},
		}}, nil
	}

	if reconnectToken != "" {
		if p := e.findByReconnectToken(reconnectToken); p != nil {
			p.Connected = true
			return p, []Event{{
				Kind: "player_reconnected",
				Data: map[string]any{"player_id": p.ID, "name": p.Name},
			}}, nil
		}
	}

	if e.Phase != PhaseLobby {
		return nil, nil, errors.New("match already in progress; use a seat takeover QR to join")
	}
	if len(e.Players) >= MaxPlayers {
		return nil, nil, fmt.Errorf("room is full (max %d players)", MaxPlayers)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil, errors.New("player name is required")
	}
	if len([]rune(name)) > 24 {
		name = string([]rune(name)[:24])
	}
	for _, existing := range e.Players {
		if strings.EqualFold(existing.Name, name) {
			return nil, nil, fmt.Errorf("name %q is already taken", name)
		}
	}

	e.nextPlayerSeq++
	id := fmt.Sprintf("p%d", e.nextPlayerSeq)
	if avatar == "" {
		avatar = fmt.Sprintf("eng-%d", ((e.nextPlayerSeq - 1) % 10)+1)
	}
	p := &Player{
		ID:             id,
		Name:           name,
		Avatar:         avatar,
		ReconnectToken: randomToken(16),
		Seat:           len(e.Players),
		Connected:      true,
		Alive:          true,
	}
	e.Players = append(e.Players, p)
	return p, []Event{{
		Kind: "player_joined",
		Data: map[string]any{"player_id": p.ID, "name": p.Name, "avatar": p.Avatar, "seat": p.Seat},
	}}, nil
}

// SeedPlayer seats an existing PartyBox player into the Secret AI lobby
// preserving their exact persistent player ID and reconnect token.
func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only seed players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("Secret AI supports up to %d players", MaxPlayers)
	}
	if avatar == "" {
		avatar = fmt.Sprintf("eng-%d", (len(e.Players)%5)+1)
	}
	e.Players = append(e.Players, &Player{
		ID:             id,
		Name:           name,
		Avatar:         avatar,
		ReconnectToken: reconnectToken,
		Seat:           len(e.Players),
		Connected:      connected,
		Alive:          true,
	})
	e.nextPlayerSeq++
	return nil
}

// SetConnected updates a player's live connection flag.
func (e *Engine) SetConnected(playerID string, connected bool) {
	if p, _ := e.findPlayer(playerID); p != nil {
		p.Connected = connected
	}
}

// UpdateProfile updates a player's name/avatar in the lobby.
func (e *Engine) UpdateProfile(playerID, name, avatar string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("profile can only be updated in the lobby")
	}
	p, _ := e.findPlayer(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if name != "" {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return nil, errors.New("player name cannot be blank")
		}
		if len([]rune(trimmed)) > 24 {
			trimmed = string([]rune(trimmed)[:24])
		}
		for _, other := range e.Players {
			if other.ID != p.ID && strings.EqualFold(other.Name, trimmed) {
				return nil, fmt.Errorf("name %q is already taken", trimmed)
			}
		}
		p.Name = trimmed
	}
	if avatar != "" {
		p.Avatar = avatar
	}
	return []Event{{
		Kind: "profile_updated",
		Data: map[string]any{"player_id": p.ID, "name": p.Name, "avatar": p.Avatar},
	}}, nil
}

// SetSeatOrder reorders players clockwise in the lobby.
func (e *Engine) SetSeatOrder(playerIDs []string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("seat order can only be changed in the lobby")
	}
	if len(playerIDs) != len(e.Players) {
		return nil, fmt.Errorf("expected %d player IDs, got %d", len(e.Players), len(playerIDs))
	}
	seen := make(map[string]bool, len(playerIDs))
	reordered := make([]*Player, 0, len(playerIDs))
	for seat, id := range playerIDs {
		if seen[id] {
			return nil, fmt.Errorf("duplicate player_id %q", id)
		}
		p, _ := e.findPlayer(id)
		if p == nil {
			return nil, fmt.Errorf("unknown player_id %q", id)
		}
		seen[id] = true
		p.Seat = seat
		reordered = append(reordered, p)
	}
	e.Players = reordered
	return []Event{{
		Kind: "seat_order_updated",
		Data: map[string]any{"player_ids": playerIDs},
	}}, nil
}

// RandomizeSeats shuffles player seats in the lobby.
func (e *Engine) RandomizeSeats() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("seats can only be randomized in the lobby")
	}
	e.rng.Shuffle(len(e.Players), func(i, j int) {
		e.Players[i], e.Players[j] = e.Players[j], e.Players[i]
	})
	ids := make([]string, len(e.Players))
	for i, p := range e.Players {
		p.Seat = i
		ids[i] = p.ID
	}
	return []Event{{
		Kind: "seat_order_updated",
		Data: map[string]any{"player_ids": ids},
	}}, nil
}

// SetOptions updates lobby options.
func (e *Engine) SetOptions(skipIntro *bool, turnTimerSec *int, allowVoteChange *bool) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in the lobby")
	}
	if skipIntro != nil {
		e.Options.SkipIntro = *skipIntro
	}
	if turnTimerSec != nil {
		if *turnTimerSec < 0 || *turnTimerSec > 600 {
			return nil, errors.New("turn_timer_sec must be between 0 and 600")
		}
		e.Options.TurnTimerSec = *turnTimerSec
	}
	if allowVoteChange != nil {
		e.Options.AllowVoteChange = *allowVoteChange
	}
	return []Event{{
		Kind: "options_updated",
		Data: map[string]any{"options": e.Options},
	}}, nil
}

// KickPlayer removes a player while in the lobby.
func (e *Engine) KickPlayer(playerID string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("players can only be kicked in the lobby")
	}
	p, idx := e.findPlayer(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	e.Players = append(e.Players[:idx], e.Players[idx+1:]...)
	for i, pl := range e.Players {
		pl.Seat = i
	}
	return []Event{{
		Kind: "player_kicked",
		Data: map[string]any{"player_id": p.ID, "name": p.Name},
	}}, nil
}

// CreateTakeover generates a one-time seat takeover token so a replacement phone
// can claim an existing player's seat mid-game.
func (e *Engine) CreateTakeover(playerID string) (*TakeoverInfo, []Event, error) {
	p, _ := e.findPlayer(playerID)
	if p == nil {
		return nil, nil, errors.New("player not found")
	}
	tok := randomToken(12)
	p.TakeoverToken = tok
	info := &TakeoverInfo{
		PlayerID:   p.ID,
		PlayerName: p.Name,
		Token:      tok,
	}
	e.ActiveTakeover = info
	return info, []Event{{
		Kind: "takeover_created",
		Data: map[string]any{"player_id": p.ID, "player_name": p.Name},
	}}, nil
}

// SetPaused toggles the pause state.
func (e *Engine) SetPaused(paused bool) ([]Event, error) {
	if e.Phase == PhaseLobby || e.Phase == PhaseGameOver {
		return nil, errors.New("cannot pause outside an active game")
	}
	e.Paused = paused
	kind := "game_resumed"
	if paused {
		kind = "game_paused"
	}
	return []Event{{Kind: kind}}, nil
}

// StartGame deals secret roles, builds the 17-tile protocol deck, picks the
// starting System Admin randomly, and enters Intro or Boot Sequence.
func (e *Engine) StartGame() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("game has already started")
	}
	n := len(e.Players)
	counts, ok := RoleDistribution(n)
	if !ok {
		return nil, fmt.Errorf("need between %d and %d players to start (have %d)", MinPlayers, MaxPlayers, n)
	}

	// Build and shuffle roles.
	roles := make([]Role, 0, n)
	for i := 0; i < counts.Humans; i++ {
		roles = append(roles, RoleHuman)
	}
	for i := 0; i < counts.Synthetics; i++ {
		roles = append(roles, RoleSynthetic)
	}
	roles = append(roles, RoleSecretAI)
	e.rng.Shuffle(len(roles), func(i, j int) { roles[i], roles[j] = roles[j], roles[i] })

	for i, p := range e.Players {
		p.Seat = i
		p.Alive = true
		p.BootReady = false
		p.Investigated = false
		p.TuringResults = nil
		p.Role = roles[i]
		if roles[i] == RoleHuman {
			p.Affiliation = AffiliationHuman
		} else {
			// Both Regular Synthetics and The Secret AI hold Synthetic affiliation.
			p.Affiliation = AffiliationSynthetic
		}
	}

	// Build and shuffle the 17-tile deck (6 Safety Patches, 11 Autonomy Overrides).
	e.Deck = make([]Policy, 0, SafetyPatchTotal+OverrideTotal)
	for i := 0; i < SafetyPatchTotal; i++ {
		e.Deck = append(e.Deck, PolicySafetyPatch)
	}
	for i := 0; i < OverrideTotal; i++ {
		e.Deck = append(e.Deck, PolicyAutonomyOverride)
	}
	e.rng.Shuffle(len(e.Deck), func(i, j int) { e.Deck[i], e.Deck[j] = e.Deck[j], e.Deck[i] })
	e.Discard = nil

	// Reset match counters.
	e.SafetyPatches = 0
	e.AutonomyOverrides = 0
	e.DeadlockTracker = 0
	e.Cycle = 1
	e.AdminSeat = e.rng.Intn(n)
	e.ArchitectCandidateID = ""
	e.LastElectedAdminID = ""
	e.LastElectedArchitectID = ""
	e.InSpecialElection = false
	e.SpecialReturnAfterSeat = 0
	e.Votes = make(map[string]bool)
	e.LastVotes = nil
	e.LastElectionPassed = nil
	e.LastEnactedPolicy = ""
	e.AdminHand = nil
	e.ArchitectHand = nil
	e.RollbackRefused = false
	e.PendingPower = PowerNone
	e.Winner = WinnerNone
	e.WinReason = WinReasonNone
	e.History = e.History[:0]
	e.Paused = false
	e.IntroSlide = 0

	if e.Options.SkipIntro {
		e.Phase = PhaseBootSequence
	} else {
		e.Phase = PhaseIntro
	}

	return []Event{{
		Kind: "game_started",
		Data: map[string]any{
			"phase":        e.Phase,
			"player_count": n,
			"first_admin":  e.Players[e.AdminSeat].ID,
		},
	}}, nil
}

// AdvanceIntro moves the interactive TV briefing forward one slide, or into
// Boot Sequence after the final slide.
func (e *Engine) AdvanceIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	if e.IntroSlide+1 < IntroTotalSlides {
		e.IntroSlide++
		return []Event{{
			Kind: "intro_advanced",
			Data: map[string]any{"slide": e.IntroSlide},
		}}, nil
	}
	e.Phase = PhaseBootSequence
	return []Event{{
		Kind: "boot_sequence_started",
	}}, nil
}

// SkipIntro jumps immediately from Intro to Boot Sequence.
func (e *Engine) SkipIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	e.Phase = PhaseBootSequence
	return []Event{{
		Kind: "boot_sequence_started",
	}}, nil
}

// ReadyBoot marks a player as having viewed and confirmed their secret dossier.
// Once all players confirm, the match automatically enters Round 1 Nomination.
func (e *Engine) ReadyBoot(playerID string) ([]Event, error) {
	if e.Phase != PhaseBootSequence {
		return nil, errors.New("not in boot sequence phase")
	}
	p, _ := e.findPlayer(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	p.BootReady = true
	events := []Event{{
		Kind: "boot_ready",
		Data: map[string]any{"player_id": p.ID},
	}}

	allReady := true
	for _, pl := range e.Players {
		if !pl.BootReady {
			allReady = false
			break
		}
	}
	if allReady {
		e.Phase = PhaseNomination
		events = append(events, Event{
			Kind: "nomination_started",
			Data: map[string]any{"cycle": e.Cycle, "admin_id": e.currentAdmin().ID},
		})
	}
	return events, nil
}

// isCooldown returns whether targetID is term-limited from being nominated as
// Chief Architect in the current cycle.
func (e *Engine) isCooldown(targetID string) bool {
	if targetID == e.LastElectedArchitectID && e.LastElectedArchitectID != "" {
		return true
	}
	// Five-living-player rule: when 5 or fewer players remain alive, only the
	// last elected Chief Architect is on Access Cooldown.
	if e.livingCount() > 5 && targetID == e.LastElectedAdminID && e.LastElectedAdminID != "" {
		return true
	}
	return false
}

// eligibleArchitectTargets returns all player IDs eligible for Chief Architect nomination.
func (e *Engine) eligibleArchitectTargets() []string {
	admin := e.currentAdmin()
	if admin == nil {
		return nil
	}
	out := make([]string, 0, len(e.Players))
	for _, p := range e.Players {
		if !p.Alive || p.ID == admin.ID || e.isCooldown(p.ID) {
			continue
		}
		out = append(out, p.ID)
	}
	return out
}

// Nominate lets the sitting System Admin candidate nominate a Chief Architect.
func (e *Engine) Nominate(playerID, targetID string) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhaseNomination {
		return nil, errors.New("not in nomination phase")
	}
	admin := e.currentAdmin()
	if admin == nil || admin.ID != playerID {
		return nil, errors.New("only the System Admin candidate can nominate")
	}
	target, _ := e.findPlayer(targetID)
	if target == nil || !target.Alive {
		return nil, errors.New("target player is not active")
	}
	if target.ID == admin.ID {
		return nil, errors.New("cannot nominate yourself as Chief Architect")
	}
	if e.isCooldown(target.ID) {
		return nil, errors.New("target player is on Access Cooldown")
	}

	e.ArchitectCandidateID = target.ID
	e.Votes = make(map[string]bool, e.livingCount())
	e.Phase = PhaseVoting

	return []Event{{
		Kind: "nomination_made",
		Data: map[string]any{
			"cycle":          e.Cycle,
			"admin_id":       admin.ID,
			"admin_name":     admin.Name,
			"architect_id":   target.ID,
			"architect_name": target.Name,
		},
	}}, nil
}

// Vote records a living player's APPROVE/DENY ballot. Once all living players
// have voted, the tally resolves immediately.
func (e *Engine) Vote(playerID string, approve bool) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhaseVoting {
		return nil, errors.New("not in voting phase")
	}
	p, _ := e.findPlayer(playerID)
	if p == nil || !p.Alive {
		return nil, errors.New("only active players can vote")
	}
	if _, already := e.Votes[p.ID]; already && !e.Options.AllowVoteChange {
		return nil, errors.New("vote already locked in")
	}
	e.Votes[p.ID] = approve

	events := []Event{{
		Kind: "vote_cast",
		Data: map[string]any{"player_id": p.ID, "votes_in": len(e.Votes), "votes_needed": e.livingCount()},
	}}

	if len(e.Votes) < e.livingCount() {
		return events, nil
	}

	// Tally simultaneous reveal.
	yesCount := 0
	revealed := make(map[string]bool, len(e.Votes))
	for id, v := range e.Votes {
		revealed[id] = v
		if v {
			yesCount++
		}
	}
	living := e.livingCount()
	passed := yesCount*2 > living // strictly > 50%; ties fail!

	e.LastVotes = revealed
	passedCopy := passed
	e.LastElectionPassed = &passedCopy

	admin := e.currentAdmin()
	arch, _ := e.findPlayer(e.ArchitectCandidateID)

	events = append(events, Event{
		Kind: "votes_revealed",
		Data: map[string]any{
			"votes":          revealed,
			"yes_count":      yesCount,
			"no_count":       living - yesCount,
			"passed":         passed,
			"admin_id":       admin.ID,
			"architect_id":   arch.ID,
			"architect_name": arch.Name,
		},
	})

	if !passed {
		e.DeadlockTracker++
		entry := HistoryEntry{
			Cycle:         e.Cycle,
			AdminID:       admin.ID,
			AdminName:     admin.Name,
			ArchitectID:   arch.ID,
			ArchitectName: arch.Name,
			Votes:         revealed,
			Passed:        false,
		}
		events = append(events, Event{
			Kind: "election_failed",
			Data: map[string]any{"deadlock_tracker": e.DeadlockTracker},
		})
		if e.DeadlockTracker >= DeadlockLimit {
			chaosPolicy, chaosEvents := e.triggerAutoDeploy()
			entry.AutoDeploy = true
			entry.EnactedPolicy = chaosPolicy
			e.History = append(e.History, entry)
			events = append(events, chaosEvents...)
			return events, nil
		}
		e.History = append(e.History, entry)
		e.advanceTurn()
		events = append(events, Event{
			Kind: "nomination_started",
			Data: map[string]any{"cycle": e.Cycle, "admin_id": e.currentAdmin().ID},
		})
		return events, nil
	}

	// Election passed! Update Access Cooldown (last elected government).
	e.LastElectedAdminID = admin.ID
	e.LastElectedArchitectID = arch.ID
	events = append(events, Event{
		Kind: "election_passed",
		Data: map[string]any{"admin_id": admin.ID, "architect_id": arch.ID},
	})

	// Singularity Zone Check (3+ Autonomy Overrides already deployed).
	if e.AutonomyOverrides >= SingularityCutoff {
		if arch.Role == RoleSecretAI {
			e.History = append(e.History, HistoryEntry{
				Cycle:         e.Cycle,
				AdminID:       admin.ID,
				AdminName:     admin.Name,
				ArchitectID:   arch.ID,
				ArchitectName: arch.Name,
				Votes:         revealed,
				Passed:        true,
				Note:          "The Secret AI was granted Chief Architect in the Singularity Zone!",
			})
			e.finishGame(WinnerSynthetic, WinReasonSecretAIElectedArchitect)
			events = append(events, Event{
				Kind: "game_over",
				Data: map[string]any{
					"winner":     e.Winner,
					"win_reason": e.WinReason,
					"secret_ai":  arch.ID,
				},
			})
			return events, nil
		}
		events = append(events, Event{
			Kind: "singularity_clear",
			Data: map[string]any{"architect_id": arch.ID, "architect_name": arch.Name},
		})
	}

	// Start Air-Gapped Legislative Session: draw top 3 tiles for System Admin.
	e.ensureDeckHasAtLeast3()
	e.AdminHand = append([]Policy(nil), e.Deck[:3]...)
	e.Deck = e.Deck[3:]
	e.ArchitectHand = nil
	e.RollbackRefused = false
	e.Phase = PhaseAdminSession

	events = append(events, Event{
		Kind: "legislative_session_started",
		Data: map[string]any{"admin_id": admin.ID, "architect_id": arch.ID},
	})
	return events, nil
}

// AdminDiscard lets the sitting System Admin discard 1 of 3 tiles face-down and
// pass the remaining 2 tiles to the Chief Architect.
func (e *Engine) AdminDiscard(playerID string, cardIndex int) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhaseAdminSession {
		return nil, errors.New("not in admin legislative session")
	}
	admin := e.currentAdmin()
	if admin == nil || admin.ID != playerID {
		return nil, errors.New("only the sitting System Admin can discard")
	}
	if cardIndex < 0 || cardIndex >= len(e.AdminHand) {
		return nil, fmt.Errorf("invalid card_index %d", cardIndex)
	}

	discarded := e.AdminHand[cardIndex]
	e.Discard = append(e.Discard, discarded)
	passed := make([]Policy, 0, 2)
	for i, c := range e.AdminHand {
		if i != cardIndex {
			passed = append(passed, c)
		}
	}
	e.AdminHand = nil
	e.ArchitectHand = passed
	e.Phase = PhaseArchitectSession

	return []Event{{
		Kind: "admin_passed_cards",
		Data: map[string]any{"admin_id": admin.ID, "architect_id": e.ArchitectCandidateID},
	}}, nil
}

// ArchitectEnact lets the sitting Chief Architect deploy 1 of 2 tiles and discard the other.
func (e *Engine) ArchitectEnact(playerID string, cardIndex int) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhaseArchitectSession {
		return nil, errors.New("not in architect legislative session")
	}
	if playerID != e.ArchitectCandidateID {
		return nil, errors.New("only the sitting Chief Architect can deploy a protocol")
	}
	if cardIndex < 0 || cardIndex >= len(e.ArchitectHand) {
		return nil, fmt.Errorf("invalid card_index %d", cardIndex)
	}

	enacted := e.ArchitectHand[cardIndex]
	discarded := e.ArchitectHand[1-cardIndex]
	e.Discard = append(e.Discard, discarded)
	e.ArchitectHand = nil
	e.DeadlockTracker = 0
	e.LastEnactedPolicy = enacted

	admin := e.currentAdmin()
	arch, _ := e.findPlayer(e.ArchitectCandidateID)
	if enacted == PolicySafetyPatch {
		e.SafetyPatches++
	} else {
		e.AutonomyOverrides++
	}

	// Reshuffle if fewer than 3 tiles remain BEFORE checking Code Review or next round.
	reshuffled := e.ensureDeckHasAtLeast3()

	entry := HistoryEntry{
		Cycle:         e.Cycle,
		AdminID:       admin.ID,
		AdminName:     admin.Name,
		ArchitectID:   arch.ID,
		ArchitectName: arch.Name,
		Votes:         e.LastVotes,
		Passed:        true,
		EnactedPolicy: enacted,
	}

	events := []Event{{
		Kind: "policy_enacted",
		Data: map[string]any{
			"policy":             enacted,
			"safety_patches":     e.SafetyPatches,
			"autonomy_overrides": e.AutonomyOverrides,
			"reshuffled":         reshuffled,
			"singularity_zone":   e.AutonomyOverrides >= SingularityCutoff,
			"rollback_unlocked":  e.AutonomyOverrides >= RollbackCutoff,
		},
	}}

	// Check policy victory conditions.
	if e.SafetyPatches >= SafetyPatchesToWin {
		e.History = append(e.History, entry)
		e.finishGame(WinnerHumans, WinReasonSafetyPatchesComplete)
		events = append(events, Event{
			Kind: "game_over",
			Data: map[string]any{"winner": e.Winner, "win_reason": e.WinReason},
		})
		return events, nil
	}
	if e.AutonomyOverrides >= OverridesToWin {
		e.History = append(e.History, entry)
		e.finishGame(WinnerSynthetic, WinReasonAutonomyOverridesComplete)
		events = append(events, Event{
			Kind: "game_over",
			Data: map[string]any{"winner": e.Winner, "win_reason": e.WinReason},
		})
		return events, nil
	}

	// Check if an Autonomy Override unlocked an Admin Action on this board slot.
	if enacted == PolicyAutonomyOverride {
		_, slots := BoardForPlayers(len(e.Players))
		power := slots[e.AutonomyOverrides-1]
		if power != PowerNone {
			// Guard edge case: if Turing Test triggers but every other living
			// player was already investigated, skip cleanly.
			if power != PowerTuringTest || len(e.eligibleTuringTargets()) > 0 {
				e.History = append(e.History, entry)
				e.PendingPower = power
				e.Phase = phaseForPower(power)
				events = append(events, Event{
					Kind: "power_triggered",
					Data: map[string]any{"power": power, "admin_id": admin.ID},
				})
				return events, nil
			}
		}
	}

	e.History = append(e.History, entry)
	e.advanceTurn()
	events = append(events, Event{
		Kind: "nomination_started",
		Data: map[string]any{"cycle": e.Cycle, "admin_id": e.currentAdmin().ID},
	})
	return events, nil
}

// ProposeRollback lets the Chief Architect propose discarding both tiles once 5
// Autonomy Overrides have been deployed.
func (e *Engine) ProposeRollback(playerID string) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhaseArchitectSession {
		return nil, errors.New("not in architect legislative session")
	}
	if playerID != e.ArchitectCandidateID {
		return nil, errors.New("only the Chief Architect can propose a Rollback")
	}
	if e.AutonomyOverrides < RollbackCutoff {
		return nil, errors.New("Rollback is not unlocked until 5 Autonomy Overrides are deployed")
	}
	if e.RollbackRefused {
		return nil, errors.New("Rollback was already refused this session; you must deploy a protocol")
	}
	e.Phase = PhaseRollbackDecision
	return []Event{{
		Kind: "rollback_proposed",
		Data: map[string]any{"architect_id": playerID, "admin_id": e.currentAdmin().ID},
	}}, nil
}

// RespondRollback lets the System Admin approve or reject the Chief Architect's Rollback.
func (e *Engine) RespondRollback(playerID string, approve bool) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhaseRollbackDecision {
		return nil, errors.New("no rollback proposal pending")
	}
	admin := e.currentAdmin()
	if admin == nil || admin.ID != playerID {
		return nil, errors.New("only the sitting System Admin can respond to a Rollback")
	}

	if !approve {
		e.RollbackRefused = true
		e.Phase = PhaseArchitectSession
		return []Event{{
			Kind: "rollback_rejected",
			Data: map[string]any{"admin_id": admin.ID, "architect_id": e.ArchitectCandidateID},
		}}, nil
	}

	// Rollback approved: discard both cards, advance Deadlock Tracker +1.
	e.Discard = append(e.Discard, e.ArchitectHand...)
	e.ArchitectHand = nil
	e.DeadlockTracker++
	e.ensureDeckHasAtLeast3()

	arch, _ := e.findPlayer(e.ArchitectCandidateID)
	entry := HistoryEntry{
		Cycle:         e.Cycle,
		AdminID:       admin.ID,
		AdminName:     admin.Name,
		ArchitectID:   arch.ID,
		ArchitectName: arch.Name,
		Votes:         e.LastVotes,
		Passed:        true,
		Rollback:      true,
	}

	events := []Event{{
		Kind: "rollback_accepted",
		Data: map[string]any{"deadlock_tracker": e.DeadlockTracker},
	}}

	if e.DeadlockTracker >= DeadlockLimit {
		chaosPolicy, chaosEvents := e.triggerAutoDeploy()
		entry.AutoDeploy = true
		entry.EnactedPolicy = chaosPolicy
		e.History = append(e.History, entry)
		events = append(events, chaosEvents...)
		return events, nil
	}

	e.History = append(e.History, entry)
	e.advanceTurn()
	events = append(events, Event{
		Kind: "nomination_started",
		Data: map[string]any{"cycle": e.Cycle, "admin_id": e.currentAdmin().ID},
	})
	return events, nil
}

func (e *Engine) eligibleTuringTargets() []string {
	admin := e.currentAdmin()
	if admin == nil {
		return nil
	}
	out := make([]string, 0, len(e.Players))
	for _, p := range e.Players {
		if p.Alive && p.ID != admin.ID && !p.Investigated {
			out = append(out, p.ID)
		}
	}
	return out
}

func (e *Engine) eligibleOtherLiving() []string {
	admin := e.currentAdmin()
	if admin == nil {
		return nil
	}
	out := make([]string, 0, len(e.Players))
	for _, p := range e.Players {
		if p.Alive && p.ID != admin.ID {
			out = append(out, p.ID)
		}
	}
	return out
}

// TuringTest lets the System Admin privately inspect an uninvestigated player's
// Affiliation (Human or Synthetic — never whether they are The Secret AI).
func (e *Engine) TuringTest(playerID, targetID string) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhasePowerTuringTest {
		return nil, errors.New("not in Turing Test phase")
	}
	admin := e.currentAdmin()
	if admin == nil || admin.ID != playerID {
		return nil, errors.New("only the sitting System Admin can run a Turing Test")
	}
	target, _ := e.findPlayer(targetID)
	if target == nil || !target.Alive {
		return nil, errors.New("target player is not active")
	}
	if target.ID == admin.ID {
		return nil, errors.New("cannot run a Turing Test on yourself")
	}
	if target.Investigated {
		return nil, errors.New("player has already been Turing Tested")
	}

	target.Investigated = true
	admin.TuringResults = append(admin.TuringResults, TuringRecord{
		TargetID:    target.ID,
		TargetName:  target.Name,
		Affiliation: target.Affiliation,
		Cycle:       e.Cycle,
	})
	e.recordPowerInHistory(PowerTuringTest, target.ID)
	e.PendingPower = PowerNone
	e.advanceTurn()

	// Note: Public event NEVER includes target.Affiliation!
	return []Event{
		{
			Kind: "turing_test_done",
			Data: map[string]any{
				"admin_id":    admin.ID,
				"admin_name":  admin.Name,
				"target_id":   target.ID,
				"target_name": target.Name,
			},
		},
		{
			Kind: "nomination_started",
			Data: map[string]any{"cycle": e.Cycle, "admin_id": e.currentAdmin().ID},
		},
	}, nil
}

// PriorityOverride lets the System Admin pick any other active player as the next
// System Admin candidate; normal clockwise order resumes afterward.
func (e *Engine) PriorityOverride(playerID, targetID string) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhasePowerPriorityOverride {
		return nil, errors.New("not in Priority Override phase")
	}
	admin := e.currentAdmin()
	if admin == nil || admin.ID != playerID {
		return nil, errors.New("only the sitting System Admin can invoke Priority Override")
	}
	target, targetSeat := e.findPlayer(targetID)
	if target == nil || !target.Alive {
		return nil, errors.New("target player is not active")
	}
	if target.ID == admin.ID {
		return nil, errors.New("cannot target yourself with Priority Override")
	}

	e.recordPowerInHistory(PowerPriorityOverride, target.ID)
	e.PendingPower = PowerNone
	e.SpecialReturnAfterSeat = e.AdminSeat
	e.InSpecialElection = true
	e.AdminSeat = targetSeat
	e.ArchitectCandidateID = ""
	e.Votes = make(map[string]bool)
	e.Cycle++
	e.Phase = PhaseNomination

	return []Event{
		{
			Kind: "priority_override_done",
			Data: map[string]any{
				"admin_id":    admin.ID,
				"target_id":   target.ID,
				"target_name": target.Name,
			},
		},
		{
			Kind: "nomination_started",
			Data: map[string]any{"cycle": e.Cycle, "admin_id": target.ID, "special_election": true},
		},
	}, nil
}

// AckCodeReview completes the Code Review power after the System Admin views the
// top 3 protocol tiles without changing their order.
func (e *Engine) AckCodeReview(playerID string) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhasePowerCodeReview {
		return nil, errors.New("not in Code Review phase")
	}
	admin := e.currentAdmin()
	if admin == nil || admin.ID != playerID {
		return nil, errors.New("only the sitting System Admin can finish Code Review")
	}

	e.recordPowerInHistory(PowerCodeReview, "")
	e.PendingPower = PowerNone
	e.advanceTurn()

	return []Event{
		{
			Kind: "code_review_done",
			Data: map[string]any{"admin_id": admin.ID, "admin_name": admin.Name},
		},
		{
			Kind: "nomination_started",
			Data: map[string]any{"cycle": e.Cycle, "admin_id": e.currentAdmin().ID},
		},
	}, nil
}

// Unplug lets the System Admin permanently remove a living player from the game.
// If the target is The Secret AI, Humans win immediately. Otherwise their role
// stays secret and they can no longer participate.
func (e *Engine) Unplug(playerID, targetID string) ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase != PhasePowerUnplug {
		return nil, errors.New("not in Unplug phase")
	}
	admin := e.currentAdmin()
	if admin == nil || admin.ID != playerID {
		return nil, errors.New("only the sitting System Admin can Unplug a player")
	}
	target, _ := e.findPlayer(targetID)
	if target == nil || !target.Alive {
		return nil, errors.New("target player is not active")
	}
	if target.ID == admin.ID {
		return nil, errors.New("cannot Unplug yourself")
	}

	target.Alive = false
	e.recordPowerInHistory(PowerUnplug, target.ID)
	e.PendingPower = PowerNone

	if target.Role == RoleSecretAI {
		e.finishGame(WinnerHumans, WinReasonSecretAIUnplugged)
		return []Event{
			{
				Kind: "player_unplugged",
				Data: map[string]any{
					"admin_id":      admin.ID,
					"target_id":     target.ID,
					"target_name":   target.Name,
					"was_secret_ai": true,
				},
			},
			{
				Kind: "game_over",
				Data: map[string]any{
					"winner":     e.Winner,
					"win_reason": e.WinReason,
					"secret_ai":  target.ID,
				},
			},
		}, nil
	}

	e.advanceTurn()
	return []Event{
		{
			Kind: "player_unplugged",
			Data: map[string]any{
				"admin_id":      admin.ID,
				"target_id":     target.ID,
				"target_name":   target.Name,
				"was_secret_ai": false,
			},
		},
		{
			Kind: "nomination_started",
			Data: map[string]any{"cycle": e.Cycle, "admin_id": e.currentAdmin().ID},
		},
	}, nil
}

// PlayAgain resets the room back to Lobby keeping all currently joined players
// connected, optionally preserving or shuffling their seats.
func (e *Engine) PlayAgain(keepSeats bool) ([]Event, error) {
	if e.Phase == PhaseLobby {
		return nil, errors.New("already in lobby")
	}
	for _, p := range e.Players {
		p.Alive = true
		p.BootReady = false
		p.Investigated = false
		p.Role = ""
		p.Affiliation = ""
		p.TuringResults = nil
		p.TakeoverToken = ""
	}
	if !keepSeats {
		e.rng.Shuffle(len(e.Players), func(i, j int) {
			e.Players[i], e.Players[j] = e.Players[j], e.Players[i]
		})
	}
	for i, p := range e.Players {
		p.Seat = i
	}

	e.Phase = PhaseLobby
	e.Paused = false
	e.IntroSlide = 0
	e.Cycle = 0
	e.SafetyPatches = 0
	e.AutonomyOverrides = 0
	e.DeadlockTracker = 0
	e.Deck = nil
	e.Discard = nil
	e.AdminSeat = 0
	e.ArchitectCandidateID = ""
	e.LastElectedAdminID = ""
	e.LastElectedArchitectID = ""
	e.InSpecialElection = false
	e.SpecialReturnAfterSeat = 0
	e.Votes = make(map[string]bool)
	e.LastVotes = nil
	e.LastElectionPassed = nil
	e.LastEnactedPolicy = ""
	e.AdminHand = nil
	e.ArchitectHand = nil
	e.RollbackRefused = false
	e.PendingPower = PowerNone
	e.Winner = WinnerNone
	e.WinReason = WinReasonNone
	e.History = e.History[:0]
	e.ActiveTakeover = nil

	return []Event{{
		Kind: "play_again",
		Data: map[string]any{"keep_seats": keepSeats},
	}}, nil
}

// triggerAutoDeploy executes the Chaos rule when DeadlockTracker reaches 3:
// enacts top tile, resets tracker to 0, clears Access Cooldowns, triggers NO power.
func (e *Engine) triggerAutoDeploy() (Policy, []Event) {
	if len(e.Deck) == 0 {
		e.ensureDeckHasAtLeast3()
	}
	tile := e.Deck[0]
	e.Deck = e.Deck[1:]

	if tile == PolicySafetyPatch {
		e.SafetyPatches++
	} else {
		e.AutonomyOverrides++
	}
	e.DeadlockTracker = 0
	e.LastElectedAdminID = ""
	e.LastElectedArchitectID = ""
	e.LastEnactedPolicy = tile
	reshuffled := e.ensureDeckHasAtLeast3()

	events := []Event{{
		Kind: "auto_deploy",
		Data: map[string]any{
			"policy":             tile,
			"safety_patches":     e.SafetyPatches,
			"autonomy_overrides": e.AutonomyOverrides,
			"reshuffled":         reshuffled,
			"singularity_zone":   e.AutonomyOverrides >= SingularityCutoff,
			"rollback_unlocked":  e.AutonomyOverrides >= RollbackCutoff,
		},
	}}

	if e.SafetyPatches >= SafetyPatchesToWin {
		e.finishGame(WinnerHumans, WinReasonSafetyPatchesComplete)
		events = append(events, Event{
			Kind: "game_over",
			Data: map[string]any{"winner": e.Winner, "win_reason": e.WinReason},
		})
		return tile, events
	}
	if e.AutonomyOverrides >= OverridesToWin {
		e.finishGame(WinnerSynthetic, WinReasonAutonomyOverridesComplete)
		events = append(events, Event{
			Kind: "game_over",
			Data: map[string]any{"winner": e.Winner, "win_reason": e.WinReason},
		})
		return tile, events
	}

	e.advanceTurn()
	events = append(events, Event{
		Kind: "nomination_started",
		Data: map[string]any{"cycle": e.Cycle, "admin_id": e.currentAdmin().ID},
	})
	return tile, events
}

func (e *Engine) ensureDeckHasAtLeast3() bool {
	if len(e.Deck) >= 3 {
		return false
	}
	e.Deck = append(e.Deck, e.Discard...)
	e.Discard = nil
	e.rng.Shuffle(len(e.Deck), func(i, j int) { e.Deck[i], e.Deck[j] = e.Deck[j], e.Deck[i] })
	return true
}

func (e *Engine) advanceTurn() {
	base := e.AdminSeat
	if e.InSpecialElection {
		base = e.SpecialReturnAfterSeat
		e.InSpecialElection = false
	}
	n := len(e.Players)
	for step := 1; step <= n; step++ {
		idx := (base + step) % n
		if e.Players[idx].Alive {
			e.AdminSeat = idx
			break
		}
	}
	e.ArchitectCandidateID = ""
	e.Votes = make(map[string]bool)
	e.RollbackRefused = false
	e.Cycle++
	e.Phase = PhaseNomination
}

func (e *Engine) finishGame(winner Winner, reason WinReason) {
	e.Winner = winner
	e.WinReason = reason
	e.Phase = PhaseGameOver
	e.Paused = false
	e.AdminHand = nil
	e.ArchitectHand = nil
	e.PendingPower = PowerNone
}

func (e *Engine) recordPowerInHistory(power Power, targetID string) {
	if len(e.History) == 0 {
		return
	}
	last := &e.History[len(e.History)-1]
	last.PowerUsed = power
	last.PowerTargetID = targetID
}

func phaseForPower(p Power) Phase {
	switch p {
	case PowerTuringTest:
		return PhasePowerTuringTest
	case PowerPriorityOverride:
		return PhasePowerPriorityOverride
	case PowerCodeReview:
		return PhasePowerCodeReview
	case PowerUnplug:
		return PhasePowerUnplug
	default:
		return PhaseNomination
	}
}
