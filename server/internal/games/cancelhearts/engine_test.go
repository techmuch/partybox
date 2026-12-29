package cancelhearts

import (
	"encoding/json"
	mrand "math/rand"
	"strings"
	"testing"
)

func seedPlayers(t *testing.T, e *Engine, count int) {
	t.Helper()
	names := []string{"Ada", "Ben", "Cam", "Dia", "Eli", "Fay", "Gus", "Hana", "Ian", "Joy"}
	for i := 0; i < count; i++ {
		if err := e.SeedPlayer(
			"p"+string(rune('1'+i)),
			names[i],
			"avatar-01",
			"tok-"+names[i],
			true,
		); err != nil {
			t.Fatalf("SeedPlayer(%d): %v", i, err)
		}
	}
}

func TestDoubleDeckDealCountsAndKitty(t *testing.T) {
	// 5 players -> 104 / 5 = 20 cards each + 4-card face-down Kitty.
	e5 := NewEngine("CH5P", mrand.New(mrand.NewSource(42)))
	seedPlayers(t, e5, 5)
	skip := true
	_, _ = e5.SetOptions(OptionsPatch{SkipIntro: &skip})
	if _, err := e5.StartGame(); err != nil {
		t.Fatalf("StartGame 5p: %v", err)
	}
	if e5.Phase != PhasePass {
		t.Fatalf("expected PhasePass on Hand 1, got %s", e5.Phase)
	}
	if e5.PassDir != PassLeft {
		t.Fatalf("expected PassLeft on Hand 1, got %s", e5.PassDir)
	}
	if len(e5.Kitty) != 4 {
		t.Fatalf("expected 4-card Kitty for 5p, got %d", len(e5.Kitty))
	}
	if e5.HandTotalPenalty != 52 {
		t.Fatalf("expected 52 total penalty points in 104-card double deck, got %d", e5.HandTotalPenalty)
	}
	for _, p := range e5.Players {
		if len(p.Hand) != 20 {
			t.Fatalf("expected 20 cards for %s, got %d", p.Name, len(p.Hand))
		}
	}

	// 4 players -> 13 cards each from the 104-card double deck, 0 kitty.
	e4 := NewEngine("CH4P", mrand.New(mrand.NewSource(42)))
	seedPlayers(t, e4, 4)
	_, _ = e4.SetOptions(OptionsPatch{SkipIntro: &skip})
	if _, err := e4.StartGame(); err != nil {
		t.Fatalf("StartGame 4p: %v", err)
	}
	if len(e4.Kitty) != 0 {
		t.Fatalf("expected 0-card Kitty for 4p, got %d", len(e4.Kitty))
	}
	for _, p := range e4.Players {
		if len(p.Hand) != 13 {
			t.Fatalf("expected 13 cards for 4p, got %d", len(p.Hand))
		}
	}
}

func TestPassCardsRotation(t *testing.T) {
	e := NewEngine("PASS", mrand.New(mrand.NewSource(7)))
	seedPlayers(t, e, 4)
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	_, _ = e.StartGame()

	sent := make(map[string][]int)
	for _, p := range e.Players {
		ids := []int{p.Hand[0].ID, p.Hand[1].ID, p.Hand[2].ID}
		sent[p.ID] = ids
		if _, err := e.PassCards(p.ID, ids); err != nil {
			t.Fatalf("PassCards(%s): %v", p.ID, err)
		}
	}
	if e.Phase != PhasePlayTrick {
		t.Fatalf("expected PhasePlayTrick after all pass, got %s", e.Phase)
	}

	// PassLeft means seat i passes to (i+1)%4.
	for i, p := range e.Players {
		from := e.Players[(i+3)%4]
		for _, cid := range sent[from.ID] {
			if !hasCardID(p.Hand, cid) {
				t.Fatalf("seat %d (%s) missing passed card %d from %s", i, p.Name, cid, from.Name)
			}
		}
		if len(p.PassedInIDs) != 3 {
			t.Fatalf("expected 3 PassedInIDs, got %d", len(p.PassedInIDs))
		}
	}
}

func TestPairCancellationAndPenaltyRetention(t *testing.T) {
	e := NewEngine("CANC", mrand.New(mrand.NewSource(1)))
	seedPlayers(t, e, 4)
	e.Phase = PhasePlayTrick
	e.HandNumber = 1
	e.TrickNumber = 2 // not Trick 1 so penalty cards are legal
	e.TotalTricks = 5
	e.HeartsBroken = true
	e.LeaderIdx = 0
	e.TurnOffset = 0
	e.KittyClaimed = true

	// Setup exact hands for a dramatic cancellation trick:
	// p1 leads A♠ (copy 0)
	// p2 plays A♠ (copy 1) -> CANCELS BOTH A♠!
	// p3 plays Q♠ (copy 0) -> worth 13 pts, uncancelled highest remaining ♠ -> WINS!
	// Wait: let's also test cancelled Q♠ retaining points!
	// Let's do:
	// p1 leads Q♠ (copy 0, 13 pts)
	// p2 plays Q♠ (copy 1, 13 pts) -> BOTH Q♠ CANCEL OUT! (26 pts still in trick!)
	// p3 plays 10♠ (copy 0) -> highest uncancelled ♠ -> WINS and eats ALL 26 pts!!
	// p4 plays 5♠ (copy 0)
	e.Players[0].Hand = []Card{{ID: 1, Suit: SuitSpades, Rank: 12, Copy: 0}, {ID: 90, Suit: SuitClubs, Rank: 2, Copy: 0}}
	e.Players[1].Hand = []Card{{ID: 2, Suit: SuitSpades, Rank: 12, Copy: 1}, {ID: 91, Suit: SuitClubs, Rank: 3, Copy: 0}}
	e.Players[2].Hand = []Card{{ID: 3, Suit: SuitSpades, Rank: 10, Copy: 0}, {ID: 92, Suit: SuitClubs, Rank: 4, Copy: 0}}
	e.Players[3].Hand = []Card{{ID: 4, Suit: SuitSpades, Rank: 5, Copy: 0}, {ID: 93, Suit: SuitClubs, Rank: 5, Copy: 0}}

	plays := []struct {
		pid string
		cid int
	}{
		{"p1", 1}, {"p2", 2}, {"p3", 3}, {"p4", 4},
	}
	for _, pl := range plays {
		if _, err := e.PlayCard(pl.pid, pl.cid, false); err != nil {
			t.Fatalf("PlayCard(%s, %d): %v", pl.pid, pl.cid, err)
		}
	}

	if e.Phase != PhaseTrickResult {
		t.Fatalf("expected PhaseTrickResult, got %s", e.Phase)
	}
	if !e.CurrentTrick[0].Cancelled || !e.CurrentTrick[1].Cancelled {
		t.Fatalf("expected both Q♠ cards to be marked Cancelled")
	}
	if e.CurrentTrick[2].Cancelled || !e.CurrentTrick[2].Winner {
		t.Fatalf("expected p3's 10♠ to win after Q♠ pair cancelled")
	}
	if e.LastTrickWinnerID != "p3" {
		t.Fatalf("expected winner p3, got %s", e.LastTrickWinnerID)
	}
	if e.Players[2].HandPoints != 26 {
		t.Fatalf("expected p3 to absorb 26 penalty points from BOTH cancelled Q♠, got %d", e.Players[2].HandPoints)
	}
}

func TestTotalCancellationCarryOverPotAndKitty(t *testing.T) {
	e := NewEngine("POT", mrand.New(mrand.NewSource(9)))
	seedPlayers(t, e, 4)
	e.Phase = PhasePlayTrick
	e.HandNumber = 1
	e.TrickNumber = 1
	e.TotalTricks = 2
	e.HeartsBroken = true
	e.LeaderIdx = 0
	e.TurnOffset = 0
	// Put a 2-card Kitty with 1 Heart (1 pt) and 1 Club (0 pt).
	e.Kitty = []Card{
		{ID: 80, Suit: SuitHearts, Rank: 9, Copy: 0},
		{ID: 81, Suit: SuitClubs, Rank: 2, Copy: 0},
	}
	e.KittyClaimed = false

	// Trick 1: ALL FOUR cards cancel in two pairs (K♣/K♣ and 7♣/7♣)!
	// Trick 2: p1 leads again (same leader!), p2 wins with A♣ and sweeps Pot + Kitty + Heart!
	e.Players[0].Hand = []Card{{ID: 10, Suit: SuitClubs, Rank: 13, Copy: 0}, {ID: 20, Suit: SuitClubs, Rank: 4, Copy: 0}}
	e.Players[1].Hand = []Card{{ID: 11, Suit: SuitClubs, Rank: 13, Copy: 1}, {ID: 21, Suit: SuitClubs, Rank: 14, Copy: 0}}
	e.Players[2].Hand = []Card{{ID: 12, Suit: SuitClubs, Rank: 7, Copy: 0}, {ID: 22, Suit: SuitHearts, Rank: 10, Copy: 0}}
	e.Players[3].Hand = []Card{{ID: 13, Suit: SuitClubs, Rank: 7, Copy: 1}, {ID: 23, Suit: SuitClubs, Rank: 3, Copy: 0}}

	// Play Trick 1:
	for i, cid := range []int{10, 11, 12, 13} {
		if _, err := e.PlayCard(e.Players[i].ID, cid, false); err != nil {
			t.Fatalf("Trick 1 PlayCard p%d: %v", i+1, err)
		}
	}
	if !e.LastTrickCancelled {
		t.Fatalf("expected LastTrickCancelled=true when all led-suit cards cancel")
	}
	if len(e.PotCards) != 4 {
		t.Fatalf("expected 4 cards in Carry-Over Pot, got %d", len(e.PotCards))
	}
	if e.KittyClaimed {
		t.Fatalf("Kitty should NOT be claimed on a totally cancelled trick")
	}
	if e.LeaderIdx != 0 {
		t.Fatalf("same leader (seat 0) must lead next trick after total cancellation, got %d", e.LeaderIdx)
	}

	// Advance to Trick 2:
	if _, err := e.NextRound(); err != nil {
		t.Fatalf("NextRound -> Trick 2: %v", err)
	}
	for i, cid := range []int{20, 21, 22, 23} {
		if _, err := e.PlayCard(e.Players[i].ID, cid, false); err != nil {
			t.Fatalf("Trick 2 PlayCard p%d: %v", i+1, err)
		}
	}
	if e.LastTrickWinnerID != "p2" {
		t.Fatalf("expected p2 to win Trick 2, got %s", e.LastTrickWinnerID)
	}
	if !e.LastTrickTookKitty || !e.KittyClaimed {
		t.Fatalf("expected p2 to claim Kitty on first won trick")
	}
	if len(e.PotCards) != 0 {
		t.Fatalf("expected Carry-Over Pot to be cleared after p2 won Trick 2")
	}
	// p2 took 10♥ (1 pt) + Kitty 9♥ (1 pt) = 2 pts!
	if e.Players[1].HandPoints != 2 {
		t.Fatalf("expected p2 HandPoints=2 (10♥ + Kitty 9♥), got %d", e.Players[1].HandPoints)
	}
}

func TestShootTheMoon(t *testing.T) {
	e := NewEngine("MOON", mrand.New(mrand.NewSource(3)))
	seedPlayers(t, e, 4)
	e.Phase = PhaseTrickResult
	e.HandNumber = 1
	e.TrickNumber = 1
	e.TotalTricks = 1
	e.Options.TargetScore = 50
	e.HandTotalPenalty = 26
	e.Players[0].HandPoints = 26 // Ada took ALL penalty points in play!

	if _, err := e.NextRound(); err != nil {
		t.Fatalf("NextRound finishHand: %v", err)
	}
	if e.LastMoonShooter != "Ada" {
		t.Fatalf("expected LastMoonShooter=Ada, got %q", e.LastMoonShooter)
	}
	if e.Players[0].TotalScore != 0 {
		t.Fatalf("expected shooter Ada to score 0, got %d", e.Players[0].TotalScore)
	}
	for i := 1; i < 4; i++ {
		if e.Players[i].TotalScore != 26 {
			t.Fatalf("expected opponent %s to receive +26, got %d", e.Players[i].Name, e.Players[i].TotalScore)
		}
	}
}

func TestZeroSecretLeakage(t *testing.T) {
	e := NewEngine("LEAK", mrand.New(mrand.NewSource(99)))
	seedPlayers(t, e, 5)
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	_, _ = e.StartGame()

	// Submit a pending pass for p1
	p1 := e.Players[0]
	_, err := e.PassCards(p1.ID, []int{p1.Hand[0].ID, p1.Hand[1].ID, p1.Hand[2].ID})
	if err != nil {
		t.Fatalf("PassCards p1: %v", err)
	}

	tv := e.Projection(ViewerTV, "")
	if tv.Self != nil {
		t.Fatalf("TV projection must NEVER contain Self")
	}
	if tv.KittyCount != 4 {
		t.Fatalf("TV projection should show KittyCount=4, got %d", tv.KittyCount)
	}
	tvBytes, _ := json.Marshal(tv)
	if strings.Contains(string(tvBytes), `"hand"`) || strings.Contains(string(tvBytes), `"pending_pass_ids"`) {
		t.Fatalf("TV projection leaked private hand/pass fields: %s", string(tvBytes))
	}

	// p2 must NEVER see p1's hand or pending pass
	p2View := e.Projection(ViewerPlayer, "p2")
	if p2View.Self == nil || p2View.Self.PlayerID != "p2" {
		t.Fatalf("p2 projection missing Self")
	}
	if len(p2View.Self.PendingPassIDs) != 0 {
		t.Fatalf("p2 should not see pending pass IDs before passing")
	}
	for _, c := range p2View.Self.Hand {
		if hasCardID(p1.Hand, c.ID) {
			t.Fatalf("p2 hand overlapped with p1 card ID %d", c.ID)
		}
	}
}
