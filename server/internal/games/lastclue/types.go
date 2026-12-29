// Package lastclue implements the pure, deterministic rules engine and
// viewer-scoped projections for Last Clue Standing (PartyBox's cooperative
// duplicate-cancelling word game inspired by Just One).
package lastclue

const (
	MinPlayers       = 3
	MaxPlayers       = 10
	DefaultDeckSize  = 13
	IntroTotalStages = 4
)

// ViewerRole identifies TV vs Player projection.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Phase is the state-machine stage of a Last Clue Standing match.
type Phase string

const (
	PhaseLobby       Phase = "lobby"
	PhaseIntro       Phase = "intro"
	PhaseWriteClues  Phase = "write_clues"
	PhaseReviewClues Phase = "review_clues"
	PhaseGuess       Phase = "guess"
	PhaseRoundResult Phase = "round_result"
	PhaseGameOver    Phase = "game_over"
)

// ClueStatus tracks whether a submitted clue survived or was zapped.
type ClueStatus string

const (
	ClueValid       ClueStatus = "valid"
	ClueDuplicate   ClueStatus = "duplicate"
	ClueInvalidWord ClueStatus = "invalid_target"
	ClueManualZap   ClueStatus = "manual_zap"
)

// RoundOutcome records how a Mystery Card resolved.
type RoundOutcome string

const (
	OutcomeCorrect RoundOutcome = "correct"
	OutcomePassed  RoundOutcome = "passed"
	OutcomeWrong   RoundOutcome = "wrong"
)

// PackInfo describes one toggleable 100-word Mystery Word pack.
type PackInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// Options configures a Last Clue Standing match.
type Options struct {
	DeckSize  int      `json:"deck_size"` // 13 (Classic), 7 (Quick), or 5 (Sprint)
	Packs     []string `json:"packs"`
	SkipIntro bool     `json:"skip_intro"`
}

func DefaultOptions() Options {
	return Options{
		DeckSize:  DefaultDeckSize,
		Packs:     DefaultPackIDs(),
		SkipIntro: false,
	}
}

// ClueEntry is one submitted clue on a player's easel.
type ClueEntry struct {
	Index      int        `json:"index"`
	PlayerID   string     `json:"player_id"`
	PlayerName string     `json:"player_name"`
	Slot       int        `json:"slot"` // 0 (or 0..1 in 3-player mode)
	Word       string     `json:"word"`
	Status     ClueStatus `json:"status"`
	AutoStatus ClueStatus `json:"auto_status"` // original server auto-classification
}

// Player stores server-side seat state.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Connected      bool
	ReconnectToken string
}

// RoundRecord archives one resolved Mystery Card.
type RoundRecord struct {
	CardNumber     int          `json:"card_number"`
	MysteryWord    string       `json:"mystery_word"`
	PackLabel      string       `json:"pack_label"`
	GuesserID      string       `json:"guesser_id"`
	GuesserName    string       `json:"guesser_name"`
	Outcome        RoundOutcome `json:"outcome"`
	GuessText      string       `json:"guess_text,omitempty"`
	SurvivingCount int          `json:"surviving_count"`
	ZappedCount    int          `json:"zapped_count"`
	BurnedExtra    bool         `json:"burned_extra"`
	Clues          []ClueEntry  `json:"clues"`
}

// Event is emitted for TV audio cues and CLI streams.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// PlayerPublicView is the safe public representation of one player.
type PlayerPublicView struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	Seat         int    `json:"seat"`
	Connected    bool   `json:"connected"`
	IsGuesser    bool   `json:"is_guesser"`
	HasSubmitted bool   `json:"has_submitted"`
}

// ClueSlotView is a viewer-scoped representation of one clue podium.
// ZERO-SECRET-LEAKAGE: Word is empty ("") when Hidden is true!
type ClueSlotView struct {
	Index      int        `json:"index"`
	PlayerID   string     `json:"player_id"`
	PlayerName string     `json:"player_name"`
	Slot       int        `json:"slot"`
	Word       string     `json:"word,omitempty"`
	Status     ClueStatus `json:"status"`
	Zapped     bool       `json:"zapped"`
	Hidden     bool       `json:"hidden"`
}

// SelfView holds strictly scoped private info for one player's phone.
// ZERO-SECRET-LEAKAGE: MysteryWord is NEVER sent to the active Guesser during
// write_clues, review_clues, or guess phases!
type SelfView struct {
	PlayerID       string   `json:"player_id"`
	Name           string   `json:"name"`
	Avatar         string   `json:"avatar"`
	Seat           int      `json:"seat"`
	IsGuesser      bool     `json:"is_guesser"`
	MysteryWord    string   `json:"mystery_word,omitempty"` // ONLY for Clue-Givers (or after reveal)
	MyClues        []string `json:"my_clues,omitempty"`
	CanSubmitClues bool     `json:"can_submit_clues"`
	CanReviewClues bool     `json:"can_review_clues"`
	CanGuess       bool     `json:"can_guess"`
}

// GameView is the viewer-scoped snapshot broadcast over WebSocket.
type GameView struct {
	RoomCode          string             `json:"room_code"`
	Phase             Phase              `json:"phase"`
	Paused            bool               `json:"paused"`
	CardNumber        int                `json:"card_number"`
	DeckSize          int                `json:"deck_size"`
	DeckRemaining     int                `json:"deck_remaining"`
	Score             int                `json:"score"`
	PassedCount       int                `json:"passed_count"`
	WrongCount        int                `json:"wrong_count"`
	BurnedCount       int                `json:"burned_count"`
	Streak            int                `json:"streak"`
	BestStreak        int                `json:"best_streak"`
	CluesPerGiver     int                `json:"clues_per_giver"` // 2 for 3p, 1 for 4-10p
	IntroStage        int                `json:"intro_stage"`
	IntroTotalStages  int                `json:"intro_total_stages"`
	Options           Options            `json:"options"`
	PackLabel         string             `json:"pack_label,omitempty"`
	GuesserID         string             `json:"guesser_id,omitempty"`
	GuesserName       string             `json:"guesser_name,omitempty"`
	MysteryWord       string             `json:"mystery_word,omitempty"` // ONLY in round_result / game_over!
	SubmittedGivers   int                `json:"submitted_givers"`
	TotalGivers       int                `json:"total_givers"`
	SurvivingCount    int                `json:"surviving_count"`
	ZappedCount       int                `json:"zapped_count"`
	Clues             []ClueSlotView     `json:"clues,omitempty"`
	LastOutcome       RoundOutcome       `json:"last_outcome,omitempty"`
	LastGuess         string             `json:"last_guess,omitempty"`
	LastBurnedExtra   bool               `json:"last_burned_extra"`
	RatingTitle       string             `json:"rating_title,omitempty"`
	RatingSubtitle    string             `json:"rating_subtitle,omitempty"`
	CoopWon           bool               `json:"coop_won"`
	Players           []PlayerPublicView `json:"players"`
	History           []RoundRecord      `json:"history,omitempty"`
	Self              *SelfView          `json:"self,omitempty"`
}
