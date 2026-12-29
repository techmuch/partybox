package highstakes

import (
	"math/rand"
	"testing"
	"time"
)

func makeRoster(names ...string) []RosterPlayer {
	out := make([]RosterPlayer, len(names))
	for i, n := range names {
		out[i] = RosterPlayer{
			ID:        "p" + string(rune('1'+i)),
			Name:      n,
			Avatar:    "fox",
			Seat:      i,
			Connected: true,
		}
	}
	return out
}

func TestQuestionBankIntegrity(t *testing.T) {
	all := QuestionsForPacks(nil)
	if len(all) != 120 {
		t.Fatalf("expected 120 original questions, got %d", len(all))
	}
	seenID := map[string]bool{}
	packCounts := map[string]int{}
	for _, q := range all {
		if q.ID == "" || seenID[q.ID] {
			t.Fatalf("duplicate or empty question ID: %q", q.ID)
		}
		seenID[q.ID] = true
		if q.Prompt == "" || q.Unit == "" || q.Factoid == "" {
			t.Fatalf("incomplete question %s", q.ID)
		}
		if q.Answer < 0 {
			t.Fatalf("negative answer on %s: %d", q.ID, q.Answer)
		}
		packCounts[q.Pack]++
	}
	for _, p := range AllPackIDs() {
		if packCounts[p] != 30 {
			t.Fatalf("pack %s expected 30 questions, got %d", p, packCounts[p])
		}
	}
}

func TestSymmetricCenteredOddsLadder(t *testing.T) {
	cases := []struct {
		k    int
		want []int // slots 0..k
	}{
		{1, []int{6, 2}},
		{2, []int{6, 3, 3}},
		{3, []int{6, 3, 2, 3}},
		{4, []int{6, 4, 3, 3, 4}},
		{5, []int{6, 4, 3, 2, 3, 4}},
		{6, []int{6, 5, 4, 3, 3, 4, 5}},
		{7, []int{6, 5, 4, 3, 2, 3, 4, 5}},
		{8, []int{6, 6, 5, 4, 3, 3, 4, 5, 6}},
	}
	for _, tc := range cases {
		for s, want := range tc.want {
			if got := ComputeOdds(tc.k, s); got != want {
				t.Fatalf("K=%d slot=%d: got %d:1, want %d:1", tc.k, s, got, want)
			}
		}
	}
}

func TestZeroSecretLeakageDuringGuessAndWager(t *testing.T) {
	now := time.Now()
	e := NewEngine("TEST", rand.New(rand.NewSource(42)))
	e.SyncPlayers(makeRoster("Alice", "Bob", "Cara"))
	opts := DefaultOptions()
	opts.SkipIntro = true
	if err := e.SetOptions(opts); err != nil {
		t.Fatal(err)
	}
	if err := e.Start(now); err != nil {
		t.Fatal(err)
	}

	// Submit guess for p1 only — must not leak to TV or p2!
	if err := e.SubmitGuess("p1", 1234, now); err != nil {
		t.Fatal(err)
	}
	tvGuess := e.Projection(ViewerTV, "", now)
	if tvGuess.Question.Answer != nil || tvGuess.Question.Factoid != "" {
		t.Fatalf("LEAK: TV received answer or factoid during guess phase!")
	}
	if len(tvGuess.Mat) != 0 {
		t.Fatalf("LEAK: TV received mat during guess phase!")
	}
	p2Guess := e.Projection(ViewerPlayer, "p2", now)
	if p2Guess.Question.Answer != nil || p2Guess.Self.MyGuess != nil {
		t.Fatalf("LEAK: p2 saw answer or someone else's guess!")
	}

	// Finish guesses -> wager phase
	_ = e.SubmitGuess("p2", 2000, now)
	_ = e.SubmitGuess("p3", 3000, now)
	if e.Phase != PhaseWager {
		t.Fatalf("expected wager phase, got %s", e.Phase)
	}
	tvWager := e.Projection(ViewerTV, "", now)
	if tvWager.Question.Answer != nil || tvWager.Question.Factoid != "" {
		t.Fatalf("LEAK: TV received answer or factoid during wager phase!")
	}
	p1Wager := e.Projection(ViewerPlayer, "p1", now)
	if p1Wager.Question.Answer != nil {
		t.Fatalf("LEAK: player received answer during wager phase!")
	}

	// Lock bets -> reveal answer & factoid
	_ = e.LockBets("p1", now)
	_ = e.LockBets("p2", now)
	_ = e.LockBets("p3", now)
	if e.Phase != PhaseRoundResult {
		t.Fatalf("expected round_result, got %s", e.Phase)
	}
	tvRev := e.Projection(ViewerTV, "", now)
	if tvRev.Question.Answer == nil || tvRev.Question.Factoid == "" || tvRev.WinningSlotIndex == nil {
		t.Fatalf("expected full reveal during round_result")
	}
}

func TestDuplicateStackingAllTooHighAndBankrollPayouts(t *testing.T) {
	now := time.Now()
	e := NewEngine("MATH", rand.New(rand.NewSource(7)))
	e.SyncPlayers(makeRoster("Alice", "Bob", "Cara", "Dan"))
	opts := DefaultOptions()
	opts.SkipIntro = true
	opts.TotalRounds = 5
	_ = e.SetOptions(opts)
	_ = e.Start(now)

	// Force deterministic answer = 100
	e.CurrentQuestion.Answer = 100

	// Alice & Bob both guess 90 (duplicate stack!), Cara guesses 50, Dan guesses 150 (over!)
	_ = e.SubmitGuess("p1", 90, now)
	_ = e.SubmitGuess("p2", 90, now)
	_ = e.SubmitGuess("p3", 50, now)
	_ = e.SubmitGuess("p4", 150, now)

	// Unique sorted guesses: [50 (slot 1, 3:1), 90 (slot 2, 2:1), 150 (slot 3, 3:1)]
	if len(e.Mat) != 4 {
		t.Fatalf("expected 4 mat slots (ALL HIGH + 3 unique), got %d", len(e.Mat))
	}
	if len(e.Mat[2].PlayerIDs) != 2 || e.Mat[2].Odds != 2 {
		t.Fatalf("expected 2 stacked players on slot 2 at 2:1, got %+v", e.Mat[2])
	}

	// Alice puts both Free chips on slot 2 (2:1) -> +3 closest bonus + 2 + 2 = +7
	// Bob puts Bet 0 on slot 2 (2:1), Bet 1 on slot 3 (3:1, loses) -> +3 closest + 2 = +5
	// Cara puts both on slot 1 (3:1, loses) -> 0
	// Dan puts both on slot 2 (2:1) -> +2 + 2 = +4
	_ = e.PlaceBet("p1", 0, 2, 0)
	_ = e.PlaceBet("p1", 1, 2, 0)
	_ = e.PlaceBet("p2", 0, 2, 0)
	_ = e.PlaceBet("p2", 1, 3, 0)
	_ = e.PlaceBet("p3", 0, 1, 0)
	_ = e.PlaceBet("p3", 1, 1, 0)
	_ = e.PlaceBet("p4", 0, 2, 0)
	_ = e.PlaceBet("p4", 1, 2, 0)

	for _, id := range []string{"p1", "p2", "p3", "p4"} {
		_ = e.LockBets(id, now)
	}
	if e.WinningSlotIdx != 2 {
		t.Fatalf("expected slot 2 (90) to win for answer 100, got %d", e.WinningSlotIdx)
	}
	wantR1 := map[string]int{"p1": 7, "p2": 5, "p3": 0, "p4": 4}
	for id, want := range wantR1 {
		if got := e.playerByID(id).Bankroll; got != want {
			t.Fatalf("R1 %s bankroll got %d, want %d", id, got, want)
		}
	}

	// Round 2: ALL TOO HIGH (6:1) test + Risking bankroll chips!
	if err := e.NextRound(now); err != nil {
		t.Fatal(err)
	}
	e.CurrentQuestion.Answer = 50
	_ = e.SubmitGuess("p1", 80, now)
	_ = e.SubmitGuess("p2", 90, now)
	_ = e.SubmitGuess("p3", 100, now)
	_ = e.SubmitGuess("p4", 120, now)

	// Reject over-bankroll risk
	if err := e.PlaceBet("p1", 0, 0, 8); err == nil {
		t.Fatalf("expected error risking 8 with bankroll 7")
	}
	// Alice goes ALL-IN (+7 extra on Bet 0) on ALL TOO HIGH (6:1) + Free Bet 1 on ALL TOO HIGH!
	// Profit = (1+7)*6 + (1+0)*6 = 48 + 6 = +54 -> new bankroll = 7 + 54 = 61!
	if err := e.PlaceBet("p1", 0, 0, 7); err != nil {
		t.Fatal(err)
	}
	if err := e.PlaceBet("p1", 1, 0, 0); err != nil {
		t.Fatal(err)
	}
	// Bob risks 3 on slot 1 (WRONG) and 2 on slot 2 (WRONG) -> loses 5 -> bankroll 0!
	if err := e.PlaceBet("p2", 0, 1, 3); err != nil {
		t.Fatal(err)
	}
	if err := e.PlaceBet("p2", 1, 2, 2); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"p1", "p2", "p3", "p4"} {
		_ = e.LockBets(id, now)
	}
	if e.WinningSlotIdx != 0 {
		t.Fatalf("expected ALL TOO HIGH (slot 0) to win, got %d", e.WinningSlotIdx)
	}
	if len(e.ClosestBonusIDs) != 0 {
		t.Fatalf("expected NO closest bonus on ALL TOO HIGH")
	}
	if got := e.playerByID("p1").Bankroll; got != 61 {
		t.Fatalf("Alice ALL-IN bankroll got %d, want 61", got)
	}
	if got := e.playerByID("p2").Bankroll; got != 0 {
		t.Fatalf("Bob losing risked chips bankroll got %d, want 0", got)
	}
}

func TestTimersAndFull5RoundMatch(t *testing.T) {
	now := time.Now()
	e := NewEngine("FULL", rand.New(rand.NewSource(99)))
	e.SyncPlayers(makeRoster("A", "B", "C"))
	opts := DefaultOptions()
	opts.TotalRounds = 5
	opts.SkipIntro = true
	opts.GuessTimerSec = 25
	opts.WagerTimerSec = 30
	_ = e.SetOptions(opts)
	_ = e.Start(now)

	// Test pause/resume + tick expiration on round 1
	_ = e.Pause(now.Add(5 * time.Second))
	if e.Tick(now.Add(60 * time.Second)) {
		t.Fatalf("tick should not fire while paused")
	}
	_ = e.Resume(now.Add(60 * time.Second))
	if !e.Tick(now.Add(81 * time.Second)) || e.Phase != PhaseWager {
		t.Fatalf("expected guess timer tick to advance to wager, phase=%s", e.Phase)
	}
	if !e.Tick(now.Add(112 * time.Second)) || e.Phase != PhaseRoundResult {
		t.Fatalf("expected wager timer tick to advance to round_result, phase=%s", e.Phase)
	}

	// Play rounds 2..5 to GameOver
	for r := 2; r <= 5; r++ {
		if err := e.NextRound(now); err != nil {
			t.Fatalf("round %d NextRound: %v", r, err)
		}
		_ = e.SubmitGuess("p1", e.CurrentQuestion.Answer, now)
		_ = e.SubmitGuess("p2", e.CurrentQuestion.Answer+50, now)
		_ = e.SubmitGuess("p3", e.CurrentQuestion.Answer+100, now)
		_ = e.PlaceBet("p1", 0, 1, e.playerByID("p1").Bankroll)
		_ = e.LockBets("p1", now)
		_ = e.LockBets("p2", now)
		_ = e.LockBets("p3", now)
	}
	if err := e.NextRound(now); err != nil {
		t.Fatal(err)
	}
	if e.Phase != PhaseGameOver {
		t.Fatalf("expected game_over after round 5, got %s", e.Phase)
	}
	if len(e.WinnerIDs) != 1 || e.WinnerIDs[0] != "p1" {
		t.Fatalf("expected p1 to win match, winners=%v", e.WinnerIDs)
	}
}
