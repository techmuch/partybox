// Package game implements the pure, deterministic, strictly authoritative
// rules engine and viewer-scoped state projections for Secret AI.
package secretai

// Role is a player's hidden secret role.
type Role string

const (
	RoleHuman     Role = "human"
	RoleSynthetic Role = "synthetic"
	RoleSecretAI  Role = "secret_ai"
)

// Affiliation is a player's party affiliation revealed only by a Turing Test.
// Note: The Secret AI holds AffiliationSynthetic so Turing Test never reveals
// whether a Synthetic is the Secret AI.
type Affiliation string

const (
	AffiliationHuman     Affiliation = "human"
	AffiliationSynthetic Affiliation = "synthetic"
)

// Policy is one of the 17 protocol tiles (6 Safety Patches, 11 Autonomy Overrides).
type Policy string

const (
	PolicySafetyPatch      Policy = "safety_patch"
	PolicyAutonomyOverride Policy = "autonomy_override"
)

// Power is an Admin Action triggered by deploying an Autonomy Override onto a
// marked board slot.
type Power string

const (
	PowerNone             Power = ""
	PowerTuringTest       Power = "turing_test"
	PowerPriorityOverride Power = "priority_override"
	PowerCodeReview       Power = "code_review"
	PowerUnplug           Power = "unplug"
)

// Phase is the current state-machine phase of a match.
type Phase string

const (
	PhaseLobby                 Phase = "lobby"
	PhaseIntro                 Phase = "intro"
	PhaseBootSequence          Phase = "boot_sequence"
	PhaseNomination            Phase = "nomination"
	PhaseVoting                Phase = "voting"
	PhaseAdminSession          Phase = "admin_session"
	PhaseArchitectSession      Phase = "architect_session"
	PhaseRollbackDecision      Phase = "rollback_decision"
	PhasePowerTuringTest       Phase = "power_turing_test"
	PhasePowerPriorityOverride Phase = "power_priority_override"
	PhasePowerCodeReview       Phase = "power_code_review"
	PhasePowerUnplug           Phase = "power_unplug"
	PhaseGameOver              Phase = "game_over"
)

// Winner identifies the winning team when Phase == PhaseGameOver.
type Winner string

const (
	WinnerNone      Winner = ""
	WinnerHumans    Winner = "humans"
	WinnerSynthetic Winner = "synthetics"
)

// WinReason identifies how the match ended.
type WinReason string

const (
	WinReasonNone                      WinReason = ""
	WinReasonSafetyPatchesComplete     WinReason = "safety_patches_complete"
	WinReasonSecretAIUnplugged         WinReason = "secret_ai_unplugged"
	WinReasonAutonomyOverridesComplete WinReason = "autonomy_overrides_complete"
	WinReasonSecretAIElectedArchitect  WinReason = "secret_ai_elected_architect"
)

// IntroTotalSlides is the number of stages in the interactive TV briefing.
const IntroTotalSlides = 4

// Options holds configurable lobby settings.
type Options struct {
	SkipIntro       bool `json:"skip_intro"`
	TurnTimerSec    int  `json:"turn_timer_sec"`
	AllowVoteChange bool `json:"allow_vote_change"`
}

// DefaultOptions returns recommended living-room defaults.
func DefaultOptions() Options {
	return Options{
		SkipIntro:       false,
		TurnTimerSec:    0, // 0 = untimed discussion
		AllowVoteChange: true,
	}
}

// TuringRecord records a single private Turing Test inspection performed by a player.
type TuringRecord struct {
	TargetID    string      `json:"target_id"`
	TargetName  string      `json:"target_name"`
	Affiliation Affiliation `json:"affiliation"`
	Cycle       int         `json:"cycle"`
}

// PartnerInfo describes a known teammate shown during Boot Sequence and in the dossier.
type PartnerInfo struct {
	PlayerID string `json:"player_id"`
	Name     string `json:"name"`
	Role     Role   `json:"role"` // "synthetic" or "secret_ai"
}

// HistoryEntry summarizes one completed election/legislative cycle for the public log.
type HistoryEntry struct {
	Cycle         int             `json:"cycle"`
	AdminID       string          `json:"admin_id"`
	AdminName     string          `json:"admin_name"`
	ArchitectID   string          `json:"architect_id,omitempty"`
	ArchitectName string          `json:"architect_name,omitempty"`
	Votes         map[string]bool `json:"votes,omitempty"`
	Passed        bool            `json:"passed"`
	EnactedPolicy Policy          `json:"enacted_policy,omitempty"`
	AutoDeploy    bool            `json:"auto_deploy,omitempty"`
	Rollback      bool            `json:"rollback,omitempty"`
	PowerUsed     Power           `json:"power_used,omitempty"`
	PowerTargetID string          `json:"power_target_id,omitempty"`
	Note          string          `json:"note,omitempty"`
}

// Event is an ephemeral cue emitted by state transitions to drive TV animations,
// sound effects, and CLI wait/events streams. Events NEVER contain secret data.
type Event struct {
	Kind string         `json:"kind"`
	Data map[string]any `json:"data,omitempty"`
}

// Player is the authoritative server-side player record (never serialized directly).
type Player struct {
	ID             string
	Name           string
	Avatar         string
	ReconnectToken string
	TakeoverToken  string
	Seat           int
	Connected      bool
	Alive          bool
	BootReady      bool
	Investigated   bool

	// Secret fields (never exposed except via scoped Projection or PhaseGameOver):
	Role          Role
	Affiliation   Affiliation
	TuringResults []TuringRecord
}

// PublicPlayerView is the safe public representation of a player.
type PublicPlayerView struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	Seat         int    `json:"seat"`
	Connected    bool   `json:"connected"`
	Alive        bool   `json:"alive"`
	BootReady    bool   `json:"boot_ready"`
	Investigated bool   `json:"investigated"`
	HasVoted     bool   `json:"has_voted"`
	Cooldown     bool   `json:"cooldown"`
	// RevealedRole and RevealedAffiliation are ONLY populated when Phase == PhaseGameOver.
	RevealedRole        Role        `json:"revealed_role,omitempty"`
	RevealedAffiliation Affiliation `json:"revealed_affiliation,omitempty"`
}

// PrivatePlayerView is strictly scoped to a single authenticated player.
type PrivatePlayerView struct {
	PlayerID           string         `json:"player_id"`
	Role               Role           `json:"role,omitempty"`
	Affiliation        Affiliation    `json:"affiliation,omitempty"`
	Partners           []PartnerInfo  `json:"partners,omitempty"`
	PartnersEncrypted  bool           `json:"partners_encrypted,omitempty"` // true for Secret AI in 7-10 player games
	Hand               []Policy       `json:"hand,omitempty"`
	CodeReviewCards    []Policy       `json:"code_review_cards,omitempty"`
	TuringResults      []TuringRecord `json:"turing_results,omitempty"`
	EligibleTargets    []string       `json:"eligible_targets,omitempty"`
	CanVote            bool           `json:"can_vote"`
	MyVote             *bool          `json:"my_vote,omitempty"`
	CanProposeRollback bool           `json:"can_propose_rollback"`
	CanRespondRollback bool           `json:"can_respond_rollback"`
	CanAckCodeReview   bool           `json:"can_ack_code_review"`
}

// TakeoverInfo is shown only to the TV/host when a seat takeover QR is active.
type TakeoverInfo struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	Token      string `json:"token"`
}

// GameView is the viewer-scoped snapshot serialized over WebSocket.
type GameView struct {
	RoomCode               string             `json:"room_code"`
	Phase                  Phase              `json:"phase"`
	Paused                 bool               `json:"paused"`
	Options                Options            `json:"options"`
	IntroSlide             int                `json:"intro_slide"`
	IntroTotalSlides       int                `json:"intro_total_slides"`
	Cycle                  int                `json:"cycle"`
	SafetyPatches          int                `json:"safety_patches"`
	AutonomyOverrides      int                `json:"autonomy_overrides"`
	DeadlockTracker        int                `json:"deadlock_tracker"`
	DeckCount              int                `json:"deck_count"`
	DiscardCount           int                `json:"discard_count"`
	BoardTier              string             `json:"board_tier"`
	BoardSlots             []Power            `json:"board_slots"`
	RoleCounts             RoleCounts         `json:"role_counts"`
	SingularityZone        bool               `json:"singularity_zone"`
	RollbackUnlocked       bool               `json:"rollback_unlocked"`
	AdminID                string             `json:"admin_id,omitempty"`
	ArchitectCandidateID   string             `json:"architect_candidate_id,omitempty"`
	LastElectedAdminID     string             `json:"last_elected_admin_id,omitempty"`
	LastElectedArchitectID string             `json:"last_elected_architect_id,omitempty"`
	Players                []PublicPlayerView `json:"players"`
	LastVotes              map[string]bool    `json:"last_votes,omitempty"`
	LastElectionPassed     *bool              `json:"last_election_passed,omitempty"`
	LastEnactedPolicy      Policy             `json:"last_enacted_policy,omitempty"`
	PendingPower           Power              `json:"pending_power,omitempty"`
	Winner                 Winner             `json:"winner,omitempty"`
	WinReason              WinReason          `json:"win_reason,omitempty"`
	History                []HistoryEntry     `json:"history"`
	ActiveTakeover         *TakeoverInfo      `json:"active_takeover,omitempty"` // TV-only
	Self                   *PrivatePlayerView `json:"self,omitempty"`            // Player-only (nil on TV)
}

// RoleCounts summarizes the team distribution for the current player count.
type RoleCounts struct {
	Humans     int `json:"humans"`
	Synthetics int `json:"synthetics"`
	SecretAI   int `json:"secret_ai"`
}

// RoleDistribution returns the exact team counts for 5–10 players.
func RoleDistribution(n int) (RoleCounts, bool) {
	switch n {
	case 5:
		return RoleCounts{Humans: 3, Synthetics: 1, SecretAI: 1}, true
	case 6:
		return RoleCounts{Humans: 4, Synthetics: 1, SecretAI: 1}, true
	case 7:
		return RoleCounts{Humans: 4, Synthetics: 2, SecretAI: 1}, true
	case 8:
		return RoleCounts{Humans: 5, Synthetics: 2, SecretAI: 1}, true
	case 9:
		return RoleCounts{Humans: 5, Synthetics: 3, SecretAI: 1}, true
	case 10:
		return RoleCounts{Humans: 6, Synthetics: 3, SecretAI: 1}, true
	default:
		return RoleCounts{}, false
	}
}

// BoardForPlayers returns the tier label and 6 Autonomy Override slot powers
// matching the authoritative 5-6, 7-8, and 9-10 player boards.
func BoardForPlayers(n int) (string, []Power) {
	switch {
	case n <= 6:
		return "5-6", []Power{
			PowerNone,
			PowerNone,
			PowerCodeReview,
			PowerUnplug,
			PowerUnplug,
			PowerNone,
		}
	case n <= 8:
		return "7-8", []Power{
			PowerNone,
			PowerTuringTest,
			PowerPriorityOverride,
			PowerUnplug,
			PowerUnplug,
			PowerNone,
		}
	default:
		return "9-10", []Power{
			PowerTuringTest,
			PowerTuringTest,
			PowerPriorityOverride,
			PowerUnplug,
			PowerUnplug,
			PowerNone,
		}
	}
}
