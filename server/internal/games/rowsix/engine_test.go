package rowsix

import (
	mrand "math/rand"
	"testing"
)

func TestCardBoltsExactOfficialValues(t *testing.T) {
	cases := []struct {
		num  int
		want int
	}{
		{1, 1}, {2, 1}, {5, 2}, {10, 3}, {11, 5}, {15, 2},
		{20, 3}, {22, 5}, {33, 5}, {50, 3}, {55, 7}, {66, 5},
		{75, 2}, {99, 5}, {100, 3}, {104, 1},
	}
	for _, tc := range cases {
		if got := CardBolts(tc.num); got != tc.want {
			t.Errorf("CardBolts(%d) = %d, want %d", tc.num, got, tc.want)
		}
	}
}

func TestZeroSecretLeakagePlacementAndSixthCardOverload(t *testing.T) {
	e := NewEngine("TEST", mrand.New(mrand.NewSource(42)))
	skip := true
	blitz := 0 // 1-Hand Blitz
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip, TargetBolts: &blitz})
	for i, name := range []string{"Alice", "Bob", "Cara"} {
		_ = e.SeedPlayer("p"+string(rune('1'+i)), name, "op-1", "tok", true)
	}
	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame: %v", err)
	}
	if e.Phase != PhasePickCard {
		t.Fatalf("expected pick_card, got %s", e.Phase)
	}

	// Set up deterministic rows & hands to test exact Ascending, Smallest Diff, 6th-Card Overload, and Too-Low ChooseRow!
	e.Rows[0] = []Card{{10, 3}, {11, 5}, {12, 1}, {13, 1}, {14, 1}} // 5 cards = 11 bolts! Next card >=15 & <20 overloads!
	e.Rows[1] = []Card{{20, 3}}                                    // 1 card = 3 bolts
	e.Rows[2] = []Card{{40, 3}}                                    // 1 card = 3 bolts
	e.Rows[3] = []Card{{80, 3}}                                    // 1 card = 3 bolts
	e.Players[0].Hand = []Card{{5, 2}}                             // Too low for ALL rows -> ChooseRow!
	e.Players[1].Hand = []Card{{16, 1}}                            // Smallest diff -> Row 0 (5 cards) -> 6th-Card Overload (+11 bolts)!
	e.Players[2].Hand = []Card{{25, 2}}                            // Smallest diff -> Row 1 (safe)

	// ZERO-SECRET-LEAKAGE: TV must NEVER see private hands or pending picks!
	_, _ = e.PlayCard("p1", 5)
	tv := e.Projection(ViewerTV, "")
	if tv.Self != nil || len(tv.ResolvingQueue) != 0 {
		t.Fatal("TV leaked private picks before all players submitted!")
	}
	p2v := e.Projection(ViewerPlayer, "p2")
	if p2v.Self.MyPickedCard != nil {
		t.Fatal("p2 should not see p1's pick")
	}

	// Remaining players pick -> lowest card (#5 by p1) triggers PhaseChooseRow!
	_, _ = e.PlayCard("p2", 16)
	_, _ = e.PlayCard("p3", 25)
	if e.Phase != PhaseChooseRow {
		t.Fatalf("expected choose_row for p1's card #5, got %s", e.Phase)
	}

	// Non-chooser rejected
	if _, err := e.ChooseRow("p2", 1, false); err == nil {
		t.Fatal("expected non-chooser ChooseRow to be rejected")
	}

	// p1 takes Row 3 (3 bolts), starting Row 3 with #5.
	// Then #16 (p2) automatically lands on Row 0 (end=14 < 16, closest!) -> 6th-card overload (+11 bolts)!
	// Then #25 (p3) lands cleanly on Row 1 (end=20 < 25)!
	if _, err := e.ChooseRow("p1", 3, false); err != nil {
		t.Fatalf("ChooseRow: %v", err)
	}
	if e.Players[0].TotalBolts != 3 {
		t.Fatalf("expected p1 to take 3 bolts from Row 3, got %d", e.Players[0].TotalBolts)
	}
	if e.Players[1].TotalBolts != 11 {
		t.Fatalf("expected p2 to take 11 bolts from 6th-card Overload on Row 0, got %d", e.Players[1].TotalBolts)
	}
	if e.Players[2].TotalBolts != 0 {
		t.Fatalf("expected p3 to take 0 bolts, got %d", e.Players[2].TotalBolts)
	}
}

func TestTacticalDeckAndFullBlitzHand(t *testing.T) {
	e := NewEngine("TACT", mrand.New(mrand.NewSource(7)))
	skip := true
	tact := true
	blitz := 0
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip, TacticalDeck: &tact, TargetBolts: &blitz})
	_ = e.SeedPlayer("p1", "A", "op-1", "t1", true)
	_ = e.SeedPlayer("p2", "B", "op-2", "t2", true)

	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame 2p: %v", err)
	}
	// Official Tactical Deck formula: 2*10 + 4 = 24 cards!
	if e.DeckSize != 24 {
		t.Fatalf("expected tactical deck size 24 for 2p, got %d", e.DeckSize)
	}

	// Play all 10 turns to game_over!
	for turn := 1; turn <= HandSize; turn++ {
		for _, p := range e.Players {
			if _, err := e.PlayCard(p.ID, p.Hand[0].Number); err != nil {
				t.Fatalf("turn %d %s PlayCard: %v", turn, p.ID, err)
			}
		}
		for e.Phase == PhaseChooseRow {
			chooser := e.ResolvingQueue[e.ResolveIndex].PlayerID
			if _, err := e.ChooseRow(chooser, 0, false); err != nil {
				t.Fatalf("turn %d ChooseRow: %v", turn, err)
			}
		}
	}
	if e.Phase != PhaseGameOver || len(e.WinnerIDs) == 0 {
		t.Fatalf("expected game_over after 10 turns in Blitz, got phase=%s winners=%v", e.Phase, e.WinnerIDs)
	}
}
