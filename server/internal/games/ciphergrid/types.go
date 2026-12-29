package ciphergrid

const (
	MinPlayers       = 2
	MaxPlayers       = 10
	BoardSize        = 25
	IntroTotalStages = 4
	UnlimitedCount   = -1
)

// ViewerRole identifies TV vs Player projection.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Mode selects Team Clash (4-10p) vs Co-op Black Ops (2-10p, auto for 2-3p).
type Mode string

const (
	ModeTeams Mode = "teams"
	ModeCoop  Mode = "coop"
)

// Team identifies Crimson Cell vs Cobalt Cell.
type Team string

const (
	TeamCrimson Team = "crimson"
	TeamCobalt  Team = "cobalt"
)

// Role identifies Handler (Spymaster) vs Field Agent (Operative).
type Role string

const (
	RoleHandler Role = "handler"
	RoleAgent   Role = "agent"
)

// TileColor is the secret allegiance of each tile on the 5x5 grid.
type TileColor string

const (
	ColorHidden    TileColor = "hidden"
	ColorCrimson   TileColor = "crimson"
	ColorCobalt    TileColor = "cobalt"
	ColorBystander TileColor = "bystander"
	ColorBlackout  TileColor = "blackout"
)

// Phase is the state-machine stage of a Cipher Grid match.
type Phase string

const (
	PhaseLobby     Phase = "lobby"
	PhaseIntro     Phase = "intro"
	PhaseClueTurn  Phase = "clue_turn"
	PhaseGuessTurn Phase = "guess_turn"
	PhaseGameOver  Phase = "game_over"
)

// WinReason explains how a Cipher Grid match concluded.
type WinReason string

const (
	WinReasonNone        WinReason = ""
	WinReasonAllCleared  WinReason = "all_agents_cleared"
	WinReasonBlackoutHit WinReason = "blackout_triggered"
	WinReasonCoopCleared WinReason = "coop_agents_cleared"
	WinReasonCoopTimeout WinReason = "coop_rival_finished"
)

// Options configures a Cipher Grid match.
type Options struct {
	Mode      Mode     `json:"mode"` // auto-defaults to coop for 2-3p
	Packs     []string `json:"packs"`
	SkipIntro bool     `json:"skip_intro"`
}

func DefaultOptions() Options {
	return Options{
		Mode:      ModeTeams,
		Packs:     DefaultPackIDs(),
		SkipIntro: false,
	}
}

// Player stores server-side seat state for Cipher Grid.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Team           Team
	Role           Role
	Connected      bool
	ReconnectToken string
}

// BoardTile stores the authoritative state of one 5x5 tile.
type BoardTile struct {
	Index      int
	Word       string
	Color      TileColor
	Revealed   bool
	RevealedBy string
}

// ClueRecord logs one Handler clue + every tile revealed during that turn.
type ClueRecord struct {
	TurnNumber  int       `json:"turn_number"`
	Team        Team      `json:"team"`
	HandlerID   string    `json:"handler_id"`
	HandlerName string    `json:"handler_name"`
	Word        string    `json:"word"`
	Count       int       `json:"count"` // 1..9, 0, or -1 (Unlimited)
	Reveals     []RevealLog `json:"reveals,omitempty"`
}

// RevealLog records one tile flip within a turn.
type RevealLog struct {
	Index      int       `json:"index"`
	Word       string    `json:"word"`
	Color      TileColor `json:"color"`
	ByPlayer   string    `json:"by_player"`
	ByName     string    `json:"by_name"`
}

// Event is emitted for TV audio/animations and CLI streams.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// TileView is the safe public representation of one tile on the 5x5 board.
// SECURITY: Color is ALWAYS ColorHidden while Revealed == false (except after game_over).
type TileView struct {
	Index       int       `json:"index"`
	Word        string    `json:"word"`
	Revealed    bool      `json:"revealed"`
	Color       TileColor `json:"color"`
	RevealedBy  string    `json:"revealed_by,omitempty"`
	MarkedBy    []string  `json:"marked_by,omitempty"` // player IDs currently eyeing this tile
}

// PlayerPublicView is the safe public view of one player.
type PlayerPublicView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Avatar    string `json:"avatar"`
	Seat      int    `json:"seat"`
	Team      Team   `json:"team"`
	Role      Role   `json:"role"`
	Connected bool   `json:"connected"`
}

// SelfView holds strictly scoped private state for one player's phone.
// SECURITY: KeyColors is ONLY populated when Role == RoleHandler!
type SelfView struct {
	PlayerID       string      `json:"player_id"`
	Name           string      `json:"name"`
	Avatar         string      `json:"avatar"`
	Seat           int         `json:"seat"`
	Team           Team        `json:"team"`
	Role           Role        `json:"role"`
	KeyColors      []TileColor `json:"key_colors,omitempty"` // ONLY for Handlers!
	CanSubmitClue  bool        `json:"can_submit_clue"`
	CanMarkTile    bool        `json:"can_mark_tile"`
	CanRevealTile  bool        `json:"can_reveal_tile"`
	CanPassTurn    bool        `json:"can_pass_turn"`
	MyMarkedTile   *int        `json:"my_marked_tile,omitempty"`
}

// GameView is the viewer-scoped snapshot broadcast over WebSocket.
type GameView struct {
	RoomCode          string             `json:"room_code"`
	Phase             Phase              `json:"phase"`
	Paused            bool               `json:"paused"`
	TurnNumber        int                `json:"turn_number"`
	IntroStage        int                `json:"intro_stage"`
	IntroTotalStages  int                `json:"intro_total_stages"`
	Options           Options            `json:"options"`
	EffectiveMode     Mode               `json:"effective_mode"`
	Players           []PlayerPublicView `json:"players"`
	StartingTeam      Team               `json:"starting_team,omitempty"`
	ActiveTeam        Team               `json:"active_team,omitempty"`
	ActiveHandlerID   string             `json:"active_handler_id,omitempty"`
	ActiveHandlerName string             `json:"active_handler_name,omitempty"`
	Tiles             []TileView         `json:"tiles,omitempty"`
	CrimsonRemaining  int                `json:"crimson_remaining"`
	CobaltRemaining   int                `json:"cobalt_remaining"`
	CrimsonTotal      int                `json:"crimson_total"`
	CobaltTotal       int                `json:"cobalt_total"`
	CurrentClueWord   string             `json:"current_clue_word,omitempty"`
	CurrentClueCount  int                `json:"current_clue_count"` // 1..9, 0, or -1 (Unlimited)
	GuessesMade       int                `json:"guesses_made"`
	GuessesAllowed    int                `json:"guesses_allowed"` // -1 = unlimited, else N+1
	LastReveal        *RevealLog         `json:"last_reveal,omitempty"`
	WinnerTeam        Team               `json:"winner_team,omitempty"`
	WinReason         WinReason          `json:"win_reason,omitempty"`
	CoopWon           bool               `json:"coop_won,omitempty"`
	CoopRating        string             `json:"coop_rating,omitempty"`
	History           []ClueRecord       `json:"history,omitempty"`
	Self              *SelfView          `json:"self,omitempty"`
}
