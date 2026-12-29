package room

import (
	"context"
	"encoding/json"
	"log/slog"
	mrand "math/rand"
	"testing"
	"time"

	"partybox/server/internal/games"
	"partybox/server/internal/protocol"
)

func TestBriefingControlsAndIntroLifecycle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Construct a synchronous Room (no actor goroutine) to test briefing command
	// handling deterministically without websocket sockets or races.
	rm := &Room{
		Code:           "TEST",
		HostToken:      "tok",
		log:            slog.Default(),
		ctx:            ctx,
		cancel:         cancel,
		rng:            mrand.New(mrand.NewSource(42)),
		focusedGameID:  games.GameDeadDrop,
		filter:         "all",
		tvOverlay:      "none",
		leaderboardTab: "overall",
		audioVolume:    75,
		clients:        make(map[uint64]*clientConn),
		lastActive:     time.Now(),
	}

	tv := &clientConn{id: 1, role: protocol.ViewerTV, out: make(chan []byte, 128)}
	hostPhone := &clientConn{id: 2, role: protocol.ViewerPlayer, out: make(chan []byte, 128)}
	guestPhone := &clientConn{id: 3, role: protocol.ViewerPlayer, out: make(chan []byte, 128)}
	rm.clients[tv.id] = tv
	rm.clients[hostPhone.id] = hostPhone
	rm.clients[guestPhone.id] = guestPhone

	sendCmd := func(c *clientConn, wireType string, payload any) {
		var raw json.RawMessage
		if payload != nil {
			b, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("marshal %s: %v", wireType, err)
			}
			raw = b
		}
		rm.handleCommand(c, protocol.ClientEnvelope{ID: wireType, Type: wireType, Payload: raw})
		// Drain outbound channels so buffers never fill.
		for _, cl := range rm.clients {
			for len(cl.out) > 0 {
				<-cl.out
			}
		}
	}

	// Join 5 players (first becomes Party Host Remote).
	names := []string{"Alice", "Bob", "Cara", "Dan", "Eve"}
	for i, name := range names {
		conn := &clientConn{id: uint64(10 + i), role: protocol.ViewerPlayer, out: make(chan []byte, 128)}
		if i == 0 {
			conn = hostPhone
		} else if i == 1 {
			conn = guestPhone
		}
		rm.clients[conn.id] = conn
		sendCmd(conn, "player.join", protocol.PlayerJoinPayload{Name: name})
	}

	// Non-host guest cannot open or control the TV briefing.
	sendCmd(guestPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "open", GameID: games.GameSecretAI})
	if rm.briefing != nil {
		t.Fatal("expected guest phone briefing open to be rejected")
	}

	// Host Phone opens Secret AI briefing from Home screen.
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "open", GameID: games.GameSecretAI})
	if rm.tvOverlay != "briefing" || rm.briefing == nil || !rm.briefing.Playing || rm.briefing.GameID != games.GameSecretAI {
		t.Fatalf("expected active playing Secret AI briefing overlay, got overlay=%q briefing=%+v", rm.tvOverlay, rm.briefing)
	}
	seq1 := rm.briefing.CommandSeq

	// Host Phone pauses and seeks to Admin Powers chapter (182s).
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "pause"})
	if rm.briefing.Playing {
		t.Fatal("expected briefing to pause")
	}
	pos := 182.0
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "seek", PositionSec: &pos})
	if rm.briefing.PositionSec != 182.0 || rm.briefing.CommandSeq <= seq1 {
		t.Fatalf("expected seek to 182s with bumped command_seq, got %+v", rm.briefing)
	}

	// Relative seek delta (-15s -> 167s).
	delta := -15.0
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "seek_delta", DeltaSec: &delta})
	if rm.briefing.PositionSec != 167.0 {
		t.Fatalf("expected 167.0s after -15s delta, got %v", rm.briefing.PositionSec)
	}
	seqBeforeSync := rm.briefing.CommandSeq

	// TV sync updates duration/position without bumping CommandSeq.
	dur := 351.0
	syncPos := 168.5
	sendCmd(tv, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "sync", PositionSec: &syncPos, DurationSec: &dur})
	if rm.briefing.CommandSeq != seqBeforeSync || rm.briefing.DurationSec != 351.0 {
		t.Fatalf("expected TV sync to preserve CommandSeq=%d and set duration=351, got %+v", seqBeforeSync, rm.briefing)
	}

	// Host Phone restarts and then closes overlay.
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "restart"})
	if rm.briefing.PositionSec != 0 || !rm.briefing.Playing {
		t.Fatalf("expected restart to jump to 0 and play, got %+v", rm.briefing)
	}
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "close"})
	if rm.tvOverlay != "none" || rm.briefing != nil {
		t.Fatalf("expected briefing closed, got overlay=%q briefing=%+v", rm.tvOverlay, rm.briefing)
	}

	// Select Secret AI and start match -> enters PhaseIntro and auto-starts briefing video!
	sendCmd(hostPhone, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameSecretAI})
	sendCmd(hostPhone, "host.start_game", nil)
	if rm.sa == nil || string(rm.sa.Phase) != "intro" {
		t.Fatalf("expected Secret AI intro phase, got %+v", rm.sa)
	}
	if rm.briefing == nil || !rm.briefing.Playing || rm.briefing.GameID != games.GameSecretAI {
		t.Fatalf("expected Secret AI intro to auto-start video briefing, got %+v", rm.briefing)
	}

	// Verify TV and Phone projections both include Briefing state.
	tvView := rm.buildViewFor(tv)
	phoneView := rm.buildViewFor(hostPhone)
	if tvView.Briefing == nil || phoneView.Briefing == nil || tvView.Briefing.GameID != games.GameSecretAI {
		t.Fatalf("expected briefing state in both TV and Phone projections, got tv=%+v phone=%+v", tvView.Briefing, phoneView.Briefing)
	}

	// Skipping intro stops briefing cleanly and enters boot_sequence.
	sendCmd(hostPhone, "host.skip_intro", nil)
	if string(rm.sa.Phase) != "boot_sequence" || rm.briefing != nil {
		t.Fatalf("expected boot_sequence with briefing cleared, got phase=%s briefing=%+v", rm.sa.Phase, rm.briefing)
	}

	// Now verify Dead Drop follows the exact same embedded video briefing lifecycle!
	sendCmd(hostPhone, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameDeadDrop})
	sendCmd(hostPhone, "host.start_game", nil)
	if rm.dd == nil || string(rm.dd.Phase) != "intro" {
		t.Fatalf("expected Dead Drop intro phase, got %+v", rm.dd)
	}
	if rm.briefing == nil || !rm.briefing.Playing || rm.briefing.GameID != games.GameDeadDrop {
		t.Fatalf("expected Dead Drop intro to auto-start video briefing, got %+v", rm.briefing)
	}
	ddPos := 100.15
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "seek", PositionSec: &ddPos})
	if rm.briefing.PositionSec != 100.15 {
		t.Fatalf("expected Dead Drop briefing seek to 100.15s, got %v", rm.briefing.PositionSec)
	}
	sendCmd(hostPhone, "host.skip_intro", nil)
	if string(rm.dd.Phase) != "role_reveal" || rm.briefing != nil {
		t.Fatalf("expected Dead Drop role_reveal with briefing cleared, got phase=%s briefing=%+v", rm.dd.Phase, rm.briefing)
	}

	// Verify Spectrum Dial follows the exact same embedded video briefing lifecycle!
	sendCmd(hostPhone, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameSpectrum})
	sendCmd(hostPhone, "host.start_game", nil)
	if rm.sp == nil || string(rm.sp.Phase) != "intro" {
		t.Fatalf("expected Spectrum Dial intro phase, got %+v", rm.sp)
	}
	if rm.briefing == nil || !rm.briefing.Playing || rm.briefing.GameID != games.GameSpectrum {
		t.Fatalf("expected Spectrum Dial intro to auto-start video briefing, got %+v", rm.briefing)
	}
	spPos := 86.08
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "seek", PositionSec: &spPos})
	if rm.briefing.PositionSec != 86.08 {
		t.Fatalf("expected Spectrum Dial briefing seek to 86.08s, got %v", rm.briefing.PositionSec)
	}
	sendCmd(hostPhone, "host.skip_intro", nil)
	if string(rm.sp.Phase) != "psychic_clue" || rm.briefing != nil {
		t.Fatalf("expected Spectrum Dial psychic_clue with briefing cleared, got phase=%s briefing=%+v", rm.sp.Phase, rm.briefing)
	}

	// Verify High Stakes follows the exact same embedded video briefing lifecycle!
	sendCmd(hostPhone, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameHighStakes})
	sendCmd(hostPhone, "host.start_game", nil)
	if rm.hs == nil || string(rm.hs.Phase) != "intro" {
		t.Fatalf("expected High Stakes intro phase, got %+v", rm.hs)
	}
	if rm.briefing == nil || !rm.briefing.Playing || rm.briefing.GameID != games.GameHighStakes {
		t.Fatalf("expected High Stakes intro to auto-start video briefing, got %+v", rm.briefing)
	}
	hsPos := 106.10
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "seek", PositionSec: &hsPos})
	if rm.briefing.PositionSec != 106.10 {
		t.Fatalf("expected High Stakes briefing seek to 106.10s, got %v", rm.briefing.PositionSec)
	}
	sendCmd(hostPhone, "host.skip_intro", nil)
	if string(rm.hs.Phase) != "guess" || rm.briefing != nil {
		t.Fatalf("expected High Stakes guess phase with briefing cleared, got phase=%s briefing=%+v", rm.hs.Phase, rm.briefing)
	}

	// Verify Wiretap follows the exact same embedded video briefing lifecycle!
	sendCmd(hostPhone, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameWiretap})
	sendCmd(hostPhone, "host.start_game", nil)
	if rm.wt == nil || string(rm.wt.Phase) != "intro" {
		t.Fatalf("expected Wiretap intro phase, got %+v", rm.wt)
	}
	if rm.briefing == nil || !rm.briefing.Playing || rm.briefing.GameID != games.GameWiretap {
		t.Fatalf("expected Wiretap intro to auto-start video briefing, got %+v", rm.briefing)
	}
	wtPos := 107.53
	sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "seek", PositionSec: &wtPos})
	if rm.briefing.PositionSec != 107.53 {
		t.Fatalf("expected Wiretap briefing seek to 107.53s, got %v", rm.briefing.PositionSec)
	}
	sendCmd(hostPhone, "host.skip_intro", nil)
	if string(rm.wt.Phase) != "encrypt" || rm.briefing != nil {
		t.Fatalf("expected Wiretap encrypt phase with briefing cleared, got phase=%s briefing=%+v", rm.wt.Phase, rm.briefing)
	}

	// Verify all 6 remaining games follow the exact same embedded video briefing lifecycle!
	cases := []struct {
		gameID    string
		seekSec   float64
		wantPhase string
		getPhase  func() string
	}{
		{games.GameCipherGrid, 93.79, "clue_turn", func() string { return string(rm.cg.Phase) }},
		{games.GameRowSix, 81.29, "pick_card", func() string { return string(rm.rs.Phase) }},
		{games.GameCancelHearts, 61.11, "pass", func() string { return string(rm.ch.Phase) }},
		{games.GameLastClue, 93.53, "write_clues", func() string { return string(rm.lc.Phase) }},
		{games.GameMidnightSwap, 107.14, "deal_peek", func() string { return string(rm.ms.Phase) }},
	}
	for _, tc := range cases {
		sendCmd(hostPhone, "party.select_game", protocol.PartySelectGamePayload{GameID: tc.gameID})
		sendCmd(hostPhone, "host.start_game", nil)
		if tc.getPhase() != "intro" {
			t.Fatalf("%s: expected intro phase, got %s", tc.gameID, tc.getPhase())
		}
		if rm.briefing == nil || !rm.briefing.Playing || rm.briefing.GameID != tc.gameID {
			t.Fatalf("%s: expected intro to auto-start video briefing, got %+v", tc.gameID, rm.briefing)
		}
		pos := tc.seekSec
		sendCmd(hostPhone, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "seek", PositionSec: &pos})
		if rm.briefing.PositionSec != tc.seekSec {
			t.Fatalf("%s: expected seek to %v, got %v", tc.gameID, tc.seekSec, rm.briefing.PositionSec)
		}
		sendCmd(hostPhone, "host.skip_intro", nil)
		if tc.getPhase() != tc.wantPhase || rm.briefing != nil {
			t.Fatalf("%s: expected phase=%s with briefing cleared, got phase=%s briefing=%+v", tc.gameID, tc.wantPhase, tc.getPhase(), rm.briefing)
		}
	}

	// X-Line supports 2-4 players: verify X-Line with a 4-player room!
	rm4 := &Room{
		Code:           "XLNE",
		HostToken:      "tok",
		log:            slog.Default(),
		ctx:            ctx,
		cancel:         cancel,
		rng:            mrand.New(mrand.NewSource(99)),
		focusedGameID:  games.GameXLine,
		filter:         "all",
		tvOverlay:      "none",
		leaderboardTab: "overall",
		audioVolume:    75,
		clients:        make(map[uint64]*clientConn),
		lastActive:     time.Now(),
	}
	h4 := &clientConn{id: 1, role: protocol.ViewerPlayer, out: make(chan []byte, 128)}
	rm4.clients[h4.id] = h4
	send4 := func(c *clientConn, wireType string, payload any) {
		var raw json.RawMessage
		if payload != nil {
			raw, _ = json.Marshal(payload)
		}
		rm4.handleCommand(c, protocol.ClientEnvelope{ID: wireType, Type: wireType, Payload: raw})
		for _, cl := range rm4.clients {
			for len(cl.out) > 0 {
				<-cl.out
			}
		}
	}
	for i, name := range []string{"A", "B", "C", "D"} {
		cl := &clientConn{id: uint64(10 + i), role: protocol.ViewerPlayer, out: make(chan []byte, 128)}
		if i == 0 {
			cl = h4
		}
		rm4.clients[cl.id] = cl
		send4(cl, "player.join", protocol.PlayerJoinPayload{Name: name})
	}
	send4(h4, "party.select_game", protocol.PartySelectGamePayload{GameID: games.GameXLine})
	send4(h4, "host.start_game", nil)
	if rm4.xl == nil || string(rm4.xl.Phase) != "intro" || rm4.briefing == nil || rm4.briefing.GameID != games.GameXLine {
		t.Fatalf("xline: expected intro with active briefing, got phase=%v briefing=%+v", rm4.xl, rm4.briefing)
	}
	xlPos := 84.62
	send4(h4, "party.briefing_control", protocol.PartyBriefingControlPayload{Action: "seek", PositionSec: &xlPos})
	if rm4.briefing.PositionSec != 84.62 {
		t.Fatalf("xline: expected seek to 84.62, got %v", rm4.briefing.PositionSec)
	}
	send4(h4, "host.skip_intro", nil)
	if string(rm4.xl.Phase) != "pick_card" || rm4.briefing != nil {
		t.Fatalf("xline: expected pick_card with briefing cleared, got phase=%s briefing=%+v", rm4.xl.Phase, rm4.briefing)
	}
}
