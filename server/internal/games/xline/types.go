package xline

const (
	MinPlayers       = 2
	MaxPlayers       = 4
	DeckSize         = 100
	InitialHandSize  = 8
	NumCenterRows    = 3
	DefaultRounds    = 2
	IntroTotalStages = 4
)

// CenterRowCaps defines the official X nimmt! / Take a Number capacities: 3, 4, and 5 cards.
var CenterRowCaps = [NumCenterRows]int{3, 4, 5}

// ViewerRole identifies TV vs Player projection.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Phase is the state-machine stage of an X-Line match.
type Phase string

const (
	PhaseLobby        Phase = "lobby"
	PhaseIntro        Phase = "intro"
	PhasePickCard     Phase = "pick_card"
	PhaseChooseRow    Phase = "choose_row"
	PhaseFeedXRow     Phase = "feed_xrow"
	PhaseRoundSummary Phase = "round_summary"
	PhaseGameOver     Phase = "game_over"
)

// Options configures an X-Line match.
type Options struct {
	TotalRounds int  `json:"total_rounds"` // 1, 2 (official default), or 3
	SkipIntro   bool `json:"skip_intro"`
}

func DefaultOptions() Options {
	return Options{
		TotalRounds: DefaultRounds,
		SkipIntro:   false,
	}
}

// Card is one numbered Power Cell (1..100) with its exact Hazard Bolt count.
type Card struct {
	Number int `json:"number"`
	Bolts  int `json:"bolts"`
}

// CardBolts returns the official penalty value (1, 2, 3, 5, or 7).
func CardBolts(n int) int {
	switch {
	case n == 55:
		return 7
	case n%11 == 0:
		return 5
	case n%10 == 0:
		return 3
	case n%5 == 0:
		return 2
	default:
		return 1
	}
}

// Player stores server-side seat state for X-Line.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Connected      bool
	ReconnectToken string
	Hand           []Card
	XRow           []Card // Personal face-up ascending X-Line
	DoublePile     []Card // Cards broken out of X-Line -> DOUBLE (2x) penalty!
	RoundBolts     int
	TotalBolts     int
}

// PendingPlay is one player's revealed card waiting to resolve in ascending order.
type PendingPlay struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	Card       Card   `json:"card"`
	Resolved   bool   `json:"resolved"`
}

// TurnAction logs one card placement or X-Row break for the TV ticker.
type TurnAction struct {
	PlayerID    string `json:"player_id"`
	PlayerName  string `json:"player_name"`
	Card        Card   `json:"card"`
	RowIndex    int    `json:"row_index"`
	TookRow     bool   `json:"took_row"`
	XCardNumber int    `json:"x_card_number,omitempty"`
	XRowBroken  bool   `json:"x_row_broken,omitempty"`
}

// RoundRecord archives one completed round's penalty breakdown.
type RoundRecord struct {
	RoundNumber int            `json:"round_number"`
	RoundBolts  map[string]int `json:"round_bolts"`
	TotalBolts  map[string]int `json:"total_bolts"`
}

// Event is emitted for TV audio/animations and CLI streams.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// CenterRowView summarizes one of the 3 variable-capacity center rows (3 / 4 / 5).
type CenterRowView struct {
	Index      int    `json:"index"`
	Capacity   int    `json:"capacity"`
	Cards      []Card `json:"cards"`
	TotalBolts int    `json:"total_bolts"`
}

// PlayerPublicView exposes safe public info including face-up personal X-Line & 2x pile count.
type PlayerPublicView struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Avatar         string `json:"avatar"`
	Seat           int    `json:"seat"`
	Connected      bool   `json:"connected"`
	CardsLeft      int    `json:"cards_left"`
	XRow           []Card `json:"x_row"`
	XRowBolts      int    `json:"x_row_bolts"`
	DoubleBolts    int    `json:"double_bolts"` // already doubled (2x) live penalty!
	DoubleCards    int    `json:"double_cards"`
	RoundBolts     int    `json:"round_bolts"`
	TotalBolts     int    `json:"total_bolts"`
	HasPicked      bool   `json:"has_picked"`
	IsActivePrompt bool   `json:"is_active_prompt"`
}

// SelfView holds strictly scoped private hand & action permissions for one player.
type SelfView struct {
	PlayerID     string `json:"player_id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	Seat         int    `json:"seat"`
	Hand         []Card `json:"hand,omitempty"`
	XRow         []Card `json:"x_row,omitempty"`
	MyPickedCard *int   `json:"my_picked_card,omitempty"`
	CanPickCard  bool   `json:"can_pick_card"`
	CanChooseRow bool   `json:"can_choose_row"`
	CanFeedXRow  bool   `json:"can_feed_xrow"`
}

// GameView is the viewer-scoped snapshot broadcast over WebSocket.
type GameView struct {
	RoomCode         string             `json:"room_code"`
	Phase            Phase              `json:"phase"`
	Paused           bool               `json:"paused"`
	RoundNumber      int                `json:"round_number"`
	TurnNumber       int                `json:"turn_number"`
	IntroStage       int                `json:"intro_stage"`
	IntroTotalStages int                `json:"intro_total_stages"`
	Options          Options            `json:"options"`
	Players          []PlayerPublicView `json:"players"`
	Rows             []CenterRowView    `json:"rows,omitempty"`
	ResolvingQueue   []PendingPlay      `json:"resolving_queue,omitempty"`
	PromptPlayerID   string             `json:"prompt_player_id,omitempty"`
	PromptPlayerName string             `json:"prompt_player_name,omitempty"`
	PromptCard       *Card              `json:"prompt_card,omitempty"`
	LastTurnActions  []TurnAction       `json:"last_turn_actions,omitempty"`
	WinnerIDs        []string           `json:"winner_ids,omitempty"`
	History          []RoundRecord      `json:"history,omitempty"`
	Self             *SelfView          `json:"self,omitempty"`
}
