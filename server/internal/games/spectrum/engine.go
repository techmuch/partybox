package spectrum

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	mrand "math/rand"
	"strings"
)

// Engine is the pure, deterministic rules engine for Spectrum Dial.
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	EffectiveMode Mode
	Players       []*Player

	RoundNumber int
	Overtime    bool
	IntroStage  int

	ActiveTeam     Team
	solarPsychicIx int
	pulsePsychicIx int
	coopPsychicIx  int
	PsychicID      string

	Card       SpectrumCard
	TargetPos  float64 // secret 4..96
	ClueText   string
	DialPos    float64
	LivePicks  map[string]float64
	RivalBet   BetSide
	RivalVotes map[string]BetSide

	LastPointsScored int
	LastRivalScored  int
	CatchUpTriggered bool
	CoopBonusCard    bool

	SolarScore    int
	PulseScore    int
	CoopScore     int
	CoopCardsLeft int
	WinnerTeam    Team
	CoopWon       bool

	History     []RoundRecord
	usedCardIDs map[string]bool
	rng         *mrand.Rand
}

// NewEngine creates a fresh Spectrum Dial lobby engine.
func NewEngine(roomCode string, rng *mrand.Rand) *Engine {
	if rng == nil {
		var b [8]byte
		_, _ = rand.Read(b[:])
		var seed int64
		for _, v := range b {
			seed = (seed << 8) | int64(v)
		}
		rng = mrand.New(mrand.NewSource(seed))
	}
	return &Engine{
		RoomCode:    roomCode,
		Phase:       PhaseLobby,
		Options:     DefaultOptions(),
		DialPos:     50,
		LivePicks:   make(map[string]float64),
		RivalVotes:  make(map[string]BetSide),
		usedCardIDs: make(map[string]bool),
		rng:         rng,
	}
}

// SeedPlayer seats an existing PartyBox player into the Spectrum Dial lobby,
// auto-balancing Team Solar vs Team Pulse.
func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only add players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("Spectrum Dial supports up to %d players", MaxPlayers)
	}
	team := TeamSolar
	if e.teamCount(TeamSolar) > e.teamCount(TeamPulse) {
		team = TeamPulse
	}
	e.Players = append(e.Players, &Player{
		ID:             id,
		Name:           name,
		Avatar:         avatar,
		Seat:           len(e.Players),
		Team:           team,
		Connected:      connected,
		ReconnectToken: reconnectToken,
	})
	return nil
}

func (e *Engine) SetConnected(playerID string, connected bool) {
	if p := e.playerByID(playerID); p != nil {
		p.Connected = connected
	}
}

func (e *Engine) UpdateProfile(playerID, name, avatar string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("profile can only be updated in lobby")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if strings.TrimSpace(name) != "" {
		p.Name = strings.TrimSpace(name)
	}
	if avatar != "" {
		p.Avatar = avatar
	}
	return []Event{{Kind: "profile_updated"}}, nil
}

func (e *Engine) SetSeatOrder(playerIDs []string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("seats can only be reordered in lobby")
	}
	if len(playerIDs) != len(e.Players) {
		return nil, fmt.Errorf("expected %d player IDs, got %d", len(e.Players), len(playerIDs))
	}
	byID := make(map[string]*Player, len(e.Players))
	for _, p := range e.Players {
		byID[p.ID] = p
	}
	out := make([]*Player, 0, len(e.Players))
	seen := make(map[string]bool)
	for i, id := range playerIDs {
		p, ok := byID[id]
		if !ok || seen[id] {
			return nil, fmt.Errorf("invalid player ID %q", id)
		}
		seen[id] = true
		p.Seat = i
		out = append(out, p)
	}
	e.Players = out
	return []Event{{Kind: "seats_updated"}}, nil
}

func (e *Engine) KickPlayer(playerID string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("players can only be kicked in lobby")
	}
	for i, p := range e.Players {
		if p.ID == playerID {
			e.Players = append(e.Players[:i], e.Players[i+1:]...)
			for idx, pl := range e.Players {
				pl.Seat = idx
			}
			return []Event{{Kind: "player_kicked"}}, nil
		}
	}
	return nil, errors.New("player not found")
}

// SwitchTeam moves a player to TeamSolar or TeamPulse in lobby.
func (e *Engine) SwitchTeam(playerID string, team Team) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("teams can only be changed in lobby")
	}
	if team != TeamSolar && team != TeamPulse {
		return nil, fmt.Errorf("invalid team %q", team)
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	p.Team = team
	return []Event{{Kind: "teams_updated", Data: map[string]any{"player_id": playerID, "team": team}}}, nil
}

// BalanceTeams randomly splits players evenly across Team Solar and Team Pulse.
func (e *Engine) BalanceTeams() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("teams can only be balanced in lobby")
	}
	perm := e.rng.Perm(len(e.Players))
	for i, idx := range perm {
		if i%2 == 0 {
			e.Players[idx].Team = TeamSolar
		} else {
			e.Players[idx].Team = TeamPulse
		}
	}
	return []Event{{Kind: "teams_updated"}}, nil
}

// OptionsPatch allows partial option updates from host.set_options.
type OptionsPatch struct {
	Mode        *Mode
	TargetScore *int
	Packs       []string
	HasPacks    bool
	SkipIntro   *bool
	TypedClues  *bool
	CatchUpRule *bool
}

func (e *Engine) SetOptions(patch OptionsPatch) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in lobby")
	}
	if patch.Mode != nil {
		if *patch.Mode != ModeTeams && *patch.Mode != ModeCoop {
			return nil, fmt.Errorf("invalid mode %q (use teams or coop)", *patch.Mode)
		}
		e.Options.Mode = *patch.Mode
	}
	if patch.TargetScore != nil {
		v := *patch.TargetScore
		if v < 4 {
			v = 4
		}
		if v > 20 {
			v = 20
		}
		e.Options.TargetScore = v
	}
	if patch.HasPacks {
		if len(patch.Packs) == 0 {
			e.Options.Packs = DefaultPackIDs()
		} else {
			e.Options.Packs = append([]string(nil), patch.Packs...)
		}
	}
	if patch.SkipIntro != nil {
		e.Options.SkipIntro = *patch.SkipIntro
	}
	if patch.TypedClues != nil {
		e.Options.TypedClues = *patch.TypedClues
	}
	if patch.CatchUpRule != nil {
		e.Options.CatchUpRule = *patch.CatchUpRule
	}
	return []Event{{Kind: "options_updated"}}, nil
}

func (e *Engine) effectiveMode() Mode {
	if len(e.Players) < 4 {
		return ModeCoop
	}
	return e.Options.Mode
}

// StartGame validates seats/teams and launches intro or Round 1.
func (e *Engine) StartGame() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("game can only be started from lobby")
	}
	if len(e.Players) < MinPlayers || len(e.Players) > MaxPlayers {
		return nil, fmt.Errorf("Spectrum Dial requires %d to %d players (currently %d)", MinPlayers, MaxPlayers, len(e.Players))
	}

	e.EffectiveMode = e.effectiveMode()
	if e.EffectiveMode == ModeTeams {
		// Auto-fix unbalanced teams where one side has fewer than 2 players.
		if e.teamCount(TeamSolar) < 2 || e.teamCount(TeamPulse) < 2 {
			_, _ = e.BalanceTeams()
		}
	}

	e.Paused = false
	e.RoundNumber = 0
	e.Overtime = false
	e.SolarScore = 0
	e.PulseScore = 0
	e.CoopScore = 0
	e.CoopCardsLeft = DefaultCoopCards
	e.WinnerTeam = ""
	e.CoopWon = false
	e.History = nil
	e.solarPsychicIx = 0
	e.pulsePsychicIx = 0
	e.coopPsychicIx = 0
	e.ActiveTeam = TeamSolar
	if e.rng.Intn(2) == 1 {
		e.ActiveTeam = TeamPulse
	}

	if !e.Options.SkipIntro {
		e.Phase = PhaseIntro
		e.IntroStage = 0
		return []Event{{Kind: "intro_started", Data: map[string]any{"mode": e.EffectiveMode}}}, nil
	}
	return e.beginTurn()
}

func (e *Engine) AdvanceIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	e.IntroStage++
	if e.IntroStage >= IntroTotalStages {
		return e.beginTurn()
	}
	return []Event{{Kind: "intro_advanced", Data: map[string]any{"stage": e.IntroStage}}}, nil
}

func (e *Engine) SkipIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	return e.beginTurn()
}

func (e *Engine) SetPaused(paused bool) ([]Event, error) {
	if e.Phase == PhaseLobby || e.Phase == PhaseGameOver {
		return nil, errors.New("cannot pause in lobby or game over")
	}
	e.Paused = paused
	kind := "game_resumed"
	if paused {
		kind = "game_paused"
	}
	return []Event{{Kind: kind}}, nil
}

func (e *Engine) PlayAgain(keepSeats bool) ([]Event, error) {
	e.Phase = PhaseLobby
	e.Paused = false
	e.RoundNumber = 0
	e.Overtime = false
	e.SolarScore = 0
	e.PulseScore = 0
	e.CoopScore = 0
	e.WinnerTeam = ""
	e.CoopWon = false
	e.History = nil
	e.ClueText = ""
	e.DialPos = 50
	e.LivePicks = make(map[string]float64)
	e.RivalVotes = make(map[string]BetSide)
	if !keepSeats {
		_, _ = e.BalanceTeams()
	}
	return []Event{{Kind: "returned_to_lobby"}}, nil
}

// --- Turn Flow ---

func (e *Engine) beginTurn() ([]Event, error) {
	e.RoundNumber++
	e.ClueText = ""
	e.DialPos = 50
	e.LivePicks = make(map[string]float64)
	e.RivalBet = BetNone
	e.RivalVotes = make(map[string]BetSide)
	e.LastPointsScored = 0
	e.LastRivalScored = 0
	e.CatchUpTriggered = false
	e.CoopBonusCard = false

	e.Card = e.drawCard()
	// Uniform target in [5, 95] rounded to 0.5 for crisp dial alignment.
	e.TargetPos = 5 + float64(e.rng.Intn(181))*0.5

	// Pick next Psychic on the active team (or rotating globally in Co-op).
	if e.EffectiveMode == ModeCoop {
		p := e.Players[e.coopPsychicIx%len(e.Players)]
		e.coopPsychicIx++
		e.PsychicID = p.ID
	} else {
		members := e.teamPlayers(e.ActiveTeam)
		if e.ActiveTeam == TeamSolar {
			p := members[e.solarPsychicIx%len(members)]
			e.solarPsychicIx++
			e.PsychicID = p.ID
		} else {
			p := members[e.pulsePsychicIx%len(members)]
			e.pulsePsychicIx++
			e.PsychicID = p.ID
		}
	}

	e.Phase = PhasePsychicClue
	return []Event{{
		Kind: "spectrum_turn_started",
		Data: map[string]any{
			"round":       e.RoundNumber,
			"active_team": e.ActiveTeam,
			"psychic_id":  e.PsychicID,
			"left":        e.Card.Left,
			"right":       e.Card.Right,
		},
	}}, nil
}

// SubmitClue marks the Broadcaster's clue given (spoken aloud or typed) and opens live dial tuning.
func (e *Engine) SubmitClue(playerID, clue string) ([]Event, error) {
	if e.Phase != PhasePsychicClue {
		return nil, errors.New("not waiting for Broadcaster clue")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if playerID != e.PsychicID {
		return nil, errors.New("only the active Broadcaster may give the clue")
	}
	clean := strings.TrimSpace(clue)
	if e.Options.TypedClues && clean == "" {
		return nil, errors.New("enter a clue before submitting")
	}
	if len([]rune(clean)) > 64 {
		clean = string([]rune(clean)[:64])
	}
	e.ClueText = clean
	e.Phase = PhaseDialTurn
	return []Event{{
		Kind: "spectrum_clue_given",
		Data: map[string]any{"psychic_id": playerID, "clue": clean},
	}}, nil
}

// AdvanceClue allows the Host/TV to confirm a spoken clue on behalf of the Broadcaster.
func (e *Engine) AdvanceClue() ([]Event, error) {
	if e.Phase != PhasePsychicClue {
		return nil, errors.New("not waiting for Broadcaster clue")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	e.Phase = PhaseDialTurn
	return []Event{{Kind: "spectrum_clue_given", Data: map[string]any{"psychic_id": e.PsychicID}}}, nil
}

func (e *Engine) canTuneDial(p *Player) bool {
	if p == nil || p.ID == e.PsychicID {
		return false
	}
	if e.EffectiveMode == ModeCoop {
		return true
	}
	return p.Team == e.ActiveTeam
}

// SetDial updates a teammate's live dial position (0..100) and moves the shared TV needle live!
func (e *Engine) SetDial(playerID string, pos float64) ([]Event, error) {
	if e.Phase != PhaseDialTurn {
		return nil, errors.New("dial can only be tuned during dial turn")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if !e.canTuneDial(p) {
		return nil, errors.New("only active teammates (not the Broadcaster) may tune the dial")
	}
	if pos < 0 {
		pos = 0
	}
	if pos > 100 {
		pos = 100
	}
	pos = math.Round(pos*2) / 2 // 0.5 precision
	e.LivePicks[playerID] = pos
	e.DialPos = pos
	return []Event{{
		Kind: "spectrum_dial_moved",
		Data: map[string]any{"player_id": playerID, "pos": pos},
	}}, nil
}

// LockDial locks the active team's dial position and advances to Rival Left/Right Bet (Teams) or Shutter Reveal (Co-op).
func (e *Engine) LockDial(playerID string, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseDialTurn {
		return nil, errors.New("not in dial tuning phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if !isHostOverride {
		p := e.playerByID(playerID)
		if !e.canTuneDial(p) {
			return nil, errors.New("only active teammates may lock the dial")
		}
	}

	if e.EffectiveMode == ModeCoop {
		return e.resolveReveal()
	}

	e.Phase = PhaseRivalBet
	return []Event{{
		Kind: "spectrum_dial_locked",
		Data: map[string]any{"dial_pos": e.DialPos},
	}}, nil
}

// BetSide records the opposing team's Left or Right prediction and triggers the dramatic Shutter Reveal!
func (e *Engine) PlaceRivalBet(playerID string, side BetSide, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseRivalBet {
		return nil, errors.New("not in rival Left/Right bet phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if side != BetLeft && side != BetRight {
		return nil, errors.New("bet side must be left or right")
	}
	if !isHostOverride {
		p := e.playerByID(playerID)
		if p == nil || p.Team == e.ActiveTeam {
			return nil, errors.New("only the opposing team may place the Left/Right bet")
		}
		e.RivalVotes[playerID] = side
	}
	e.RivalBet = side
	return e.resolveReveal()
}

// ScoreZone calculates official Wavelength target zone points (4 / 3 / 2 / 0).
// Boundary rule: exact edge awards the higher score.
func ScoreZone(dialPos, targetPos float64) int {
	diff := math.Abs(dialPos - targetPos)
	switch {
	case diff <= BullseyeHalfWidth:
		return 4
	case diff <= InnerHalfWidth:
		return 3
	case diff <= OuterHalfWidth:
		return 2
	default:
		return 0
	}
}

func (e *Engine) resolveReveal() ([]Event, error) {
	pts := ScoreZone(e.DialPos, e.TargetPos)
	e.LastPointsScored = pts
	e.LastRivalScored = 0
	e.CatchUpTriggered = false
	e.CoopBonusCard = false

	if e.EffectiveMode == ModeCoop {
		e.CoopScore += pts
		e.CoopCardsLeft--
		if pts == 4 {
			// Official Co-op rule: hitting bullseye grants +1 bonus card!
			e.CoopCardsLeft++
			e.CoopBonusCard = true
		}
	} else {
		// Team Clash scoring
		if e.ActiveTeam == TeamSolar {
			e.SolarScore += pts
		} else {
			e.PulseScore += pts
		}

		// Official Left/Right bonus: opposing team scores +1 if correct AND active team did NOT hit 4-pt bullseye!
		if pts < 4 && e.RivalBet != BetNone {
			correctLeft := e.TargetPos < e.DialPos
			correctRight := e.TargetPos > e.DialPos
			if (e.RivalBet == BetLeft && correctLeft) || (e.RivalBet == BetRight && correctRight) {
				e.LastRivalScored = 1
				if e.ActiveTeam == TeamSolar {
					e.PulseScore++
				} else {
					e.SolarScore++
				}
			}
		}

		// Official Catch-Up Rule: if active team hit 4 pts AND is still strictly trailing after scoring!
		if e.Options.CatchUpRule && pts == 4 {
			activeScore, rivalScore := e.SolarScore, e.PulseScore
			if e.ActiveTeam == TeamPulse {
				activeScore, rivalScore = e.PulseScore, e.SolarScore
			}
			if activeScore < rivalScore {
				e.CatchUpTriggered = true
			}
		}
	}

	psychic := e.playerByID(e.PsychicID)
	psychicName := ""
	if psychic != nil {
		psychicName = psychic.Name
	}
	e.History = append(e.History, RoundRecord{
		RoundNumber:   e.RoundNumber,
		ActiveTeam:    e.ActiveTeam,
		PsychicID:     e.PsychicID,
		PsychicName:   psychicName,
		Card:          e.Card,
		ClueText:      e.ClueText,
		TargetPos:     e.TargetPos,
		DialPos:       e.DialPos,
		PointsScored:  e.LastPointsScored,
		RivalBet:      e.RivalBet,
		RivalScored:   e.LastRivalScored,
		CatchUpBonus:  e.CatchUpTriggered,
		CoopBonusCard: e.CoopBonusCard,
	})

	events := []Event{{
		Kind: "spectrum_revealed",
		Data: map[string]any{
			"points":         pts,
			"rival_scored":   e.LastRivalScored,
			"catch_up":       e.CatchUpTriggered,
			"coop_bonus":     e.CoopBonusCard,
			"target_pos":     e.TargetPos,
			"dial_pos":       e.DialPos,
			"solar_score":    e.SolarScore,
			"pulse_score":    e.PulseScore,
			"coop_score":     e.CoopScore,
		},
	}}

	// Check win conditions!
	if e.EffectiveMode == ModeCoop {
		if e.CoopCardsLeft <= 0 {
			e.Phase = PhaseGameOver
			e.CoopWon = e.CoopScore >= CoopWinThreshold
			events = append(events, Event{Kind: "game_over", Data: map[string]any{"coop_score": e.CoopScore, "coop_won": e.CoopWon}})
			return events, nil
		}
	} else {
		target := e.Options.TargetScore
		if e.SolarScore >= target || e.PulseScore >= target {
			if e.SolarScore != e.PulseScore {
				e.Phase = PhaseGameOver
				if e.SolarScore > e.PulseScore {
					e.WinnerTeam = TeamSolar
				} else {
					e.WinnerTeam = TeamPulse
				}
				events = append(events, Event{Kind: "game_over", Data: map[string]any{"winner_team": e.WinnerTeam}})
				return events, nil
			}
			// Tied >= target_score -> Sudden-Death Overtime!
			e.Overtime = true
		}
	}

	e.Phase = PhaseRoundReveal
	return events, nil
}

// NextTurn advances from round_reveal to the next turn (swapping teams unless Catch-Up Bonus triggered!).
func (e *Engine) NextTurn() ([]Event, error) {
	if e.Phase != PhaseRoundReveal {
		return nil, errors.New("next turn is only available after reveal")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.EffectiveMode == ModeTeams && !e.CatchUpTriggered {
		if e.ActiveTeam == TeamSolar {
			e.ActiveTeam = TeamPulse
		} else {
			e.ActiveTeam = TeamSolar
		}
	}
	return e.beginTurn()
}

// CoopRatingLabel maps final Co-op Hive-Mind score to a fun rank badge.
func CoopRatingLabel(score int) string {
	switch {
	case score >= 24:
		return "PURE HIVE MIND"
	case score >= 18:
		return "TELEPATHIC SYNC"
	case score >= 12:
		return "TUNED IN"
	default:
		return "STATIC INTERFERENCE"
	}
}

func (e *Engine) drawCard() SpectrumCard {
	pool := FilterByPacks(e.Options.Packs)
	var avail []SpectrumCard
	for _, c := range pool {
		if !e.usedCardIDs[c.ID] {
			avail = append(avail, c)
		}
	}
	if len(avail) == 0 {
		e.usedCardIDs = make(map[string]bool)
		avail = pool
	}
	pick := avail[e.rng.Intn(len(avail))]
	e.usedCardIDs[pick.ID] = true
	return pick
}

func (e *Engine) playerByID(id string) *Player {
	for _, p := range e.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (e *Engine) teamCount(t Team) int {
	n := 0
	for _, p := range e.Players {
		if p.Team == t {
			n++
		}
	}
	return n
}

func (e *Engine) teamPlayers(t Team) []*Player {
	var out []*Player
	for _, p := range e.Players {
		if p.Team == t {
			out = append(out, p)
		}
	}
	return out
}
