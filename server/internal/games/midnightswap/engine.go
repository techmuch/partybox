package midnightswap

import (
	"crypto/rand"
	"errors"
	"fmt"
	mrand "math/rand"
	"strings"
	"time"
)

const antiOracleStepDuration = 4500 * time.Millisecond

// Engine is the pure, deterministic state machine for Midnight Swap.
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	Players    []*Player
	IntroStage int

	RolePool     []Role
	CenterCards  []Role // exactly 3 center cards
	NightSteps   []Role // subset of CanonicalWakeOrder present in RolePool
	NightStepIdx int
	StepAutoAt   time.Time // non-zero when current Night role is unassigned (Anti-Oracle timing shield!)

	DebateEndsAt   time.Time
	DebatePausedMs int64

	NightReplay   []NightReplayEntry
	EliminatedIDs []string
	WinningTeams  []Team
	WinnerIDs     []string
	OutcomeTitle  string
	OutcomeDetail string

	nowFn func() time.Time
	rng   *mrand.Rand
}

// NewEngine creates a fresh Midnight Swap lobby engine.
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
		RoomCode: roomCode,
		Phase:    PhaseLobby,
		Options:  DefaultOptions(),
		nowFn:    time.Now,
		rng:      rng,
	}
}

func (e *Engine) now() time.Time {
	if e.nowFn != nil {
		return e.nowFn()
	}
	return time.Now()
}

func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only add players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("Midnight Swap supports up to %d players", MaxPlayers)
	}
	e.Players = append(e.Players, &Player{
		ID:             id,
		Name:           name,
		Avatar:         avatar,
		Seat:           len(e.Players),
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

// OptionsPatch allows partial updates via host.set_options.
type OptionsPatch struct {
	Preset         *Preset
	DebateTimerSec *int
	SkipIntro      *bool
}

func (e *Engine) SetOptions(patch OptionsPatch) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in lobby")
	}
	if patch.Preset != nil {
		switch *patch.Preset {
		case PresetClassic, PresetFullMoon, PresetTwilight:
			e.Options.Preset = *patch.Preset
		default:
			return nil, fmt.Errorf("invalid preset %q", *patch.Preset)
		}
	}
	if patch.DebateTimerSec != nil {
		v := *patch.DebateTimerSec
		if v < 0 {
			v = 0
		}
		if v > 600 {
			v = 600
		}
		e.Options.DebateTimerSec = v
	}
	if patch.SkipIntro != nil {
		e.Options.SkipIntro = *patch.SkipIntro
	}
	return []Event{{Kind: "options_updated"}}, nil
}

// BuildRoleDeck builds an exact N+3 balanced role pool for preset and playerCount.
func BuildRoleDeck(preset Preset, playerCount int) []Role {
	need := playerCount + CenterCount
	var priority []Role
	switch preset {
	case PresetFullMoon:
		priority = []Role{
			RoleShadow, RoleShadow,
			RoleOracle, RolePickpocket, RoleTrickster,
			RoleAcolyte, RoleJester, RoleVigilante,
			RoleSleepwalker, RoleNightOwl,
			RoleTwin, RoleTwin, RoleTownsfolk,
		}
	case PresetTwilight:
		priority = []Role{
			RoleShadow, RoleShadow,
			RolePickpocket, RoleTrickster, RoleSleepwalker,
			RoleNightOwl, RoleJester, RoleAcolyte,
			RoleOracle, RoleVigilante,
			RoleTwin, RoleTwin, RoleTownsfolk,
		}
	default: // PresetClassic
		priority = []Role{
			RoleShadow, RoleShadow,
			RoleOracle, RolePickpocket, RoleTrickster, RoleTownsfolk,
			RoleSleepwalker, RoleNightOwl,
			RoleVigilante, RoleJester,
			RoleTwin, RoleTwin, RoleAcolyte,
		}
	}
	if need <= len(priority) {
		out := append([]Role(nil), priority[:need]...)
		// Never include only 1 Lantern Twin — replace lonely Twin with Townsfolk!
		twins := 0
		for _, r := range out {
			if r == RoleTwin {
				twins++
			}
		}
		if twins == 1 {
			for i, r := range out {
				if r == RoleTwin {
					out[i] = RoleTownsfolk
				}
			}
		}
		return out
	}
	out := append([]Role(nil), priority...)
	for len(out) < need {
		out = append(out, RoleTownsfolk)
	}
	return out
}

func (e *Engine) StartGame() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("game can only be started from lobby")
	}
	if len(e.Players) < MinPlayers || len(e.Players) > MaxPlayers {
		return nil, fmt.Errorf("Midnight Swap requires %d to %d players (currently %d)", MinPlayers, MaxPlayers, len(e.Players))
	}
	e.Paused = false
	if !e.Options.SkipIntro {
		e.Phase = PhaseIntro
		e.IntroStage = 0
		return []Event{{Kind: "intro_started"}}, nil
	}
	return e.dealAndStartPeek(), nil
}

func (e *Engine) AdvanceIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	e.IntroStage++
	if e.IntroStage >= IntroTotalStages {
		return e.dealAndStartPeek(), nil
	}
	return []Event{{Kind: "intro_advanced", Data: map[string]any{"stage": e.IntroStage}}}, nil
}

func (e *Engine) SkipIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	return e.dealAndStartPeek(), nil
}

func (e *Engine) SetPaused(paused bool) ([]Event, error) {
	if e.Phase == PhaseLobby || e.Phase == PhaseReveal {
		return nil, errors.New("cannot pause in lobby or reveal")
	}
	if e.Paused == paused {
		return nil, nil
	}
	e.Paused = paused
	if e.Phase == PhaseDayDebate && e.Options.DebateTimerSec > 0 {
		if paused {
			rem := time.Until(e.DebateEndsAt).Milliseconds()
			if rem < 0 {
				rem = 0
			}
			e.DebatePausedMs = rem
		} else {
			e.DebateEndsAt = e.now().Add(time.Duration(e.DebatePausedMs) * time.Millisecond)
		}
	}
	if paused {
		return []Event{{Kind: "game_paused"}}, nil
	}
	return []Event{{Kind: "game_resumed"}}, nil
}

func (e *Engine) PlayAgain(keepSeats bool) ([]Event, error) {
	e.Phase = PhaseLobby
	e.Paused = false
	e.RolePool = nil
	e.CenterCards = nil
	e.NightSteps = nil
	e.NightStepIdx = 0
	e.NightReplay = nil
	e.EliminatedIDs = nil
	e.WinningTeams = nil
	e.WinnerIDs = nil
	e.OutcomeTitle = ""
	e.OutcomeDetail = ""
	for _, p := range e.Players {
		p.StartingRole = ""
		p.CurrentRole = ""
		p.ReadyNight = false
		p.NightDone = false
		p.NightLog = nil
		p.ReadyVote = false
		p.VoteTargetID = ""
		p.Eliminated = false
	}
	if !keepSeats {
		e.rng.Shuffle(len(e.Players), func(i, j int) { e.Players[i], e.Players[j] = e.Players[j], e.Players[i] })
		for i, p := range e.Players {
			p.Seat = i
		}
	}
	return []Event{{Kind: "returned_to_lobby"}}, nil
}

func (e *Engine) dealAndStartPeek() []Event {
	pool := BuildRoleDeck(e.Options.Preset, len(e.Players))
	e.RolePool = append([]Role(nil), pool...)

	shuffled := append([]Role(nil), pool...)
	e.rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	for i, p := range e.Players {
		r := shuffled[i]
		p.StartingRole = r
		p.CurrentRole = r
		p.ReadyNight = false
		p.NightDone = false
		p.NightLog = nil
		p.ReadyVote = false
		p.VoteTargetID = ""
		p.Eliminated = false
	}
	e.CenterCards = append([]Role(nil), shuffled[len(e.Players):len(e.Players)+CenterCount]...)

	// Build canonical wake steps for roles present in RolePool.
	inPool := make(map[Role]bool, len(e.RolePool))
	for _, r := range e.RolePool {
		inPool[r] = true
	}
	e.NightSteps = nil
	for _, r := range CanonicalWakeOrder {
		if inPool[r] {
			e.NightSteps = append(e.NightSteps, r)
		}
	}
	e.NightStepIdx = 0
	e.NightReplay = nil
	e.EliminatedIDs = nil
	e.WinningTeams = nil
	e.WinnerIDs = nil
	e.OutcomeTitle = ""
	e.OutcomeDetail = ""
	e.Phase = PhaseDealPeek

	return []Event{{Kind: "ms_dealt", Data: map[string]any{"role_count": len(e.RolePool)}}}
}

// ReadyNight confirms a player has viewed their starting role card before Dusk falls.
func (e *Engine) ReadyNight(playerID string) ([]Event, error) {
	if e.Phase != PhaseDealPeek {
		return nil, errors.New("not in starting-role peek phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	p.ReadyNight = true
	for _, pl := range e.Players {
		if !pl.ReadyNight {
			return []Event{{Kind: "ms_ready_night", Data: map[string]any{"player_id": playerID}}}, nil
		}
	}
	return e.beginNight(), nil
}

func (e *Engine) beginNight() []Event {
	e.Phase = PhaseNight
	e.NightStepIdx = 0
	return e.prepareNightStep()
}

func (e *Engine) activeNightRole() Role {
	if e.Phase != PhaseNight || e.NightStepIdx < 0 || e.NightStepIdx >= len(e.NightSteps) {
		return ""
	}
	return e.NightSteps[e.NightStepIdx]
}

func (e *Engine) actorsForRole(role Role) []*Player {
	var out []*Player
	for _, p := range e.Players {
		if p.StartingRole == role {
			out = append(out, p)
		}
	}
	return out
}

func (e *Engine) prepareNightStep() []Event {
	if e.NightStepIdx >= len(e.NightSteps) {
		return e.beginDayDebate()
	}
	role := e.NightSteps[e.NightStepIdx]
	actors := e.actorsForRole(role)
	for _, p := range e.Players {
		p.NightDone = false
	}

	// Pre-populate automatic sight intel for passive-info wake roles (Shadow pack, Acolyte, Lantern Twins, Night Owl)
	// so their phone immediately displays what they see when they wake!
	switch role {
	case RoleShadow:
		if len(actors) >= 2 {
			for _, a := range actors {
				var mates []string
				for _, other := range actors {
					if other.ID != a.ID {
						mates = append(mates, other.Name)
					}
				}
				a.NightLog = append(a.NightLog, fmt.Sprintf("Fellow Shadow(s): %s", strings.Join(mates, ", ")))
			}
		}
	case RoleAcolyte:
		shadows := e.actorsForRole(RoleShadow)
		for _, a := range actors {
			if len(shadows) == 0 {
				a.NightLog = append(a.NightLog, "No players hold Shadow — both Shadows are in the Center!")
			} else {
				var names []string
				for _, s := range shadows {
					names = append(names, s.Name)
				}
				a.NightLog = append(a.NightLog, fmt.Sprintf("The Shadow(s) are: %s (they don't know you!)", strings.Join(names, ", ")))
			}
		}
	case RoleTwin:
		for _, a := range actors {
			if len(actors) == 1 {
				a.NightLog = append(a.NightLog, "Your fellow Lantern Twin is sleeping in the Center!")
			} else {
				var mates []string
				for _, other := range actors {
					if other.ID != a.ID {
						mates = append(mates, other.Name)
					}
				}
				a.NightLog = append(a.NightLog, fmt.Sprintf("Your Lantern Twin is: %s", strings.Join(mates, ", ")))
			}
		}
	case RoleNightOwl:
		for _, a := range actors {
			curMeta := RoleInfo(a.CurrentRole)
			if a.CurrentRole == RoleNightOwl {
				a.NightLog = append(a.NightLog, "Checked your card at dawn: you are STILL the Night Owl!")
			} else {
				a.NightLog = append(a.NightLog, fmt.Sprintf("SWAPPED IN THE DARK! Your final card is now %s %s!", curMeta.Icon, curMeta.Name))
			}
		}
	}

	if len(actors) == 0 {
		// Anti-Oracle Timing Shield: hold unassigned Center roles for 4.5s so players
		// can NEVER tell which roles are in the Center from instant skips!
		e.StepAutoAt = e.now().Add(antiOracleStepDuration)
	} else {
		e.StepAutoAt = time.Time{}
	}

	meta := RoleInfo(role)
	return []Event{{
		Kind: "ms_night_step",
		Data: map[string]any{
			"step":      e.NightStepIdx + 1,
			"total":     len(e.NightSteps),
			"role":      role,
			"role_name": meta.Name,
		},
	}}
}

// SubmitNightAction processes the active Night Role holder's secret phone action.
func (e *Engine) SubmitNightAction(playerID string, in NightActionInput) ([]Event, error) {
	if e.Phase != PhaseNight {
		return nil, errors.New("not in Night phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	role := e.activeNightRole()
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if p.StartingRole != role {
		return nil, errors.New("it is not your role's turn to wake")
	}
	if p.NightDone {
		return nil, errors.New("you already completed your night action")
	}

	actors := e.actorsForRole(role)
	meta := RoleInfo(role)

	switch role {
	case RoleShadow:
		isLone := len(actors) == 1
		if isLone && in.Action == "peek_center" {
			if len(in.CenterIndices) != 1 || in.CenterIndices[0] < 0 || in.CenterIndices[0] >= CenterCount {
				return nil, errors.New("choose 1 Center card (0..2) to peek")
			}
			ci := in.CenterIndices[0]
			cm := RoleInfo(e.CenterCards[ci])
			p.NightLog = append(p.NightLog, fmt.Sprintf("Lone Shadow peek — Center #%d is %s %s", ci+1, cm.Icon, cm.Name))
			e.appendReplay(role, p.Name, fmt.Sprintf("Lone Shadow peeked at Center #%d (%s)", ci+1, cm.Name))
		} else {
			if len(actors) >= 2 && len(e.NightReplay) == 0 {
				var names []string
				for _, a := range actors {
					names = append(names, a.Name)
				}
				e.appendReplay(role, strings.Join(names, " & "), "Shadows recognized each other in the dark")
			} else if isLone {
				e.appendReplay(role, p.Name, "Lone Shadow chose not to peek at the Center")
			}
		}

	case RoleAcolyte:
		e.appendReplay(role, p.Name, "Acolyte learned who the Shadows are")

	case RoleTwin:
		// Log once for Lantern Twins
		logged := false
		for _, r := range e.NightReplay {
			if r.Role == RoleTwin {
				logged = true
			}
		}
		if !logged {
			if len(actors) == 1 {
				e.appendReplay(role, p.Name, "Saw that the other Lantern Twin was in the Center")
			} else {
				e.appendReplay(role, actors[0].Name+" & "+actors[1].Name, "Lantern Twins confirmed each other")
			}
		}

	case RoleOracle:
		switch in.Action {
		case "peek_player":
			if len(in.TargetIDs) != 1 || in.TargetIDs[0] == p.ID {
				return nil, errors.New("choose 1 other player to inspect")
			}
			target := e.playerByID(in.TargetIDs[0])
			if target == nil {
				return nil, errors.New("target player not found")
			}
			tm := RoleInfo(target.CurrentRole)
			p.NightLog = append(p.NightLog, fmt.Sprintf("Oracle vision — %s holds %s %s", target.Name, tm.Icon, tm.Name))
			e.appendReplay(role, p.Name, fmt.Sprintf("Inspected %s's card (%s)", target.Name, tm.Name))
		case "peek_center":
			if len(in.CenterIndices) != 2 || in.CenterIndices[0] == in.CenterIndices[1] {
				return nil, errors.New("choose 2 distinct Center cards (0..2)")
			}
			c0, c1 := in.CenterIndices[0], in.CenterIndices[1]
			if c0 < 0 || c0 >= CenterCount || c1 < 0 || c1 >= CenterCount {
				return nil, errors.New("invalid Center card index")
			}
			m0, m1 := RoleInfo(e.CenterCards[c0]), RoleInfo(e.CenterCards[c1])
			p.NightLog = append(p.NightLog, fmt.Sprintf("Oracle vision — Center #%d is %s %s, Center #%d is %s %s",
				c0+1, m0.Icon, m0.Name, c1+1, m1.Icon, m1.Name))
			e.appendReplay(role, p.Name, fmt.Sprintf("Inspected Center #%d (%s) & #%d (%s)", c0+1, m0.Name, c1+1, m1.Name))
		case "skip", "ack":
			e.appendReplay(role, p.Name, "Chose not to use Oracle vision")
		default:
			return nil, errors.New("Oracle must peek_player (1 player) or peek_center (2 center cards)")
		}

	case RolePickpocket:
		if in.Action == "swap_pickpocket" {
			if len(in.TargetIDs) != 1 || in.TargetIDs[0] == p.ID {
				return nil, errors.New("choose 1 other player to steal from")
			}
			target := e.playerByID(in.TargetIDs[0])
			if target == nil {
				return nil, errors.New("target player not found")
			}
			p.CurrentRole, target.CurrentRole = target.CurrentRole, p.CurrentRole
			newMeta := RoleInfo(p.CurrentRole)
			p.NightLog = append(p.NightLog, fmt.Sprintf("Stole %s's card! You are now %s %s (Team: %s)!",
				target.Name, newMeta.Icon, newMeta.Name, strings.ToUpper(string(newMeta.Team))))
			e.appendReplay(role, p.Name, fmt.Sprintf("Swapped with %s and became %s %s!", target.Name, newMeta.Icon, newMeta.Name))
		} else {
			p.NightLog = append(p.NightLog, "Kept your own Pickpocket card (no swap).")
			e.appendReplay(role, p.Name, "Kept their own card (no swap)")
		}

	case RoleTrickster:
		if in.Action == "swap_trickster" {
			if len(in.TargetIDs) != 2 || in.TargetIDs[0] == in.TargetIDs[1] || in.TargetIDs[0] == p.ID || in.TargetIDs[1] == p.ID {
				return nil, errors.New("choose 2 distinct OTHER players to swap")
			}
			t1 := e.playerByID(in.TargetIDs[0])
			t2 := e.playerByID(in.TargetIDs[1])
			if t1 == nil || t2 == nil {
				return nil, errors.New("target player not found")
			}
			t1.CurrentRole, t2.CurrentRole = t2.CurrentRole, t1.CurrentRole
			p.NightLog = append(p.NightLog, fmt.Sprintf("Blindly swapped %s and %s!", t1.Name, t2.Name))
			e.appendReplay(role, p.Name, fmt.Sprintf("Blindly swapped %s ⇄ %s!", t1.Name, t2.Name))
		} else {
			p.NightLog = append(p.NightLog, "Chose not to swap anyone.")
			e.appendReplay(role, p.Name, "Left everyone's cards untouched")
		}

	case RoleSleepwalker:
		if len(in.CenterIndices) != 1 || in.CenterIndices[0] < 0 || in.CenterIndices[0] >= CenterCount {
			return nil, errors.New("Sleepwalker MUST blindly swap with 1 Center card (0..2)")
		}
		ci := in.CenterIndices[0]
		p.CurrentRole, e.CenterCards[ci] = e.CenterCards[ci], p.CurrentRole
		newMeta := RoleInfo(p.CurrentRole)
		p.NightLog = append(p.NightLog, fmt.Sprintf("Blindly traded your card with Center #%d (you don't know what you took!).", ci+1))
		e.appendReplay(role, p.Name, fmt.Sprintf("Blindly traded with Center #%d (became %s %s!)", ci+1, newMeta.Icon, newMeta.Name))

	case RoleNightOwl:
		curMeta := RoleInfo(p.CurrentRole)
		e.appendReplay(role, p.Name, fmt.Sprintf("Woke last and saw they held %s %s", curMeta.Icon, curMeta.Name))

	default:
		_ = meta
	}

	p.NightDone = true

	// Check if all actors for this wake role are done!
	for _, a := range actors {
		if !a.NightDone {
			return []Event{{Kind: "ms_night_action_done", Data: map[string]any{"role": role}}}, nil
		}
	}
	e.NightStepIdx++
	return e.prepareNightStep(), nil
}

// AdvanceNight lets the Host advance PhaseDealPeek -> PhaseNight or skip a stalled Night step.
func (e *Engine) AdvanceNight() ([]Event, error) {
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if e.Phase == PhaseDealPeek {
		return e.beginNight(), nil
	}
	if e.Phase == PhaseNight {
		e.NightStepIdx++
		return e.prepareNightStep(), nil
	}
	return nil, errors.New("not in starting peek or Night phase")
}

func (e *Engine) beginDayDebate() []Event {
	e.Phase = PhaseDayDebate
	e.StepAutoAt = time.Time{}
	if e.Options.DebateTimerSec > 0 {
		e.DebateEndsAt = e.now().Add(time.Duration(e.Options.DebateTimerSec) * time.Second)
	} else {
		e.DebateEndsAt = time.Time{}
	}
	return []Event{{Kind: "ms_dawn_broken", Data: map[string]any{"debate_sec": e.Options.DebateTimerSec}}}
}

// ReadyVote lets a player signal readiness to start the Final Vote during Day Debate.
func (e *Engine) ReadyVote(playerID string) ([]Event, error) {
	if e.Phase != PhaseDayDebate {
		return nil, errors.New("not in Day Debate phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	p.ReadyVote = true
	for _, pl := range e.Players {
		if !pl.ReadyVote {
			return []Event{{Kind: "ms_ready_vote", Data: map[string]any{"player_id": playerID}}}, nil
		}
	}
	return e.StartVote()
}

// StartVote ends Day Debate immediately and opens the Final Elimination Vote.
func (e *Engine) StartVote() ([]Event, error) {
	if e.Phase != PhaseDayDebate {
		return nil, errors.New("not in Day Debate phase")
	}
	e.Phase = PhaseVote
	e.DebateEndsAt = time.Time{}
	for _, p := range e.Players {
		p.VoteTargetID = ""
	}
	return []Event{{Kind: "ms_vote_started"}}, nil
}

// CastVote records a player's secret elimination vote (cannot vote for self).
func (e *Engine) CastVote(playerID, targetID string) ([]Event, error) {
	if e.Phase != PhaseVote {
		return nil, errors.New("not in Final Vote phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if targetID == playerID {
		return nil, errors.New("you cannot vote for yourself")
	}
	if e.playerByID(targetID) == nil {
		return nil, errors.New("invalid vote target")
	}

	p.VoteTargetID = targetID
	votedCount := 0
	for _, pl := range e.Players {
		if pl.VoteTargetID != "" {
			votedCount++
		}
	}
	evs := []Event{{
		Kind: "ms_vote_cast",
		Data: map[string]any{"voted": votedCount, "total": len(e.Players)},
	}}
	if votedCount == len(e.Players) {
		evs = append(evs, e.resolveVotes()...)
	}
	return evs, nil
}

// Tick drives the Anti-Oracle Night auto-advance (for unassigned Center roles)
// and the Day Debate countdown timer!
func (e *Engine) Tick(now time.Time) ([]Event, bool) {
	if e.Paused {
		return nil, false
	}
	if e.Phase == PhaseNight && !e.StepAutoAt.IsZero() && !now.Before(e.StepAutoAt) {
		e.NightStepIdx++
		return e.prepareNightStep(), true
	}
	if e.Phase == PhaseDayDebate && !e.DebateEndsAt.IsZero() && !now.Before(e.DebateEndsAt) {
		evs, err := e.StartVote()
		if err == nil {
			return evs, true
		}
	}
	return nil, false
}

func (e *Engine) resolveVotes() []Event {
	counts := make(map[string]int, len(e.Players))
	maxVotes := 0
	for _, p := range e.Players {
		if p.VoteTargetID != "" {
			counts[p.VoteTargetID]++
			if counts[p.VoteTargetID] > maxVotes {
				maxVotes = counts[p.VoteTargetID]
			}
		}
	}

	elimSet := make(map[string]bool)
	// Official rule: if maxVotes <= 1 (e.g., circle vote!), NO ONE dies!
	if maxVotes >= 2 {
		for _, p := range e.Players {
			if counts[p.ID] == maxVotes {
				elimSet[p.ID] = true
			}
		}
	}

	// Official Vigilante (Hunter) chain rule: if an eliminated player's FINAL role
	// is Vigilante, whoever they voted for ALSO dies immediately!
	for _, p := range e.Players {
		if elimSet[p.ID] && p.CurrentRole == RoleVigilante && p.VoteTargetID != "" {
			elimSet[p.VoteTargetID] = true
		}
	}

	e.EliminatedIDs = nil
	for _, p := range e.Players {
		if elimSet[p.ID] {
			p.Eliminated = true
			e.EliminatedIDs = append(e.EliminatedIDs, p.ID)
		}
	}

	// Evaluate final roles & exact official One Night win conditions!
	shadowsInPlay := 0
	shadowsEliminated := 0
	jesterEliminated := false
	acolyteInPlay := false
	acolyteSurvived := false
	townEliminated := false

	for _, p := range e.Players {
		switch p.CurrentRole {
		case RoleShadow:
			shadowsInPlay++
			if p.Eliminated {
				shadowsEliminated++
			}
		case RoleAcolyte:
			acolyteInPlay = true
			if !p.Eliminated {
				acolyteSurvived = true
			}
		case RoleJester:
			if p.Eliminated {
				jesterEliminated = true
			}
		default:
			if p.Eliminated {
				townEliminated = true
			}
		}
	}

	var winTeams []Team
	var title, detail string

	if jesterEliminated {
		winTeams = append(winTeams, TeamSolo)
	}

	if shadowsInPlay > 0 {
		if shadowsEliminated > 0 {
			winTeams = append(winTeams, TeamTown)
			if jesterEliminated {
				title = "🎭 JESTER & TOWN SHARE VICTORY!"
				detail = "Both the Jester and a Shadow fell at the final vote!"
			} else {
				title = "☀️ TOWN VICTORY!"
				detail = "At least one Shadow was exposed and eliminated!"
			}
		} else if jesterEliminated {
			// Official rule: if Jester dies and NO Shadow dies, ONLY Jester wins!
			title = "🎭 JESTER'S FOLLY — SOLO VICTORY!"
			detail = "The village fell for the Jester's trap! Neither Town nor Shadows win!"
		} else {
			winTeams = append(winTeams, TeamShadow)
			title = "🐺 SHADOWS RULE THE NIGHT!"
			detail = "Every Shadow survived the village vote!"
		}
	} else {
		// 0 Shadows among players (all Shadows were hidden in the 3 Center cards!)
		if len(e.EliminatedIDs) == 0 {
			winTeams = append(winTeams, TeamTown)
			title = "☀️ PEACEFUL VILLAGE VICTORY!"
			detail = "All Shadows were in the Center—and the village spared everyone!"
		} else if jesterEliminated {
			title = "🎭 JESTER'S FOLLY — SOLO VICTORY!"
			detail = "No Shadows were in town, and the village voted out the Jester!"
		} else if acolyteInPlay && acolyteSurvived && townEliminated {
			winTeams = append(winTeams, TeamShadow)
			title = "🕯️ ACOLYTE VICTORY!"
			detail = "No Shadows were in town, yet the Acolyte survived while an innocent fell!"
		} else {
			title = "💀 NO WINNERS!"
			detail = "All Shadows were in the Center—eliminating an innocent loses for everyone!"
		}
	}

	winTeamSet := make(map[Team]bool, len(winTeams))
	for _, t := range winTeams {
		winTeamSet[t] = true
	}
	e.WinningTeams = winTeams
	e.OutcomeTitle = title
	e.OutcomeDetail = detail
	e.WinnerIDs = nil
	for _, p := range e.Players {
		if winTeamSet[RoleInfo(p.CurrentRole).Team] {
			e.WinnerIDs = append(e.WinnerIDs, p.ID)
		}
	}

	e.Phase = PhaseReveal
	return []Event{{
		Kind: "ms_revealed",
		Data: map[string]any{
			"winning_teams": winTeams,
			"eliminated":    len(e.EliminatedIDs),
			"title":         title,
		},
	}}
}

func (e *Engine) appendReplay(role Role, actorName, summary string) {
	meta := RoleInfo(role)
	e.NightReplay = append(e.NightReplay, NightReplayEntry{
		Step:      len(e.NightReplay) + 1,
		Role:      role,
		RoleName:  meta.Name,
		Icon:      meta.Icon,
		ActorName: actorName,
		Summary:   summary,
	})
}

func (e *Engine) playerByID(id string) *Player {
	for _, p := range e.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}
