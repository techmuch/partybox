package rowsix

const (
	MinPlayers         = 2
	MaxPlayers         = 10
	HandSize           = 10
	NumRows            = 4
	MaxCardsPerRow     = 5
	DefaultTargetBolts = 66
	IntroTotalStages   = 4
)

// ViewerRole identifies TV vs Player projection.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Phase is the state-machine stage of a Row Six match.
type Phase string

const (
	PhaseLobby       Phase = "lobby"
	PhaseIntro       Phase = "intro"
	PhasePickCard    Phase = "pick_card"
	PhaseChooseRow   Phase = "choose_row"
	PhaseHandSummary Phase = "hand_summary"
	PhaseGameOver    Phase = "game_over"
)

// Options configures a Row Six match.
type Options struct {
	TargetBolts  int  `json:"target_bolts"` // 66 (Classic), 33 (Quick), or 0 (1-Hand Blitz)
	TacticalDeck bool `json:"tactical_deck"` // if true, use cards 1..(10*N + 4)
	SkipIntro    bool `json:"skip_intro"`
}

func DefaultOptions() Options {
	return Options{
		TargetBolts:  DefaultTargetBolts,
		TacticalDeck: false,
		SkipIntro:    false,
	}
}

// Card is one numbered Power Cell (1..104) with its exact Hazard Bolt count.
type Card struct {
	Number int `json:"number"`
	Bolts  int `json:"bolts"`
}

// CardBolts returns the official 6 nimmt! / Take 5 penalty value (1, 2, 3, 5, or 7).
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

// Player stores server-side seat state for Row Six.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Connected      bool
	ReconnectToken string
	Hand           []Card
	TotalBolts     int
	HandBolts      int
}

// PendingPlay is one player's revealed card waiting to be placed during resolution.
type PendingPlay struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	Card       Card   `json:"card"`
	Resolved   bool   `json:"resolved"`
}

// TurnAction records what happened when one played card landed on a row.
type TurnAction struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	Card       Card   `json:"card"`
	RowIndex   int    `json:"row_index"`
	Overload   bool   `json:"overload"`   // true if 6th card or chosen low-card row take
	WasLowCard bool   `json:"was_low_card"`
	BoltsTaken int    `json:"bolts_taken"`
}

// HandRecord archives one completed 10-turn hand.
type HandRecord struct {
	HandNumber int            `json:"hand_number"`
	HandBolts  map[string]int `json:"hand_bolts"`
	TotalBolts map[string]int `json:"total_bolts"`
}

// Event is emitted for TV audio/animations and CLI streams.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// RowView summarizes one of the 4 live table rows.
type RowView struct {
	Index      int    `json:"index"`
	Cards      []Card `json:"cards"`
	TotalBolts int    `json:"total_bolts"`
}

// PlayerPublicView is the safe public view of one player.
type PlayerPublicView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Avatar     string `json:"avatar"`
	Seat       int    `json:"seat"`
	Connected  bool   `json:"connected"`
	TotalBolts int    `json:"total_bolts"`
	HandBolts  int    `json:"hand_bolts"`
	HasPicked  bool   `json:"has_picked"`
	IsChooser  bool   `json:"is_chooser"`
	CardsLeft  int    `json:"cards_left"`
}

// SelfView holds strictly scoped private hand & action permissions for one player.
// ZERO-SECRET-LEAKAGE: Hand and MyPickedCard are visible ONLY to this player!
type SelfView struct {
	PlayerID     string `json:"player_id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	Seat         int    `json:"seat"`
	TotalBolts   int    `json:"total_bolts"`
	HandBolts    int    `json:"hand_bolts"`
	Hand         []Card `json:"hand,omitempty"`
	MyPickedCard *int   `json:"my_picked_card,omitempty"`
	CanPickCard  bool   `json:"can_pick_card"`
	CanChooseRow bool   `json:"can_choose_row"`
}

// GameView is the viewer-scoped snapshot broadcast over WebSocket.
type GameView struct {
	RoomCode         string             `json:"room_code"`
	Phase            Phase              `json:"phase"`
	Paused           bool               `json:"paused"`
	HandNumber       int                `json:"hand_number"`
	TurnNumber       int                `json:"turn_number"` // 1..10
	IntroStage       int                `json:"intro_stage"`
	IntroTotalStages int                `json:"intro_total_stages"`
	Options          Options            `json:"options"`
	DeckSize         int                `json:"deck_size"`
	Players          []PlayerPublicView `json:"players"`
	Rows             []RowView          `json:"rows,omitempty"`
	// Revealed ONLY during PhaseChooseRow (sorted ascending):
	ResolvingQueue   []PendingPlay      `json:"resolving_queue,omitempty"`
	ChooserID        string             `json:"chooser_id,omitempty"`
	ChooserName      string             `json:"chooser_name,omitempty"`
	ChooserCard      *Card              `json:"chooser_card,omitempty"`
	// Last completed turn's play-by-play recap for the TV banner:
	LastTurnActions  []TurnAction       `json:"last_turn_actions,omitempty"`
	WinnerIDs        []string           `json:"winner_ids,omitempty"`
	History          []HandRecord       `json:"history,omitempty"`
	Self             *SelfView          `json:"self,omitempty"`
}
