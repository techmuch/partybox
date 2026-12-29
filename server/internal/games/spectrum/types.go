package spectrum

const (
	MinPlayers          = 2
	MaxPlayers          = 10
	DefaultTargetScore  = 10
	DefaultCoopCards    = 7
	CoopWinThreshold    = 18
	IntroTotalStages    = 4
	BullseyeHalfWidth   = 2.5
	InnerHalfWidth      = 7.5
	OuterHalfWidth      = 12.5
)

// ViewerRole identifies TV vs Player projection.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Mode selects Team Clash (4-10p) vs Co-op Hive-Mind (2-10p).
type Mode string

const (
	ModeTeams Mode = "teams"
	ModeCoop  Mode = "coop"
)

// Team identifies the two opposing teams in ModeTeams.
type Team string

const (
	TeamSolar Team = "solar" // Team 1 (Amber)
	TeamPulse Team = "pulse" // Team 2 (Cyan)
)

// BetSide is the opposing team's Left/Right prediction relative to the locked needle.
type BetSide string

const (
	BetNone  BetSide = ""
	BetLeft  BetSide = "left"
	BetRight BetSide = "right"
)

// Phase is the state-machine stage of a Spectrum Dial match.
type Phase string

const (
	PhaseLobby       Phase = "lobby"
	PhaseIntro       Phase = "intro"
	PhasePsychicClue Phase = "psychic_clue"
	PhaseDialTurn    Phase = "dial_turn"
	PhaseRivalBet    Phase = "rival_bet"
	PhaseRoundReveal Phase = "round_reveal"
	PhaseGameOver    Phase = "game_over"
)

// Options configures a Spectrum Dial match.
type Options struct {
	Mode         Mode     `json:"mode"` // auto-defaults to coop for 2-3p, teams for 4+
	TargetScore  int      `json:"target_score"`
	Packs        []string `json:"packs"`
	SkipIntro    bool     `json:"skip_intro"`
	TypedClues   bool     `json:"typed_clues"` // false = spoken aloud default
	CatchUpRule  bool     `json:"catch_up_rule"`
}

func DefaultOptions() Options {
	return Options{
		Mode:        ModeTeams,
		TargetScore: DefaultTargetScore,
		Packs:       DefaultPackIDs(),
		SkipIntro:   false,
		TypedClues:  false,
		CatchUpRule: true,
	}
}

// Player stores server-side seat state for Spectrum Dial.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Team           Team
	Connected      bool
	ReconnectToken string
}

// RoundRecord archives one completed Spectrum Dial turn.
type RoundRecord struct {
	RoundNumber   int          `json:"round_number"`
	ActiveTeam    Team         `json:"active_team"`
	PsychicID     string       `json:"psychic_id"`
	PsychicName   string       `json:"psychic_name"`
	Card          SpectrumCard `json:"card"`
	ClueText      string       `json:"clue_text,omitempty"`
	TargetPos     float64      `json:"target_pos"`
	DialPos       float64      `json:"dial_pos"`
	PointsScored  int          `json:"points_scored"`
	RivalBet      BetSide      `json:"rival_bet,omitempty"`
	RivalScored   int          `json:"rival_scored"`
	CatchUpBonus  bool         `json:"catch_up_bonus"`
	CoopBonusCard bool         `json:"coop_bonus_card"`
}

// Event is emitted for TV audio/animations and CLI streams.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// PlayerPublicView is the safe public representation of a player.
type PlayerPublicView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Avatar    string `json:"avatar"`
	Seat      int    `json:"seat"`
	Team      Team   `json:"team"`
	Connected bool   `json:"connected"`
	IsPsychic bool   `json:"is_psychic"`
}

// SelfView holds strictly scoped private state for one player's phone.
type SelfView struct {
	PlayerID       string   `json:"player_id"`
	Name           string   `json:"name"`
	Avatar         string   `json:"avatar"`
	Seat           int      `json:"seat"`
	Team           Team     `json:"team"`
	IsPsychic      bool     `json:"is_psychic"`
	TargetPos      *float64 `json:"target_pos,omitempty"` // ONLY populated for the active Psychic!
	CanSubmitClue  bool     `json:"can_submit_clue"`
	CanTuneDial    bool     `json:"can_tune_dial"`
	CanLockDial    bool     `json:"can_lock_dial"`
	CanBetSide     bool     `json:"can_bet_side"`
	MyDialPos      *float64 `json:"my_dial_pos,omitempty"`
	MyBetSide      BetSide  `json:"my_bet_side,omitempty"`
}

// GameView is the viewer-scoped snapshot broadcast over WebSocket.
type GameView struct {
	RoomCode          string              `json:"room_code"`
	Phase             Phase               `json:"phase"`
	Paused            bool                `json:"paused"`
	RoundNumber       int                 `json:"round_number"`
	Overtime          bool                `json:"overtime"`
	IntroStage        int                 `json:"intro_stage"`
	IntroTotalStages  int                 `json:"intro_total_stages"`
	Options           Options             `json:"options"`
	EffectiveMode     Mode                `json:"effective_mode"`
	Players           []PlayerPublicView  `json:"players"`
	ActiveTeam        Team                `json:"active_team"`
	PsychicID         string              `json:"psychic_id,omitempty"`
	PsychicName       string              `json:"psychic_name,omitempty"`
	Card              *SpectrumCard       `json:"card,omitempty"`
	ClueText          string              `json:"clue_text,omitempty"`
	DialPos           float64             `json:"dial_pos"` // 0..100 live needle position
	LiveDialPicks     map[string]float64  `json:"live_dial_picks,omitempty"`
	RivalBet          BetSide             `json:"rival_bet,omitempty"`
	RivalBetVotes     map[string]BetSide  `json:"rival_bet_votes,omitempty"`
	// Revealed ONLY in PhaseRoundReveal and PhaseGameOver:
	TargetPos         *float64            `json:"target_pos,omitempty"`
	LastPointsScored  int                 `json:"last_points_scored"`
	LastRivalScored   int                 `json:"last_rival_scored"`
	CatchUpTriggered  bool                `json:"catch_up_triggered"`
	CoopBonusCard     bool                `json:"coop_bonus_card"`
	// Scoreboards
	SolarScore        int                 `json:"solar_score"`
	PulseScore        int                 `json:"pulse_score"`
	CoopScore         int                 `json:"coop_score"`
	CoopCardsLeft     int                 `json:"coop_cards_left"`
	CoopRating        string              `json:"coop_rating,omitempty"`
	WinnerTeam        Team                `json:"winner_team,omitempty"` // "solar", "pulse", or ""
	CoopWon           bool                `json:"coop_won,omitempty"`
	History           []RoundRecord       `json:"history,omitempty"`
	Self              *SelfView           `json:"self,omitempty"`
}
