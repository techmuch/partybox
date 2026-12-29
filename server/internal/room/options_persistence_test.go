package room

import (
	"context"
	"encoding/json"
	"log/slog"
	mrand "math/rand"
	"testing"
	"time"

	"partybox/server/internal/games"
	"partybox/server/internal/games/ciphergrid"
	"partybox/server/internal/games/deaddrop"
	"partybox/server/internal/games/midnightswap"
	"partybox/server/internal/games/spectrum"
	"partybox/server/internal/protocol"
	"partybox/server/internal/settings"
)

func TestAllGamesPersistLastSettingsToDisk(t *testing.T) {
	dir := t.TempDir()
	st1, err := settings.Open(dir)
	if err != nil {
		t.Fatalf("settings.Open: %v", err)
	}

	newSyncRoom := func(st *settings.Store) (*Room, *clientConn, func(string, any)) {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		rm := &Room{
			Code:           "PERS",
			HostToken:      "tok",
			settings:       st,
			log:            slog.Default(),
			ctx:            ctx,
			cancel:         cancel,
			rng:            mrand.New(mrand.NewSource(123)),
			focusedGameID:  games.GameDeadDrop,
			filter:         "all",
			tvOverlay:      "none",
			leaderboardTab: "overall",
			audioVolume:    75,
			clients:        make(map[uint64]*clientConn),
			lastActive:     time.Now(),
		}
		host := &clientConn{id: 1, role: protocol.ViewerPlayer, out: make(chan []byte, 128)}
		rm.clients[host.id] = host
		send := func(wireType string, payload any) {
			var raw json.RawMessage
			if payload != nil {
				b, err := json.Marshal(payload)
				if err != nil {
					t.Fatalf("marshal %s: %v", wireType, err)
				}
				raw = b
			}
			rm.handleCommand(host, protocol.ClientEnvelope{ID: wireType, Type: wireType, Payload: raw})
			for _, cl := range rm.clients {
				for len(cl.out) > 0 {
					<-cl.out
				}
			}
		}
		send("player.join", protocol.PlayerJoinPayload{Name: "Host"})
		return rm, host, send
	}

	rm1, _, send1 := newSyncRoom(st1)

	boolPtr := func(v bool) *bool { return &v }
	intPtr := func(v int) *int { return &v }

	// 1. Dead Drop
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameDeadDrop})
	origRules := deaddrop.ScoringRulesOriginal
	typedClue := deaddrop.ClueModeTyped
	send1("host.set_options", protocol.HostSetOptionsPayload{
		ScoringRules:      &origRules,
		ClueMode:          &typedClue,
		TargetScore:       intPtr(7),
		VoteTimerSec:      intPtr(45),
		StrictBlackout78p: boolPtr(false),
		SkipIntro:         boolPtr(true),
	})

	// 2. Secret AI
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameSecretAI})
	send1("host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro:       boolPtr(true),
		TurnTimerSec:    intPtr(90),
		AllowVoteChange: boolPtr(true),
	})

	// 3. Spectrum Dial
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameSpectrum})
	spMode := spectrum.ModeCoop
	send1("host.set_options", protocol.HostSetOptionsPayload{
		SpectrumMode: &spMode,
		TargetScore:  intPtr(12),
		TypedClues:   boolPtr(true),
		CatchUpRule:  boolPtr(false),
		SkipIntro:    boolPtr(true),
	})

	// 4. Cipher Grid
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameCipherGrid})
	cgMode := ciphergrid.ModeCoop
	send1("host.set_options", protocol.HostSetOptionsPayload{
		CipherMode: &cgMode,
		SkipIntro:  boolPtr(true),
	})

	// 5. Wiretap
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameWiretap})
	send1("host.set_options", protocol.HostSetOptionsPayload{
		SkipIntro: boolPtr(true),
	})

	// 6. Row Six
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameRowSix})
	send1("host.set_options", protocol.HostSetOptionsPayload{
		TargetBolts:  intPtr(33),
		TacticalDeck: boolPtr(true),
		SkipIntro:    boolPtr(true),
	})

	// 7. X-Line
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameXLine})
	send1("host.set_options", protocol.HostSetOptionsPayload{
		TotalRounds: intPtr(3),
		SkipIntro:   boolPtr(true),
	})

	// 8. Cancellation Hearts
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameCancelHearts})
	send1("host.set_options", protocol.HostSetOptionsPayload{
		TargetScore: intPtr(50),
		SkipIntro:   boolPtr(true),
	})

	// 9. Last Clue Standing
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameLastClue})
	send1("host.set_options", protocol.HostSetOptionsPayload{
		DeckSize:  intPtr(7),
		SkipIntro: boolPtr(true),
	})

	// 10. Midnight Swap
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameMidnightSwap})
	msPreset := midnightswap.PresetFullMoon
	send1("host.set_options", protocol.HostSetOptionsPayload{
		MSPreset:       &msPreset,
		DebateTimerSec: intPtr(180),
		SkipIntro:      boolPtr(true),
	})

	// 11. High Stakes
	send1("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameHighStakes})
	send1("host.set_options", protocol.HostSetOptionsPayload{
		TotalRounds:     intPtr(5),
		HSGuessTimerSec: intPtr(25),
		HSWagerTimerSec: intPtr(30),
		SkipIntro:       boolPtr(true),
	})
	_ = rm1

	// Reopen settings.yaml from disk cleanly (simulating a full server restart!)
	st2, err := settings.Open(dir)
	if err != nil {
		t.Fatalf("reopen settings.Open: %v", err)
	}
	rm2, _, send2 := newSyncRoom(st2)

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameDeadDrop})
	if rm2.dd.Options.ScoringRules != deaddrop.ScoringRulesOriginal ||
		rm2.dd.Options.ClueMode != deaddrop.ClueModeTyped ||
		rm2.dd.Options.TargetScore != 7 ||
		rm2.dd.Options.VoteTimerSec != 45 ||
		rm2.dd.Options.StrictBlackout78p != false ||
		!rm2.dd.Options.SkipIntro {
		t.Fatalf("Dead Drop did not restore saved options: %+v", rm2.dd.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameSecretAI})
	if !rm2.sa.Options.SkipIntro || rm2.sa.Options.TurnTimerSec != 90 || !rm2.sa.Options.AllowVoteChange {
		t.Fatalf("Secret AI did not restore saved options: %+v", rm2.sa.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameSpectrum})
	if rm2.sp.Options.Mode != spectrum.ModeCoop || rm2.sp.Options.TargetScore != 12 || !rm2.sp.Options.TypedClues || rm2.sp.Options.CatchUpRule || !rm2.sp.Options.SkipIntro {
		t.Fatalf("Spectrum Dial did not restore saved options: %+v", rm2.sp.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameCipherGrid})
	if rm2.cg.Options.Mode != ciphergrid.ModeCoop || !rm2.cg.Options.SkipIntro {
		t.Fatalf("Cipher Grid did not restore saved options: %+v", rm2.cg.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameWiretap})
	if !rm2.wt.Options.SkipIntro {
		t.Fatalf("Wiretap did not restore saved options: %+v", rm2.wt.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameRowSix})
	if rm2.rs.Options.TargetBolts != 33 || !rm2.rs.Options.TacticalDeck || !rm2.rs.Options.SkipIntro {
		t.Fatalf("Row Six did not restore saved options: %+v", rm2.rs.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameXLine})
	if rm2.xl.Options.TotalRounds != 3 || !rm2.xl.Options.SkipIntro {
		t.Fatalf("X-Line did not restore saved options: %+v", rm2.xl.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameCancelHearts})
	if rm2.ch.Options.TargetScore != 50 || !rm2.ch.Options.SkipIntro {
		t.Fatalf("Cancellation Hearts did not restore saved options: %+v", rm2.ch.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameLastClue})
	if rm2.lc.Options.DeckSize != 7 || !rm2.lc.Options.SkipIntro {
		t.Fatalf("Last Clue Standing did not restore saved options: %+v", rm2.lc.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameMidnightSwap})
	if rm2.ms.Options.Preset != midnightswap.PresetFullMoon || rm2.ms.Options.DebateTimerSec != 180 || !rm2.ms.Options.SkipIntro {
		t.Fatalf("Midnight Swap did not restore saved options: %+v", rm2.ms.Options)
	}

	send2("party.select_game", protocol.PartySelectGamePayload{GameID: games.GameHighStakes})
	if rm2.hs.Options.TotalRounds != 5 || rm2.hs.Options.GuessTimerSec != 25 || rm2.hs.Options.WagerTimerSec != 30 || !rm2.hs.Options.SkipIntro {
		t.Fatalf("High Stakes did not restore saved options: %+v", rm2.hs.Options)
	}
}
