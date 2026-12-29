// Package midnightswap implements the pure, deterministic rules engine and
// zero-secret-leakage projections for Midnight Swap (PartyBox's Gothic
// lantern-noir rapid social deduction game inspired by One Night Ultimate Werewolf).
package midnightswap

import "time"

const (
	MinPlayers       = 3
	MaxPlayers       = 10
	CenterCount      = 3
	DefaultDebateSec = 240 // 4 minutes
	IntroTotalStages = 4
)

// ViewerRole identifies TV vs Player projection.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Team is the winning allegiance of a role card.
type Team string

const (
	TeamTown   Team = "town"
	TeamShadow Team = "shadow"
	TeamSolo   Team = "solo"
)

// Role identifies one of the 11 original Midnight Swap character roles.
type Role string

const (
	RoleShadow      Role = "shadow"      // 2x — Team Shadow; sees other Shadow, or lone Shadow peeks 1 Center card
	RoleAcolyte     Role = "acolyte"     // 1x — Team Shadow; sees Shadows (Shadows don't see Acolyte)
	RoleTwin        Role = "twin"        // 2x — Team Town; sees other Lantern Twin
	RoleOracle      Role = "oracle"      // 1x — Team Town; peeks 1 player OR 2 Center cards
	RolePickpocket  Role = "pickpocket"  // 1x — Team Town*; steals & swaps 1 player's card and views new card
	RoleTrickster   Role = "trickster"   // 1x — Team Town; swaps 2 other players' cards blindly
	RoleSleepwalker Role = "sleepwalker" // 1x — Team Town*; swaps own card blindly with 1 Center card
	RoleNightOwl    Role = "nightowl"    // 1x — Team Town; wakes last and peeks own final card
	RoleVigilante   Role = "vigilante"   // 1x — Team Town; passive; if eliminated, vote target also dies
	RoleJester      Role = "jester"      // 1x — Team Solo; passive; wins if eliminated
	RoleTownsfolk   Role = "townsfolk"   // up to 3x — Team Town; passive
)

// CanonicalWakeOrder defines the exact official night execution sequence.
var CanonicalWakeOrder = []Role{
	RoleShadow,
	RoleAcolyte,
	RoleTwin,
	RoleOracle,
	RolePickpocket,
	RoleTrickster,
	RoleSleepwalker,
	RoleNightOwl,
}

// RoleMeta holds display metadata for one role.
type RoleMeta struct {
	ID        Role   `json:"id"`
	Name      string `json:"name"`
	Team      Team   `json:"team"`
	Icon      string `json:"icon"`
	WakeOrder int    `json:"wake_order"` // 1..8, or 0 for passive
	Summary   string `json:"summary"`
}

func RoleInfo(r Role) RoleMeta {
	switch r {
	case RoleShadow:
		return RoleMeta{ID: r, Name: "Shadow", Team: TeamShadow, Icon: "🐺", WakeOrder: 1, Summary: "See fellow Shadow(s). If Lone Shadow, peek 1 Center card."}
	case RoleAcolyte:
		return RoleMeta{ID: r, Name: "Acolyte", Team: TeamShadow, Icon: "🕯️", WakeOrder: 2, Summary: "See who the Shadows are—they don't know you!"}
	case RoleTwin:
		return RoleMeta{ID: r, Name: "Lantern Twin", Team: TeamTown, Icon: "🏮", WakeOrder: 3, Summary: "See your fellow Lantern Twin (or know they're in the Center)."}
	case RoleOracle:
		return RoleMeta{ID: r, Name: "Oracle", Team: TeamTown, Icon: "👁️", WakeOrder: 4, Summary: "Inspect 1 other player's card OR 2 Center cards."}
	case RolePickpocket:
		return RoleMeta{ID: r, Name: "Pickpocket", Team: TeamTown, Icon: "🧤", WakeOrder: 5, Summary: "Swap cards with 1 player and view your new role (and new team!)."}
	case RoleTrickster:
		return RoleMeta{ID: r, Name: "Trickster", Team: TeamTown, Icon: "🃏", WakeOrder: 6, Summary: "Swap two OTHER players' cards blindly without peeking."}
	case RoleSleepwalker:
		return RoleMeta{ID: r, Name: "Sleepwalker", Team: TeamTown, Icon: "🌙", WakeOrder: 7, Summary: "Must blindly swap your card with 1 Center card without looking!"}
	case RoleNightOwl:
		return RoleMeta{ID: r, Name: "Night Owl", Team: TeamTown, Icon: "🦉", WakeOrder: 8, Summary: "Wake last and peek at your own final card to see if you were swapped!"}
	case RoleVigilante:
		return RoleMeta{ID: r, Name: "Vigilante", Team: TeamTown, Icon: "🏹", WakeOrder: 0, Summary: "Passive: if voted out, whoever you voted for ALSO dies!"}
	case RoleJester:
		return RoleMeta{ID: r, Name: "Jester", Team: TeamSolo, Icon: "🎭", WakeOrder: 0, Summary: "Solo chaos: you WIN if the village votes to eliminate you!"}
	default:
		return RoleMeta{ID: RoleTownsfolk, Name: "Townsfolk", Team: TeamTown, Icon: "🛡️", WakeOrder: 0, Summary: "No night power—catch lies and expose the Shadows!"}
	}
}

// Preset selects a balanced N+3 role composition.
type Preset string

const (
	PresetClassic  Preset = "classic"
	PresetFullMoon Preset = "full_moon"
	PresetTwilight Preset = "twilight"
)

// Phase is the state-machine stage of a Midnight Swap round.
type Phase string

const (
	PhaseLobby     Phase = "lobby"
	PhaseIntro     Phase = "intro"
	PhaseDealPeek  Phase = "deal_peek"
	PhaseNight     Phase = "night"
	PhaseDayDebate Phase = "day_debate"
	PhaseVote      Phase = "vote"
	PhaseReveal    Phase = "reveal"
)

// Options configures a Midnight Swap match.
type Options struct {
	Preset         Preset `json:"preset"`
	DebateTimerSec int    `json:"debate_timer_sec"` // 0 = no timer, else seconds (default 240)
	SkipIntro      bool   `json:"skip_intro"`
}

func DefaultOptions() Options {
	return Options{
		Preset:         PresetClassic,
		DebateTimerSec: DefaultDebateSec,
		SkipIntro:      false,
	}
}

// NightActionInput is submitted by the active Night Role holder(s).
type NightActionInput struct {
	Action        string   `json:"action"` // "ack", "peek_player", "peek_center", "swap_pickpocket", "swap_trickster", "swap_sleepwalker", "skip"
	TargetIDs     []string `json:"target_ids,omitempty"`
	CenterIndices []int    `json:"center_indices,omitempty"`
}

// NightReplayEntry logs one step of the night for the post-vote TV Replay!
type NightReplayEntry struct {
	Step      int    `json:"step"`
	Role      Role   `json:"role"`
	RoleName  string `json:"role_name"`
	Icon      string `json:"icon"`
	ActorName string `json:"actor_name"`
	Summary   string `json:"summary"`
}

// Player stores server-side seat state.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Connected      bool
	ReconnectToken string

	StartingRole Role
	CurrentRole  Role
	ReadyNight   bool
	NightDone    bool
	NightLog     []string // strictly private intel learned by this player at night
	ReadyVote    bool
	VoteTargetID string
	Eliminated   bool
}

// Event is emitted for TV audio/animations and CLI streams.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// PlayerPublicView is the safe public representation of one player.
// ZERO-SECRET-LEAKAGE: StartingRole, CurrentRole, VoteTargetID are ONLY populated on PhaseReveal!
type PlayerPublicView struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	Seat         int    `json:"seat"`
	Connected    bool   `json:"connected"`
	ReadyNight   bool   `json:"ready_night"`
	ReadyVote    bool   `json:"ready_vote"`
	HasVoted     bool   `json:"has_voted"`
	Eliminated   bool   `json:"eliminated"`
	VotesAgainst int    `json:"votes_against,omitempty"`
	StartingRole Role   `json:"starting_role,omitempty"`
	CurrentRole  Role   `json:"current_role,omitempty"`
	Swapped      bool   `json:"swapped,omitempty"`
	VoteTargetID string `json:"vote_target_id,omitempty"`
	Won          bool   `json:"won,omitempty"`
}

// SelfView holds strictly scoped private state for one player's phone.
type SelfView struct {
	PlayerID       string   `json:"player_id"`
	Name           string   `json:"name"`
	Avatar         string   `json:"avatar"`
	Seat           int      `json:"seat"`
	StartingRole   Role     `json:"starting_role,omitempty"`
	StartingMeta   RoleMeta `json:"starting_meta"`
	NightLog       []string `json:"night_log,omitempty"`
	IsActiveNight  bool     `json:"is_active_night"`
	IsLoneShadow   bool     `json:"is_lone_shadow"`
	CanReadyNight  bool     `json:"can_ready_night"`
	CanActNight    bool     `json:"can_act_night"`
	CanReadyVote   bool     `json:"can_ready_vote"`
	CanVote        bool     `json:"can_vote"`
	MyVoteTargetID string   `json:"my_vote_target_id,omitempty"`
}

// GameView is the viewer-scoped snapshot broadcast over WebSocket.
type GameView struct {
	RoomCode          string             `json:"room_code"`
	Phase             Phase              `json:"phase"`
	Paused            bool               `json:"paused"`
	IntroStage        int                `json:"intro_stage"`
	IntroTotalStages  int                `json:"intro_total_stages"`
	Options           Options            `json:"options"`
	RolePool          []RoleMeta         `json:"role_pool,omitempty"`
	NightStepIdx      int                `json:"night_step_idx"`
	NightTotalSteps   int                `json:"night_total_steps"`
	ActiveNightRole   Role               `json:"active_night_role,omitempty"`
	ActiveNightMeta   *RoleMeta          `json:"active_night_meta,omitempty"`
	DebateEndsAt      *time.Time         `json:"debate_ends_at,omitempty"`
	DebateRemainingMs int64              `json:"debate_remaining_ms,omitempty"`
	// Revealed ONLY on PhaseReveal:
	CenterCards   []RoleMeta         `json:"center_cards,omitempty"`
	NightReplay   []NightReplayEntry `json:"night_replay,omitempty"`
	EliminatedIDs []string           `json:"eliminated_ids,omitempty"`
	WinningTeams  []Team             `json:"winning_teams,omitempty"`
	WinnerIDs     []string           `json:"winner_ids,omitempty"`
	OutcomeTitle  string             `json:"outcome_title,omitempty"`
	OutcomeDetail string             `json:"outcome_detail,omitempty"`
	Players       []PlayerPublicView `json:"players"`
	Self          *SelfView          `json:"self,omitempty"`
}
