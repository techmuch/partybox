// Package protocol defines the unified typed JSON wire envelopes, command
// payloads, PartyBox console views, and authoritative command/endpoint
// registries used by both the server and the full-parity `partybox` CLI.
package protocol

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"

	"partybox/server/internal/games"
	"partybox/server/internal/games/cancelhearts"
	"partybox/server/internal/games/ciphergrid"
	"partybox/server/internal/games/deaddrop"
	"partybox/server/internal/games/highstakes"
	"partybox/server/internal/games/lastclue"
	"partybox/server/internal/games/midnightswap"
	"partybox/server/internal/games/rowsix"
	"partybox/server/internal/games/secretai"
	"partybox/server/internal/games/spectrum"
	"partybox/server/internal/games/wiretap"
	"partybox/server/internal/games/xline"
	"partybox/server/internal/settings"
	"partybox/server/internal/stats"
	"partybox/server/internal/topics"
)

// AppVersion uses Calendar Versioning (YYYY.MM.DD.HHMM) injected at build time
// via -ldflags "-X partybox/server/internal/protocol.AppVersion=...".
var AppVersion = "2026.12.23.dev"

// BootID uniquely identifies this running server process so TV & Phone clients
// know immediately when a restarted upgraded server has booted.
var BootID = func() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}()

const ProtocolVersion = 12

// UpgradeInfo notifies TV & Phone clients when a newer PartyBox binary has
// been installed on disk and is ready to restart.
type UpgradeInfo struct {
	Available      bool      `json:"available"`
	CurrentVersion string    `json:"current_version"`
	NewVersion     string    `json:"new_version,omitempty"`
	DetectedAt     time.Time `json:"detected_at,omitempty"`
}

// ViewerRole identifies whether a WebSocket connection is the TV or a Player phone.
type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// PartyPlayerView represents one player in the persistent PartyBox roster.
type PartyPlayerView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Avatar    string `json:"avatar"`
	Seat      int    `json:"seat"`
	Connected bool   `json:"connected"`
	IsHost    bool   `json:"is_host"`
}

// TakeoverInfo holds a one-time mid-game phone seat takeover token.
type TakeoverInfo struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	Token      string `json:"token"`
}

// BriefingState tracks synchronized TV video briefing playback controlled
// remotely from the Host's phone (video plays strictly on the TV).
type BriefingState struct {
	GameID          string  `json:"game_id"`
	Playing         bool    `json:"playing"`
	PositionSec     float64 `json:"position_sec"`
	DurationSec     float64 `json:"duration_sec"`
	CommandSeq      uint64  `json:"command_seq"`
	UpdatedAtUnixMs int64   `json:"updated_at_unix_ms"`
}

// PartyView is the unified viewer-scoped snapshot broadcast over WebSocket.
// It carries the PartyBox console appliance state PLUS whichever game engine
// (Dead Drop or Secret AI) is currently active.
type PartyView struct {
	Version        string                     `json:"version"`
	BootID         string                     `json:"boot_id"`
	Upgrade        *UpgradeInfo               `json:"upgrade,omitempty"`
	RoomCode       string                     `json:"room_code"`
	ActiveGameID   string                     `json:"active_game_id"`   // "" on Home screen, "deaddrop", "secretai", "spectrum", "ciphergrid", "wiretap", or "rowsix"
	FocusedGameID  string                     `json:"focused_game_id"`  // highlighted game on TV Home carousel
	Filter         string                     `json:"filter"`           // "all" | "fits_group" | "quick" | "deduction" | "word"
	TVOverlay      string                     `json:"tv_overlay"`       // "none" | "hall_of_fame" | "how_to_play" | "history" | "takeover" | "settings" | "wifi" | "briefing"
	LeaderboardTab string                     `json:"leaderboard_tab"`  // "overall" | "deaddrop" | "secretai" | "spectrum" | "ciphergrid" | "wiretap" | "rowsix" | "recent"
	AudioMuted     bool                       `json:"audio_muted"`
	AudioVolume    int                        `json:"audio_volume"` // 0..100
	Briefing       *BriefingState             `json:"briefing,omitempty"`
	HostPlayerID   string                     `json:"host_player_id,omitempty"`
	Players        []PartyPlayerView          `json:"players"`
	Games          []games.GameMeta           `json:"games"`
	ActiveTakeover *TakeoverInfo              `json:"active_takeover,omitempty"` // TV & Host remote only
	Leaderboard    *stats.LeaderboardResponse `json:"leaderboard,omitempty"`
	Settings       *settings.View             `json:"settings,omitempty"`
	SelfPlayerID   string                     `json:"self_player_id,omitempty"`
	SelfIsHost     bool                       `json:"self_is_host"`
	DeadDrop       *deaddrop.GameView         `json:"deaddrop,omitempty"`
	SecretAI       *secretai.GameView         `json:"secretai,omitempty"`
	Spectrum       *spectrum.GameView         `json:"spectrum,omitempty"`
	CipherGrid     *ciphergrid.GameView       `json:"ciphergrid,omitempty"`
	Wiretap        *wiretap.GameView          `json:"wiretap,omitempty"`
	RowSix         *rowsix.GameView           `json:"rowsix,omitempty"`
	XLine          *xline.GameView            `json:"xline,omitempty"`
	CancelHearts   *cancelhearts.GameView     `json:"cancelhearts,omitempty"`
	LastClue       *lastclue.GameView         `json:"lastclue,omitempty"`
	MidnightSwap   *midnightswap.GameView     `json:"midnightswap,omitempty"`
	HighStakes     *highstakes.GameView       `json:"highstakes,omitempty"`
}

// ClientEnvelope is sent from any WebSocket client (TV, Phone, or CLI session).
type ClientEnvelope struct {
	ID      string          `json:"id,omitempty"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// ServerEnvelope is sent from the server to a single WebSocket client.
type ServerEnvelope struct {
	Type  string          `json:"type"` // "state", "event", "ack", "error", "welcome"
	ID    string          `json:"id,omitempty"`
	OK    *bool           `json:"ok,omitempty"`
	Error string          `json:"error,omitempty"`
	State *PartyView      `json:"state,omitempty"`
	Event *SequencedEvent `json:"event,omitempty"`
	Data  map[string]any  `json:"data,omitempty"`
}

// SequencedEvent wraps an ephemeral room event with a monotonic sequence number.
type SequencedEvent struct {
	Seq  uint64         `json:"seq"`
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// --- Party Console Remote command payloads (TV OR Host Phone!) ---

type PartyFocusGamePayload struct {
	GameID string `json:"game_id"`
}

type PartySetFilterPayload struct {
	Filter string `json:"filter"`
}

type PartySetTVOverlayPayload struct {
	Overlay        string `json:"overlay"`
	LeaderboardTab string `json:"leaderboard_tab,omitempty"`
}

type PartySetAudioPayload struct {
	Muted  *bool `json:"muted,omitempty"`
	Volume *int  `json:"volume,omitempty"`
}

type PartySelectGamePayload struct {
	GameID string `json:"game_id"`
}

type PartyTransferHostPayload struct {
	PlayerID string `json:"player_id"`
}

type PartyUpdateSettingsPayload struct {
	WiFi settings.WiFiConfig `json:"wifi"`
}

type PartyBriefingControlPayload struct {
	Action      string   `json:"action"` // "open" | "close" | "play" | "pause" | "toggle" | "restart" | "seek" | "seek_delta" | "sync"
	GameID      string   `json:"game_id,omitempty"`
	PositionSec *float64 `json:"position_sec,omitempty"`
	DeltaSec    *float64 `json:"delta_sec,omitempty"`
	DurationSec *float64 `json:"duration_sec,omitempty"`
	Playing     *bool    `json:"playing,omitempty"`
}

// --- Shared Host / Active-Game command payloads (TV OR Host Phone!) ---

type HostSetSeatOrderPayload struct {
	PlayerIDs []string `json:"player_ids"`
}

type HostSetOptionsPayload struct {
	// Dead Drop options
	ClueMode          *deaddrop.ClueMode     `json:"clue_mode,omitempty"`
	VoteMode          *deaddrop.VoteMode     `json:"vote_mode,omitempty"`
	ScoringRules      *deaddrop.ScoringRules `json:"scoring_rules,omitempty"`
	VoteTimerSec      *int                   `json:"vote_timer_sec,omitempty"`
	TargetScore       *int               `json:"target_score,omitempty"`
	TopicPacks        *[]string          `json:"topic_packs,omitempty"`
	CustomRound       *bool              `json:"custom_round,omitempty"`
	StrictBlackout78p *bool              `json:"strict_blackout_7_8p,omitempty"`
	SuddenDeathTies   *bool              `json:"sudden_death_ties,omitempty"`
	DebateTimerSec    *int               `json:"debate_timer_sec,omitempty"`
	// Shared & Secret AI options
	SkipIntro       *bool `json:"skip_intro,omitempty"`
	TurnTimerSec    *int  `json:"turn_timer_sec,omitempty"`
	AllowVoteChange *bool `json:"allow_vote_change,omitempty"`
	// Spectrum Dial options
	SpectrumMode  *spectrum.Mode `json:"spectrum_mode,omitempty"`
	SpectrumPacks *[]string      `json:"spectrum_packs,omitempty"`
	TypedClues    *bool          `json:"typed_clues,omitempty"`
	CatchUpRule   *bool          `json:"catch_up_rule,omitempty"`
	// Cipher Grid options
	CipherMode  *ciphergrid.Mode `json:"cipher_mode,omitempty"`
	CipherPacks *[]string        `json:"cipher_packs,omitempty"`
	// Wiretap options
	WiretapPacks *[]string `json:"wiretap_packs,omitempty"`
	// Row Six (Take 5) options
	TargetBolts  *int  `json:"target_bolts,omitempty"`
	TacticalDeck *bool `json:"tactical_deck,omitempty"`
	// X-Line (Take a Number) options
	TotalRounds *int `json:"total_rounds,omitempty"`
	// Last Clue Standing options
	DeckSize      *int      `json:"deck_size,omitempty"`
	LastCluePacks *[]string `json:"lastclue_packs,omitempty"`
	// Midnight Swap options
	MSPreset *midnightswap.Preset `json:"ms_preset,omitempty"`
	// High Stakes (Wits & Wagers) options
	HSPacks         *[]string `json:"hs_packs,omitempty"`
	HSGuessTimerSec *int      `json:"hs_guess_timer_sec,omitempty"`
	HSWagerTimerSec *int      `json:"hs_wager_timer_sec,omitempty"`
}

type HostSwitchTeamPayload struct {
	PlayerID string `json:"player_id"`
	Team     string `json:"team"` // Spectrum: solar|pulse; Cipher Grid: crimson|cobalt
}

type HostSetHandlerPayload struct {
	PlayerID string `json:"player_id"`
}

type HostKickPlayerPayload struct {
	PlayerID string `json:"player_id"`
}

type HostCreateTakeoverPayload struct {
	PlayerID string `json:"player_id"`
}

type HostPlayAgainPayload struct {
	KeepSeats bool `json:"keep_seats"`
}

// --- Player / Phone command payloads ---

type PlayerJoinPayload struct {
	Name           string `json:"name"`
	Avatar         string `json:"avatar,omitempty"`
	ReconnectToken string `json:"reconnect_token,omitempty"`
	TakeoverToken  string `json:"takeover_token,omitempty"`
}

type PlayerUpdateProfilePayload struct {
	Name   string `json:"name,omitempty"`
	Avatar string `json:"avatar,omitempty"`
}

type PlayerSubmitCustomWordsPayload struct {
	Category string   `json:"category,omitempty"`
	Words    []string `json:"words"`
}

type PlayerSubmitCluePayload struct {
	Word string `json:"word,omitempty"`
}

type PlayerSuspectPayload struct {
	SuspectID string `json:"suspect_id"`
}

type PlayerGuessWordPayload struct {
	WordIndex *int   `json:"word_index,omitempty"`
	WordText  string `json:"word_text,omitempty"`
}

// Secret AI player payloads
type PlayerTargetPayload struct {
	TargetID string `json:"target_id"`
}

type PlayerVotePayload struct {
	Approve bool `json:"approve"`
}

type PlayerCardIndexPayload struct {
	CardIndex int `json:"card_index"`
}

type PlayerRespondRollbackPayload struct {
	Approve bool `json:"approve"`
}

// Spectrum Dial player & host-override payloads
type PlayerSetDialPayload struct {
	Pos float64 `json:"pos"`
}

type PlayerBetSidePayload struct {
	Side spectrum.BetSide `json:"side"`
}

// Cipher Grid player & host-override payloads
type PlayerCipherCluePayload struct {
	Word  string `json:"word"`
	Count int    `json:"count"` // 1..9, 0 (Zero), or -1 (Unlimited)
}

type PlayerTileIndexPayload struct {
	TileIndex int `json:"tile_index"`
}

// Wiretap player payloads
type PlayerWiretapCluesPayload struct {
	Clues []string `json:"clues"`
}

type PlayerWiretapCodePayload struct {
	TargetTeam wiretap.Team `json:"target_team"`
	Code       []int        `json:"code"`
}

type PlayerWiretapTiebreakPayload struct {
	Guesses []string `json:"guesses"`
}

// Row Six (Take 5) player & host-override payloads
type PlayerPlayCardPayload struct {
	CardNumber int `json:"card_number"`
}

type PlayerChooseRowPayload struct {
	RowIndex int `json:"row_index"`
}

// Cancellation Hearts player payloads
type PlayerPassCardsPayload struct {
	CardIDs []int `json:"card_ids"`
}

// Last Clue Standing player payloads
type PlayerLCCluesPayload struct {
	Clues []string `json:"clues"`
}

type PlayerLCToggleCluePayload struct {
	ClueIndex int `json:"clue_index"`
}

type PlayerLCGuessPayload struct {
	Guess string `json:"guess,omitempty"`
	Pass  bool   `json:"pass,omitempty"`
}

// Midnight Swap player payloads
type PlayerMSNightActionPayload = midnightswap.NightActionInput

// High Stakes (Wits & Wagers) player payloads
type PlayerHSGuessPayload struct {
	Value int `json:"value"`
}

type PlayerHSBetPayload struct {
	BetIndex   int `json:"bet_index"`
	SlotIndex  int `json:"slot_index"`
	ExtraChips int `json:"extra_chips"`
}

// --- REST API response types ---

type HealthResponse struct {
	OK bool `json:"ok"`
}

type VersionResponse struct {
	Version         string       `json:"version"`
	ProtocolVersion int          `json:"protocol_version"`
	BootID          string       `json:"boot_id"`
	Upgrade         *UpgradeInfo `json:"upgrade,omitempty"`
}

type RestartResponse struct {
	OK         bool   `json:"ok"`
	Restarting bool   `json:"restarting"`
	NewVersion string `json:"new_version,omitempty"`
}

type NetworkResponse struct {
	PrimaryIP  string   `json:"primary_ip"`
	IPs        []string `json:"ips"`
	Port       int      `json:"port"`
	BaseURL    string   `json:"base_url"`
	OverrideIP string   `json:"override_ip,omitempty"`
}

type GamesListResponse struct {
	Games []games.GameMeta `json:"games"`
}

type TopicsResponse struct {
	Packs      []topics.PackInfo `json:"packs"`
	TotalGrids int               `json:"total_grids"`
}

type SpectrumPacksResponse struct {
	Packs      []spectrum.PackInfo `json:"packs"`
	TotalCards int                 `json:"total_cards"`
}

type CipherPacksResponse struct {
	Packs      []ciphergrid.PackInfo `json:"packs"`
	TotalWords int                   `json:"total_words"`
}

type WiretapPacksResponse struct {
	Packs      []wiretap.PackInfo `json:"packs"`
	TotalWords int                `json:"total_words"`
}

type LastCluePacksResponse struct {
	Packs      []lastclue.PackInfo `json:"packs"`
	TotalWords int                 `json:"total_words"`
}

type HighStakesPacksResponse struct {
	Packs          []highstakes.PackMeta `json:"packs"`
	TotalQuestions int                   `json:"total_questions"`
}

type CreateRoomResponse struct {
	RoomCode  string `json:"room_code"`
	HostToken string `json:"host_token"`
	JoinURL   string `json:"join_url"`
	TVURL     string `json:"tv_url"`
}

type RoomInfoResponse struct {
	RoomCode     string `json:"room_code"`
	ActiveGameID string `json:"active_game_id"`
	Phase        string `json:"phase"`
	PlayerCount  int    `json:"player_count"`
	MaxPlayers   int    `json:"max_players"`
	Joinable     bool   `json:"joinable"`
	JoinURL      string `json:"join_url"`
}

// --- Authoritative Command & Endpoint Registries (100% CLI Parity) ---

type CommandSpec struct {
	WireType    string
	Role        ViewerRole
	CLIPath     []string
	Description string
}

func AllCommands() []CommandSpec {
	return []CommandSpec{
		// PartyBox Console Remote commands (TV or Party Host Phone)
		{WireType: "party.focus_game", Role: ViewerTV, CLIPath: []string{"party", "focus-game"}, Description: "Highlight a game on the TV Home carousel"},
		{WireType: "party.set_filter", Role: ViewerTV, CLIPath: []string{"party", "set-filter"}, Description: "Filter games on the TV Home screen"},
		{WireType: "party.set_tv_overlay", Role: ViewerTV, CLIPath: []string{"party", "set-overlay"}, Description: "Show/hide Hall of Fame, How to Play, History, or Takeover overlay on TV"},
		{WireType: "party.set_audio", Role: ViewerTV, CLIPath: []string{"party", "set-audio"}, Description: "Mute/unmute or adjust TV console audio volume"},
		{WireType: "party.select_game", Role: ViewerTV, CLIPath: []string{"party", "select-game"}, Description: "Launch a game lobby (deaddrop or secretai) with the current party"},
		{WireType: "party.return_home", Role: ViewerTV, CLIPath: []string{"party", "return-home"}, Description: "Return TV and all connected phones to the PartyBox Home Screen"},
		{WireType: "party.transfer_host", Role: ViewerTV, CLIPath: []string{"party", "transfer-host"}, Description: "Transfer Host Remote control to another connected phone"},
		{WireType: "party.reset_stats", Role: ViewerTV, CLIPath: []string{"party", "reset-stats"}, Description: "Reset persistent Hall of Fame stats for a fresh season"},
		{WireType: "party.update_settings", Role: ViewerTV, CLIPath: []string{"party", "set-settings"}, Description: "Update persistent console settings (including Guest Wi-Fi QR credentials)"},
		{WireType: "party.briefing_control", Role: ViewerTV, CLIPath: []string{"party", "briefing"}, Description: "Control TV video briefing playback (open, close, play, pause, toggle, restart, seek, seek_delta)"},
		{WireType: "party.restart_server", Role: ViewerTV, CLIPath: []string{"party", "restart-server"}, Description: "Restart upgraded PartyBox server and automatically reload all connected clients"},

		// Active-game Host commands (TV or Party Host Phone)
		{WireType: "host.set_seat_order", Role: ViewerTV, CLIPath: []string{"host", "set-seat-order"}, Description: "Set clockwise player seating order"},
		{WireType: "host.randomize_seats", Role: ViewerTV, CLIPath: []string{"host", "randomize-seats"}, Description: "Randomize player seating order"},
		{WireType: "host.set_options", Role: ViewerTV, CLIPath: []string{"host", "set-options"}, Description: "Update options for the active game"},
		{WireType: "host.kick_player", Role: ViewerTV, CLIPath: []string{"host", "kick-player"}, Description: "Remove a player from the party / lobby"},
		{WireType: "host.create_takeover", Role: ViewerTV, CLIPath: []string{"host", "create-takeover"}, Description: "Create a one-time mid-game seat takeover QR token"},
		{WireType: "host.start_game", Role: ViewerTV, CLIPath: []string{"host", "start-game"}, Description: "Start the active game match"},
		{WireType: "host.advance_intro", Role: ViewerTV, CLIPath: []string{"host", "advance-intro"}, Description: "Advance the interactive TV intro briefing"},
		{WireType: "host.skip_intro", Role: ViewerTV, CLIPath: []string{"host", "skip-intro"}, Description: "Skip the interactive TV intro briefing"},
		{WireType: "host.advance_clue", Role: ViewerTV, CLIPath: []string{"host", "advance-clue"}, Description: "[Dead Drop / Spectrum] Advance spoken clue turn"},
		{WireType: "host.start_vote", Role: ViewerTV, CLIPath: []string{"host", "start-vote"}, Description: "[Dead Drop] Start Live Countdown Burn Vote"},
		{WireType: "host.lock_vote", Role: ViewerTV, CLIPath: []string{"host", "lock-vote"}, Description: "[Dead Drop] Lock live votes early"},
		{WireType: "host.next_round", Role: ViewerTV, CLIPath: []string{"host", "next-round"}, Description: "[Dead Drop / Spectrum / Wiretap / Row Six] Start next round / hand after summary"},
		{WireType: "host.switch_team", Role: ViewerTV, CLIPath: []string{"host", "switch-team"}, Description: "[Spectrum / Cipher Grid / Wiretap] Move a player between teams"},
		{WireType: "host.balance_teams", Role: ViewerTV, CLIPath: []string{"host", "balance-teams"}, Description: "[Spectrum / Cipher Grid / Wiretap] Randomly balance teams"},
		{WireType: "host.lock_dial", Role: ViewerTV, CLIPath: []string{"host", "lock-dial"}, Description: "[Spectrum Dial] Lock the active team's dial position"},
		{WireType: "host.bet_side", Role: ViewerTV, CLIPath: []string{"host", "bet-side"}, Description: "[Spectrum Dial] Submit rival Left/Right bet from TV/Host Remote"},
		{WireType: "host.set_handler", Role: ViewerTV, CLIPath: []string{"host", "set-handler"}, Description: "[Cipher Grid] Designate a player as their team's Handler (Spymaster)"},
		{WireType: "host.reveal_tile", Role: ViewerTV, CLIPath: []string{"host", "reveal-tile"}, Description: "[Cipher Grid] Reveal a 5x5 tile from TV/Host Remote"},
		{WireType: "host.pass_turn", Role: ViewerTV, CLIPath: []string{"host", "pass-turn"}, Description: "[Cipher Grid] End the active team's guessing turn from TV/Host Remote"},
		{WireType: "host.choose_row", Role: ViewerTV, CLIPath: []string{"host", "choose-row"}, Description: "[Row Six / X-Line] Override low-card row choice from TV/Host Remote"},
		{WireType: "host.feed_xrow", Role: ViewerTV, CLIPath: []string{"host", "feed-xrow"}, Description: "[X-Line] Override personal X-Line card placement from TV/Host Remote"},
		{WireType: "host.play_card", Role: ViewerTV, CLIPath: []string{"host", "play-card"}, Description: "[Cancellation Hearts] Override active player's trick card from TV/Host Remote"},
		{WireType: "host.lc_approve_review", Role: ViewerTV, CLIPath: []string{"host", "lc-approve"}, Description: "[Last Clue Standing] Approve clue review and reveal surviving clues on TV"},
		{WireType: "host.lc_pass_guess", Role: ViewerTV, CLIPath: []string{"host", "lc-pass"}, Description: "[Last Clue Standing] Pass the active Guesser's turn from TV/Host Remote"},
		{WireType: "host.ms_advance_night", Role: ViewerTV, CLIPath: []string{"host", "ms-advance-night"}, Description: "[Midnight Swap] Advance starting peek or skip stalled Night step"},
		{WireType: "host.hs_lock_guesses", Role: ViewerTV, CLIPath: []string{"host", "hs-lock-guesses"}, Description: "[High Stakes] End Guess phase early and deal the Casino Payout Mat"},
		{WireType: "host.hs_lock_wagers", Role: ViewerTV, CLIPath: []string{"host", "hs-lock-wagers"}, Description: "[High Stakes] End Wager phase early and reveal the True Answer"},
		{WireType: "host.pause", Role: ViewerTV, CLIPath: []string{"host", "pause"}, Description: "Pause the active match"},
		{WireType: "host.resume", Role: ViewerTV, CLIPath: []string{"host", "resume"}, Description: "Resume the paused match"},
		{WireType: "host.play_again", Role: ViewerTV, CLIPath: []string{"host", "play-again"}, Description: "Reset active game to lobby for another match"},

		// Shared Player commands
		{WireType: "player.join", Role: ViewerPlayer, CLIPath: []string{"player", "join"}, Description: "Join PartyBox room (or reconnect / take over seat)"},
		{WireType: "player.update_profile", Role: ViewerPlayer, CLIPath: []string{"player", "update-profile"}, Description: "Update player name or avatar"},

		// Dead Drop Player commands
		{WireType: "player.submit_custom_words", Role: ViewerPlayer, CLIPath: []string{"player", "submit-custom-words"}, Description: "[Dead Drop] Submit words for a Custom 4x4 Cover Grid"},
		{WireType: "player.ready_role", Role: ViewerPlayer, CLIPath: []string{"player", "ready-role"}, Description: "[Dead Drop] Confirm secret dossier viewed"},
		{WireType: "player.submit_clue", Role: ViewerPlayer, CLIPath: []string{"player", "submit-clue"}, Description: "[Dead Drop] Complete Signal turn (spoken or typed)"},
		{WireType: "player.ready_vote", Role: ViewerPlayer, CLIPath: []string{"player", "ready-vote"}, Description: "[Dead Drop] Mark ready for Burn Vote"},
		{WireType: "player.cast_vote", Role: ViewerPlayer, CLIPath: []string{"player", "cast-vote"}, Description: "[Dead Drop] Cast or switch live Burn Vote"},
		{WireType: "player.break_tie", Role: ViewerPlayer, CLIPath: []string{"player", "break-tie"}, Description: "[Dead Drop] Cell Lead breaks a top-vote tie"},
		{WireType: "player.guess_word", Role: ViewerPlayer, CLIPath: []string{"player", "guess-word"}, Description: "[Dead Drop] Caught Mole submits Final Decode guess"},

		// Secret AI Player commands
		{WireType: "player.ready_boot", Role: ViewerPlayer, CLIPath: []string{"player", "ready-boot"}, Description: "[Secret AI] Confirm role viewed during Boot Sequence"},
		{WireType: "player.nominate", Role: ViewerPlayer, CLIPath: []string{"player", "nominate"}, Description: "[Secret AI] System Admin nominates Chief Architect"},
		{WireType: "player.vote", Role: ViewerPlayer, CLIPath: []string{"player", "vote"}, Description: "[Secret AI] Cast APPROVE or DENY ballot"},
		{WireType: "player.admin_discard", Role: ViewerPlayer, CLIPath: []string{"player", "admin-discard"}, Description: "[Secret AI] System Admin discards 1 of 3 tiles"},
		{WireType: "player.architect_enact", Role: ViewerPlayer, CLIPath: []string{"player", "architect-enact"}, Description: "[Secret AI] Chief Architect deploys 1 of 2 tiles"},
		{WireType: "player.propose_rollback", Role: ViewerPlayer, CLIPath: []string{"player", "propose-rollback"}, Description: "[Secret AI] Chief Architect proposes a Rollback"},
		{WireType: "player.respond_rollback", Role: ViewerPlayer, CLIPath: []string{"player", "respond-rollback"}, Description: "[Secret AI] System Admin approves or refuses Rollback"},
		{WireType: "player.turing_test", Role: ViewerPlayer, CLIPath: []string{"player", "turing-test"}, Description: "[Secret AI] Inspect an untested player's affiliation"},
		{WireType: "player.priority_override", Role: ViewerPlayer, CLIPath: []string{"player", "priority-override"}, Description: "[Secret AI] Pick next System Admin candidate"},
		{WireType: "player.ack_code_review", Role: ViewerPlayer, CLIPath: []string{"player", "ack-code-review"}, Description: "[Secret AI] Finish Code Review top-3 peek"},
		{WireType: "player.unplug", Role: ViewerPlayer, CLIPath: []string{"player", "unplug"}, Description: "[Secret AI] Permanently unplug a player"},

		// Spectrum Dial Player commands
		{WireType: "player.set_dial", Role: ViewerPlayer, CLIPath: []string{"player", "set-dial"}, Description: "[Spectrum Dial] Sweep live oscilloscope dial (0..100)"},
		{WireType: "player.lock_dial", Role: ViewerPlayer, CLIPath: []string{"player", "lock-dial"}, Description: "[Spectrum Dial] Lock the active team's dial position"},
		{WireType: "player.bet_side", Role: ViewerPlayer, CLIPath: []string{"player", "bet-side"}, Description: "[Spectrum Dial] Rival team bets LEFT or RIGHT of locked needle"},

		// Cipher Grid Player commands
		{WireType: "player.claim_handler", Role: ViewerPlayer, CLIPath: []string{"player", "claim-handler"}, Description: "[Cipher Grid] Claim Handler (Spymaster) role for your team in lobby"},
		{WireType: "player.cipher_clue", Role: ViewerPlayer, CLIPath: []string{"player", "cipher-clue"}, Description: "[Cipher Grid] Active Handler transmits single-word clue + count"},
		{WireType: "player.mark_tile", Role: ViewerPlayer, CLIPath: []string{"player", "mark-tile"}, Description: "[Cipher Grid] Field Agent toggles a live suggestion mark on a 5x5 tile"},
		{WireType: "player.reveal_tile", Role: ViewerPlayer, CLIPath: []string{"player", "reveal-tile"}, Description: "[Cipher Grid] Field Agent confirms & flips a 5x5 tile"},
		{WireType: "player.pass_turn", Role: ViewerPlayer, CLIPath: []string{"player", "pass-turn"}, Description: "[Cipher Grid] Field Agent ends guessing turn (after >=1 guess)"},

		// Wiretap Player commands
		{WireType: "player.wiretap_clues", Role: ViewerPlayer, CLIPath: []string{"player", "wiretap-clues"}, Description: "[Wiretap] Active Encryptor submits 3 clues for their secret 3-digit code"},
		{WireType: "player.wiretap_code", Role: ViewerPlayer, CLIPath: []string{"player", "wiretap-code"}, Description: "[Wiretap] Submit 3-digit Decode (own) or Intercept (rival, Round 2+) guess"},
		{WireType: "player.wiretap_tiebreak", Role: ViewerPlayer, CLIPath: []string{"player", "wiretap-tiebreak"}, Description: "[Wiretap] Submit 4 keyword guesses (#1..#4) during tiebreaker"},

		// Row Six (Take 5), X-Line (Take a Number) & Cancellation Hearts Player commands
		{WireType: "player.play_card", Role: ViewerPlayer, CLIPath: []string{"player", "play-card"}, Description: "[Row Six / X-Line / Cancellation Hearts] Play 1 card from your hand"},
		{WireType: "player.choose_row", Role: ViewerPlayer, CLIPath: []string{"player", "choose-row"}, Description: "[Row Six / X-Line] Choose which row to take when your card is too low"},
		{WireType: "player.feed_xrow", Role: ViewerPlayer, CLIPath: []string{"player", "feed-xrow"}, Description: "[X-Line] Place 1 card from your hand into your personal ascending X-Line"},
		{WireType: "player.pass_cards", Role: ViewerPlayer, CLIPath: []string{"player", "pass-cards"}, Description: "[Cancellation Hearts] Select 3 card IDs to pass before the hand begins"},

		// Last Clue Standing (Just One) Player commands
		{WireType: "player.lc_submit_clues", Role: ViewerPlayer, CLIPath: []string{"player", "lc-clues"}, Description: "[Last Clue Standing] Submit 1 clue word (or 2 in 3-player mode)"},
		{WireType: "player.lc_toggle_clue", Role: ViewerPlayer, CLIPath: []string{"player", "lc-toggle-clue"}, Description: "[Last Clue Standing] Strike or restore a clue during private group review"},
		{WireType: "player.lc_approve_review", Role: ViewerPlayer, CLIPath: []string{"player", "lc-approve"}, Description: "[Last Clue Standing] Lock clue review and send surviving clues to TV"},
		{WireType: "player.lc_guess", Role: ViewerPlayer, CLIPath: []string{"player", "lc-guess"}, Description: "[Last Clue Standing] Active Guesser submits 1 guess or passes safely"},

		// Midnight Swap (One Night) Player commands
		{WireType: "player.ms_ready_night", Role: ViewerPlayer, CLIPath: []string{"player", "ms-ready-night"}, Description: "[Midnight Swap] Confirm starting role viewed before Night begins"},
		{WireType: "player.ms_night_action", Role: ViewerPlayer, CLIPath: []string{"player", "ms-night"}, Description: "[Midnight Swap] Submit active Night Role action (peek, swap, or ack)"},
		{WireType: "player.ms_vote", Role: ViewerPlayer, CLIPath: []string{"player", "ms-vote"}, Description: "[Midnight Swap] Cast secret final elimination vote"},

		// High Stakes (Wits & Wagers) Player commands
		{WireType: "player.hs_submit_guess", Role: ViewerPlayer, CLIPath: []string{"player", "hs-guess"}, Description: "[High Stakes] Submit secret numeric trivia guess"},
		{WireType: "player.hs_place_bet", Role: ViewerPlayer, CLIPath: []string{"player", "hs-bet"}, Description: "[High Stakes] Place or move Bet 0/1 onto a Payout Mat slot (+ optional extra bankroll chips)"},
		{WireType: "player.hs_lock_bets", Role: ViewerPlayer, CLIPath: []string{"player", "hs-lock-bets"}, Description: "[High Stakes] Lock in both bets for the current round"},
	}
}

type HTTPEndpointSpec struct {
	Method      string
	Pattern     string
	CLIPath     []string
	Description string
}

func AllHTTPEndpoints() []HTTPEndpointSpec {
	return []HTTPEndpointSpec{
		{Method: "GET", Pattern: "/healthz", CLIPath: []string{"health"}, Description: "Check server health"},
		{Method: "GET", Pattern: "/api/version", CLIPath: []string{"version"}, Description: "Show server & protocol version"},
		{Method: "GET", Pattern: "/api/network", CLIPath: []string{"network"}, Description: "Show detected LAN IPs and join base URL"},
		{Method: "GET", Pattern: "/api/games", CLIPath: []string{"games", "list"}, Description: "List all games bundled in PartyBox"},
		{Method: "GET", Pattern: "/api/leaderboard", CLIPath: []string{"leaderboard"}, Description: "Show Hall of Fame top winning players"},
		{Method: "GET", Pattern: "/api/topics", CLIPath: []string{"topics", "list"}, Description: "List Dead Drop original 4x4 topic packs"},
		{Method: "GET", Pattern: "/api/spectrum/packs", CLIPath: []string{"spectrum", "packs"}, Description: "List Spectrum Dial original binary card packs"},
		{Method: "GET", Pattern: "/api/ciphergrid/packs", CLIPath: []string{"ciphergrid", "packs"}, Description: "List Cipher Grid original 400+ codename word packs"},
		{Method: "GET", Pattern: "/api/wiretap/packs", CLIPath: []string{"wiretap", "packs"}, Description: "List Wiretap original 400+ keyword packs"},
		{Method: "GET", Pattern: "/api/lastclue/packs", CLIPath: []string{"lastclue", "packs"}, Description: "List Last Clue Standing original 400 Mystery Word packs"},
		{Method: "GET", Pattern: "/api/highstakes/packs", CLIPath: []string{"highstakes", "packs"}, Description: "List High Stakes original 120 numeric trivia question packs"},
		{Method: "POST", Pattern: "/api/rooms", CLIPath: []string{"room", "create"}, Description: "Create a new PartyBox room"},
		{Method: "GET", Pattern: "/api/rooms/{code}", CLIPath: []string{"room", "info"}, Description: "Get public PartyBox room status"},
		{Method: "GET", Pattern: "/api/rooms/{code}/qr.svg", CLIPath: []string{"room", "qr"}, Description: "Render room join QR code as SVG"},
		{Method: "GET", Pattern: "/api/settings", CLIPath: []string{"settings", "get"}, Description: "Show persistent PartyBox console settings (Wi-Fi QR config)"},
		{Method: "PUT", Pattern: "/api/settings", CLIPath: []string{"settings", "set"}, Description: "Update persistent PartyBox console settings (Wi-Fi QR config)"},
		{Method: "GET", Pattern: "/api/wifi/qr.svg", CLIPath: []string{"wifi", "qr"}, Description: "Render configured Guest Wi-Fi QR code as SVG"},
		{Method: "POST", Pattern: "/api/system/restart", CLIPath: []string{"system", "restart"}, Description: "Trigger graceful server restart and notify all connected clients to reload"},
	}
}
