package ciphergrid

import (
	mrand "math/rand"
	"testing"
)

func TestWordBankIntegrity(t *testing.T) {
	if TotalWords() < 400 {
		t.Fatalf("expected at least 400 original words, got %d", TotalWords())
	}
	packs := Packs()
	if len(packs) != 4 {
		t.Fatalf("expected 4 packs, got %d", len(packs))
	}
	all := WordsForPacks(nil)
	if len(all) < 380 {
		t.Fatalf("expected >=380 unique words across packs, got %d", len(all))
	}
}

func TestZeroSecretLeakageAndTeamClashRules(t *testing.T) {
	e := NewEngine("TEST", mrand.New(mrand.NewSource(42)))
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	for i, name := range []string{"Alice", "Bob", "Cara", "Dan"} {
		if err := e.SeedPlayer("p"+string(rune('1'+i)), name, "op-1", "tok", true); err != nil {
			t.Fatalf("SeedPlayer: %v", err)
		}
	}
	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame: %v", err)
	}
	if e.Phase != PhaseClueTurn {
		t.Fatalf("expected clue_turn, got %s", e.Phase)
	}

	// Verify 9/8/7/1 exact tile distribution
	counts := map[TileColor]int{}
	for _, tile := range e.Tiles {
		counts[tile.Color]++
	}
	if counts[ColorBlackout] != 1 || counts[ColorBystander] != 7 || counts[ColorCrimson]+counts[ColorCobalt] != 17 {
		t.Fatalf("unexpected board color counts: %+v", counts)
	}

	// ZERO-SECRET-LEAKAGE: TV must NEVER see hidden tile colors!
	tv := e.Projection(ViewerTV, "")
	for _, tile := range tv.Tiles {
		if tile.Color != ColorHidden {
			t.Fatalf("TV leaked unrevealed tile %d color %s!", tile.Index, tile.Color)
		}
	}

	// ZERO-SECRET-LEAKAGE: Field Agents must NEVER see KeyColors; Handlers DO!
	var activeHandlerID, activeAgentID string
	for _, p := range e.Players {
		pv := e.Projection(ViewerPlayer, p.ID)
		if p.Role == RoleHandler {
			if len(pv.Self.KeyColors) != BoardSize {
				t.Fatalf("Handler %s did not receive 25 key colors", p.ID)
			}
			if p.Team == e.ActiveTeam {
				activeHandlerID = p.ID
			}
		} else {
			if len(pv.Self.KeyColors) != 0 {
				t.Fatalf("Field Agent %s leaked KeyColors!", p.ID)
			}
			if p.Team == e.ActiveTeam {
				activeAgentID = p.ID
			}
		}
	}

	// Anti-oracle clue check: cannot use ANY unrevealed board word (even bystander/opponent!)
	if _, err := e.SubmitClue(activeHandlerID, e.Tiles[0].Word, 2); err == nil {
		t.Fatal("expected board word clue to be rejected")
	}
	if _, err := e.SubmitClue(activeHandlerID, "TWO WORDS", 2); err == nil {
		t.Fatal("expected multi-word clue to be rejected")
	}

	// Valid clue of 1 => N+1 = 2 allowed guesses!
	if _, err := e.SubmitClue(activeHandlerID, "QUANTUM", 1); err != nil {
		t.Fatalf("SubmitClue: %v", err)
	}
	if e.Phase != PhaseGuessTurn || e.GuessesAllowed != 2 {
		t.Fatalf("expected guess_turn with 2 allowed guesses, got phase=%s allowed=%d", e.Phase, e.GuessesAllowed)
	}

	// Cannot pass before making at least 1 guess!
	if _, err := e.PassTurn(activeAgentID, false); err == nil {
		t.Fatal("expected PassTurn before 1st guess to be rejected")
	}

	// Find an own-team tile and reveal it -> stays active, PassTurn now allowed!
	ownColor := ColorCrimson
	if e.ActiveTeam == TeamCobalt {
		ownColor = ColorCobalt
	}
	ownIdx := -1
	blackoutIdx := -1
	for i, tile := range e.Tiles {
		if tile.Color == ownColor && ownIdx == -1 {
			ownIdx = i
		}
		if tile.Color == ColorBlackout {
			blackoutIdx = i
		}
	}

	if _, err := e.MarkTile(activeAgentID, ownIdx); err != nil {
		t.Fatalf("MarkTile: %v", err)
	}
	if _, err := e.RevealTile(activeAgentID, ownIdx, false); err != nil {
		t.Fatalf("RevealTile own: %v", err)
	}
	if e.Phase != PhaseGuessTurn {
		t.Fatalf("expected to stay in guess_turn after own hit (N+1 bonus), got %s", e.Phase)
	}

	// Now hit Blackout -> instant loss for active team!
	losingTeam := e.ActiveTeam
	if _, err := e.RevealTile(activeAgentID, blackoutIdx, false); err != nil {
		t.Fatalf("RevealTile blackout: %v", err)
	}
	if e.Phase != PhaseGameOver || e.WinnerTeam == losingTeam || e.WinReason != WinReasonBlackoutHit {
		t.Fatalf("expected instant loss on Blackout, got phase=%s winner=%s reason=%s", e.Phase, e.WinnerTeam, e.WinReason)
	}
}

func TestCoopTwoPlayerModeAndZeroUnlimitedClues(t *testing.T) {
	e := NewEngine("COOP", mrand.New(mrand.NewSource(7)))
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	_ = e.SeedPlayer("p1", "Solo1", "op-1", "t1", true)
	_ = e.SeedPlayer("p2", "Solo2", "op-2", "t2", true)

	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame 2p: %v", err)
	}
	if e.EffectiveMode != ModeCoop {
		t.Fatalf("expected auto ModeCoop for 2p, got %s", e.EffectiveMode)
	}
	handler := e.teamHandler(TeamCrimson)
	var agentID string
	for _, p := range e.Players {
		if p.Role == RoleAgent {
			agentID = p.ID
		}
	}

	// Submit Unlimited (-1) clue -> unlimited guesses, clear all 9 Crimson agents in 1 sweep!
	if _, err := e.SubmitClue(handler.ID, "TELEPATHY", UnlimitedCount); err != nil {
		t.Fatalf("SubmitClue unlimited: %v", err)
	}
	if e.GuessesAllowed != UnlimitedCount {
		t.Fatalf("expected unlimited guesses, got %d", e.GuessesAllowed)
	}
	for i, tile := range e.Tiles {
		if tile.Color == ColorCrimson {
			if _, err := e.RevealTile(agentID, i, false); err != nil {
				t.Fatalf("RevealTile %d: %v", i, err)
			}
		}
	}
	if e.Phase != PhaseGameOver || !e.CoopWon || e.WinReason != WinReasonCoopCleared {
		t.Fatalf("expected Co-op win, got phase=%s won=%v reason=%s", e.Phase, e.CoopWon, e.WinReason)
	}
}
