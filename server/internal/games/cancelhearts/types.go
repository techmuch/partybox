package cancelhearts

const (
	MinPlayers         = 4
	MaxPlayers         = 10
	DefaultTargetScore = 100
	PassCount          = 3
	IntroTotalStages   = 4
)

// ViewerRole identifies TV vs Player projection.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Suit represents the four standard playing card suits.
type Suit string

const (
	SuitClubs    Suit = "C"
	SuitDiamonds Suit = "D"
	SuitSpades   Suit = "S"
	SuitHearts   Suit = "H"
)

// PassDir determines the 3-card passing direction for a hand.
type PassDir string

const (
	PassLeft   PassDir = "left"
	PassRight  PassDir = "right"
	PassAcross PassDir = "across"
	PassHold   PassDir = "hold"
)

// Phase is the state-machine stage of a Cancellation Hearts match.
type Phase string

const (
	PhaseLobby       Phase = "lobby"
	PhaseIntro       Phase = "intro"
	PhasePass        Phase = "pass"
	PhasePlayTrick   Phase = "play_trick"
	PhaseTrickResult Phase = "trick_result"
	PhaseHandSummary Phase = "hand_summary"
	PhaseGameOver    Phase = "game_over"
)

// Options configures a Cancellation Hearts match.
type Options struct {
	TargetScore int  `json:"target_score"` // 100 (Classic), 50 (Quick), or 0 (1-Hand Blitz)
	SkipIntro   bool `json:"skip_intro"`
}

func DefaultOptions() Options {
	return Options{
		TargetScore: DefaultTargetScore,
		SkipIntro:   false,
	}
}

// Card is one physical card in the 104-card double deck (unique ID 0..103).
type Card struct {
	ID   int  `json:"id"`   // unique across both decks (0..103)
	Suit Suit `json:"suit"` // "C", "D", "S", "H"
	Rank int  `json:"rank"` // 2..14 (11=J, 12=Q, 13=K, 14=A)
	Copy int  `json:"copy"` // 0 or 1 (which of the two decks)
}

// PenaltyPoints returns 1 for Hearts, 13 for Queen of Spades, 0 otherwise.
func (c Card) PenaltyPoints() int {
	if c.Suit == SuitHearts {
		return 1
	}
	if c.Suit == SuitSpades && c.Rank == 12 {
		return 13
	}
	return 0
}

// Label returns a human-readable compact label like "Q♠" or "10♥".
func (c Card) Label() string {
	ranks := map[int]string{11: "J", 12: "Q", 13: "K", 14: "A"}
	r := ranks[c.Rank]
	if r == "" {
		if c.Rank == 10 {
			r = "10"
		} else {
			r = string(rune('0' + c.Rank))
		}
	}
	sym := map[Suit]string{SuitClubs: "♣", SuitDiamonds: "♦", SuitSpades: "♠", SuitHearts: "♥"}[c.Suit]
	return r + sym
}

// PlayedCard records one card laid on the current trick table.
type PlayedCard struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	Card       Card   `json:"card"`
	Cancelled  bool   `json:"cancelled"` // true when matched by its twin in the same trick!
	Winner     bool   `json:"winner"`    // true on the winning card of the trick
}

// Player stores server-side seat state for Cancellation Hearts.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Connected      bool
	ReconnectToken string
	Hand           []Card
	PassedInIDs    []int
	HandPoints     int
	TotalScore     int
	TricksWon      int
}

// HandRecord archives one completed hand's points & Moon status.
type HandRecord struct {
	HandNumber int            `json:"hand_number"`
	HandPoints map[string]int `json:"hand_points"`
	TotalScore map[string]int `json:"total_score"`
	MoonPlayer string         `json:"moon_player,omitempty"`
}

// Event is emitted for TV audio/animations and CLI streams.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// PlayerPublicView is the safe public representation of a player.
type PlayerPublicView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Avatar     string `json:"avatar"`
	Seat       int    `json:"seat"`
	Connected  bool   `json:"connected"`
	CardsLeft  int    `json:"cards_left"`
	HandPoints int    `json:"hand_points"`
	TotalScore int    `json:"total_score"`
	TricksWon  int    `json:"tricks_won"`
	HasPassed  bool   `json:"has_passed"`
	IsTurn     bool   `json:"is_turn"`
	IsLeader   bool   `json:"is_leader"`
}

// SelfView holds strictly scoped private hand & legal move IDs for one player.
// ZERO-SECRET-LEAKAGE: Hand and PendingPassIDs are visible ONLY to this player!
type SelfView struct {
	PlayerID       string `json:"player_id"`
	Name           string `json:"name"`
	Avatar         string `json:"avatar"`
	Seat           int    `json:"seat"`
	Hand           []Card `json:"hand,omitempty"`
	PassedInIDs    []int  `json:"passed_in_ids,omitempty"`
	PendingPassIDs []int  `json:"pending_pass_ids,omitempty"`
	LegalCardIDs   []int  `json:"legal_card_ids,omitempty"`
	CanPass        bool   `json:"can_pass"`
	CanPlayCard    bool   `json:"can_play_card"`
}

// GameView is the viewer-scoped snapshot broadcast over WebSocket.
type GameView struct {
	RoomCode          string             `json:"room_code"`
	Phase             Phase              `json:"phase"`
	Paused            bool               `json:"paused"`
	HandNumber        int                `json:"hand_number"`
	TrickNumber       int                `json:"trick_number"`
	TotalTricks       int                `json:"total_tricks"`
	IntroStage        int                `json:"intro_stage"`
	IntroTotalStages  int                `json:"intro_total_stages"`
	Options           Options            `json:"options"`
	PassDir           PassDir            `json:"pass_dir,omitempty"`
	HeartsBroken      bool               `json:"hearts_broken"`
	KittyCount        int                `json:"kitty_count"`
	PotCardsCount     int                `json:"pot_cards_count"`
	PotPoints         int                `json:"pot_points"`
	LedSuit           Suit               `json:"led_suit,omitempty"`
	LeaderID          string             `json:"leader_id,omitempty"`
	ActivePlayerID    string             `json:"active_player_id,omitempty"`
	ActivePlayerName  string             `json:"active_player_name,omitempty"`
	CurrentTrick      []PlayedCard       `json:"current_trick,omitempty"`
	// Populated on PhaseTrickResult:
	LastTrickWinnerID   string `json:"last_trick_winner_id,omitempty"`
	LastTrickWinnerName string `json:"last_trick_winner_name,omitempty"`
	LastTrickCancelled  bool   `json:"last_trick_cancelled"`
	LastTrickPoints     int    `json:"last_trick_points"`
	LastTrickTookKitty  bool   `json:"last_trick_took_kitty"`
	LastTrickKittyPts   int    `json:"last_trick_kitty_pts"`
	LastMoonShooter     string `json:"last_moon_shooter,omitempty"`
	Players             []PlayerPublicView `json:"players"`
	WinnerIDs           []string           `json:"winner_ids,omitempty"`
	History             []HandRecord       `json:"history,omitempty"`
	Self                *SelfView          `json:"self,omitempty"`
}
