package xline

import (
	mrand "math/rand"
	"testing"
)

func TestVariableRowsXRowAndDoublePenaltyBreak(t *testing.T) {
	e := NewEngine("TEST", mrand.New(mrand.NewSource(42)))
	skip := true
	oneRound := 1
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip, TotalRounds: &oneRound})
	_ = e.SeedPlayer("p1", "Alice", "op-1", "t1", true)
	_ = e.SeedPlayer("p2", "Bob", "op-2", "t2", true)

	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame: %v", err)
	}
	if len(e.Players[0].Hand) != InitialHandSize {
		t.Fatalf("expected 8 initial hand cards, got %d", len(e.Players[0].Hand))
	}

	// Deterministic setup:
	// Row 0 (cap 3) is FULL with 3 cards: 10 (3), 11 (5), 12 (1)
	// Row 1 (cap 4): 40 (3)
	// Row 2 (cap 5): 70 (3)
	e.Rows[0] = []Card{{10, 3}, {11, 5}, {12, 1}}
	e.Rows[1] = []Card{{40, 3}}
	e.Rows[2] = []Card{{70, 3}}
	e.Players[0].Hand = []Card{{15, 2}, {60, 3}}
	e.Players[0].XRow = []Card{{55, 7}} // Already has #55 (7 bolts) in X-Row!
	e.Players[1].Hand = []Card{{45, 2}} // Bob will empty his hand this turn -> ends round!

	// ZERO-SECRET-LEAKAGE: TV must not see pending picks
	_, _ = e.PlayCard("p1", 15)
	if tv := e.Projection(ViewerTV, ""); tv.Self != nil || len(tv.ResolvingQueue) != 0 {
		t.Fatal("TV leaked private pick before all players submitted!")
	}
	_, _ = e.PlayCard("p2", 45)

	// Alice's #15 overflows Row 0 (cap 3) -> Row 0's 3 cards enter Alice's hand -> PhaseFeedXRow!
	if e.Phase != PhaseFeedXRow {
		t.Fatalf("expected feed_xrow after overflowing cap-3 Row 0, got %s", e.Phase)
	}
	// Alice now holds {10, 11, 12, 60}; let's feed #10 (< #55) -> BREAKS X-Row!
	// #55 (7 bolts) sweeps into DoublePile -> worth 14 bolts!
	if _, err := e.FeedXRow("p1", 10, false); err != nil {
		t.Fatalf("FeedXRow: %v", err)
	}

	// Bob's #45 then lands safely on Row 1 -> Bob has 0 hand cards -> Round 1 ends -> Game Over!
	if e.Phase != PhaseGameOver {
		t.Fatalf("expected game_over after Bob emptied his hand, got %s", e.Phase)
	}
	// Bob: 0 hand + 0 XRow + 0 DoublePile = 0 bolts!
	if e.Players[1].TotalBolts != 0 {
		t.Fatalf("expected Bob to score 0 bolts, got %d", e.Players[1].TotalBolts)
	}
	// Alice: DoublePile(#55 = 14) + XRow(#10 = 3) + Hand(#11=5 + #12=1 + #60=3 = 9) = 26 bolts!
	if e.Players[0].TotalBolts != 26 {
		t.Fatalf("expected Alice to score 26 bolts (14 double + 3 xrow + 9 hand), got %d", e.Players[0].TotalBolts)
	}
	if len(e.WinnerIDs) != 1 || e.WinnerIDs[0] != "p2" {
		t.Fatalf("expected Bob (p2) to win, got %v", e.WinnerIDs)
	}
}
