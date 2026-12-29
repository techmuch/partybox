package midnightswap

import (
	"encoding/json"
	mrand "math/rand"
	"strings"
	"testing"
	"time"
)

func seedPlayers(t *testing.T, e *Engine, count int) {
	t.Helper()
	names := []string{"Ada", "Ben", "Cam", "Dia", "Eli", "Fay", "Gus", "Hana", "Ian", "Joy"}
	for i := 0; i < count; i++ {
		if err := e.SeedPlayer("p"+string(rune('1'+i)), names[i], "op-1", "tok-"+names[i], true); err != nil {
			t.Fatalf("SeedPlayer(%d): %v", i, err)
		}
	}
}

func TestDeckSizingAndNoLonelyTwin(t *testing.T) {
	for _, preset := range []Preset{PresetClassic, PresetFullMoon, PresetTwilight} {
		for n := MinPlayers; n <= MaxPlayers; n++ {
			deck := BuildRoleDeck(preset, n)
			if len(deck) != n+CenterCount {
				t.Fatalf("preset %s %dp: expected %d cards, got %d", preset, n, n+CenterCount, len(deck))
			}
			twins := 0
			for _, r := range deck {
				if r == RoleTwin {
					twins++
				}
			}
			if twins == 1 {
				t.Fatalf("preset %s %dp: should never deal a lonely Lantern Twin", preset, n)
			}
		}
	}
}

func TestFullNightSwapChainAndNightOwlSeesFinalCard(t *testing.T) {
	e := NewEngine("SWAP", mrand.New(mrand.NewSource(1)))
	seedPlayers(t, e, 5)
	// Deterministic controlled assignment:
	// p1=Shadow (Lone Shadow!), p2=Pickpocket, p3=Trickster, p4=Sleepwalker, p5=NightOwl
	// Center = [Shadow, Oracle, Townsfolk]
	e.RolePool = []Role{RoleShadow, RoleShadow, RoleOracle, RolePickpocket, RoleTrickster, RoleSleepwalker, RoleNightOwl, RoleTownsfolk}
	e.CenterCards = []Role{RoleShadow, RoleOracle, RoleTownsfolk}
	e.Players[0].StartingRole, e.Players[0].CurrentRole = RoleShadow, RoleShadow
	e.Players[1].StartingRole, e.Players[1].CurrentRole = RolePickpocket, RolePickpocket
	e.Players[2].StartingRole, e.Players[2].CurrentRole = RoleTrickster, RoleTrickster
	e.Players[3].StartingRole, e.Players[3].CurrentRole = RoleSleepwalker, RoleSleepwalker
	e.Players[4].StartingRole, e.Players[4].CurrentRole = RoleNightOwl, RoleNightOwl
	e.NightSteps = []Role{RoleShadow, RoleOracle, RolePickpocket, RoleTrickster, RoleSleepwalker, RoleNightOwl}
	e.beginNight()

	// Step 1: Lone Shadow (p1) peeks Center #1 (index 0 = Shadow)
	if _, err := e.SubmitNightAction("p1", NightActionInput{Action: "peek_center", CenterIndices: []int{0}}); err != nil {
		t.Fatalf("Lone Shadow peek: %v", err)
	}
	// Step 2: Oracle is in Center -> anti-oracle timer must hold until Tick(now + 5s)!
	if e.activeNightRole() != RoleOracle || e.StepAutoAt.IsZero() {
		t.Fatalf("expected unassigned Oracle with Anti-Oracle StepAutoAt, got role=%s", e.activeNightRole())
	}
	if _, changed := e.Tick(e.StepAutoAt.Add(10 * time.Millisecond)); !changed {
		t.Fatal("expected Tick past StepAutoAt to advance unassigned Oracle")
	}

	// Step 3: Pickpocket (p2) steals from p1 (Shadow) -> p2 is now Shadow, p1 is now Pickpocket!
	if e.activeNightRole() != RolePickpocket {
		t.Fatalf("expected Pickpocket step, got %s", e.activeNightRole())
	}
	if _, err := e.SubmitNightAction("p2", NightActionInput{Action: "swap_pickpocket", TargetIDs: []string{"p1"}}); err != nil {
		t.Fatalf("Pickpocket swap: %v", err)
	}
	if e.Players[1].CurrentRole != RoleShadow || e.Players[0].CurrentRole != RolePickpocket {
		t.Fatalf("Pickpocket swap failed: p1=%s p2=%s", e.Players[0].CurrentRole, e.Players[1].CurrentRole)
	}

	// Step 4: Trickster (p3) swaps p2 (now Shadow!) and p5 (NightOwl) -> p5 becomes Shadow!
	if _, err := e.SubmitNightAction("p3", NightActionInput{Action: "swap_trickster", TargetIDs: []string{"p2", "p5"}}); err != nil {
		t.Fatalf("Trickster swap: %v", err)
	}
	if e.Players[4].CurrentRole != RoleShadow || e.Players[1].CurrentRole != RoleNightOwl {
		t.Fatalf("Trickster swap failed: p2=%s p5=%s", e.Players[1].CurrentRole, e.Players[4].CurrentRole)
	}

	// Step 5: Sleepwalker (p4) blindly swaps with Center #2 (index 1 = Oracle)
	if _, err := e.SubmitNightAction("p4", NightActionInput{Action: "swap_sleepwalker", CenterIndices: []int{1}}); err != nil {
		t.Fatalf("Sleepwalker swap: %v", err)
	}
	if e.Players[3].CurrentRole != RoleOracle || e.CenterCards[1] != RoleSleepwalker {
		t.Fatalf("Sleepwalker swap failed: p4=%s center[1]=%s", e.Players[3].CurrentRole, e.CenterCards[1])
	}

	// Step 6: Night Owl (p5) wakes last and MUST see that they were swapped into Shadow!
	if e.activeNightRole() != RoleNightOwl {
		t.Fatalf("expected NightOwl step, got %s", e.activeNightRole())
	}
	if len(e.Players[4].NightLog) == 0 || !strings.Contains(e.Players[4].NightLog[0], "Shadow") {
		t.Fatalf("NightOwl should see post-swap Shadow role, got log: %v", e.Players[4].NightLog)
	}
	if _, err := e.SubmitNightAction("p5", NightActionInput{Action: "ack"}); err != nil {
		t.Fatalf("NightOwl ack: %v", err)
	}

	if e.Phase != PhaseDayDebate {
		t.Fatalf("expected PhaseDayDebate after NightOwl finishes, got %s", e.Phase)
	}
	if len(e.NightReplay) < 5 {
		t.Fatalf("expected full NightReplay steps, got %d", len(e.NightReplay))
	}
}

func TestWinConditionsCircleVoteVigilanteAndJester(t *testing.T) {
	// Case A: 0 Shadows among players + Circle Vote (everyone gets 1 vote -> no one dies) -> Town Wins!
	e1 := NewEngine("CIRC", mrand.New(mrand.NewSource(2)))
	seedPlayers(t, e1, 4)
	e1.Phase = PhaseVote
	for _, p := range e1.Players {
		p.StartingRole, p.CurrentRole = RoleTownsfolk, RoleTownsfolk
	}
	e1.CenterCards = []Role{RoleShadow, RoleShadow, RoleOracle}
	_, _ = e1.CastVote("p1", "p2")
	_, _ = e1.CastVote("p2", "p3")
	_, _ = e1.CastVote("p3", "p4")
	_, _ = e1.CastVote("p4", "p1")
	if len(e1.EliminatedIDs) != 0 || len(e1.WinningTeams) != 1 || e1.WinningTeams[0] != TeamTown {
		t.Fatalf("0-Shadow circle vote should be peaceful Town victory, got elim=%v teams=%v", e1.EliminatedIDs, e1.WinningTeams)
	}

	// Case B: Vigilante gets voted out, chains onto Shadow -> Town Wins!
	e2 := NewEngine("VIG", mrand.New(mrand.NewSource(3)))
	seedPlayers(t, e2, 4)
	e2.Phase = PhaseVote
	e2.Players[0].CurrentRole = RoleVigilante
	e2.Players[1].CurrentRole = RoleShadow
	e2.Players[2].CurrentRole = RoleTownsfolk
	e2.Players[3].CurrentRole = RoleTownsfolk
	_, _ = e2.CastVote("p1", "p2") // Vigilante aims at Shadow!
	_, _ = e2.CastVote("p2", "p1")
	_, _ = e2.CastVote("p3", "p1")
	_, _ = e2.CastVote("p4", "p1")
	if len(e2.EliminatedIDs) != 2 || !e2.Players[1].Eliminated || e2.WinningTeams[0] != TeamTown {
		t.Fatalf("Vigilante chain should eliminate Shadow & win for Town: elim=%v teams=%v", e2.EliminatedIDs, e2.WinningTeams)
	}

	// Case C: Jester voted out alone while Shadow survives -> ONLY Jester (TeamSolo) wins!
	e3 := NewEngine("JEST", mrand.New(mrand.NewSource(4)))
	seedPlayers(t, e3, 4)
	e3.Phase = PhaseVote
	e3.Players[0].CurrentRole = RoleJester
	e3.Players[1].CurrentRole = RoleShadow
	e3.Players[2].CurrentRole = RoleTownsfolk
	e3.Players[3].CurrentRole = RoleTownsfolk
	_, _ = e3.CastVote("p1", "p2")
	_, _ = e3.CastVote("p2", "p1")
	_, _ = e3.CastVote("p3", "p1")
	_, _ = e3.CastVote("p4", "p1")
	if len(e3.WinningTeams) != 1 || e3.WinningTeams[0] != TeamSolo {
		t.Fatalf("Jester dying alone must be TeamSolo-only win, got %v", e3.WinningTeams)
	}
}

func TestZeroSecretLeakageBeforeReveal(t *testing.T) {
	e := NewEngine("LEAK", mrand.New(mrand.NewSource(9)))
	seedPlayers(t, e, 4)
	skip := true
	_, _ = e.SetOptions(OptionsPatch{SkipIntro: &skip})
	_, _ = e.StartGame()

	tvBytes, _ := json.Marshal(e.Projection(ViewerTV, ""))
	for _, field := range []string{"starting_role", "current_role", "center_cards", "night_replay"} {
		if strings.Contains(string(tvBytes), `"`+field+`"`) {
			t.Fatalf("TV projection leaked %q before reveal: %s", field, string(tvBytes))
		}
	}

	// Player 1 must NEVER see other players' roles or center cards
	p1View := e.Projection(ViewerPlayer, "p1")
	if p1View.Self == nil || p1View.Self.StartingRole == "" {
		t.Fatal("p1 missing own StartingRole")
	}
	if len(p1View.CenterCards) != 0 || len(p1View.NightReplay) != 0 {
		t.Fatal("p1 leaked CenterCards or NightReplay before reveal")
	}
	for _, pl := range p1View.Players {
		if pl.StartingRole != "" || pl.CurrentRole != "" {
			t.Fatalf("p1 leaked public player role for %s", pl.Name)
		}
	}
}
