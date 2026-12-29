package secretai

import (
	"encoding/json"
	"fmt"
	mrand "math/rand"
	"strings"
	"testing"
)

func setupStartedGame(t *testing.T, n int, seed int64) *Engine {
	t.Helper()
	e := NewEngine("TEST", mrand.New(mrand.NewSource(seed)))
	skip := true
	if _, err := e.SetOptions(&skip, nil, nil); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < n; i++ {
		if _, _, err := e.JoinPlayer(fmt.Sprintf("Player%d", i+1), "", "", ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.StartGame(); err != nil {
		t.Fatal(err)
	}
	if e.Phase != PhaseBootSequence {
		t.Fatalf("expected boot_sequence, got %s", e.Phase)
	}
	for _, p := range e.Players {
		if _, err := e.ReadyBoot(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	if e.Phase != PhaseNomination {
		t.Fatalf("expected nomination after all ready, got %s", e.Phase)
	}
	return e
}

func electGovernment(t *testing.T, e *Engine, targetID string) {
	t.Helper()
	admin := e.currentAdmin()
	if _, err := e.Nominate(admin.ID, targetID); err != nil {
		t.Fatalf("nominate(%s -> %s): %v", admin.ID, targetID, err)
	}
	for _, p := range e.Players {
		if !p.Alive {
			continue
		}
		if _, err := e.Vote(p.ID, true); err != nil {
			t.Fatalf("vote(%s): %v", p.ID, err)
		}
	}
}

func pickEligibleTarget(e *Engine) string {
	targets := e.eligibleArchitectTargets()
	if len(targets) == 0 {
		panic("no eligible architect targets")
	}
	return targets[0]
}

func TestRoleDistributionAndNightKnowledge(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		e := setupStartedGame(t, n, int64(100+n))
		want, _ := RoleDistribution(n)
		got := RoleCounts{}
		var secretAI *Player
		var synthetics []*Player
		for _, p := range e.Players {
			switch p.Role {
			case RoleHuman:
				got.Humans++
				if p.Affiliation != AffiliationHuman {
					t.Fatalf("n=%d: human has affiliation %s", n, p.Affiliation)
				}
			case RoleSynthetic:
				got.Synthetics++
				synthetics = append(synthetics, p)
				if p.Affiliation != AffiliationSynthetic {
					t.Fatalf("n=%d: synthetic has affiliation %s", n, p.Affiliation)
				}
			case RoleSecretAI:
				got.SecretAI++
				secretAI = p
				if p.Affiliation != AffiliationSynthetic {
					t.Fatalf("n=%d: secret AI must have synthetic affiliation, got %s", n, p.Affiliation)
				}
			}
		}
		if got != want {
			t.Fatalf("n=%d: got %+v, want %+v", n, got, want)
		}

		// Verify 5-6 vs 7-10 night visibility.
		aiView := e.Projection(ViewerPlayer, secretAI.ID)
		if n <= 6 {
			if aiView.Self.PartnersEncrypted || len(aiView.Self.Partners) != 1 {
				t.Fatalf("n=%d: Secret AI should see 1 synthetic partner, got %+v", n, aiView.Self)
			}
		} else {
			if !aiView.Self.PartnersEncrypted || len(aiView.Self.Partners) != 0 {
				t.Fatalf("n=%d: Secret AI should be blind to partners, got %+v", n, aiView.Self)
			}
		}
		for _, syn := range synthetics {
			sv := e.Projection(ViewerPlayer, syn.ID)
			if len(sv.Self.Partners) != want.Synthetics { // other synthetics + secret AI
				t.Fatalf("n=%d: synthetic %s sees %d partners, want %d", n, syn.ID, len(sv.Self.Partners), want.Synthetics)
			}
		}
	}
}

func TestZeroSecretLeakageInTVAndOtherPlayerProjections(t *testing.T) {
	e := setupStartedGame(t, 7, 42)
	// Elect a government so AdminHand is populated.
	admin := e.currentAdmin()
	archID := pickEligibleTarget(e)
	electGovernment(t, e, archID)

	if e.Phase != PhaseAdminSession {
		t.Fatalf("expected admin_session, got %s", e.Phase)
	}

	// TV projection must never contain Self, secret roles, or hands.
	tv := e.Projection(ViewerTV, "")
	if tv.Self != nil {
		t.Fatal("TV projection must have nil Self")
	}
	rawTV, _ := json.Marshal(tv)
	rawPlayers, _ := json.Marshal(tv.Players)
	for _, forbidden := range []string{`"revealed_role"`, `"hand"`, `"code_review_cards"`, `"turing_results"`, `"partners"`} {
		if strings.Contains(string(rawTV), forbidden) {
			t.Fatalf("TV projection leaked %s: %s", forbidden, string(rawTV))
		}
	}
	if strings.Contains(string(rawPlayers), `"secret_ai"`) {
		t.Fatalf("TV players leaked secret_ai role: %s", string(rawPlayers))
	}

	// Non-admin player must not see AdminHand.
	for _, p := range e.Players {
		pv := e.Projection(ViewerPlayer, p.ID)
		if p.ID == admin.ID {
			if len(pv.Self.Hand) != 3 {
				t.Fatalf("admin should see 3 cards, got %d", len(pv.Self.Hand))
			}
		} else {
			if len(pv.Self.Hand) != 0 {
				t.Fatalf("non-admin %s leaked hand %v", p.ID, pv.Self.Hand)
			}
		}
	}

	// Pass 2 cards to Architect; now Admin must NOT see Hand, Architect MUST see 2.
	if _, err := e.AdminDiscard(admin.ID, 0); err != nil {
		t.Fatal(err)
	}
	if len(e.Projection(ViewerPlayer, admin.ID).Self.Hand) != 0 {
		t.Fatal("admin should not see hand after passing to architect")
	}
	if len(e.Projection(ViewerPlayer, archID).Self.Hand) != 2 {
		t.Fatal("architect should see 2 cards")
	}
}

func TestFiveLivingPlayerCooldownException(t *testing.T) {
	e := setupStartedGame(t, 5, 7)
	admin1 := e.currentAdmin()
	arch1 := pickEligibleTarget(e)
	electGovernment(t, e, arch1)
	if _, err := e.AdminDiscard(admin1.ID, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ArchitectEnact(arch1, 0); err != nil {
		t.Fatal(err)
	}
	// With 5 living players: last Architect is blocked, last Admin IS eligible!
	admin2 := e.currentAdmin()
	if _, err := e.Nominate(admin2.ID, arch1); err == nil {
		t.Fatal("expected last Architect to be on Access Cooldown")
	}
	if admin2.ID != admin1.ID {
		if _, err := e.Nominate(admin2.ID, admin1.ID); err != nil {
			t.Fatalf("expected last Admin %s to be eligible with 5 living players, got error: %v", admin1.ID, err)
		}
	}

	// Now verify 6 living players blocks BOTH last Admin and last Architect.
	e6 := setupStartedGame(t, 6, 7)
	a1 := e6.currentAdmin()
	ch1 := pickEligibleTarget(e6)
	electGovernment(t, e6, ch1)
	_, _ = e6.AdminDiscard(a1.ID, 0)
	_, _ = e6.ArchitectEnact(ch1, 0)
	a2 := e6.currentAdmin()
	if a2.ID != a1.ID {
		if _, err := e6.Nominate(a2.ID, a1.ID); err == nil {
			t.Fatal("expected last Admin to be blocked with 6 living players")
		}
	}
}

func TestDeadlockAutoDeployClearsCooldownAndSkipsPower(t *testing.T) {
	e := setupStartedGame(t, 5, 11)
	// Force 2 overrides already enacted and next top tile = override (slot 3 = Code Review on 5-6 board).
	e.AutonomyOverrides = 2
	e.Deck = append([]Policy{PolicyAutonomyOverride}, e.Deck...)
	e.LastElectedAdminID = e.Players[0].ID
	e.LastElectedArchitectID = e.Players[1].ID

	// Fail 3 votes in a row (tie or all-deny).
	for i := 0; i < 3; i++ {
		admin := e.currentAdmin()
		target := pickEligibleTarget(e)
		if _, err := e.Nominate(admin.ID, target); err != nil {
			t.Fatal(err)
		}
		for _, p := range e.Players {
			if _, err := e.Vote(p.ID, false); err != nil {
				t.Fatal(err)
			}
		}
	}

	if e.AutonomyOverrides != 3 {
		t.Fatalf("expected Auto-Deploy to enact 3rd override, got %d", e.AutonomyOverrides)
	}
	if e.DeadlockTracker != 0 {
		t.Fatalf("expected deadlock tracker reset to 0, got %d", e.DeadlockTracker)
	}
	if e.LastElectedAdminID != "" || e.LastElectedArchitectID != "" {
		t.Fatal("expected Auto-Deploy to clear Access Cooldowns")
	}
	if e.Phase != PhaseNomination {
		t.Fatalf("expected Auto-Deploy to skip Code Review power and enter nomination, got %s", e.Phase)
	}
}

func TestTieVoteFailsElection(t *testing.T) {
	e := setupStartedGame(t, 6, 15)
	admin := e.currentAdmin()
	target := pickEligibleTarget(e)
	if _, err := e.Nominate(admin.ID, target); err != nil {
		t.Fatal(err)
	}
	for i, p := range e.Players {
		if _, err := e.Vote(p.ID, i < 3); err != nil { // 3 yes, 3 no = tie
			t.Fatal(err)
		}
	}
	if e.DeadlockTracker != 1 || e.Phase != PhaseNomination {
		t.Fatalf("expected tie to fail election and advance tracker to 1; tracker=%d phase=%s", e.DeadlockTracker, e.Phase)
	}
}

func TestSingularityZoneSecretAIElectedWinsImmediately(t *testing.T) {
	e := setupStartedGame(t, 7, 21)
	e.AutonomyOverrides = 3
	var ai *Player
	for _, p := range e.Players {
		if p.Role == RoleSecretAI {
			ai = p
			break
		}
	}
	if e.currentAdmin().ID == ai.ID {
		e.AdminSeat = (e.AdminSeat + 1) % len(e.Players)
	}
	electGovernment(t, e, ai.ID)
	if e.Phase != PhaseGameOver || e.Winner != WinnerSynthetic || e.WinReason != WinReasonSecretAIElectedArchitect {
		t.Fatalf("expected synthetic win via Secret AI elected Architect, got phase=%s winner=%s reason=%s", e.Phase, e.Winner, e.WinReason)
	}
	// On game over, TV projection reveals all roles.
	tv := e.Projection(ViewerTV, "")
	for _, pv := range tv.Players {
		if pv.RevealedRole == "" {
			t.Fatalf("expected revealed role on game over for %s", pv.ID)
		}
	}
}

func TestUnplugSecretAIWinsAndNonSecretAIStaysHidden(t *testing.T) {
	e := setupStartedGame(t, 5, 33)
	// Force 4th Autonomy Override -> Unplug power.
	e.AutonomyOverrides = 3
	e.Deck = append([]Policy{PolicyAutonomyOverride, PolicyAutonomyOverride, PolicyAutonomyOverride}, e.Deck...)

	var human, ai *Player
	for _, p := range e.Players {
		if p.Role == RoleSecretAI {
			ai = p
		} else if p.Role == RoleHuman && p.ID != e.currentAdmin().ID && human == nil {
			human = p
		}
	}
	admin := e.currentAdmin()
	// Elect a non-AI architect so game continues.
	electGovernment(t, e, human.ID)
	_, _ = e.AdminDiscard(admin.ID, 0)
	_, _ = e.ArchitectEnact(human.ID, 0)

	if e.Phase != PhasePowerUnplug {
		t.Fatalf("expected power_unplug, got %s", e.Phase)
	}

	// Unplug non-AI human first -> must NOT reveal their role and game continues.
	events, err := e.Unplug(admin.ID, human.ID)
	if err != nil {
		t.Fatal(err)
	}
	if human.Alive {
		t.Fatal("expected unplugged player to be dead")
	}
	if e.Phase != PhaseNomination {
		t.Fatalf("expected nomination after unplugging non-AI, got %s", e.Phase)
	}
	if events[0].Data["was_secret_ai"] != false {
		t.Fatalf("unexpected event data: %+v", events[0])
	}
	tv := e.Projection(ViewerTV, "")
	for _, pv := range tv.Players {
		if pv.RevealedRole != "" {
			t.Fatal("role must NOT be revealed after unplugging non-AI")
		}
	}

	// Now trigger 5th override and unplug Secret AI -> Humans win!
	e.Deck = append([]Policy{PolicyAutonomyOverride, PolicyAutonomyOverride, PolicyAutonomyOverride}, e.Deck...)
	// Ensure current admin is not Secret AI.
	if e.currentAdmin().ID == ai.ID {
		e.advanceTurn()
	}
	admin2 := e.currentAdmin()
	var nonAIArch string
	for _, tid := range e.eligibleArchitectTargets() {
		if tid != ai.ID {
			nonAIArch = tid
			break
		}
	}
	electGovernment(t, e, nonAIArch)
	_, _ = e.AdminDiscard(admin2.ID, 0)
	_, _ = e.ArchitectEnact(nonAIArch, 0)
	if e.Phase != PhasePowerUnplug {
		t.Fatalf("expected power_unplug on 5th override, got %s", e.Phase)
	}
	if _, err := e.Unplug(admin2.ID, ai.ID); err != nil {
		t.Fatal(err)
	}
	if e.Phase != PhaseGameOver || e.Winner != WinnerHumans || e.WinReason != WinReasonSecretAIUnplugged {
		t.Fatalf("expected human win via unplugging Secret AI, got %s %s %s", e.Phase, e.Winner, e.WinReason)
	}
}

func TestPriorityOverrideReturnsToNormalRotation(t *testing.T) {
	e := setupStartedGame(t, 7, 50)
	// Slot 3 on 7-8 board = Priority Override.
	e.AutonomyOverrides = 2
	e.AdminSeat = 0
	e.Deck = append([]Policy{PolicyAutonomyOverride, PolicyAutonomyOverride, PolicyAutonomyOverride}, e.Deck...)

	electGovernment(t, e, e.Players[1].ID)
	_, _ = e.AdminDiscard(e.Players[0].ID, 0)
	_, _ = e.ArchitectEnact(e.Players[1].ID, 0)
	if e.Phase != PhasePowerPriorityOverride {
		t.Fatalf("expected priority_override, got %s", e.Phase)
	}
	// Seat 0 picks Seat 5 as special Admin.
	if _, err := e.PriorityOverride(e.Players[0].ID, e.Players[5].ID); err != nil {
		t.Fatal(err)
	}
	if e.AdminSeat != 5 {
		t.Fatalf("expected AdminSeat=5, got %d", e.AdminSeat)
	}
	// Fail Seat 5's election -> rotation must return to Seat 1 (left of Seat 0), NOT Seat 6!
	if _, err := e.Nominate(e.Players[5].ID, e.Players[2].ID); err != nil {
		t.Fatal(err)
	}
	for _, p := range e.Players {
		_, _ = e.Vote(p.ID, false)
	}
	if e.AdminSeat != 1 {
		t.Fatalf("expected rotation to return to seat 1 after special election, got seat %d", e.AdminSeat)
	}
}

func TestTuringTestNoDoubleInvestigationAndPrivateResult(t *testing.T) {
	e := setupStartedGame(t, 9, 77)
	// Slot 1 on 9-10 board = Turing Test.
	e.Deck = append([]Policy{PolicyAutonomyOverride, PolicyAutonomyOverride, PolicyAutonomyOverride}, e.Deck...)
	admin := e.currentAdmin()
	arch := pickEligibleTarget(e)
	electGovernment(t, e, arch)
	_, _ = e.AdminDiscard(admin.ID, 0)
	_, _ = e.ArchitectEnact(arch, 0)
	if e.Phase != PhasePowerTuringTest {
		t.Fatalf("expected turing_test, got %s", e.Phase)
	}
	// Run Turing Test on arch.
	if _, err := e.TuringTest(admin.ID, arch); err != nil {
		t.Fatal(err)
	}
	// Admin sees result; nobody else does.
	adminView := e.Projection(ViewerPlayer, admin.ID)
	if len(adminView.Self.TuringResults) != 1 || adminView.Self.TuringResults[0].TargetID != arch {
		t.Fatalf("expected admin to see Turing Test result, got %+v", adminView.Self.TuringResults)
	}
	otherView := e.Projection(ViewerPlayer, arch)
	if len(otherView.Self.TuringResults) != 0 {
		t.Fatal("other player must not see admin's Turing Test result")
	}

	// Trigger Slot 2 Turing Test -> already investigated player cannot be tested again!
	e.Deck = append([]Policy{PolicyAutonomyOverride, PolicyAutonomyOverride, PolicyAutonomyOverride}, e.Deck...)
	admin2 := e.currentAdmin()
	arch2 := pickEligibleTarget(e)
	electGovernment(t, e, arch2)
	_, _ = e.AdminDiscard(admin2.ID, 0)
	_, _ = e.ArchitectEnact(arch2, 0)
	if _, err := e.TuringTest(admin2.ID, arch); err == nil {
		t.Fatal("expected error when investigating same player twice")
	}
}

func TestRollbackUnlockRejectAcceptAndAutoDeploy(t *testing.T) {
	e := setupStartedGame(t, 5, 99)
	e.AutonomyOverrides = 5 // Rollback unlocked!
	e.DeadlockTracker = 2   // One more deadlock triggers Auto-Deploy!
	e.Deck = []Policy{PolicyAutonomyOverride, PolicyAutonomyOverride, PolicyAutonomyOverride, PolicySafetyPatch, PolicySafetyPatch}

	var nonAIArch string
	for _, tid := range e.eligibleArchitectTargets() {
		p, _ := e.findPlayer(tid)
		if p.Role != RoleSecretAI {
			nonAIArch = tid
			break
		}
	}
	admin := e.currentAdmin()
	electGovernment(t, e, nonAIArch)
	_, _ = e.AdminDiscard(admin.ID, 0)

	// Architect proposes Rollback -> Admin rejects -> Architect cannot propose again.
	if _, err := e.ProposeRollback(nonAIArch); err != nil {
		t.Fatal(err)
	}
	if _, err := e.RespondRollback(admin.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ProposeRollback(nonAIArch); err == nil {
		t.Fatal("expected error proposing rollback twice in same session")
	}

	// Reset refusal for testing acceptance -> pushes tracker from 2 to 3 -> Auto-Deploy!
	e.RollbackRefused = false
	if _, err := e.ProposeRollback(nonAIArch); err != nil {
		t.Fatal(err)
	}
	if _, err := e.RespondRollback(admin.ID, true); err != nil {
		t.Fatal(err)
	}
	if e.SafetyPatches != 1 || e.DeadlockTracker != 0 {
		t.Fatalf("expected rollback hitting deadlock 3 to auto-deploy safety patch and reset tracker; patches=%d tracker=%d", e.SafetyPatches, e.DeadlockTracker)
	}
	if e.LastElectedAdminID != "" || e.LastElectedArchitectID != "" {
		t.Fatal("expected rollback-triggered Auto-Deploy to clear Access Cooldowns")
	}
}

func TestCodeReviewPeekAndPlayAgain(t *testing.T) {
	e := setupStartedGame(t, 5, 123)
	e.AutonomyOverrides = 2
	// Put 3 overrides on top, followed by known sequence [Safety, Override, Safety]
	e.Deck = []Policy{
		PolicyAutonomyOverride, PolicyAutonomyOverride, PolicyAutonomyOverride,
		PolicySafetyPatch, PolicyAutonomyOverride, PolicySafetyPatch,
	}
	admin := e.currentAdmin()
	arch := pickEligibleTarget(e)
	electGovernment(t, e, arch)
	_, _ = e.AdminDiscard(admin.ID, 0)
	_, _ = e.ArchitectEnact(arch, 0)

	if e.Phase != PhasePowerCodeReview {
		t.Fatalf("expected code_review on 3rd override in 5-player game, got %s", e.Phase)
	}
	av := e.Projection(ViewerPlayer, admin.ID)
	if len(av.Self.CodeReviewCards) != 3 ||
		av.Self.CodeReviewCards[0] != PolicySafetyPatch ||
		av.Self.CodeReviewCards[1] != PolicyAutonomyOverride ||
		av.Self.CodeReviewCards[2] != PolicySafetyPatch {
		t.Fatalf("unexpected Code Review cards: %v", av.Self.CodeReviewCards)
	}
	// Non-admin must not see Code Review cards.
	if len(e.Projection(ViewerPlayer, arch).Self.CodeReviewCards) != 0 {
		t.Fatal("non-admin leaked Code Review cards")
	}
	if _, err := e.AckCodeReview(admin.ID); err != nil {
		t.Fatal(err)
	}
	if e.Phase != PhaseNomination {
		t.Fatalf("expected nomination after ack_code_review, got %s", e.Phase)
	}

	// PlayAgain returns everyone to lobby cleanly.
	if _, err := e.PlayAgain(true); err != nil {
		t.Fatal(err)
	}
	if e.Phase != PhaseLobby || len(e.Players) != 5 || e.AutonomyOverrides != 0 {
		t.Fatalf("play_again failed to reset cleanly: phase=%s players=%d overrides=%d", e.Phase, len(e.Players), e.AutonomyOverrides)
	}
}
