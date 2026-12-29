package wiretap

import (
	mrand "math/rand"
	"testing"
)

func TestWordBankIntegrity(t *testing.T) {
	if TotalWords() < 400 {
		t.Fatalf("expected >=400 original keywords, got %d", TotalWords())
	}
	if len(Packs()) != 4 {
		t.Fatalf("expected 4 packs, got %d", len(Packs()))
	}
	if len(allCodePermutations) != 24 {
		t.Fatalf("expected 24 permutations, got %d", len(allCodePermutations))
	}
}

func TestZeroSecretLeakageAndDualStationRules(t *testing.T) {
	e := NewEngine("TEST", mrand.New(mrand.NewSource(42)))
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	for i, name := range []string{"Alice", "Bob", "Cara", "Dan"} {
		_ = e.SeedPlayer("p"+string(rune('1'+i)), name, "op-1", "tok", true)
	}
	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame: %v", err)
	}
	if e.Phase != PhaseEncrypt || e.RoundNumber != 1 {
		t.Fatalf("expected encrypt round 1, got %s r%d", e.Phase, e.RoundNumber)
	}

	// ZERO-SECRET-LEAKAGE: TV must NEVER see keywords or secret codes during encrypt!
	tv := e.Projection(ViewerTV, "")
	if len(tv.Amber.Keywords) != 0 || len(tv.Emerald.Keywords) != 0 {
		t.Fatal("TV leaked secret keywords!")
	}
	if len(tv.AmberTx.Code) != 0 || len(tv.EmeraldTx.Code) != 0 {
		t.Fatal("TV leaked secret 3-digit codes!")
	}

	// Verify per-player scoping: Amber sees ONLY Amber keywords, Encryptor sees ONLY own code!
	var amEnc, amDec, emEnc, emDec string
	for _, p := range e.Players {
		pv := e.Projection(ViewerPlayer, p.ID)
		if len(pv.Self.OwnKeywords) != 4 {
			t.Fatalf("player %s missing 4 own keywords", p.ID)
		}
		if pv.Self.IsEncryptor {
			if len(pv.Self.SecretCode) != 3 {
				t.Fatalf("Encryptor %s missing 3-digit code", p.ID)
			}
			if p.Team == TeamAmber {
				amEnc = p.ID
			} else {
				emEnc = p.ID
			}
		} else {
			if len(pv.Self.SecretCode) != 0 {
				t.Fatalf("non-Encryptor %s leaked SecretCode!", p.ID)
			}
			if p.Team == TeamAmber {
				amDec = p.ID
			} else {
				emDec = p.ID
			}
		}
	}

	// Cannot submit own secret keyword as a clue
	if _, err := e.SubmitClues(amEnc, []string{e.amberKeywords[0], "beta", "gamma"}); err == nil {
		t.Fatal("expected own keyword clue to be rejected")
	}

	// Both Encryptors submit 3 clues -> moves to PhaseDecode
	if _, err := e.SubmitClues(amEnc, []string{"alpha", "beta", "gamma"}); err != nil {
		t.Fatalf("amber SubmitClues: %v", err)
	}
	// Clues must remain hidden until BOTH Encryptors submit!
	if len(e.Projection(ViewerTV, "").AmberTx.Clues) != 0 {
		t.Fatal("TV revealed Amber clues before Emerald submitted!")
	}
	if _, err := e.SubmitClues(emEnc, []string{"delta", "epsilon", "zeta"}); err != nil {
		t.Fatalf("emerald SubmitClues: %v", err)
	}
	if e.Phase != PhaseDecode {
		t.Fatalf("expected decode phase, got %s", e.Phase)
	}

	// Official Round 1 rule: Intercept MUST be rejected on Round 1!
	if _, err := e.SubmitCode(amDec, TeamEmerald, []int{1, 2, 3}); err == nil {
		t.Fatal("expected Round 1 intercept to be rejected")
	}

	// Both teams decode correctly on Round 1 -> PhaseRoundReveal, 0 faults, dossier populated!
	if _, err := e.SubmitCode(amDec, TeamAmber, e.amberTx.Code); err != nil {
		t.Fatalf("amber decode: %v", err)
	}
	if _, err := e.SubmitCode(emDec, TeamEmerald, e.emeraldTx.Code); err != nil {
		t.Fatalf("emerald decode: %v", err)
	}
	if e.Phase != PhaseRoundReveal {
		t.Fatalf("expected round_reveal, got %s", e.Phase)
	}
	if e.amberFaults != 0 || e.emeraldFaults != 0 {
		t.Fatalf("expected 0 faults, got am=%d em=%d", e.amberFaults, e.emeraldFaults)
	}

	// Advance to Round 2 & Round 3: Amber intercepts Emerald TWICE -> Amber WINS!
	for r := 2; r <= 3; r++ {
		if _, err := e.NextRound(); err != nil {
			t.Fatalf("NextRound %d: %v", r, err)
		}
		amEnc = e.amberTx.EncryptorID
		emEnc = e.emeraldTx.EncryptorID
		for _, p := range e.Players {
			if p.Team == TeamAmber && p.ID != amEnc {
				amDec = p.ID
			}
			if p.Team == TeamEmerald && p.ID != emEnc {
				emDec = p.ID
			}
		}
		_, _ = e.SubmitClues(amEnc, []string{"c1", "c2", "c3"})
		_, _ = e.SubmitClues(emEnc, []string{"d1", "d2", "d3"})
		// Both decode own correctly; Amber intercepts Emerald accurately; Emerald misses intercept!
		_, _ = e.SubmitCode(amDec, TeamAmber, e.amberTx.Code)
		_, _ = e.SubmitCode(emDec, TeamEmerald, e.emeraldTx.Code)
		_, _ = e.SubmitCode(amDec, TeamEmerald, e.emeraldTx.Code)
		wrong := []int{e.amberTx.Code[1], e.amberTx.Code[0], e.amberTx.Code[2]}
		_, _ = e.SubmitCode(emDec, TeamAmber, wrong)
	}

	if e.Phase != PhaseGameOver || e.WinnerTeam != TeamAmber || e.amberIntercepts != 2 {
		t.Fatalf("expected Amber win with 2 intercepts, got phase=%s winner=%s int=%d", e.Phase, e.WinnerTeam, e.amberIntercepts)
	}
	// On Game Over, TV finally reveals all keywords!
	finalTV := e.Projection(ViewerTV, "")
	if len(finalTV.Amber.Keywords) != 4 || len(finalTV.Emerald.Keywords) != 4 {
		t.Fatal("expected TV to reveal all keywords on game_over")
	}
}

func TestThreePlayerSoloWiretapperMode(t *testing.T) {
	e := NewEngine("SOLO", mrand.New(mrand.NewSource(99)))
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	_ = e.SeedPlayer("p1", "Amy", "op-1", "t1", true)
	_ = e.SeedPlayer("p2", "Ben", "op-2", "t2", true)
	_ = e.SeedPlayer("p3", "Zed", "op-3", "t3", true)

	if _, err := e.StartGame(); err != nil {
		t.Fatalf("StartGame 3p: %v", err)
	}
	if e.EffectiveMode != ModeSolo || e.MaxRounds != 5 {
		t.Fatalf("expected 3p Solo mode (5 rounds), got mode=%s max=%d", e.EffectiveMode, e.MaxRounds)
	}

	// Solo Wiretapper must receive 0 keywords!
	var wiretapperID string
	for _, p := range e.Players {
		if p.Team == TeamEmerald {
			wiretapperID = p.ID
			pv := e.Projection(ViewerPlayer, p.ID)
			if len(pv.Self.OwnKeywords) != 0 {
				t.Fatal("Solo Wiretapper must not receive any keywords!")
			}
		}
	}

	// Round 1: Amber miscommunicates -> Official 3p rule hands +1 Intercept Token to Wiretapper!
	amEnc := e.amberTx.EncryptorID
	var amDec string
	for _, p := range e.Players {
		if p.Team == TeamAmber && p.ID != amEnc {
			amDec = p.ID
		}
	}
	_, _ = e.SubmitClues(amEnc, []string{"one", "two", "three"})
	wrong := []int{e.amberTx.Code[2], e.amberTx.Code[1], e.amberTx.Code[0]}
	_, _ = e.SubmitCode(amDec, TeamAmber, wrong)
	if e.emeraldIntercepts != 1 {
		t.Fatalf("expected 3p Amber miscommunication to grant Wiretapper +1 intercept, got %d", e.emeraldIntercepts)
	}

	// Round 2: Wiretapper intercepts accurately -> hits 2 intercepts -> Wiretapper wins!
	_, _ = e.NextRound()
	amEnc = e.amberTx.EncryptorID
	for _, p := range e.Players {
		if p.Team == TeamAmber && p.ID != amEnc {
			amDec = p.ID
		}
	}
	_, _ = e.SubmitClues(amEnc, []string{"four", "five", "six"})
	_, _ = e.SubmitCode(amDec, TeamAmber, e.amberTx.Code)
	_, _ = e.SubmitCode(wiretapperID, TeamAmber, e.amberTx.Code)

	if e.Phase != PhaseGameOver || e.WinnerTeam != TeamEmerald {
		t.Fatalf("expected Solo Wiretapper win, got phase=%s winner=%s", e.Phase, e.WinnerTeam)
	}
}
