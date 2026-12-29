package cli

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"partybox/server/internal/games"
	"partybox/server/internal/games/cancelhearts"
	"partybox/server/internal/games/ciphergrid"
	"partybox/server/internal/games/deaddrop"
	"partybox/server/internal/games/highstakes"
	"partybox/server/internal/games/lastclue"
	"partybox/server/internal/games/midnightswap"
	"partybox/server/internal/games/rowsix"
	"partybox/server/internal/games/secretai"
	"partybox/server/internal/games/spectrum"
	"partybox/server/internal/games/wiretap"
	"partybox/server/internal/games/xline"
	"partybox/server/internal/lobby"
	"partybox/server/internal/protocol"
	"partybox/server/internal/settings"
	"partybox/server/internal/stats"
	"partybox/server/internal/transport"
)

func startPartyBoxServer(t *testing.T) (*httptest.Server, *stats.Store) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	st, err := stats.Open(t.TempDir())
	if err != nil {
		t.Fatalf("stats.Open: %v", err)
	}
	mgr := lobby.New(ctx, st, log)
	t.Cleanup(mgr.CloseAll)
	srv := httptest.NewServer(transport.NewMux(mgr, st, transport.ServerConfig{Log: log}))
	t.Cleanup(srv.Close)
	return srv, st
}

func createRoomHTTP(t *testing.T, baseURL string) protocol.CreateRoomResponse {
	t.Helper()
	resp, err := http.Post(baseURL+"/api/rooms", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/rooms: %v", err)
	}
	defer resp.Body.Close()
	var out protocol.CreateRoomResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode CreateRoomResponse: %v", err)
	}
	return out
}

// TestZeroKeyboardPhoneHostMultiGameE2E verifies the complete Raspberry Pi
// zero-keyboard workflow:
//   1. 5 players scan QR on the PartyBox Home Screen; Player 1 auto-becomes Host.
//   2. Player 1 (using ONLY their phone!) navigates the TV carousel, opens Hall
//      of Fame, launches Dead Drop, plays to game_over (zero secret leakage!).
//   3. Player 1 returns everyone to PartyBox Home and launches Secret AI with
//      the SAME 5 connected phones (zero re-scanning!), plays to game_over.
//   4. Persistent Hall of Fame records BOTH matches accurately.
func TestZeroKeyboardPhoneHostMultiGameE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook", "Cipher"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}

	hostPhone := players[0]
	if !hostPhone.State().SelfIsHost {
		t.Fatal("expected first player (David) to automatically become Party Host")
	}
	if players[1].State().SelfIsHost {
		t.Fatal("expected non-host player not to have host privileges")
	}

	// Non-host phone must be rejected on console remote commands.
	if _, err := players[1].SendCommand(ctx, "party.focus_game", protocol.PartyFocusGamePayload{GameID: games.GameSecretAI}); err == nil {
		t.Fatal("expected non-host party.focus_game to be rejected")
	}

	// Host Phone navigates TV Home completely without keyboard/mouse!
	if _, err := hostPhone.SendCommand(ctx, "party.focus_game", protocol.PartyFocusGamePayload{GameID: games.GameSecretAI}); err != nil {
		t.Fatalf("hostPhone focus_game: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "party.set_tv_overlay", protocol.PartySetTVOverlayPayload{Overlay: "hall_of_fame", LeaderboardTab: "overall"}); err != nil {
		t.Fatalf("hostPhone set_tv_overlay: %v", err)
	}
	muted := true
	if _, err := hostPhone.SendCommand(ctx, "party.set_audio", protocol.PartySetAudioPayload{Muted: &muted}); err != nil {
		t.Fatalf("hostPhone set_audio: %v", err)
	}

	// =========================================================================
	// GAME 1: DEAD DROP (launched & controlled 100% from hostPhone!)
	// =========================================================================
	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameDeadDrop}); err != nil {
		t.Fatalf("select_game deaddrop: %v", err)
	}
	skip := true
	target2 := 2 // 1-round quick match to test full flow + stats!
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro:   &skip,
		TargetScore: &target2,
	}); err != nil {
		t.Fatalf("hostPhone set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("hostPhone start_game: %v", err)
	}

	stTV, err := tv.WaitForPhase(string(deaddrop.PhaseRoleReveal), 5*time.Second)
	if err != nil {
		t.Fatalf("wait deaddrop role_reveal: %v", err)
	}
	if stTV.DeadDrop == nil || stTV.DeadDrop.MolePlayerID != "" || stTV.DeadDrop.TargetWord != "" {
		t.Fatal("TV leaked Dead Drop secrets!")
	}

	var mole *Session
	var opTarget string
	for _, ps := range players {
		pst, err := ps.WaitForPhase(string(deaddrop.PhaseRoleReveal), 5*time.Second)
		if err != nil {
			t.Fatalf("player wait role_reveal: %v", err)
		}
		if pst.DeadDrop.Self.Role == deaddrop.RoleMole {
			mole = ps
			// CRITICAL: Even if hostPhone IS the Mole, it must NEVER see TargetWord!
			if pst.DeadDrop.Self.TargetWord != "" || pst.DeadDrop.TargetIndex != nil {
				t.Fatal("Mole (or Host Phone Mole!) leaked TargetWord!")
			}
		} else {
			opTarget = pst.DeadDrop.Self.TargetWord
		}
		if _, err := ps.SendCommand(ctx, "player.ready_role", nil); err != nil {
			t.Fatalf("ready_role: %v", err)
		}
	}

	cur, err := tv.WaitForPhase(string(deaddrop.PhaseClueTurn), 5*time.Second)
	if err != nil {
		t.Fatalf("wait clue_turn: %v", err)
	}
	for turn := 0; turn < len(players); turn++ {
		var sp *Session
		for _, ps := range players {
			if ps.PlayerID() == cur.DeadDrop.ActiveSpeakerID {
				sp = ps
				break
			}
		}
		if _, err := sp.SendCommand(ctx, "player.submit_clue", protocol.PlayerSubmitCluePayload{}); err != nil {
			t.Fatalf("submit_clue: %v", err)
		}
		cur = sp.State()
	}

	if _, err := tv.WaitForPhase(string(deaddrop.PhaseDebate), 5*time.Second); err != nil {
		t.Fatalf("wait debate: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_vote", nil); err != nil {
		t.Fatalf("hostPhone start_vote: %v", err)
	}
	if _, err := tv.WaitForPhase(string(deaddrop.PhaseVote), 5*time.Second); err != nil {
		t.Fatalf("wait vote: %v", err)
	}

	// Everyone votes for an innocent -> Mole escapes (+1) and enters Final Decode for bonus +1 (+2 total = TargetScore 2 -> game_over!).
	var innocentID string
	var opTargetIdx int
	for _, ps := range players {
		if ps.PlayerID() != mole.PlayerID() {
			if innocentID == "" {
				innocentID = ps.PlayerID()
			}
			if st := ps.State(); st != nil && st.DeadDrop != nil && st.DeadDrop.Self != nil && st.DeadDrop.Self.TargetIndex != nil {
				opTargetIdx = *st.DeadDrop.Self.TargetIndex
			}
		}
	}
	for _, ps := range players {
		pick := innocentID
		if ps.PlayerID() == innocentID {
			pick = mole.PlayerID()
		}
		if _, err := ps.SendCommand(ctx, "player.cast_vote", protocol.PlayerSuspectPayload{SuspectID: pick}); err != nil {
			t.Fatalf("cast_vote: %v", err)
		}
	}
	if _, err := hostPhone.SendCommand(ctx, "host.lock_vote", nil); err != nil {
		t.Fatalf("hostPhone lock_vote: %v", err)
	}
	if _, err := tv.WaitForPhase(string(deaddrop.PhaseMoleGuess), 5*time.Second); err != nil {
		t.Fatalf("wait deaddrop mole_guess after escape: %v", err)
	}
	if _, err := mole.SendCommand(ctx, "player.guess_word", protocol.PlayerGuessWordPayload{WordIndex: &opTargetIdx}); err != nil {
		t.Fatalf("escaped mole guess_word: %v", err)
	}
	if _, err := tv.WaitForPhase(string(deaddrop.PhaseGameOver), 5*time.Second); err != nil {
		t.Fatalf("wait deaddrop game_over: %v", err)
	}

	// =========================================================================
	// SEAMLESS SWITCH -> GAME 2: SECRET AI (ZERO RE-SCANNING!)
	// =========================================================================
	if _, err := hostPhone.SendCommand(ctx, "party.return_home", nil); err != nil {
		t.Fatalf("return_home: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameSecretAI}); err != nil {
		t.Fatalf("select_game secretai: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{SkipIntro: &skip}); err != nil {
		t.Fatalf("secretai set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("secretai start_game: %v", err)
	}

	if _, err := tv.WaitForPhase(string(secretai.PhaseBootSequence), 5*time.Second); err != nil {
		t.Fatalf("wait secretai boot_sequence: %v", err)
	}
	for _, ps := range players {
		if _, err := ps.SendCommand(ctx, "player.ready_boot", nil); err != nil {
			t.Fatalf("ready_boot: %v", err)
		}
	}

	// Play Secret AI cycles until game_over (all 5 players approve everything so game concludes rapidly).
	for step := 0; step < 60; step++ {
		stNow := tv.State()
		if stNow.SecretAI.Phase == secretai.PhaseGameOver {
			break
		}
		switch stNow.SecretAI.Phase {
		case secretai.PhaseNomination:
			admin := findSession(players, stNow.SecretAI.AdminID)
			elig := admin.State().SecretAI.Self.EligibleTargets
			if len(elig) == 0 {
				time.Sleep(15 * time.Millisecond)
				continue
			}
			if _, err := admin.SendCommand(ctx, "player.nominate", protocol.PlayerTargetPayload{TargetID: elig[0]}); err != nil {
				t.Fatalf("nominate: %v", err)
			}
		case secretai.PhaseVoting:
			for _, ps := range players {
				if ps.State().SecretAI.Self.CanVote {
					_, _ = ps.SendCommand(ctx, "player.vote", protocol.PlayerVotePayload{Approve: true})
				}
			}
		case secretai.PhaseAdminSession:
			admin := findSession(players, stNow.SecretAI.AdminID)
			if _, err := admin.SendCommand(ctx, "player.admin_discard", protocol.PlayerCardIndexPayload{CardIndex: 0}); err != nil {
				t.Fatalf("admin_discard: %v", err)
			}
		case secretai.PhaseArchitectSession:
			arch := findSession(players, stNow.SecretAI.ArchitectCandidateID)
			if _, err := arch.SendCommand(ctx, "player.architect_enact", protocol.PlayerCardIndexPayload{CardIndex: 0}); err != nil {
				t.Fatalf("architect_enact: %v", err)
			}
		case secretai.PhasePowerCodeReview:
			admin := findSession(players, stNow.SecretAI.AdminID)
			_, _ = admin.SendCommand(ctx, "player.ack_code_review", nil)
		case secretai.PhasePowerUnplug:
			admin := findSession(players, stNow.SecretAI.AdminID)
			elig := admin.State().SecretAI.Self.EligibleTargets
			_, _ = admin.SendCommand(ctx, "player.unplug", protocol.PlayerTargetPayload{TargetID: elig[0]})
		default:
			time.Sleep(20 * time.Millisecond)
		}
		time.Sleep(15 * time.Millisecond)
	}

	if tv.State().SecretAI.Phase != secretai.PhaseGameOver {
		t.Fatalf("expected Secret AI game_over, still in %s", tv.State().SecretAI.Phase)
	}

	// Verify Hall of Fame recorded BOTH Dead Drop and Secret AI matches!
	lb := st.Leaderboard()
	if lb.TotalMatches != 2 {
		t.Fatalf("expected 2 matches in Hall of Fame, got %d (opTarget=%s)", lb.TotalMatches, opTarget)
	}
	if len(lb.ByGame[games.GameDeadDrop]) != 5 || len(lb.ByGame[games.GameSecretAI]) != 5 {
		t.Fatalf("expected both games in Hall of Fame ByGame, got %+v", lb.ByGame)
	}
}

func findSession(sessions []*Session, id string) *Session {
	for _, s := range sessions {
		if s.PlayerID() == id {
			return s
		}
	}
	return nil
}

// TestZeroKeyboardPhoneHostSpectrumE2E verifies a full 4-player Spectrum Dial
// match launched and controlled 100% from Player 1's Phone Host Remote,
// including strict zero-secret-leakage checks, live dial tuning, rival Left/Right
// betting, and persistent Hall of Fame recording.
func TestZeroKeyboardPhoneHostSpectrumE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameSpectrum}); err != nil {
		t.Fatalf("select_game spectrum: %v", err)
	}
	skip := true
	target4 := 4 // 1 bullseye or 2 turns to finish quickly
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro:   &skip,
		TargetScore: &target4,
	}); err != nil {
		t.Fatalf("spectrum set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.balance_teams", nil); err != nil {
		t.Fatalf("balance_teams: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game spectrum: %v", err)
	}

	for turn := 0; turn < 12; turn++ {
		stTV, err := tv.WaitForPhase(string(spectrum.PhasePsychicClue), 5*time.Second)
		if err != nil {
			t.Fatalf("wait psychic_clue: %v", err)
		}
		if stTV.Spectrum.Phase == spectrum.PhaseGameOver {
			break
		}
		// ZERO SECRET LEAKAGE: TV must NEVER see TargetPos before reveal!
		if stTV.Spectrum.TargetPos != nil {
			t.Fatal("TV leaked Spectrum TargetPos during psychic_clue!")
		}

		var psychic, teammate, rival *Session
		var secretTarget float64
		for _, ps := range players {
			pst, err := ps.WaitForPhase(string(spectrum.PhasePsychicClue), 5*time.Second)
			if err != nil {
				t.Fatalf("player wait psychic_clue: %v", err)
			}
			if pst.Spectrum.Self.IsPsychic {
				psychic = ps
				if pst.Spectrum.Self.TargetPos == nil {
					t.Fatal("Broadcaster did not receive TargetPos!")
				}
				secretTarget = *pst.Spectrum.Self.TargetPos
			} else {
				// ZERO SECRET LEAKAGE: Non-Broadcasters (even Host Phone!) must NEVER see TargetPos!
				if pst.Spectrum.Self.TargetPos != nil || pst.Spectrum.TargetPos != nil {
					t.Fatalf("non-Broadcaster %s leaked TargetPos!", ps.PlayerID())
				}
				if pst.Spectrum.Self.Team == pst.Spectrum.ActiveTeam {
					teammate = ps
				} else {
					rival = ps
				}
			}
		}

		if _, err := psychic.SendCommand(ctx, "player.submit_clue", protocol.PlayerSubmitCluePayload{Word: "Espresso"}); err != nil {
			t.Fatalf("submit_clue: %v", err)
		}
		if _, err := tv.WaitForPhase(string(spectrum.PhaseDialTurn), 5*time.Second); err != nil {
			t.Fatalf("wait dial_turn: %v", err)
		}
		// Tune right onto the bullseye!
		if _, err := teammate.SendCommand(ctx, "player.set_dial", protocol.PlayerSetDialPayload{Pos: secretTarget}); err != nil {
			t.Fatalf("set_dial: %v", err)
		}
		if _, err := teammate.SendCommand(ctx, "player.lock_dial", nil); err != nil {
			t.Fatalf("lock_dial: %v", err)
		}
		if _, err := tv.WaitForPhase(string(spectrum.PhaseRivalBet), 5*time.Second); err != nil {
			t.Fatalf("wait rival_bet: %v", err)
		}
		if _, err := rival.SendCommand(ctx, "player.bet_side", protocol.PlayerBetSidePayload{Side: spectrum.BetLeft}); err != nil {
			t.Fatalf("bet_side: %v", err)
		}
		after, err := tv.WaitForPhase(string(spectrum.PhaseRoundReveal), 5*time.Second)
		if err != nil {
			t.Fatalf("wait round_reveal: %v", err)
		}
		if after.Spectrum.TargetPos == nil {
			t.Fatal("expected TargetPos revealed in round_reveal/game_over")
		}
		if after.Spectrum.Phase == spectrum.PhaseGameOver {
			break
		}
		if _, err := hostPhone.SendCommand(ctx, "host.next_round", nil); err != nil {
			t.Fatalf("next_round: %v", err)
		}
	}

	if tv.State().Spectrum.Phase != spectrum.PhaseGameOver {
		t.Fatalf("expected Spectrum Dial game_over, got %s", tv.State().Spectrum.Phase)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameSpectrum]) != 4 {
		t.Fatalf("expected Spectrum Dial match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestZeroKeyboardPhoneHostCipherGridE2E verifies a full 4-player Cipher Grid
// match launched and controlled 100% from Player 1's Phone Host Remote,
// enforcing strict zero-secret-leakage (TV & Field Agents NEVER see key_colors),
// live tile marking, reveal resolution, and Hall of Fame recording.
func TestZeroKeyboardPhoneHostCipherGridE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameCipherGrid}); err != nil {
		t.Fatalf("select_game ciphergrid: %v", err)
	}
	skip := true
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{SkipIntro: &skip}); err != nil {
		t.Fatalf("ciphergrid set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.balance_teams", nil); err != nil {
		t.Fatalf("balance_teams: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game ciphergrid: %v", err)
	}

	stTV, err := tv.WaitForPhase(string(ciphergrid.PhaseClueTurn), 5*time.Second)
	if err != nil {
		t.Fatalf("wait clue_turn: %v", err)
	}
	// ZERO SECRET LEAKAGE: TV must NEVER see unrevealed tile colors!
	for _, tile := range stTV.CipherGrid.Tiles {
		if tile.Color != ciphergrid.ColorHidden {
			t.Fatalf("TV leaked unrevealed tile color %s!", tile.Color)
		}
	}

	var activeHandler, activeAgent *Session
	var keyColors []ciphergrid.TileColor
	for _, ps := range players {
		pst, err := ps.WaitForPhase(string(ciphergrid.PhaseClueTurn), 5*time.Second)
		if err != nil {
			t.Fatalf("player wait clue_turn: %v", err)
		}
		if pst.CipherGrid.Self.Role == ciphergrid.RoleHandler {
			if len(pst.CipherGrid.Self.KeyColors) != ciphergrid.BoardSize {
				t.Fatalf("Handler missing 25 key_colors")
			}
			if pst.CipherGrid.Self.Team == pst.CipherGrid.ActiveTeam {
				activeHandler = ps
				keyColors = pst.CipherGrid.Self.KeyColors
			}
		} else {
			if len(pst.CipherGrid.Self.KeyColors) != 0 {
				t.Fatalf("Field Agent %s leaked key_colors!", ps.PlayerID())
			}
			if pst.CipherGrid.Self.Team == pst.CipherGrid.ActiveTeam {
				activeAgent = ps
			}
		}
	}

	// Handler transmits Unlimited (-1) clue so active team can sweep all 9 own agents!
	if _, err := activeHandler.SendCommand(ctx, "player.cipher_clue", protocol.PlayerCipherCluePayload{
		Word:  "SYNERGY",
		Count: ciphergrid.UnlimitedCount,
	}); err != nil {
		t.Fatalf("cipher_clue: %v", err)
	}
	if _, err := tv.WaitForPhase(string(ciphergrid.PhaseGuessTurn), 5*time.Second); err != nil {
		t.Fatalf("wait guess_turn: %v", err)
	}

	ownColor := ciphergrid.ColorCrimson
	if stTV.CipherGrid.ActiveTeam == ciphergrid.TeamCobalt {
		ownColor = ciphergrid.ColorCobalt
	}
	for idx, col := range keyColors {
		if col == ownColor {
			if _, err := activeAgent.SendCommand(ctx, "player.mark_tile", protocol.PlayerTileIndexPayload{TileIndex: idx}); err != nil {
				t.Fatalf("mark_tile %d: %v", idx, err)
			}
			if _, err := activeAgent.SendCommand(ctx, "player.reveal_tile", protocol.PlayerTileIndexPayload{TileIndex: idx}); err != nil {
				t.Fatalf("reveal_tile %d: %v", idx, err)
			}
		}
	}

	if _, err := tv.WaitForPhase(string(ciphergrid.PhaseGameOver), 5*time.Second); err != nil {
		t.Fatalf("wait game_over: %v", err)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameCipherGrid]) != 4 {
		t.Fatalf("expected Cipher Grid match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestZeroKeyboardPhoneHostWiretapE2E verifies a full 4-player Wiretap match
// launched & controlled 100% from Player 1's Phone Host Remote, proving strict
// zero-secret-leakage (TV NEVER sees keywords or codes; rivals NEVER see each
// other's keywords; non-Encryptors NEVER see active codes), Round 1 no-intercept,
// Round 2+ intercepts, dossier accumulation, and Hall of Fame persistence.
func TestZeroKeyboardPhoneHostWiretapE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameWiretap}); err != nil {
		t.Fatalf("select_game wiretap: %v", err)
	}
	skip := true
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{SkipIntro: &skip}); err != nil {
		t.Fatalf("wiretap set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.balance_teams", nil); err != nil {
		t.Fatalf("balance_teams: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game wiretap: %v", err)
	}

	// Play 3 rounds: Amber intercepts Emerald in Rounds 2 & 3 -> Amber wins with 2 Intercepts!
	for round := 1; round <= 3; round++ {
		stTV, err := tv.WaitForPhase(string(wiretap.PhaseEncrypt), 5*time.Second)
		if err != nil {
			t.Fatalf("r%d wait encrypt: %v", round, err)
		}
		if len(stTV.Wiretap.Amber.Keywords) != 0 || len(stTV.Wiretap.Emerald.Keywords) != 0 {
			t.Fatal("TV leaked secret Wiretap keywords!")
		}
		if len(stTV.Wiretap.AmberTx.Code) != 0 || len(stTV.Wiretap.EmeraldTx.Code) != 0 {
			t.Fatal("TV leaked secret 3-digit codes!")
		}

		var amEnc, amDec, emEnc, emDec *Session
		var amCode, emCode []int
		for _, ps := range players {
			pst, err := ps.WaitForPhase(string(wiretap.PhaseEncrypt), 5*time.Second)
			if err != nil {
				t.Fatalf("r%d player wait encrypt: %v", round, err)
			}
			self := pst.Wiretap.Self
			if self.IsEncryptor {
				if len(self.SecretCode) != 3 {
					t.Fatalf("Encryptor %s missing SecretCode", ps.PlayerID())
				}
				if self.Team == wiretap.TeamAmber {
					amEnc = ps
					amCode = self.SecretCode
				} else {
					emEnc = ps
					emCode = self.SecretCode
				}
			} else {
				if len(self.SecretCode) != 0 {
					t.Fatalf("non-Encryptor %s leaked SecretCode!", ps.PlayerID())
				}
				if self.Team == wiretap.TeamAmber {
					amDec = ps
				} else {
					emDec = ps
				}
			}
		}

		if _, err := amEnc.SendCommand(ctx, "player.wiretap_clues", protocol.PlayerWiretapCluesPayload{Clues: []string{"sigA", "sigB", "sigC"}}); err != nil {
			t.Fatalf("r%d amber clues: %v", round, err)
		}
		if _, err := emEnc.SendCommand(ctx, "player.wiretap_clues", protocol.PlayerWiretapCluesPayload{Clues: []string{"sigX", "sigY", "sigZ"}}); err != nil {
			t.Fatalf("r%d emerald clues: %v", round, err)
		}
		if _, err := tv.WaitForPhase(string(wiretap.PhaseDecode), 5*time.Second); err != nil {
			t.Fatalf("r%d wait decode: %v", round, err)
		}

		if _, err := amDec.SendCommand(ctx, "player.wiretap_code", protocol.PlayerWiretapCodePayload{TargetTeam: wiretap.TeamAmber, Code: amCode}); err != nil {
			t.Fatalf("r%d amber decode: %v", round, err)
		}
		if _, err := emDec.SendCommand(ctx, "player.wiretap_code", protocol.PlayerWiretapCodePayload{TargetTeam: wiretap.TeamEmerald, Code: emCode}); err != nil {
			t.Fatalf("r%d emerald decode: %v", round, err)
		}
		if round >= 2 {
			// Amber intercepts Emerald accurately; Emerald misses!
			if _, err := amDec.SendCommand(ctx, "player.wiretap_code", protocol.PlayerWiretapCodePayload{TargetTeam: wiretap.TeamEmerald, Code: emCode}); err != nil {
				t.Fatalf("r%d amber intercept: %v", round, err)
			}
			wrong := []int{amCode[1], amCode[0], amCode[2]}
			if _, err := emDec.SendCommand(ctx, "player.wiretap_code", protocol.PlayerWiretapCodePayload{TargetTeam: wiretap.TeamAmber, Code: wrong}); err != nil {
				t.Fatalf("r%d emerald intercept: %v", round, err)
			}
		}

		if round < 3 {
			if _, err := tv.WaitForPhase(string(wiretap.PhaseRoundReveal), 5*time.Second); err != nil {
				t.Fatalf("r%d wait round_reveal: %v", round, err)
			}
			if _, err := hostPhone.SendCommand(ctx, "host.next_round", nil); err != nil {
				t.Fatalf("r%d next_round: %v", round, err)
			}
		}
	}

	after, err := tv.WaitForPhase(string(wiretap.PhaseGameOver), 5*time.Second)
	if err != nil {
		t.Fatalf("wait game_over: %v", err)
	}
	if after.Wiretap.WinnerTeam != wiretap.TeamAmber || len(after.Wiretap.Amber.Keywords) != 4 {
		t.Fatalf("expected Amber win with revealed keywords, got %+v", after.Wiretap)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameWiretap]) != 4 {
		t.Fatalf("expected Wiretap match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestZeroKeyboardPhoneHostRowSixE2E verifies a full 4-player Row Six (Take 5)
// match launched & controlled 100% from Player 1's Phone Host Remote, proving
// strict zero-secret-leakage (TV NEVER sees hands or hidden pending picks),
// simultaneous 10-turn play, low-card choose_row resolution, and Hall of Fame persistence.
func TestZeroKeyboardPhoneHostRowSixE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameRowSix}); err != nil {
		t.Fatalf("select_game rowsix: %v", err)
	}
	skip := true
	blitz := 0 // 1-Hand Blitz (10 turns -> game_over)
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro:   &skip,
		TargetBolts: &blitz,
	}); err != nil {
		t.Fatalf("rowsix set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game rowsix: %v", err)
	}

	for turn := 1; turn <= rowsix.HandSize; turn++ {
		stTV, err := tv.WaitForPhase(string(rowsix.PhasePickCard), 5*time.Second)
		if err != nil {
			t.Fatalf("turn %d wait pick_card: %v", turn, err)
		}
		if stTV.RowSix.Self != nil || len(stTV.RowSix.ResolvingQueue) != 0 {
			t.Fatal("TV leaked private hands or pending picks!")
		}

		for _, ps := range players {
			pst, err := ps.WaitForPhase(string(rowsix.PhasePickCard), 5*time.Second)
			if err != nil {
				t.Fatalf("turn %d %s wait pick_card: %v", turn, ps.PlayerID(), err)
			}
			card := pst.RowSix.Self.Hand[0].Number
			if _, err := ps.SendCommand(ctx, "player.play_card", protocol.PlayerPlayCardPayload{CardNumber: card}); err != nil {
				t.Fatalf("turn %d %s play_card %d: %v", turn, ps.PlayerID(), card, err)
			}
		}

		// Handle any low-card choose_row interruptions cleanly!
		for {
			time.Sleep(15 * time.Millisecond)
			cur := tv.State().RowSix
			if cur.Phase == rowsix.PhaseChooseRow {
				chooser := findSession(players, cur.ChooserID)
				if _, err := chooser.SendCommand(ctx, "player.choose_row", protocol.PlayerChooseRowPayload{RowIndex: 0}); err != nil {
					t.Fatalf("turn %d choose_row: %v", turn, err)
				}
				continue
			}
			if cur.Phase == rowsix.PhaseGameOver || (cur.Phase == rowsix.PhasePickCard && cur.TurnNumber > turn) {
				break
			}
		}
	}

	if _, err := tv.WaitForPhase(string(rowsix.PhaseGameOver), 5*time.Second); err != nil {
		t.Fatalf("wait rowsix game_over: %v", err)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameRowSix]) != 4 {
		t.Fatalf("expected Row Six match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestZeroKeyboardPhoneHostXLineE2E verifies a full 3-player X-Line (Take a Number)
// match launched & controlled 100% from Player 1's Phone Host Remote, proving
// zero secret leakage, variable 3/4/5 rows, personal X-Line feeding, round-end
// on empty hand, and persistent Hall of Fame recording.
func TestZeroKeyboardPhoneHostXLineE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameXLine}); err != nil {
		t.Fatalf("select_game xline: %v", err)
	}
	skip := true
	oneRound := 1
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro:   &skip,
		TotalRounds: &oneRound,
	}); err != nil {
		t.Fatalf("xline set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game xline: %v", err)
	}

	for step := 0; step < 120; step++ {
		stTV := tv.State().XLine
		if stTV.Phase == xline.PhaseGameOver {
			break
		}
		switch stTV.Phase {
		case xline.PhasePickCard:
			if stTV.Self != nil || len(stTV.ResolvingQueue) != 0 {
				t.Fatal("TV leaked private hands or pending picks!")
			}
			for _, ps := range players {
				pst := ps.State().XLine
				if pst.Self.MyPickedCard == nil && len(pst.Self.Hand) > 0 {
					// Play highest card so someone cleanly empties their hand quickly!
					card := pst.Self.Hand[len(pst.Self.Hand)-1].Number
					if _, err := ps.SendCommand(ctx, "player.play_card", protocol.PlayerPlayCardPayload{CardNumber: card}); err != nil {
						t.Fatalf("play_card: %v", err)
					}
				}
			}
		case xline.PhaseChooseRow:
			chooser := findSession(players, stTV.PromptPlayerID)
			if _, err := chooser.SendCommand(ctx, "player.choose_row", protocol.PlayerChooseRowPayload{RowIndex: 0}); err != nil {
				t.Fatalf("choose_row: %v", err)
			}
		case xline.PhaseFeedXRow:
			feeder := findSession(players, stTV.PromptPlayerID)
			card := feeder.State().XLine.Self.Hand[0].Number
			if _, err := feeder.SendCommand(ctx, "player.feed_xrow", protocol.PlayerPlayCardPayload{CardNumber: card}); err != nil {
				t.Fatalf("feed_xrow: %v", err)
			}
		}
		time.Sleep(15 * time.Millisecond)
	}

	if _, err := tv.WaitForPhase(string(xline.PhaseGameOver), 5*time.Second); err != nil {
		t.Fatalf("wait xline game_over: %v", err)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameXLine]) != 3 {
		t.Fatalf("expected X-Line match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestZeroKeyboardPhoneHostCancelHeartsE2E verifies a full 4-player Cancellation
// Hearts match launched & controlled 100% from Player 1's Phone Host Remote,
// proving zero secret leakage, 3-card passing, legal trick play across all 13
// tricks, trick advancement via host.next_round, and persistent Hall of Fame recording.
func TestZeroKeyboardPhoneHostCancelHeartsE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameCancelHearts}); err != nil {
		t.Fatalf("select_game cancelhearts: %v", err)
	}
	skip := true
	blitz := 0 // 1-Hand Blitz (13 tricks -> game_over)
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro:   &skip,
		TargetScore: &blitz,
	}); err != nil {
		t.Fatalf("cancelhearts set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game cancelhearts: %v", err)
	}

	// Phase 1: 3-card pass
	stPass, err := tv.WaitForPhase(string(cancelhearts.PhasePass), 5*time.Second)
	if err != nil {
		t.Fatalf("wait pass: %v", err)
	}
	if stPass.CancelHearts.Self != nil {
		t.Fatal("TV leaked Self view in Cancellation Hearts!")
	}
	for _, ps := range players {
		pst, err := ps.WaitForPhase(string(cancelhearts.PhasePass), 5*time.Second)
		if err != nil {
			t.Fatalf("%s wait pass: %v", ps.PlayerID(), err)
		}
		hand := pst.CancelHearts.Self.Hand
		ids := []int{hand[0].ID, hand[1].ID, hand[2].ID}
		if _, err := ps.SendCommand(ctx, "player.pass_cards", protocol.PlayerPassCardsPayload{CardIDs: ids}); err != nil {
			t.Fatalf("%s pass_cards: %v", ps.PlayerID(), err)
		}
	}

	// Phase 2: Play all 13 tricks + advance each trick result via Host Phone Remote!
	for step := 0; step < 120; step++ {
		stTV := tv.State().CancelHearts
		if stTV.Phase == cancelhearts.PhaseGameOver {
			break
		}
		switch stTV.Phase {
		case cancelhearts.PhasePlayTrick:
			if stTV.Self != nil {
				t.Fatal("TV leaked private hands during trick play!")
			}
			active := findSession(players, stTV.ActivePlayerID)
			ast := active.State().CancelHearts
			if ast.Self == nil || !ast.Self.CanPlayCard || len(ast.Self.LegalCardIDs) == 0 {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			cardID := ast.Self.LegalCardIDs[0]
			if _, err := active.SendCommand(ctx, "player.play_card", protocol.PlayerPlayCardPayload{CardNumber: cardID}); err != nil {
				t.Fatalf("step %d %s play_card %d: %v", step, active.PlayerID(), cardID, err)
			}
		case cancelhearts.PhaseTrickResult:
			if _, err := hostPhone.SendCommand(ctx, "host.next_round", nil); err != nil {
				t.Fatalf("step %d host.next_round: %v", step, err)
			}
		}
		time.Sleep(10 * time.Millisecond)
	}

	if _, err := tv.WaitForPhase(string(cancelhearts.PhaseGameOver), 5*time.Second); err != nil {
		t.Fatalf("wait cancelhearts game_over: %v", err)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameCancelHearts]) != 4 {
		t.Fatalf("expected Cancellation Hearts match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestZeroKeyboardPhoneHostLastClueE2E verifies a full 4-player Last Clue Standing
// (Just One) 5-card Sprint launched & controlled 100% from Player 1's Phone Host
// Remote, proving strict zero-secret-leakage (TV & Guesser NEVER see the Mystery
// Word or zapped clues prematurely), collision zapping, review approval, Pass vs.
// Correct scoring, and Hall of Fame persistence.
func TestZeroKeyboardPhoneHostLastClueE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameLastClue}); err != nil {
		t.Fatalf("select_game lastclue: %v", err)
	}
	skip := true
	deck5 := 5
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro: &skip,
		DeckSize:  &deck5,
	}); err != nil {
		t.Fatalf("lastclue set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game lastclue: %v", err)
	}

	for card := 1; card <= 5; card++ {
		stTV, err := tv.WaitForPhase(string(lastclue.PhaseWriteClues), 5*time.Second)
		if err != nil {
			t.Fatalf("card %d wait write_clues: %v", card, err)
		}
		if stTV.LastClue.MysteryWord != "" {
			t.Fatal("TV leaked MysteryWord during write_clues!")
		}

		guesser := findSession(players, stTV.LastClue.GuesserID)
		gView, err := guesser.WaitForPhase(string(lastclue.PhaseWriteClues), 5*time.Second)
		if err != nil {
			t.Fatalf("card %d guesser wait write_clues: %v", card, err)
		}
		if gView.LastClue.Self.MysteryWord != "" {
			t.Fatalf("card %d active Guesser leaked MysteryWord %q!", card, gView.LastClue.Self.MysteryWord)
		}

		var secretWord string
		var givers []*Session
		for _, ps := range players {
			if ps.PlayerID() == guesser.PlayerID() {
				continue
			}
			givers = append(givers, ps)
			pv, err := ps.WaitForPhase(string(lastclue.PhaseWriteClues), 5*time.Second)
			if err != nil {
				t.Fatalf("card %d giver wait write_clues: %v", card, err)
			}
			if secretWord == "" {
				secretWord = pv.LastClue.Self.MysteryWord
			}
		}
		if secretWord == "" {
			t.Fatal("Clue-Givers missing MysteryWord!")
		}

		// Two givers intentionally collide on "ALPHA", third sends unique "BRAVO"!
		_, err = givers[0].SendCommand(ctx, "player.lc_submit_clues", protocol.PlayerLCCluesPayload{Clues: []string{"ALPHA"}})
		if err != nil {
			t.Fatalf("card %d giver0: %v", card, err)
		}
		_, err = givers[1].SendCommand(ctx, "player.lc_submit_clues", protocol.PlayerLCCluesPayload{Clues: []string{"alphas"}})
		if err != nil {
			t.Fatalf("card %d giver1: %v", card, err)
		}
		_, err = givers[2].SendCommand(ctx, "player.lc_submit_clues", protocol.PlayerLCCluesPayload{Clues: []string{"BRAVO"}})
		if err != nil {
			t.Fatalf("card %d giver2: %v", card, err)
		}

		stRev, err := tv.WaitForPhase(string(lastclue.PhaseReviewClues), 5*time.Second)
		if err != nil {
			t.Fatalf("card %d wait review_clues: %v", card, err)
		}
		if stRev.LastClue.ZappedCount != 2 || stRev.LastClue.SurvivingCount != 1 {
			t.Fatalf("card %d expected 2 zapped / 1 surviving, got %d/%d", card, stRev.LastClue.ZappedCount, stRev.LastClue.SurvivingCount)
		}
		for _, c := range stRev.LastClue.Clues {
			if c.Word != "" {
				t.Fatalf("TV leaked clue word %q during review_clues!", c.Word)
			}
		}

		if _, err := givers[0].SendCommand(ctx, "player.lc_approve_review", nil); err != nil {
			t.Fatalf("card %d approve_review: %v", card, err)
		}
		stGuess, err := tv.WaitForPhase(string(lastclue.PhaseGuess), 5*time.Second)
		if err != nil {
			t.Fatalf("card %d wait guess: %v", card, err)
		}
		for _, c := range stGuess.LastClue.Clues {
			if c.Zapped && c.Word != "" {
				t.Fatalf("TV leaked zapped clue %q during guess!", c.Word)
			}
		}

		// Cards 1..4 correct, Card 5 safe pass -> 4/5 = 80% Co-op Win!
		if card < 5 {
			_, err = guesser.SendCommand(ctx, "player.lc_guess", protocol.PlayerLCGuessPayload{Guess: secretWord})
		} else {
			_, err = guesser.SendCommand(ctx, "player.lc_guess", protocol.PlayerLCGuessPayload{Pass: true})
		}
		if err != nil {
			t.Fatalf("card %d guess: %v", card, err)
		}
		if _, err := tv.WaitForPhase(string(lastclue.PhaseRoundResult), 5*time.Second); err != nil {
			t.Fatalf("card %d wait round_result: %v", card, err)
		}
		if _, err := hostPhone.SendCommand(ctx, "host.next_round", nil); err != nil {
			t.Fatalf("card %d next_round: %v", card, err)
		}
	}

	fin, err := tv.WaitForPhase(string(lastclue.PhaseGameOver), 5*time.Second)
	if err != nil {
		t.Fatalf("wait lastclue game_over: %v", err)
	}
	if !fin.LastClue.CoopWon || fin.LastClue.Score != 4 {
		t.Fatalf("expected 4/5 Co-op Win, got score=%d won=%v", fin.LastClue.Score, fin.LastClue.CoopWon)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameLastClue]) != 4 {
		t.Fatalf("expected Last Clue Standing match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestZeroKeyboardPhoneHostMidnightSwapE2E verifies a full 5-player Midnight Swap
// match launched & controlled 100% from Player 1's Phone Host Remote, proving
// strict zero-secret-leakage, starting role peek, full sequential Night phase,
// Day Debate -> Vote -> Reveal with Night Swap Replay, and Hall of Fame persistence.
func TestZeroKeyboardPhoneHostMidnightSwapE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook", "Elena"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameMidnightSwap}); err != nil {
		t.Fatalf("select_game midnightswap: %v", err)
	}
	skip := true
	preset := midnightswap.PresetClassic
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro: &skip,
		MSPreset:  &preset,
	}); err != nil {
		t.Fatalf("midnightswap set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game midnightswap: %v", err)
	}

	// Phase 1: Deal Peek — TV must NOT leak roles!
	stPeek, err := tv.WaitForPhase(string(midnightswap.PhaseDealPeek), 5*time.Second)
	if err != nil {
		t.Fatalf("wait deal_peek: %v", err)
	}
	if len(stPeek.MidnightSwap.CenterCards) != 0 {
		t.Fatal("TV leaked CenterCards during deal_peek!")
	}
	for _, ps := range players {
		if _, err := ps.SendCommand(ctx, "player.ms_ready_night", nil); err != nil {
			t.Fatalf("%s ms_ready_night: %v", ps.PlayerID(), err)
		}
	}

	// Phase 2: Sequential Night — perform active roles or advance unassigned Center roles!
	for step := 0; step < 30; step++ {
		stTV := tv.State().MidnightSwap
		if stTV.Phase == midnightswap.PhaseDayDebate {
			break
		}
		if stTV.Phase == midnightswap.PhaseNight {
			acted := false
			for _, ps := range players {
				pst := ps.State().MidnightSwap
				if pst == nil || pst.Self == nil || !pst.Self.CanActNight {
					continue
				}
				acted = true
				var payload protocol.PlayerMSNightActionPayload
				switch stTV.ActiveNightRole {
				case midnightswap.RoleShadow:
					if pst.Self.IsLoneShadow {
						payload = protocol.PlayerMSNightActionPayload{Action: "peek_center", CenterIndices: []int{0}}
					} else {
						payload = protocol.PlayerMSNightActionPayload{Action: "ack"}
					}
				case midnightswap.RoleOracle:
					payload = protocol.PlayerMSNightActionPayload{Action: "peek_center", CenterIndices: []int{0, 2}}
				case midnightswap.RolePickpocket:
					other := players[(pst.Self.Seat+1)%len(players)].PlayerID()
					payload = protocol.PlayerMSNightActionPayload{Action: "swap_pickpocket", TargetIDs: []string{other}}
				case midnightswap.RoleTrickster:
					o1 := players[(pst.Self.Seat+1)%len(players)].PlayerID()
					o2 := players[(pst.Self.Seat+2)%len(players)].PlayerID()
					payload = protocol.PlayerMSNightActionPayload{Action: "swap_trickster", TargetIDs: []string{o1, o2}}
				case midnightswap.RoleSleepwalker:
					payload = protocol.PlayerMSNightActionPayload{Action: "swap_sleepwalker", CenterIndices: []int{1}}
				default:
					payload = protocol.PlayerMSNightActionPayload{Action: "ack"}
				}
				if _, err := ps.SendCommand(ctx, "player.ms_night_action", payload); err != nil {
					t.Fatalf("night action %s (%s): %v", ps.PlayerID(), stTV.ActiveNightRole, err)
				}
			}
			if !acted {
				// Role is in the 3 Center cards — Host advances cleanly in test!
				_, _ = hostPhone.SendCommand(ctx, "host.ms_advance_night", nil)
			}
		}
		time.Sleep(20 * time.Millisecond)
	}

	if _, err := tv.WaitForPhase(string(midnightswap.PhaseDayDebate), 5*time.Second); err != nil {
		t.Fatalf("wait day_debate: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_vote", nil); err != nil {
		t.Fatalf("host.start_vote: %v", err)
	}
	if _, err := tv.WaitForPhase(string(midnightswap.PhaseVote), 5*time.Second); err != nil {
		t.Fatalf("wait vote: %v", err)
	}

	// All 5 players cast elimination votes!
	for i, ps := range players {
		target := players[(i+1)%len(players)].PlayerID()
		if i >= 2 {
			target = players[1].PlayerID()
		}
		if _, err := ps.SendCommand(ctx, "player.ms_vote", protocol.PlayerTargetPayload{TargetID: target}); err != nil {
			t.Fatalf("%s ms_vote: %v", ps.PlayerID(), err)
		}
	}

	rev, err := tv.WaitForPhase(string(midnightswap.PhaseReveal), 5*time.Second)
	if err != nil {
		t.Fatalf("wait reveal: %v", err)
	}
	if len(rev.MidnightSwap.CenterCards) != 3 || rev.MidnightSwap.OutcomeTitle == "" {
		t.Fatalf("expected complete Reveal state, got %+v", rev.MidnightSwap)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameMidnightSwap]) != 5 {
		t.Fatalf("expected Midnight Swap match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestZeroKeyboardPhoneHostHighStakesE2E verifies a full 4-player 5-round High Stakes
// (Wits & Wagers) match launched & controlled 100% from Player 1's Phone Host Remote,
// proving strict zero-secret-leakage (Answer & Factoid never leak before reveal),
// live Casino Payout Mat betting with risked bankroll chips, and Hall of Fame persistence.
func TestZeroKeyboardPhoneHostHighStakesE2E(t *testing.T) {
	srv, st := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	names := []string{"David", "Brennan", "Maya", "Rook"}
	players := make([]*Session, len(names))
	for i, name := range names {
		ps, err := Dial(ctx, name, SessionDialOptions{
			Server:     srv.URL,
			Code:       created.RoomCode,
			Role:       protocol.ViewerPlayer,
			PlayerName: name,
		})
		if err != nil {
			t.Fatalf("Dial %s: %v", name, err)
		}
		defer ps.Close()
		players[i] = ps
	}
	hostPhone := players[0]

	if _, err := hostPhone.SendCommand(ctx, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameHighStakes}); err != nil {
		t.Fatalf("select_game highstakes: %v", err)
	}
	skip := true
	rounds := 5
	noTimer := 0
	if _, err := hostPhone.SendCommand(ctx, "host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro:       &skip,
		TotalRounds:     &rounds,
		HSGuessTimerSec: &noTimer,
		HSWagerTimerSec: &noTimer,
	}); err != nil {
		t.Fatalf("highstakes set_options: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "host.start_game", nil); err != nil {
		t.Fatalf("start_game highstakes: %v", err)
	}

	guesses := []int{50, 150, 500, 1800}
	for r := 1; r <= rounds; r++ {
		stGuess, err := tv.WaitForPhase(string(highstakes.PhaseGuess), 5*time.Second)
		if err != nil {
			t.Fatalf("round %d wait guess: %v", r, err)
		}
		if stGuess.HighStakes.Question.Answer != nil || stGuess.HighStakes.Question.Factoid != "" {
			t.Fatalf("LEAK: TV saw answer or factoid during guess phase!")
		}

		for i, ps := range players {
			if _, err := ps.SendCommand(ctx, "player.hs_submit_guess", protocol.PlayerHSGuessPayload{Value: guesses[i]}); err != nil {
				t.Fatalf("round %d %s hs_submit_guess: %v", r, ps.PlayerID(), err)
			}
		}

		stWager, err := tv.WaitForPhase(string(highstakes.PhaseWager), 5*time.Second)
		if err != nil {
			t.Fatalf("round %d wait wager: %v", r, err)
		}
		if stWager.HighStakes.Question.Answer != nil || stWager.HighStakes.Question.Factoid != "" {
			t.Fatalf("LEAK: TV saw answer or factoid during wager phase!")
		}
		if len(stWager.HighStakes.Mat) != 5 {
			t.Fatalf("round %d expected 5 mat slots (ALL HIGH + 4 unique), got %d", r, len(stWager.HighStakes.Mat))
		}

		for i, ps := range players {
			pst, err := ps.WaitForPhase(string(highstakes.PhaseWager), 5*time.Second)
			if err != nil {
				t.Fatalf("round %d %s wait wager: %v", r, ps.PlayerID(), err)
			}
			extra := 0
			if pst.HighStakes.Self.Bankroll > 0 {
				extra = pst.HighStakes.Self.Bankroll / 2
			}
			slot0 := i % len(stWager.HighStakes.Mat)
			slot1 := (i + 1) % len(stWager.HighStakes.Mat)
			if _, err := ps.SendCommand(ctx, "player.hs_place_bet", protocol.PlayerHSBetPayload{BetIndex: 0, SlotIndex: slot0, ExtraChips: extra}); err != nil {
				t.Fatalf("round %d %s bet 0: %v", r, ps.PlayerID(), err)
			}
			if _, err := ps.SendCommand(ctx, "player.hs_place_bet", protocol.PlayerHSBetPayload{BetIndex: 1, SlotIndex: slot1, ExtraChips: 0}); err != nil {
				t.Fatalf("round %d %s bet 1: %v", r, ps.PlayerID(), err)
			}
			if _, err := ps.SendCommand(ctx, "player.hs_lock_bets", nil); err != nil {
				t.Fatalf("round %d %s lock_bets: %v", r, ps.PlayerID(), err)
			}
		}

		stRes, err := tv.WaitForPhase(string(highstakes.PhaseRoundResult), 5*time.Second)
		if err != nil {
			t.Fatalf("round %d wait round_result: %v", r, err)
		}
		if stRes.HighStakes.Question.Answer == nil || stRes.HighStakes.WinningSlotIndex == nil {
			t.Fatalf("round %d expected answer & winning slot revealed", r)
		}
		if _, err := hostPhone.SendCommand(ctx, "host.next_round", nil); err != nil {
			t.Fatalf("round %d next_round: %v", r, err)
		}
	}

	if _, err := tv.WaitForPhase(string(highstakes.PhaseGameOver), 5*time.Second); err != nil {
		t.Fatalf("wait highstakes game_over: %v", err)
	}
	lb := st.Leaderboard()
	if lb.TotalMatches != 1 || len(lb.ByGame[games.GameHighStakes]) != 4 {
		t.Fatalf("expected High Stakes match recorded in Hall of Fame, got %+v", lb)
	}
}

// TestSettingsAndGuestWiFiQRE2E verifies configuring Guest Wi-Fi QR credentials
// 100% from the Host Phone Remote, strict password redaction for non-host players,
// live SVG QR generation at /api/wifi/qr.svg, and TV overlay switching.
func TestSettingsAndGuestWiFiQRE2E(t *testing.T) {
	srv, _ := startPartyBoxServer(t)
	created := createRoomHTTP(t, srv.URL)
	ctx := context.Background()

	tv, err := Dial(ctx, "tv", SessionDialOptions{
		Server:    srv.URL,
		Code:      created.RoomCode,
		Role:      protocol.ViewerTV,
		HostToken: created.HostToken,
	})
	if err != nil {
		t.Fatalf("Dial TV: %v", err)
	}
	defer tv.Close()

	hostPhone, err := Dial(ctx, "David", SessionDialOptions{
		Server:     srv.URL,
		Code:       created.RoomCode,
		Role:       protocol.ViewerPlayer,
		PlayerName: "David",
	})
	if err != nil {
		t.Fatalf("Dial Host: %v", err)
	}
	defer hostPhone.Close()

	guestPhone, err := Dial(ctx, "Maya", SessionDialOptions{
		Server:     srv.URL,
		Code:       created.RoomCode,
		Role:       protocol.ViewerPlayer,
		PlayerName: "Maya",
	})
	if err != nil {
		t.Fatalf("Dial Guest: %v", err)
	}
	defer guestPhone.Close()

	// Non-host player must NOT be allowed to update console settings!
	if _, err := guestPhone.SendCommand(ctx, "party.update_settings", protocol.PartyUpdateSettingsPayload{
		WiFi: settings.WiFiConfig{Enabled: true, SSID: "Hacked", Password: "nope", Security: "WPA"},
	}); err == nil {
		t.Fatal("expected non-host player to be denied party.update_settings")
	}

	// Host phone configures Guest Wi-Fi QR
	if _, err := hostPhone.SendCommand(ctx, "party.update_settings", protocol.PartyUpdateSettingsPayload{
		WiFi: settings.WiFiConfig{
			Enabled:  true,
			SSID:     "LivingRoom-5G",
			Password: "game-night-pass",
			Security: "WPA",
			Hidden:   false,
		},
	}); err != nil {
		t.Fatalf("host party.update_settings: %v", err)
	}
	if _, err := hostPhone.SendCommand(ctx, "party.set_tv_overlay", protocol.PartySetTVOverlayPayload{
		Overlay: "wifi",
	}); err != nil {
		t.Fatalf("host set_tv_overlay wifi: %v", err)
	}

	// Wait briefly for state fanout
	time.Sleep(80 * time.Millisecond)

	tvState := tv.State()
	if tvState.TVOverlay != "wifi" || tvState.Settings == nil || !tvState.Settings.WiFiConfigured || tvState.Settings.WiFi.SSID != "LivingRoom-5G" {
		t.Fatalf("unexpected TV settings state: overlay=%q settings=%+v", tvState.TVOverlay, tvState.Settings)
	}
	hostState := hostPhone.State()
	if hostState.Settings == nil || hostState.Settings.WiFi.Password != "game-night-pass" {
		t.Fatalf("expected Host Remote to see editable password, got %+v", hostState.Settings)
	}
	guestState := guestPhone.State()
	if guestState.Settings == nil || !guestState.Settings.WiFiConfigured || guestState.Settings.WiFi.SSID != "LivingRoom-5G" {
		t.Fatalf("expected guest phone to see Wi-Fi SSID & configured status, got %+v", guestState.Settings)
	}
	if guestState.Settings.WiFi.Password != "" {
		t.Fatalf("SECURITY LEAK: non-host phone received raw Wi-Fi password!")
	}

	// Verify /api/wifi/qr.svg serves a valid local SVG QR code
	resp, err := http.Get(srv.URL + "/api/wifi/qr.svg")
	if err != nil {
		t.Fatalf("GET /api/wifi/qr.svg: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/wifi/qr.svg status=%d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.HasPrefix(string(body), "<svg ") {
		t.Fatalf("expected SVG QR response, got %q", string(body)[:min(40, len(body))])
	}
}
