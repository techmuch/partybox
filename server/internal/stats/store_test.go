package stats

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreYAMLCreationPersistenceAndRanking(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	// Must immediately create leaderboard.yaml on startup!
	yamlPath := filepath.Join(dir, "leaderboard.yaml")
	if st.Path() != yamlPath {
		t.Fatalf("expected Path %q, got %q", yamlPath, st.Path())
	}
	initBytes, err := os.ReadFile(yamlPath)
	if err != nil {
		t.Fatalf("expected leaderboard.yaml to be created immediately on Open: %v", err)
	}
	if !strings.Contains(string(initBytes), "total_matches: 0") {
		t.Fatalf("expected readable YAML header/content, got:\n%s", string(initBytes))
	}

	if err := st.RecordMatch(MatchRecord{
		ID:        "m1",
		GameID:    "deaddrop",
		GameTitle: "DEAD DROP",
		Winners:   []string{"David"},
		Summary:   "David won 6 pts",
		Players: []PlayerResult{
			{Name: "David", Won: true, Score: 6, Extras: map[string]int{"mole_escapes": 1}},
			{Name: "Brennan", Won: false, Score: 4},
		},
	}); err != nil {
		t.Fatalf("RecordMatch 1: %v", err)
	}

	if err := st.RecordMatch(MatchRecord{
		ID:        "m2",
		GameID:    "secretai",
		GameTitle: "SECRET AI",
		Winners:   []string{"david", "Maya"},
		Summary:   "Humans deployed 5 Safety Patches",
		Players: []PlayerResult{
			{Name: "david", Won: true, Role: "human", Extras: map[string]int{"human_wins": 1}},
			{Name: "Maya", Won: true, Role: "human", Extras: map[string]int{"human_wins": 1}},
			{Name: "Brennan", Won: false, Role: "secret_ai"},
		},
	}); err != nil {
		t.Fatalf("RecordMatch 2: %v", err)
	}

	// Re-open from leaderboard.yaml to confirm atomic YAML persistence!
	reloaded, err := Open(dir)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	lb := reloaded.Leaderboard()
	if lb.TotalMatches != 2 {
		t.Fatalf("expected 2 total matches, got %d", lb.TotalMatches)
	}
	if len(lb.Overall) != 3 {
		t.Fatalf("expected 3 unique players, got %d", len(lb.Overall))
	}
	if lb.Overall[0].Wins != 2 || lb.Overall[0].BestStreak != 2 || lb.Overall[0].WinRatePct != 100 {
		t.Fatalf("unexpected #1 leader: %+v", lb.Overall[0])
	}
	if len(lb.ByGame["deaddrop"]) != 2 || len(lb.ByGame["secretai"]) != 3 {
		t.Fatalf("unexpected per-game breakdowns: %+v", lb.ByGame)
	}

	if err := reloaded.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if got := reloaded.Leaderboard().TotalMatches; got != 0 {
		t.Fatalf("expected 0 matches after reset, got %d", got)
	}
}
