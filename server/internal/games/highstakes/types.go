// Package highstakes implements the pure deterministic rules engine for
// HIGH STAKES — PartyBox's original living-room numeric-trivia & casino
// payout-mat wagering game inspired by Wits & Wagers.
package highstakes

import "time"

const (
	MinPlayers       = 3
	MaxPlayers       = 10
	IntroTotalStages = 4

	DefaultTotalRounds    = 7
	DefaultGuessTimerSec  = 35
	DefaultWagerTimerSec  = 45
	ClosestGuessBonus     = 3
	AllTooHighOdds        = 6
	MaxGuessValue         = 999999999
	BetsPerPlayer         = 2
)

type Phase string

const (
	PhaseLobby       Phase = "lobby"
	PhaseIntro       Phase = "intro"
	PhaseGuess       Phase = "guess"
	PhaseWager       Phase = "wager"
	PhaseRoundResult Phase = "round_result"
	PhaseGameOver    Phase = "game_over"
)

type ViewerRole string

const (
	ViewerTV     ViewerRole = "tv"
	ViewerPlayer ViewerRole = "player"
)

// PackMeta describes one toggleable trivia question pack.
type PackMeta struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Count       int    `json:"count"`
}

// Question is one original numeric trivia prompt with exact integer answer.
type Question struct {
	ID      string `json:"id"`
	Pack    string `json:"pack"`
	Prompt  string `json:"prompt"`
	Unit    string `json:"unit"`
	Answer  int    `json:"answer"`
	Factoid string `json:"factoid"`
}

// Options configures match length, timers, and enabled trivia packs.
type Options struct {
	TotalRounds   int      `json:"total_rounds"`    // 5 (Quick), 7 (Classic), 10 (Marathon)
	GuessTimerSec int      `json:"guess_timer_sec"` // 0 (off), 25, 35, 50
	WagerTimerSec int      `json:"wager_timer_sec"` // 0 (off), 30, 45, 60
	Packs         []string `json:"packs"`
	SkipIntro     bool     `json:"skip_intro"`
}

func DefaultOptions() Options {
	return Options{
		TotalRounds:   DefaultTotalRounds,
		GuessTimerSec: DefaultGuessTimerSec,
		WagerTimerSec: DefaultWagerTimerSec,
		Packs:         AllPackIDs(),
		SkipIntro:     false,
	}
}

// Bet represents one of a player's two wager tokens (Bet 0 or Bet 1).
type Bet struct {
	Placed     bool `json:"placed"`
	SlotIndex  int  `json:"slot_index"`  // 0 = ALL TOO HIGH, 1..K = sorted unique guess slots
	ExtraChips int  `json:"extra_chips"` // Additional risked bankroll chips stacked atop the 1 free base chip
}

// Player holds authoritative server state for one seat in High Stakes.
type Player struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Connected      bool
	Bankroll       int
	ClosestGuesses int

	// Per-round ephemeral state
	HasGuessed    bool
	GuessValue    int
	Bets          [BetsPerPlayer]Bet
	BetsLocked    bool
	LastRoundNet  int
	LastBonus     int
	LastWonBetCnt int
}

// MatBetChip shows one live bet chip stack placed on a mat slot.
type MatBetChip struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	Avatar     string `json:"avatar"`
	BetIndex   int    `json:"bet_index"`   // 0 or 1
	ExtraChips int    `json:"extra_chips"` // risked bankroll chips
	TotalStake int    `json:"total_stake"` // 1 (free base) + extra_chips
	Locked     bool   `json:"locked"`
}

// MatSlot represents one column on the Casino Payout Mat.
// Slot 0 is always "ALL TOO HIGH" (6:1). Slots 1..K are ascending unique guesses.
type MatSlot struct {
	Index       int          `json:"index"`
	IsAllHigh   bool         `json:"is_all_high"`
	GuessValue  *int         `json:"guess_value,omitempty"` // nil for ALL TOO HIGH
	Odds        int          `json:"odds"`                  // 2..6 (pays Odds to 1)
	PlayerIDs   []string     `json:"player_ids,omitempty"`
	PlayerNames []string     `json:"player_names,omitempty"`
	Bets        []MatBetChip `json:"bets"`
	IsWinner    bool         `json:"is_winner"`
}

// PlayerPublicView is safe to send to TV and all players.
type PlayerPublicView struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Avatar         string `json:"avatar"`
	Seat           int    `json:"seat"`
	Connected      bool   `json:"connected"`
	Bankroll       int    `json:"bankroll"`
	ClosestGuesses int    `json:"closest_guesses"`
	HasGuessed     bool   `json:"has_guessed"`
	BetsPlaced     int    `json:"bets_placed"`
	BetsLocked     bool   `json:"bets_locked"`
	LastRoundNet   int    `json:"last_round_net"`
	LastBonus      int    `json:"last_bonus"`
	LastWonBetCnt  int    `json:"last_won_bet_cnt"`
	Rank           int    `json:"rank,omitempty"`
	Won            bool   `json:"won,omitempty"`
}

// SelfView contains private per-player state sent ONLY to that player's phone.
type SelfView struct {
	PlayerID          string            `json:"player_id"`
	Name              string            `json:"name"`
	Avatar            string            `json:"avatar"`
	Seat              int               `json:"seat"`
	Bankroll          int               `json:"bankroll"`
	AvailableToRisk   int               `json:"available_to_risk"` // bankroll minus currently allocated extra chips
	HasGuessed        bool              `json:"has_guessed"`
	MyGuess           *int              `json:"my_guess,omitempty"`
	MyBets            [BetsPerPlayer]Bet `json:"my_bets"`
	BetsLocked        bool              `json:"bets_locked"`
	CanGuess          bool              `json:"can_guess"`
	CanWager          bool              `json:"can_wager"`
	CanLockBets       bool              `json:"can_lock_bets"`
}

// QuestionPublicView omits Answer and Factoid until PhaseRoundResult!
type QuestionPublicView struct {
	ID      string `json:"id"`
	Pack    string `json:"pack"`
	Prompt  string `json:"prompt"`
	Unit    string `json:"unit"`
	Answer  *int   `json:"answer,omitempty"`  // ZERO-LEAKAGE: nil before round_result
	Factoid string `json:"factoid,omitempty"` // ZERO-LEAKAGE: empty before round_result
}

// GameView is the viewer-scoped projection broadcast on every state change.
type GameView struct {
	RoomCode          string              `json:"room_code"`
	Phase             Phase               `json:"phase"`
	Paused            bool                `json:"paused"`
	IntroStage        int                 `json:"intro_stage"`
	IntroTotalStages  int                 `json:"intro_total_stages"`
	Options           Options             `json:"options"`
	AvailablePacks    []PackMeta          `json:"available_packs"`
	RoundNumber       int                 `json:"round_number"`
	TotalRounds       int                 `json:"total_rounds"`
	IsFinalRound      bool                `json:"is_final_round"`
	Question          *QuestionPublicView `json:"question,omitempty"`
	Mat               []MatSlot           `json:"mat,omitempty"`
	WinningSlotIndex  *int                `json:"winning_slot_index,omitempty"`
	ClosestBonusIDs   []string            `json:"closest_bonus_ids,omitempty"`
	OutcomeHeadline   string              `json:"outcome_headline,omitempty"`
	TimerEndsAt       *time.Time          `json:"timer_ends_at,omitempty"`
	TimerRemainingMs  int64               `json:"timer_remaining_ms"`
	Players           []PlayerPublicView  `json:"players"`
	WinnerIDs         []string            `json:"winner_ids,omitempty"`
	Self              *SelfView           `json:"self,omitempty"`
}

// RosterPlayer is the room-level player input used to sync seats.
type RosterPlayer struct {
	ID        string
	Name      string
	Avatar    string
	Seat      int
	Connected bool
}
