package wiretap

const (
	MinPlayers       = 3
	MaxPlayers       = 8
	KeywordsPerTeam  = 4
	CodeLength       = 3
	MaxRoundsTeams   = 8
	MaxRoundsSolo    = 5
	WinIntercepts    = 2
	LoseFaults       = 2
	IntroTotalStages = 4
)

// ViewerRole identifies TV vs Player projection.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// Mode selects Dual-Station (4-8p) vs Solo Wiretapper (3p).
type Mode string

const (
	ModeTeams Mode = "teams"
	ModeSolo  Mode = "solo" // Official 3-player asymmetrical mode
)

// Team identifies Amber Station vs Emerald Station (or Solo Wiretapper in 3p).
type Team string

const (
	TeamAmber   Team = "amber"
	TeamEmerald Team = "emerald" // In 3p Solo mode, Emerald is the 1-player Wiretapper
)

// Phase is the state-machine stage of a Wiretap match.
type Phase string

const (
	PhaseLobby           Phase = "lobby"
	PhaseIntro           Phase = "intro"
	PhaseEncrypt         Phase = "encrypt"
	PhaseDecode          Phase = "decode"
	PhaseRoundReveal     Phase = "round_reveal"
	PhaseKeywordTiebreak Phase = "keyword_tiebreak"
	PhaseGameOver        Phase = "game_over"
)

// Options configures a Wiretap match.
type Options struct {
	Packs     []string `json:"packs"`
	SkipIntro bool     `json:"skip_intro"`
}

func DefaultOptions() Options {
	return Options{
		Packs:     DefaultPackIDs(),
		SkipIntro: false,
	}
}

// Player stores server-side seat state for Wiretap.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Team           Team
	Connected      bool
	ReconnectToken string
}

// Transmission stores one station's clues, secret code, and decoding results for a round.
type Transmission struct {
	Team            Team     `json:"team"`
	EncryptorID     string   `json:"encryptor_id"`
	EncryptorName   string   `json:"encryptor_name"`
	Clues           []string `json:"clues,omitempty"` // 3 clues once submitted
	Submitted       bool     `json:"submitted"`
	Code            []int    `json:"code,omitempty"`            // 3 distinct digits in 1..4 (HIDDEN until reveal!)
	DecodeGuess     []int    `json:"decode_guess,omitempty"`    // own team's 3-digit guess
	DecodeLocked    bool     `json:"decode_locked"`
	DecodeCorrect   *bool    `json:"decode_correct,omitempty"`  // set on reveal
	InterceptGuess  []int    `json:"intercept_guess,omitempty"` // rival team's 3-digit guess (round 2+)
	InterceptLocked bool     `json:"intercept_locked"`
	InterceptRight  *bool    `json:"intercept_right,omitempty"` // set on reveal
}

// RoundRecord archives one completed round for the TV Log & Dossier Wall.
type RoundRecord struct {
	RoundNumber int           `json:"round_number"`
	Amber       *Transmission `json:"amber,omitempty"`
	Emerald     *Transmission `json:"emerald,omitempty"`
}

// Event is emitted for TV audio/animations and CLI streams.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// PlayerPublicView is the safe public view of one player.
type PlayerPublicView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Avatar      string `json:"avatar"`
	Seat        int    `json:"seat"`
	Team        Team   `json:"team"`
	Connected   bool   `json:"connected"`
	IsEncryptor bool   `json:"is_encryptor"`
}

// StationScoreboard summarizes public token counts & dossier columns for one station.
type StationScoreboard struct {
	Team          Team       `json:"team"`
	Intercepts    int        `json:"intercepts"`
	Faults        int        `json:"faults"` // Miscommunication tokens
	EncryptorID   string     `json:"encryptor_id,omitempty"`
	EncryptorName string     `json:"encryptor_name,omitempty"`
	// 4 columns of cumulative clues filed by true keyword number (#1..#4)!
	// Index 0 = clues for #1, Index 1 = #2, Index 2 = #3, Index 3 = #4.
	DossierColumns [4][]string `json:"dossier_columns"`
	// Revealed ONLY on PhaseGameOver:
	Keywords []string `json:"keywords,omitempty"`
}

// SelfView holds strictly scoped private state for one player's phone.
// ZERO-SECRET-LEAKAGE:
//   - OwnKeywords contains ONLY this player's own station's 4 keywords (empty for solo Wiretapper).
//   - SecretCode is populated ONLY for this round's Encryptor!
type SelfView struct {
	PlayerID            string   `json:"player_id"`
	Name                string   `json:"name"`
	Avatar              string   `json:"avatar"`
	Seat                int      `json:"seat"`
	Team                Team     `json:"team"`
	IsEncryptor         bool     `json:"is_encryptor"`
	OwnKeywords         []string `json:"own_keywords,omitempty"` // 4 secret words for own team ONLY!
	SecretCode          []int    `json:"secret_code,omitempty"`  // 3-digit code for own Encryptor ONLY!
	CanSubmitClues      bool     `json:"can_submit_clues"`
	CanSubmitDecode     bool     `json:"can_submit_decode"`
	CanSubmitIntercept  bool     `json:"can_submit_intercept"`
	CanSubmitTiebreak   bool     `json:"can_submit_tiebreak"`
	MyCluesSubmitted    bool     `json:"my_clues_submitted"`
	MyDecodeSubmitted   bool     `json:"my_decode_submitted"`
	MyInterceptSubmitted bool    `json:"my_intercept_submitted"`
	MyTiebreakSubmitted bool     `json:"my_tiebreak_submitted"`
}

// GameView is the viewer-scoped snapshot broadcast over WebSocket.
type GameView struct {
	RoomCode          string             `json:"room_code"`
	Phase             Phase              `json:"phase"`
	Paused            bool               `json:"paused"`
	RoundNumber       int                `json:"round_number"`
	MaxRounds         int                `json:"max_rounds"`
	IntroStage        int                `json:"intro_stage"`
	IntroTotalStages  int                `json:"intro_total_stages"`
	Options           Options            `json:"options"`
	EffectiveMode     Mode               `json:"effective_mode"`
	Players           []PlayerPublicView `json:"players"`
	Amber             StationScoreboard  `json:"amber"`
	Emerald           StationScoreboard  `json:"emerald"`
	AmberTx           *Transmission      `json:"amber_tx,omitempty"`
	EmeraldTx         *Transmission      `json:"emerald_tx,omitempty"`
	AmberTiebreakPts  int                `json:"amber_tiebreak_pts,omitempty"`
	EmeraldTiebreakPts int               `json:"emerald_tiebreak_pts,omitempty"`
	WinnerTeam        Team               `json:"winner_team,omitempty"` // "amber", "emerald", or "" if shared
	SharedVictory     bool               `json:"shared_victory,omitempty"`
	WinReason         string             `json:"win_reason,omitempty"`
	History           []RoundRecord      `json:"history,omitempty"`
	Self              *SelfView          `json:"self,omitempty"`
}
