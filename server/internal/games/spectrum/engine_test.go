package spectrum

import (
	mrand "math/rand"
	"testing"
)

func TestCardCatalogIntegrity(t *testing.T) {
	all := Catalog()
	if len(all) < 120 {
		t.Fatalf("expected >= 120 spectrum cards, got %d", len(all))
	}
	seen := make(map[string]bool)
	for _, c := range all {
		if c.ID == "" || c.Left == "" || c.Right == "" || c.Pack == "" {
			t.Fatalf("incomplete card: %+v", c)
		}
		if seen[c.ID] {
			t.Fatalf("duplicate card ID: %s", c.ID)
		}
		seen[c.ID] = true
	}
	if len(Packs()) != 4 {
		t.Fatalf("expected 4 packs, got %d", len(Packs()))
	}
}

func TestScoreZoneBoundaries(t *testing.T) {
	cases := []struct {
		dial, target float64
		want         int
	}{
		{50, 50, 4},
		{52.5, 50, 4}, // exact bullseye boundary -> higher score (4)
		{47.5, 50, 4},
		{53, 50, 3},
		{57.5, 50, 3}, // exact inner boundary -> 3
		{58, 50, 2},
		{62.5, 50, 2}, // exact outer boundary -> 2
		{63, 50, 0},
		{10, 80, 0},
	}
	for _, tc := range cases {
		if got := ScoreZone(tc.dial, tc.target); got != tc.want {
			t.Errorf("ScoreZone(%.1f, %.1f) = %d, want %d", tc.dial, tc.target, got, tc.want)
		}
	}
}

func TestZeroSecretLeakageAndTeamClashRules(t *testing.T) {
	e := NewEngine("SPEC", mrand.New(mrand.NewSource(42)))
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	for i, name := range []string{"David", "Brennan", "Maya", "Rook"} {
		_ = e.SeedPlayer("p"+string(rune('1'+i)), name, "op-1", "tok", true)
	}
	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame: %v", err)
	}

	// TV and non-psychic players MUST NEVER see TargetPos before reveal.
	tv := e.Projection(ViewerTV, "")
	if tv.TargetPos != nil {
		t.Fatalf("TV leaked TargetPos: %v", *tv.TargetPos)
	}
	for _, p := range e.Players {
		pv := e.Projection(ViewerPlayer, p.ID)
		if p.ID == e.PsychicID {
			if pv.Self.TargetPos == nil {
				t.Fatal("Psychic missing TargetPos")
			}
		} else if pv.Self.TargetPos != nil || pv.TargetPos != nil {
			t.Fatalf("non-psychic %s leaked TargetPos", p.ID)
		}
	}

	// Broadcaster submits clue -> active teammate tunes & locks -> rival bets Left/Right.
	if _, err := e.SubmitClue(e.PsychicID, "Sauna"); err != nil {
		t.Fatalf("SubmitClue: %v", err)
	}
	var teammate, rival *Player
	for _, p := range e.Players {
		if p.Team == e.ActiveTeam && p.ID != e.PsychicID {
			teammate = p
		}
		if p.Team != e.ActiveTeam {
			rival = p
		}
	}

	// Test 1: Miss bullseye slightly to the left (target - 6 -> 3 pts) and Rival correctly bets RIGHT (+1 pt).
	e.TargetPos = 60
	if _, err := e.SetDial(teammate.ID, 54); err != nil {
		t.Fatalf("SetDial: %v", err)
	}
	if _, err := e.LockDial(teammate.ID, false); err != nil {
		t.Fatalf("LockDial: %v", err)
	}
	if e.Phase != PhaseRivalBet {
		t.Fatalf("expected rival_bet, got %s", e.Phase)
	}
	if _, err := e.PlaceRivalBet(rival.ID, BetRight, false); err != nil {
		t.Fatalf("PlaceRivalBet: %v", err)
	}
	if e.Phase != PhaseRoundReveal || e.LastPointsScored != 3 || e.LastRivalScored != 1 {
		t.Fatalf("expected 3 active + 1 rival, got phase=%s active=%d rival=%d", e.Phase, e.LastPointsScored, e.LastRivalScored)
	}

	// Test 2: Catch-Up Rule! Force active team behind by 5 pts, hit 4-pt bullseye -> rival scores 0 AND CatchUpTriggered = true!
	if _, err := e.NextTurn(); err != nil {
		t.Fatalf("NextTurn: %v", err)
	}
	prevTeam := e.ActiveTeam
	if e.ActiveTeam == TeamSolar {
		e.SolarScore = 1
		e.PulseScore = 6
	} else {
		e.PulseScore = 1
		e.SolarScore = 6
	}
	_, _ = e.SubmitClue(e.PsychicID, "Dead Center")
	for _, p := range e.Players {
		if p.Team == e.ActiveTeam && p.ID != e.PsychicID {
			teammate = p
		}
		if p.Team != e.ActiveTeam {
			rival = p
		}
	}
	e.TargetPos = 50
	_, _ = e.SetDial(teammate.ID, 50)
	_, _ = e.LockDial(teammate.ID, false)
	_, _ = e.PlaceRivalBet(rival.ID, BetLeft, false)

	if e.LastPointsScored != 4 || e.LastRivalScored != 0 || !e.CatchUpTriggered {
		t.Fatalf("expected 4pt bullseye + 0 rival + CatchUpTriggered, got pts=%d rival=%d catchup=%v", e.LastPointsScored, e.LastRivalScored, e.CatchUpTriggered)
	}
	// NextTurn must KEEP ActiveTeam == prevTeam for the bonus turn!
	if _, err := e.NextTurn(); err != nil {
		t.Fatalf("bonus NextTurn: %v", err)
	}
	if e.ActiveTeam != prevTeam {
		t.Fatalf("expected Catch-Up bonus turn to keep team %s, got %s", prevTeam, e.ActiveTeam)
	}
}

func TestCoopTwoPlayerModeAndBonusCard(t *testing.T) {
	e := NewEngine("COOP", mrand.New(mrand.NewSource(9)))
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	_ = e.SeedPlayer("p1", "David", "op-1", "t1", true)
	_ = e.SeedPlayer("p2", "Brennan", "op-2", "t2", true)

	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame 2p: %v", err)
	}
	if e.EffectiveMode != ModeCoop || e.CoopCardsLeft != DefaultCoopCards {
		t.Fatalf("expected coop mode with %d cards, got mode=%s cards=%d", DefaultCoopCards, e.EffectiveMode, e.CoopCardsLeft)
	}

	_, _ = e.SubmitClue(e.PsychicID, "Bullseye")
	other := "p2"
	if e.PsychicID == "p2" {
		other = "p1"
	}
	// Exact bullseye grants 4 pts AND keeps cardsLeft == 7 (+1 bonus card!).
	_, _ = e.SetDial(other, e.TargetPos)
	_, _ = e.LockDial(other, false)
	if e.Phase != PhaseRoundReveal || e.CoopScore != 4 || !e.CoopBonusCard || e.CoopCardsLeft != DefaultCoopCards {
		t.Fatalf("expected 4pts + bonus card keeping %d left, got phase=%s score=%d bonus=%v left=%d",
			DefaultCoopCards, e.Phase, e.CoopScore, e.CoopBonusCard, e.CoopCardsLeft)
	}
}
