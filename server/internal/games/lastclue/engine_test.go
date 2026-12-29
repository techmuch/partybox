package lastclue

import (
	"encoding/json"
	mrand "math/rand"
	"strings"
	"testing"
)

func seedPlayers(t *testing.T, e *Engine, count int) {
	t.Helper()
	names := []string{"Ada", "Ben", "Cam", "Dia", "Eli", "Fay"}
	for i := 0; i < count; i++ {
		if err := e.SeedPlayer("p"+string(rune('1'+i)), names[i], "op-1", "tok-"+names[i], true); err != nil {
			t.Fatalf("SeedPlayer(%d): %v", i, err)
		}
	}
}

func TestWordBankHas400UniqueWords(t *testing.T) {
	packs, total := PacksInfo()
	if len(packs) != 4 || total != 400 {
		t.Fatalf("expected 4 packs / 400 words, got %d packs / %d words", len(packs), total)
	}
	seen := make(map[string]bool)
	for _, w := range wordsForPacks(DefaultPackIDs()) {
		if seen[w.Word] {
			t.Fatalf("duplicate word in bank: %s", w.Word)
		}
		seen[w.Word] = true
	}
}

func TestThreePlayerTwoCluesVariant(t *testing.T) {
	e := NewEngine("LC3P", mrand.New(mrand.NewSource(11)))
	seedPlayers(t, e, 3)
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame 3p: %v", err)
	}
	if e.CluesPerGiver() != 2 {
		t.Fatalf("expected 2 clues per giver in 3-player mode, got %d", e.CluesPerGiver())
	}
	// Submitting only 1 clue in 3p mode must fail.
	if _, err := e.SubmitClues("p2", []string{"OCEAN"}); err == nil {
		t.Fatal("expected error submitting 1 clue in 3-player mode")
	}
	// Submitting duplicate clues in own 2-clue hand must fail.
	if _, err := e.SubmitClues("p2", []string{"OCEAN", "oceans"}); err == nil {
		t.Fatal("expected error submitting duplicate clues in own 2-clue hand")
	}
	if _, err := e.SubmitClues("p2", []string{"OCEAN", "BEACON"}); err != nil {
		t.Fatalf("p2 SubmitClues: %v", err)
	}
	if _, err := e.SubmitClues("p3", []string{"BEACONS", "COAST"}); err != nil {
		t.Fatalf("p3 SubmitClues: %v", err)
	}
	if e.Phase != PhaseReviewClues {
		t.Fatalf("expected PhaseReviewClues, got %s", e.Phase)
	}
	surv, zap := e.clueCounts()
	if surv != 2 || zap != 2 {
		t.Fatalf("expected 2 surviving (OCEAN, COAST) & 2 zapped (BEACON/BEACONS), got %d/%d", surv, zap)
	}
}

func TestSmartCollisionZapperAndManualVeto(t *testing.T) {
	e := NewEngine("ZAP", mrand.New(mrand.NewSource(5)))
	seedPlayers(t, e, 5)
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	_, _ = e.StartGame()
	e.CurrentWord = "LIGHTHOUSE"

	// p1 is active Guesser; p2..p5 give clues:
	// p2: "beacon", p3: "beacons" (plural zap!)
	// p4: "lighthouses" (invalid target match!)
	// p5: "harbor" (valid!)
	_, _ = e.SubmitClues("p2", []string{"beacon"})
	_, _ = e.SubmitClues("p3", []string{"beacons"})
	_, _ = e.SubmitClues("p4", []string{"lighthouses"})
	_, _ = e.SubmitClues("p5", []string{"harbor"})

	if e.Phase != PhaseReviewClues {
		t.Fatalf("expected PhaseReviewClues, got %s", e.Phase)
	}
	if e.Clues[0].Status != ClueDuplicate || e.Clues[1].Status != ClueDuplicate {
		t.Fatalf("expected beacon & beacons to be ClueDuplicate, got %s / %s", e.Clues[0].Status, e.Clues[1].Status)
	}
	if e.Clues[2].Status != ClueInvalidWord {
		t.Fatalf("expected lighthouses to be ClueInvalidWord, got %s", e.Clues[2].Status)
	}
	if e.Clues[3].Status != ClueValid {
		t.Fatalf("expected harbor to be ClueValid, got %s", e.Clues[3].Status)
	}

	// Manual strike of harbor, then restore!
	if _, err := e.ToggleClue("p2", 3); err != nil {
		t.Fatalf("ToggleClue strike: %v", err)
	}
	if e.Clues[3].Status != ClueManualZap {
		t.Fatalf("expected ClueManualZap, got %s", e.Clues[3].Status)
	}
	if _, err := e.ToggleClue("p2", 3); err != nil {
		t.Fatalf("ToggleClue restore: %v", err)
	}
	if e.Clues[3].Status != ClueValid {
		t.Fatalf("expected ClueValid after restore, got %s", e.Clues[3].Status)
	}
}

func TestPassVsWrongGuessBurnPenaltyAndLastCard(t *testing.T) {
	e := NewEngine("SCORE", mrand.New(mrand.NewSource(7)))
	seedPlayers(t, e, 4)
	skip := true
	deck5 := 5
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip, DeckSize: &deck5})
	_, _ = e.StartGame()

	// Card 1: Correct (+1, deck remaining = 4)
	e.CurrentWord = "COMPASS"
	_, _ = e.SubmitClues("p2", []string{"NORTH"})
	_, _ = e.SubmitClues("p3", []string{"MAGNET"})
	_, _ = e.SubmitClues("p4", []string{"MAP"})
	_, _ = e.ApproveReview("p2", false)
	if _, err := e.SubmitGuess("p1", "compasses", false, false); err != nil {
		t.Fatalf("Card 1 correct guess: %v", err)
	}
	if e.LastOutcome != OutcomeCorrect || e.Score != 1 || e.DeckRemaining() != 4 {
		t.Fatalf("unexpected Card 1 state: outcome=%s score=%d rem=%d", e.LastOutcome, e.Score, e.DeckRemaining())
	}

	// Card 2: Pass (0 penalty, deck remaining = 3)
	_, _ = e.NextRound()
	guesser := e.activeGuesser().ID
	for _, p := range e.Players {
		if p.ID != guesser {
			_, _ = e.SubmitClues(p.ID, []string{"UNIQUE" + p.ID})
		}
	}
	_, _ = e.ApproveReview("", true)
	if _, err := e.SubmitGuess(guesser, "", true, false); err != nil {
		t.Fatalf("Card 2 pass: %v", err)
	}
	if e.LastOutcome != OutcomePassed || e.LastBurnedExtra || e.DeckRemaining() != 3 {
		t.Fatalf("unexpected Card 2 pass state: outcome=%s burned=%v rem=%d", e.LastOutcome, e.LastBurnedExtra, e.DeckRemaining())
	}

	// Card 3: Wrong guess -> burns 1 extra card from deck (deck remaining drops from 2 -> 1!)
	_, _ = e.NextRound()
	guesser = e.activeGuesser().ID
	for _, p := range e.Players {
		if p.ID != guesser {
			_, _ = e.SubmitClues(p.ID, []string{"CLUE" + p.ID})
		}
	}
	_, _ = e.ApproveReview("", true)
	if _, err := e.SubmitGuess(guesser, "COMPLETELYWRONG", false, false); err != nil {
		t.Fatalf("Card 3 wrong guess: %v", err)
	}
	if e.LastOutcome != OutcomeWrong || !e.LastBurnedExtra || e.BurnedCount != 1 || e.DeckRemaining() != 1 {
		t.Fatalf("expected extra burn on wrong guess: outcome=%s burned=%v rem=%d", e.LastOutcome, e.LastBurnedExtra, e.DeckRemaining())
	}

	// Final Card (deck remaining = 0): Wrong guess must NOT burn an extra card!
	_, _ = e.NextRound()
	guesser = e.activeGuesser().ID
	for _, p := range e.Players {
		if p.ID != guesser {
			_, _ = e.SubmitClues(p.ID, []string{"FINAL" + p.ID})
		}
	}
	_, _ = e.ApproveReview("", true)
	_, _ = e.SubmitGuess(guesser, "NOPE", false, false)
	if e.LastBurnedExtra || e.DeckRemaining() != 0 {
		t.Fatalf("final card wrong guess should not burn extra: burned=%v rem=%d", e.LastBurnedExtra, e.DeckRemaining())
	}
	_, _ = e.NextRound()
	if e.Phase != PhaseGameOver {
		t.Fatalf("expected PhaseGameOver after final card, got %s", e.Phase)
	}
}

func TestZeroSecretLeakageAcrossAllPhases(t *testing.T) {
	e := NewEngine("LEAK", mrand.New(mrand.NewSource(33)))
	seedPlayers(t, e, 4)
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	_, _ = e.StartGame()
	e.CurrentWord = "SUBMARINE"

	// PhaseWriteClues: TV and Guesser (p1) must NEVER see "SUBMARINE".
	tvWrite, _ := json.Marshal(e.Projection(ViewerTV, ""))
	gWrite, _ := json.Marshal(e.Projection(ViewerPlayer, "p1"))
	if strings.Contains(string(tvWrite), "SUBMARINE") || strings.Contains(string(gWrite), "SUBMARINE") {
		t.Fatal("leaked MysteryWord to TV or Guesser during write_clues!")
	}

	// Submit colliding clues + 1 valid clue
	_, _ = e.SubmitClues("p2", []string{"PERISCOPE"})
	_, _ = e.SubmitClues("p3", []string{"PERISCOPE"})
	_, _ = e.SubmitClues("p4", []string{"TORPEDO"})

	// PhaseReviewClues: TV and Guesser must NEVER see ANY clue words OR MysteryWord!
	tvRev, _ := json.Marshal(e.Projection(ViewerTV, ""))
	gRev, _ := json.Marshal(e.Projection(ViewerPlayer, "p1"))
	for _, secret := range []string{"SUBMARINE", "PERISCOPE", "TORPEDO"} {
		if strings.Contains(string(tvRev), secret) || strings.Contains(string(gRev), secret) {
			t.Fatalf("leaked %q to TV or Guesser during review_clues!", secret)
		}
	}
	// Clue-Giver p2 DOES see them for group review!
	cgRev, _ := json.Marshal(e.Projection(ViewerPlayer, "p2"))
	if !strings.Contains(string(cgRev), "SUBMARINE") || !strings.Contains(string(cgRev), "PERISCOPE") {
		t.Fatal("Clue-Giver p2 missing review words!")
	}

	// PhaseGuess: TV & Guesser see ONLY surviving "TORPEDO", NEVER zapped "PERISCOPE" or "SUBMARINE"!
	_, _ = e.ApproveReview("p2", false)
	tvGuess, _ := json.Marshal(e.Projection(ViewerTV, ""))
	gGuess, _ := json.Marshal(e.Projection(ViewerPlayer, "p1"))
	for _, blob := range []string{string(tvGuess), string(gGuess)} {
		if !strings.Contains(blob, "TORPEDO") {
			t.Fatal("surviving clue TORPEDO should be visible in PhaseGuess")
		}
		if strings.Contains(blob, "PERISCOPE") || strings.Contains(blob, "SUBMARINE") {
			t.Fatalf("leaked zapped clue or MysteryWord during PhaseGuess: %s", blob)
		}
	}
}
