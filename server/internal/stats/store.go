// Package stats persists living-room Hall of Fame leaderboards and recent
// match records across restarts in a human-readable YAML file (leaderboard.yaml)
// using atomic write-rename.
package stats

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

const yamlHeader = "# PartyBox Leaderboard — automatically maintained across game nights.\n"

// PlayerResult captures one player's participation in a finished match.
type PlayerResult struct {
	Name   string         `json:"name" yaml:"name"`
	Won    bool           `json:"won" yaml:"won"`
	Score  int            `json:"score,omitempty" yaml:"score,omitempty"`
	Role   string         `json:"role,omitempty" yaml:"role,omitempty"`
	Extras map[string]int `json:"extras,omitempty" yaml:"extras,omitempty"`
}

// MatchRecord stores a completed match in the persistent archive.
type MatchRecord struct {
	ID         string         `json:"id" yaml:"id"`
	GameID     string         `json:"game_id" yaml:"game_id"`
	GameTitle  string         `json:"game_title" yaml:"game_title"`
	FinishedAt time.Time      `json:"finished_at" yaml:"finished_at"`
	Winners    []string       `json:"winners" yaml:"winners"`
	Summary    string         `json:"summary" yaml:"summary"`
	Players    []PlayerResult `json:"players" yaml:"players"`
}

// PlayerStats tracks cumulative lifetime stats for one normalized player name.
type PlayerStats struct {
	Key           string         `json:"key" yaml:"key"`
	DisplayName   string         `json:"display_name" yaml:"display_name"`
	Wins          int            `json:"wins" yaml:"wins"`
	GamesPlayed   int            `json:"games_played" yaml:"games_played"`
	CurrentStreak int            `json:"current_streak" yaml:"current_streak"`
	BestStreak    int            `json:"best_streak" yaml:"best_streak"`
	GameWins      map[string]int `json:"game_wins" yaml:"game_wins,omitempty"`
	GamePlayed    map[string]int `json:"game_played" yaml:"game_played,omitempty"`
	Badges        map[string]int `json:"badges" yaml:"badges,omitempty"`
	LastPlayedAt  time.Time      `json:"last_played_at" yaml:"last_played_at"`
}

// LeaderboardEntry is the ranked row returned by GET /api/leaderboard.
type LeaderboardEntry struct {
	Rank          int            `json:"rank" yaml:"rank"`
	Name          string         `json:"name" yaml:"name"`
	Wins          int            `json:"wins" yaml:"wins"`
	GamesPlayed   int            `json:"games_played" yaml:"games_played"`
	WinRatePct    int            `json:"win_rate_pct" yaml:"win_rate_pct"`
	CurrentStreak int            `json:"current_streak" yaml:"current_streak"`
	BestStreak    int            `json:"best_streak" yaml:"best_streak"`
	GameWins      map[string]int `json:"game_wins,omitempty" yaml:"game_wins,omitempty"`
	Badges        map[string]int `json:"badges,omitempty" yaml:"badges,omitempty"`
}

// LeaderboardResponse is the full Hall of Fame payload served to TV & Phones.
type LeaderboardResponse struct {
	UpdatedAt     time.Time                     `json:"updated_at" yaml:"updated_at"`
	TotalMatches  int                           `json:"total_matches" yaml:"total_matches"`
	Overall       []LeaderboardEntry            `json:"overall" yaml:"overall"`
	ByGame        map[string][]LeaderboardEntry `json:"by_game" yaml:"by_game"`
	RecentMatches []MatchRecord                 `json:"recent_matches" yaml:"recent_matches"`
}

type persistedFile struct {
	UpdatedAt     time.Time               `json:"updated_at" yaml:"updated_at"`
	TotalMatches  int                     `json:"total_matches" yaml:"total_matches"`
	Players       map[string]*PlayerStats `json:"players" yaml:"players"`
	RecentMatches []MatchRecord           `json:"recent_matches" yaml:"recent_matches"`
}

// Store manages thread-safe persistent Hall of Fame stats in leaderboard.yaml.
type Store struct {
	mu   sync.RWMutex
	path string
	data persistedFile
}

// DefaultDataDir returns the default persistent directory for PartyBox data.
func DefaultDataDir() string {
	if v := os.Getenv("PARTYBOX_DATA"); v != "" {
		return v
	}
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "partybox")
	}
	return filepath.Join(os.TempDir(), "partybox")
}

// Open loads or creates leaderboard.yaml inside dataDir (if empty, memory-only).
// If a legacy stats.json exists without leaderboard.yaml, it is automatically
// migrated into leaderboard.yaml on startup.
func Open(dataDir string) (*Store, error) {
	s := &Store{
		data: persistedFile{
			UpdatedAt:     time.Now().UTC(),
			Players:       make(map[string]*PlayerStats),
			RecentMatches: []MatchRecord{},
		},
	}
	if dataDir != "" {
		if err := os.MkdirAll(dataDir, 0o755); err != nil {
			return nil, err
		}
		s.path = filepath.Join(dataDir, "leaderboard.yaml")
		if raw, err := os.ReadFile(s.path); err == nil && len(raw) > 0 {
			var loaded persistedFile
			if err := yaml.Unmarshal(raw, &loaded); err == nil {
				normalizeLoaded(&loaded)
				s.data = loaded
			}
		} else {
			// Check for legacy stats.json to migrate transparently.
			legacyPath := filepath.Join(dataDir, "stats.json")
			if raw, err := os.ReadFile(legacyPath); err == nil && len(raw) > 0 {
				var loaded persistedFile
				if err := json.Unmarshal(raw, &loaded); err == nil {
					normalizeLoaded(&loaded)
					s.data = loaded
				}
			}
			// Always ensure leaderboard.yaml exists on disk as soon as the binary runs!
			if err := s.saveLocked(); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

// Path returns the full path to leaderboard.yaml (or "" if memory-only).
func (s *Store) Path() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.path
}

func normalizeLoaded(loaded *persistedFile) {
	if loaded.Players == nil {
		loaded.Players = make(map[string]*PlayerStats)
	}
	for _, ps := range loaded.Players {
		if ps.GameWins == nil {
			ps.GameWins = make(map[string]int)
		}
		if ps.GamePlayed == nil {
			ps.GamePlayed = make(map[string]int)
		}
		if ps.Badges == nil {
			ps.Badges = make(map[string]int)
		}
	}
	if loaded.RecentMatches == nil {
		loaded.RecentMatches = []MatchRecord{}
	}
}

// RecordMatch persists a finished match and updates all participating players' stats.
func (s *Store) RecordMatch(rec MatchRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if rec.FinishedAt.IsZero() {
		rec.FinishedAt = time.Now().UTC()
	}
	s.data.TotalMatches++
	s.data.UpdatedAt = rec.FinishedAt

	for _, pr := range rec.Players {
		key := normalizeName(pr.Name)
		if key == "" {
			continue
		}
		ps, ok := s.data.Players[key]
		if !ok {
			ps = &PlayerStats{
				Key:        key,
				GameWins:   make(map[string]int),
				GamePlayed: make(map[string]int),
				Badges:     make(map[string]int),
			}
			s.data.Players[key] = ps
		}
		ps.DisplayName = strings.TrimSpace(pr.Name)
		ps.GamesPlayed++
		ps.GamePlayed[rec.GameID]++
		ps.LastPlayedAt = rec.FinishedAt
		if pr.Won {
			ps.Wins++
			ps.GameWins[rec.GameID]++
			ps.CurrentStreak++
			if ps.CurrentStreak > ps.BestStreak {
				ps.BestStreak = ps.CurrentStreak
			}
		} else {
			ps.CurrentStreak = 0
		}
		for bk, bv := range pr.Extras {
			if bv > 0 {
				ps.Badges[bk] += bv
			}
		}
	}

	// Prepend most recent match, cap archive at 30.
	s.data.RecentMatches = append([]MatchRecord{rec}, s.data.RecentMatches...)
	if len(s.data.RecentMatches) > 30 {
		s.data.RecentMatches = s.data.RecentMatches[:30]
	}

	return s.saveLocked()
}

// Reset clears all Hall of Fame stats for a fresh game-night season.
func (s *Store) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = persistedFile{
		UpdatedAt:     time.Now().UTC(),
		Players:       make(map[string]*PlayerStats),
		RecentMatches: []MatchRecord{},
	}
	return s.saveLocked()
}

// Leaderboard builds ranked overall and per-game top player tables.
func (s *Store) Leaderboard() LeaderboardResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	overall := make([]LeaderboardEntry, 0, len(s.data.Players))
	gameIDs := make(map[string]bool)

	for _, ps := range s.data.Players {
		for gid := range ps.GamePlayed {
			gameIDs[gid] = true
		}
		overall = append(overall, LeaderboardEntry{
			Name:          ps.DisplayName,
			Wins:          ps.Wins,
			GamesPlayed:   ps.GamesPlayed,
			WinRatePct:    pct(ps.Wins, ps.GamesPlayed),
			CurrentStreak: ps.CurrentStreak,
			BestStreak:    ps.BestStreak,
			GameWins:      cloneMap(ps.GameWins),
			Badges:        cloneMap(ps.Badges),
		})
	}
	rankEntries(overall)

	byGame := make(map[string][]LeaderboardEntry, len(gameIDs))
	for gid := range gameIDs {
		var rows []LeaderboardEntry
		for _, ps := range s.data.Players {
			played := ps.GamePlayed[gid]
			if played == 0 {
				continue
			}
			wins := ps.GameWins[gid]
			rows = append(rows, LeaderboardEntry{
				Name:          ps.DisplayName,
				Wins:          wins,
				GamesPlayed:   played,
				WinRatePct:    pct(wins, played),
				CurrentStreak: ps.CurrentStreak,
				BestStreak:    ps.BestStreak,
				Badges:        cloneMap(ps.Badges),
			})
		}
		rankEntries(rows)
		byGame[gid] = rows
	}

	recent := make([]MatchRecord, len(s.data.RecentMatches))
	copy(recent, s.data.RecentMatches)

	return LeaderboardResponse{
		UpdatedAt:     s.data.UpdatedAt,
		TotalMatches:  s.data.TotalMatches,
		Overall:       overall,
		ByGame:        byGame,
		RecentMatches: recent,
	}
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	raw, err := yaml.Marshal(&s.data)
	if err != nil {
		return err
	}
	out := append([]byte(yamlHeader), raw...)
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, out, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func pct(wins, played int) int {
	if played <= 0 {
		return 0
	}
	return int((float64(wins)/float64(played))*100 + 0.5)
}

func cloneMap(in map[string]int) map[string]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func rankEntries(rows []LeaderboardEntry) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Wins != rows[j].Wins {
			return rows[i].Wins > rows[j].Wins
		}
		if rows[i].WinRatePct != rows[j].WinRatePct {
			return rows[i].WinRatePct > rows[j].WinRatePct
		}
		if rows[i].GamesPlayed != rows[j].GamesPlayed {
			return rows[i].GamesPlayed > rows[j].GamesPlayed
		}
		return strings.ToLower(rows[i].Name) < strings.ToLower(rows[j].Name)
	})
	for i := range rows {
		rows[i].Rank = i + 1
	}
}
