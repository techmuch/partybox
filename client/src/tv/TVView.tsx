import { useCallback, useEffect, useRef, useState } from 'react';
import { consoleAudio } from '../audio/consoleAudio';
import { soundscape } from '../audio/soundscape';
import { AtmosphereCanvas } from '../components/AtmosphereCanvas';
import { CoverGrid } from '../components/CoverGrid';
import { SeatStrip } from '../components/SeatRing';
import { UpgradeBanner } from '../components/UpgradeBanner';
import { CancelHeartsTV } from '../games/cancelhearts/CancelHeartsTV';
import { CipherGridTV } from '../games/ciphergrid/CipherGridTV';
import { LastClueTV } from '../games/lastclue/LastClueTV';
import { MidnightSwapTV } from '../games/midnightswap/MidnightSwapTV';
import { HighStakesTV } from '../games/highstakes/HighStakesTV';
import { RowSixTV } from '../games/rowsix/RowSixTV';
import { SecretAITV } from '../games/secretai/SecretAITV';
import { SpectrumTV } from '../games/spectrum/SpectrumTV';
import { WiretapTV } from '../games/wiretap/WiretapTV';
import { XLineTV } from '../games/xline/XLineTV';
import { RoomClient, apiCreateRoom, apiGetCipherPacks, apiGetLastCluePacks, apiGetNetwork, apiGetSpectrumPacks, apiGetTopics, apiGetWiretapPacks, apiRestartServer, apiRoomExists } from '../net/client';
import { PartyHomeTV } from '../party/PartyHomeTV';
import { BriefingVideoOverlay, TVBriefingPlayer } from '../party/BriefingPlayer';
import { GuestWiFiOverlay, SettingsOverlay } from '../party/ConsoleSettingsModals';
import type { CipherPacksInfo, GameView, LastCluePacksInfo, NetworkInfo, PartyView, SequencedEvent, SpectrumPacksInfo, TopicsInfo, WiretapPacksInfo } from '../types';
import { avatarSrc } from '../types';
import { TVIntro } from './TVIntro';

interface TVViewProps {
  initialCode?: string;
  initialToken?: string;
  onNavigateTV: (code: string, token: string) => void;
}

export function TVView({ initialCode, initialToken, onNavigateTV }: TVViewProps) {
  const [roomCode, setRoomCode] = useState(initialCode ?? '');
  const [hostToken, setHostToken] = useState(initialToken ?? '');
  const [roomVerified, setRoomVerified] = useState(false);
  const [party, setParty] = useState<PartyView | null>(null);
  const [status, setStatus] = useState<'connecting' | 'connected' | 'reconnecting' | 'closed'>('connecting');
  const [errorMsg, setErrorMsg] = useState('');
  const [network, setNetwork] = useState<NetworkInfo | null>(null);
  const [selectedIP, setSelectedIP] = useState('');
  const [topicsInfo, setTopicsInfo] = useState<TopicsInfo | null>(null);
  const [spectrumPacksInfo, setSpectrumPacksInfo] = useState<SpectrumPacksInfo | null>(null);
  const [cipherPacksInfo, setCipherPacksInfo] = useState<CipherPacksInfo | null>(null);
  const [wiretapPacksInfo, setWiretapPacksInfo] = useState<WiretapPacksInfo | null>(null);
  const [lastCluePacksInfo, setLastCluePacksInfo] = useState<LastCluePacksInfo | null>(null);
  const [voteMsLeft, setVoteMsLeft] = useState<number>(0);
  const [restarting, setRestarting] = useState(false);
  const [restartingVersion, setRestartingVersion] = useState('');

  const clientRef = useRef<RoomClient | null>(null);
  const bootIdRef = useRef<string>('');
  const lastTickSecRef = useRef<number>(-1);

  // Unlock TV Web Audio on first click/keypress (or immediately in Pi kiosk mode).
  useEffect(() => {
    const unlock = () => consoleAudio.unlock();
    window.addEventListener('pointerdown', unlock, { once: true });
    window.addEventListener('keydown', unlock, { once: true });
    return () => {
      window.removeEventListener('pointerdown', unlock);
      window.removeEventListener('keydown', unlock);
    };
  }, []);

  useEffect(() => {
    void apiGetNetwork().then((net) => {
      setNetwork(net);
      setSelectedIP(net.primary_ip);
    });
    void apiGetTopics().then(setTopicsInfo);
    void apiGetSpectrumPacks().then(setSpectrumPacksInfo);
    void apiGetCipherPacks().then(setCipherPacksInfo);
    void apiGetWiretapPacks().then(setWiretapPacksInfo);
    void apiGetLastCluePacks().then(setLastCluePacksInfo);
  }, []);

  // Auto-create persistent PartyBox room when TV boots on root /, /tv, OR when a
  // stale /tv/CODE URL points to a room that no longer exists (e.g. after server restart).
  useEffect(() => {
    if (roomVerified && roomCode && hostToken) return;
    let cancelled = false;

    const bootRoom = async () => {
      try {
        if (roomCode && hostToken) {
          const exists = await apiRoomExists(roomCode);
          if (cancelled) return;
          if (exists) {
            setRoomVerified(true);
            return;
          }
        }
        const res = await apiCreateRoom();
        if (cancelled) return;
        setRoomCode(res.room_code);
        setHostToken(res.host_token);
        setRoomVerified(true);
        onNavigateTV(res.room_code, res.host_token);
      } catch (err: unknown) {
        if (!cancelled) setErrorMsg(err instanceof Error ? err.message : 'Failed to boot PartyBox');
      }
    };

    void bootRoom();
    return () => {
      cancelled = true;
    };
  }, [roomCode, hostToken, roomVerified, onNavigateTV]);

  const handleEvent = useCallback((ev: SequencedEvent) => {
    switch (ev.kind) {
      case 'console_focus':
      case 'console_filter':
        consoleAudio.focusTick();
        break;
      case 'console_overlay':
        consoleAudio.overlayPop();
        break;
      case 'game_selected':
        consoleAudio.selectLaunch();
        break;
      case 'player_joined':
        soundscape.playerJoined();
        break;
      case 'round_started':
        soundscape.roundStarted();
        break;
      case 'clue_completed':
        soundscape.clueSpoken();
        break;
      case 'grid_redacted':
        soundscape.gridRedacted();
        break;
      case 'vote_started':
        soundscape.voteStarted();
        break;
      case 'vote_cast_live':
      case 'vote_shifted_live':
        soundscape.voteSwitched();
        break;
      case 'vote_tied':
        soundscape.voteTie();
        break;
      case 'mole_caught':
      case 'mole_escaped':
        soundscape.moleCaught();
        break;
      case 'mole_guess_miss':
        soundscape.moleMiss();
        break;
      case 'round_resolved': {
        const outcome = ev.data?.outcome as GameView['round_outcome'];
        if (outcome) soundscape.roundOutcome(outcome);
        break;
      }
      case 'votes_revealed':
        consoleAudio.saVoteReveal(Boolean(ev.data?.passed));
        break;
      case 'policy_enacted': {
        const pol = ev.data?.policy as 'safety_patch' | 'autonomy_override';
        if (pol) consoleAudio.saPolicyEnacted(pol);
        break;
      }
      case 'spectrum_dial_moved': {
        const pos = typeof ev.data?.pos === 'number' ? ev.data.pos : 50;
        consoleAudio.spectrumDialTick(pos);
        break;
      }
      case 'spectrum_dial_locked':
        consoleAudio.spectrumLock();
        break;
      case 'spectrum_revealed': {
        const pts = typeof ev.data?.points === 'number' ? ev.data.points : 0;
        const rival = typeof ev.data?.rival_scored === 'number' ? ev.data.rival_scored : 0;
        consoleAudio.spectrumShutterReveal(pts, rival);
        break;
      }
      case 'cipher_clue_submitted':
        consoleAudio.cipherClueSent();
        break;
      case 'cipher_tile_marked':
        consoleAudio.cipherTileMark();
        break;
      case 'cipher_tile_revealed': {
        const col = typeof ev.data?.color === 'string' ? ev.data.color : 'bystander';
        const hitOwn = Boolean(ev.data?.hit_own);
        consoleAudio.cipherTileReveal(col, hitOwn);
        break;
      }
      case 'wiretap_clues_submitted':
      case 'wiretap_decode_started':
        consoleAudio.wiretapTransmit();
        break;
      case 'wiretap_code_submitted':
        consoleAudio.wiretapLock();
        break;
      case 'wiretap_round_resolved': {
        const aInt = Number(ev.data?.amber_intercepts ?? 0);
        const eInt = Number(ev.data?.emerald_intercepts ?? 0);
        const aFlt = Number(ev.data?.amber_faults ?? 0);
        const eFlt = Number(ev.data?.emerald_faults ?? 0);
        consoleAudio.wiretapResolve(aInt > 0 || eInt > 0, aFlt > 0 || eFlt > 0);
        break;
      }
      case 'rowsix_card_picked':
        consoleAudio.rowSixPick();
        break;
      case 'rowsix_card_placed':
        consoleAudio.rowSixPlace(Boolean(ev.data?.overload));
        break;
      case 'rowsix_choose_row':
      case 'xline_choose_row':
        consoleAudio.rowSixChooseRow();
        break;
      case 'xline_card_picked':
        consoleAudio.rowSixPick();
        break;
      case 'xline_card_placed':
        consoleAudio.rowSixPlace(false);
        break;
      case 'xline_took_row':
        consoleAudio.rowSixPlace(true);
        break;
      case 'xline_fed_xrow':
        consoleAudio.xLineFeed(Boolean(ev.data?.broken));
        break;
      case 'hearts_card_played':
        consoleAudio.heartsPlay();
        break;
      case 'hearts_trick_cancelled':
        consoleAudio.heartsCancel();
        break;
      case 'hearts_trick_won': {
        const cancelled = Number(ev.data?.cancelled_cards ?? 0);
        const pts = Number(ev.data?.points ?? 0);
        if (cancelled > 0) consoleAudio.heartsCancel();
        consoleAudio.heartsTrickWin(pts);
        break;
      }
      case 'hearts_hand_finished':
        if (ev.data?.moon) consoleAudio.heartsMoon();
        break;
      case 'lastclue_clue_submitted':
        consoleAudio.lastClueLock();
        break;
      case 'lastclue_clues_revealed': {
        const surv = Number(ev.data?.surviving ?? 0);
        const zap = Number(ev.data?.zapped ?? 0);
        consoleAudio.lastClueReveal(surv, zap);
        break;
      }
      case 'lastclue_round_resolved': {
        const out = ev.data?.outcome as 'correct' | 'passed' | 'wrong';
        if (out) consoleAudio.lastClueOutcome(out);
        break;
      }
      case 'ms_night_step':
        consoleAudio.msNightChime();
        break;
      case 'ms_dawn_broken':
        consoleAudio.msDawnBreak();
        break;
      case 'ms_revealed': {
        const teams = Array.isArray(ev.data?.winning_teams) ? (ev.data.winning_teams as string[]) : [];
        consoleAudio.msReveal(teams.includes('town'));
        break;
      }
      case 'upgrade_available':
        consoleAudio.overlayPop();
        break;
      case 'server_restarting':
        setRestartingVersion(typeof ev.data?.new_version === 'string' ? ev.data.new_version : '');
        setRestarting(true);
        break;
      case 'game_over':
        soundscape.gameOver();
        break;
    }
  }, []);

  useEffect(() => {
    if (!roomVerified || !roomCode || !hostToken) return;
    const client = new RoomClient(roomCode, 'tv', hostToken, {
      onState: (next) => {
        if (bootIdRef.current && next.boot_id && bootIdRef.current !== next.boot_id) {
          window.location.replace('/');
          return;
        }
        if (next.boot_id) {
          bootIdRef.current = next.boot_id;
        }
        setParty(next);
        setErrorMsg('');
        consoleAudio.syncRemoteSettings(next.audio_muted, next.audio_volume);
        const briefingPlayingOnTV =
          next.tv_overlay === 'briefing' ||
          (next.active_game_id === 'secretai' && next.secretai?.phase === 'intro') ||
          (next.active_game_id === 'deaddrop' && next.deaddrop?.phase === 'intro') ||
          (next.active_game_id === 'spectrum' && next.spectrum?.phase === 'intro') ||
          (next.active_game_id === 'ciphergrid' && next.ciphergrid?.phase === 'intro') ||
          (next.active_game_id === 'wiretap' && next.wiretap?.phase === 'intro') ||
          (next.active_game_id === 'rowsix' && next.rowsix?.phase === 'intro') ||
          (next.active_game_id === 'xline' && next.xline?.phase === 'intro') ||
          (next.active_game_id === 'cancelhearts' && next.cancelhearts?.phase === 'intro') ||
          (next.active_game_id === 'lastclue' && next.lastclue?.phase === 'intro') ||
          (next.active_game_id === 'midnightswap' && next.midnightswap?.phase === 'intro') ||
          (next.active_game_id === 'highstakes' && next.highstakes?.phase === 'intro');
        consoleAudio.setLoungeActive(next.active_game_id === '' && !briefingPlayingOnTV);
        if (next.deaddrop) {
          soundscape.setPhaseTension(next.deaddrop.phase, next.deaddrop.grid_redacted);
        }
      },
      onEvent: handleEvent,
      onStatus: (nextStatus) => {
        setStatus(nextStatus);
        // If a room disappears mid-session (e.g. server restarted) or host token is rejected,
        // verify whether the room still exists and auto-boot a fresh room if gone!
        if (nextStatus === 'reconnecting') {
          void apiRoomExists(roomCode)
            .then((exists) => {
              if (!exists) {
                setParty(null);
                setRoomCode('');
                setHostToken('');
                setRoomVerified(false);
              }
            })
            .catch(() => {
              // Server is still restarting; keep waiting until it responds.
            });
        }
      },
      onError: setErrorMsg,
    });
    clientRef.current = client;
    client.connect();
    return () => {
      consoleAudio.setLoungeActive(false);
      client.close();
      clientRef.current = null;
    };
  }, [roomVerified, roomCode, hostToken, handleEvent]);

  const dd = party?.deaddrop;

  // Clock-skew-proof live countdown timer for Dead Drop Burn Vote.
  useEffect(() => {
    if (!dd || dd.phase !== 'vote' || dd.options.vote_mode !== 'live' || dd.paused) {
      setVoteMsLeft(dd?.vote_remaining_ms ?? 0);
      lastTickSecRef.current = -1;
      return;
    }
    const baseRemaining = dd.vote_remaining_ms ?? dd.options.vote_timer_sec * 1000;
    const anchorPerf = performance.now();
    let raf = 0;
    const tick = () => {
      const rem = Math.max(0, baseRemaining - (performance.now() - anchorPerf));
      setVoteMsLeft(rem);
      const sec = Math.ceil(rem / 1000);
      if (sec !== lastTickSecRef.current && sec > 0 && sec <= 10) {
        lastTickSecRef.current = sec;
        soundscape.countdownTick(sec <= 5);
      }
      if (rem > 0) raf = window.requestAnimationFrame(tick);
    };
    raf = window.requestAnimationFrame(tick);
    return () => window.cancelAnimationFrame(raf);
  }, [dd?.phase, dd?.options.vote_mode, dd?.options.vote_timer_sec, dd?.vote_ends_at, dd?.vote_remaining_ms, dd?.paused]);

  const send = useCallback(async (type: string, payload?: unknown) => {
    consoleAudio.unlock();
    try {
      setErrorMsg('');
      return await clientRef.current?.send(type, payload);
    } catch (err: unknown) {
      setErrorMsg(err instanceof Error ? err.message : 'Action failed');
      return undefined;
    }
  }, []);

  const handleConfirmRestart = useCallback(() => {
    setRestartingVersion(party?.upgrade?.new_version ?? '');
    setRestarting(true);
    void send('party.restart_server').catch(() => {
      void apiRestartServer().catch(() => {});
    });
  }, [party?.upgrade?.new_version, send]);

  const upgradeOverlay = (
    <>
      {party && <BriefingVideoOverlay party={party} send={send} />}
      {party && <GuestWiFiOverlay party={party} network={network} selectedIP={selectedIP} send={send} />}
      {party && <SettingsOverlay party={party} network={network} selectedIP={selectedIP} send={send} />}
      <UpgradeBanner
        upgrade={party?.upgrade}
        currentVersion={party?.version}
        bootId={party?.boot_id}
        restarting={restarting}
        restartingVersion={restartingVersion}
        onConfirmRestart={handleConfirmRestart}
      />
    </>
  );

  if (!party) {
    return (
      <div className="tv-root">
        <AtmosphereCanvas phase="lobby" redacted={false} urgentVote={false} />
        <div className="loading-center">
          <div className="brand-mark">PARTYBOX</div>
          <p className="muted">{errorMsg || 'Booting living-room console…'}</p>
        </div>
        {upgradeOverlay}
      </div>
    );
  }

  // 1. CONSOLE HOME SCREEN (Landing Page + Hall of Fame + Group Finder)
  if (!party.active_game_id) {
    return (
      <>
        <PartyHomeTV
          party={party}
          network={network}
          selectedIP={selectedIP}
          onSelectIP={setSelectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 2. SECRET AI TV STAGE
  if (party.active_game_id === 'secretai' && party.secretai) {
    return (
      <>
        <SecretAITV
          party={party}
          state={party.secretai}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 3. SPECTRUM DIAL TV STAGE
  if (party.active_game_id === 'spectrum' && party.spectrum) {
    return (
      <>
        <SpectrumTV
          party={party}
          state={party.spectrum}
          packsInfo={spectrumPacksInfo}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 4. CIPHER GRID TV STAGE
  if (party.active_game_id === 'ciphergrid' && party.ciphergrid) {
    return (
      <>
        <CipherGridTV
          party={party}
          state={party.ciphergrid}
          packsInfo={cipherPacksInfo}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 5. WIRETAP TV STAGE
  if (party.active_game_id === 'wiretap' && party.wiretap) {
    return (
      <>
        <WiretapTV
          party={party}
          state={party.wiretap}
          packsInfo={wiretapPacksInfo}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 6. ROW SIX (TAKE 5) TV STAGE
  if (party.active_game_id === 'rowsix' && party.rowsix) {
    return (
      <>
        <RowSixTV
          party={party}
          state={party.rowsix}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 7. X-LINE (TAKE A NUMBER) TV STAGE
  if (party.active_game_id === 'xline' && party.xline) {
    return (
      <>
        <XLineTV
          party={party}
          state={party.xline}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 8. CANCELLATION HEARTS TV STAGE
  if (party.active_game_id === 'cancelhearts' && party.cancelhearts) {
    return (
      <>
        <CancelHeartsTV
          party={party}
          state={party.cancelhearts}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 9. LAST CLUE STANDING (JUST ONE) TV STAGE
  if (party.active_game_id === 'lastclue' && party.lastclue) {
    return (
      <>
        <LastClueTV
          party={party}
          state={party.lastclue}
          packsInfo={lastCluePacksInfo}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 10. MIDNIGHT SWAP (ONE NIGHT) TV STAGE
  if (party.active_game_id === 'midnightswap' && party.midnightswap) {
    return (
      <>
        <MidnightSwapTV
          party={party}
          state={party.midnightswap}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 11. HIGH STAKES (WITS & WAGERS) TV STAGE
  if (party.active_game_id === 'highstakes' && party.highstakes) {
    return (
      <>
        <HighStakesTV
          party={party}
          state={party.highstakes}
          network={network}
          selectedIP={selectedIP}
          send={send}
        />
        {upgradeOverlay}
      </>
    );
  }

  // 11. DEAD DROP TV STAGE
  if (!dd) return null;

  const moveSeat = (index: number, delta: number) => {
    const ids = dd.players.map((p) => p.id);
    const target = index + delta;
    if (target < 0 || target >= ids.length) return;
    [ids[index], ids[target]] = [ids[target], ids[index]];
    void send('host.set_seat_order', { player_ids: ids });
  };

  const togglePack = (packId: string) => {
    const current = new Set(dd.options.topic_packs);
    if (current.has(packId)) {
      if (current.size <= 1) return;
      current.delete(packId);
    } else {
      current.add(packId);
    }
    void send('host.set_options', { topic_packs: Array.from(current) });
  };

  const ipQuery = selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : '';
  const joinBase = network
    ? `http://${selectedIP || network.primary_ip}:${network.port}`
    : window.location.origin;
  const joinURL = `${joinBase}/join/${party.room_code}`;
  const qrURL = `/api/rooms/${party.room_code}/qr.svg${ipQuery}`;

  const voteSecLeft = Math.ceil(voteMsLeft / 1000);
  const urgentVote = dd.phase === 'vote' && dd.options.vote_mode === 'live' && voteSecLeft > 0 && voteSecLeft <= 5 && !dd.paused;
  const totalVoteMs = Math.max(1000, dd.options.vote_timer_sec * 1000);
  const voteProgressPct = Math.max(0, Math.min(100, (voteMsLeft / totalVoteMs) * 100));

  const leadName = dd.players.find((p) => p.id === dd.lead_player_id)?.name ?? '';
  const speakerName = dd.players.find((p) => p.id === dd.active_speaker_id)?.name ?? '';
  const accusedName = dd.players.find((p) => p.id === dd.accused_player_id)?.name ?? '';
  const moleName = dd.players.find((p) => p.id === dd.mole_player_id)?.name ?? '';
  const ddMeta = party.games.find((g) => g.id === 'deaddrop');

  return (
    <div className="tv-root">
      <AtmosphereCanvas phase={dd.phase} redacted={dd.grid_redacted} urgentVote={urgentVote} />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot" />
          <span className="brand-name">DEAD DROP</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {dd.round_number > 0 && (
            <span className="round-pill">
              {dd.overtime ? `OVERTIME // R${dd.round_number}` : `ROUND ${dd.round_number}`}
            </span>
          )}
          {status !== 'connected' && <span className="status-pill warn">{status.toUpperCase()}</span>}
        </div>

        <div className="tv-controls">
          {ddMeta?.briefing_video && dd.phase !== 'intro' && (
            <button
              type="button"
              className={`btn-hud ${party.tv_overlay === 'briefing' ? 'active-hud' : ''}`}
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'deaddrop',
                })
              }
            >
              🎬 Briefing
            </button>
          )}
          {dd.history && dd.history.length > 0 && (
            <button
              type="button"
              className="btn-hud"
              onClick={() =>
                void send('party.set_tv_overlay', {
                  overlay: party.tv_overlay === 'history' ? 'none' : 'history',
                })
              }
            >
              History ({dd.history.length})
            </button>
          )}
          {dd.phase !== 'lobby' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() =>
                void send('party.set_tv_overlay', {
                  overlay: party.tv_overlay === 'takeover' ? 'none' : 'takeover',
                })
              }
            >
              Takeover QR
            </button>
          )}
          {dd.phase !== 'lobby' && dd.phase !== 'game_over' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() => void send(dd.paused ? 'host.resume' : 'host.pause')}
            >
              {dd.paused ? 'Resume' : 'Pause'}
            </button>
          )}
          <button
            type="button"
            className="btn-hud"
            onClick={() => void send('party.set_audio', { muted: !party.audio_muted })}
          >
            {party.audio_muted ? '🔇 Muted' : '🔊 Audio'}
          </button>
        </div>
      </header>

      {errorMsg && <div className="toast-error">{errorMsg}</div>}

      {/* LOBBY PHASE */}
      {dd.phase === 'lobby' && (
        <main className="tv-lobby">
          <section className="lobby-join-panel">
            <div className="lobby-kicker">SCAN TO JOIN ON YOUR PHONE</div>
            <div className="qr-frame">
              <img src={qrURL} alt={`Join ${party.room_code}`} className="qr-img" />
            </div>
            <div className="lobby-code-display">{party.room_code}</div>
            <div className="lobby-url">{joinURL}</div>
          </section>

          <section className="lobby-roster-panel">
            <div className="panel-head">
              <div>
                <h2>CLOCKWISE SEATING RING ({dd.players.length}/8)</h2>
                <p className="muted">Order seats to match your living-room circle (3–8 players). Host can control everything from their phone!</p>
              </div>
              {dd.players.length >= 2 && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.randomize_seats')}>
                  Shuffle Seats
                </button>
              )}
            </div>

            {dd.players.length === 0 ? (
              <div className="empty-roster">
                <p>Waiting for operatives to scan the QR code…</p>
              </div>
            ) : (
              <div className="lobby-seat-list">
                {dd.players.map((p, idx) => (
                  <div key={p.id} className="lobby-seat-row">
                    <span className="lobby-seat-num">#{idx + 1}</span>
                    <img src={avatarSrc(p.avatar)} alt={p.name} className="lobby-avatar" />
                    <span className="lobby-seat-name">
                      {p.name} {p.id === party.host_player_id ? '👑' : ''}
                    </span>
                    <div className="lobby-seat-actions">
                      <button type="button" className="btn-mini" disabled={idx === 0} onClick={() => moveSeat(idx, -1)}>↑</button>
                      <button type="button" className="btn-mini" disabled={idx === dd.players.length - 1} onClick={() => moveSeat(idx, 1)}>↓</button>
                      <button type="button" className="btn-mini danger" onClick={() => void send('host.kick_player', { player_id: p.id })}>✕</button>
                    </div>
                  </div>
                ))}
              </div>
            )}

            <div className="lobby-options">
              <div className="opt-group">
                <label className="opt-label">TOPIC PACKS ({topicsInfo?.total_grids ?? 80} ORIGINAL GRIDS)</label>
                <div className="pack-chips">
                  {(topicsInfo?.packs ?? []).map((pack) => {
                    const active = dd.options.topic_packs.includes(pack.id);
                    return (
                      <button
                        key={pack.id}
                        type="button"
                        className={`pack-chip ${active ? 'active' : ''}`}
                        onClick={() => togglePack(pack.id)}
                      >
                        {pack.label} <span>({pack.count})</span>
                      </button>
                    );
                  })}
                </div>
              </div>

              <div className="opt-row">
                <div className="opt-control">
                  <span className="opt-label">BURN VOTE TIMER</span>
                  <div className="seg-group">
                    {[15, 20, 30, 45].map((sec) => (
                      <button
                        key={sec}
                        type="button"
                        className={`seg-btn ${dd.options.vote_timer_sec === sec ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { vote_timer_sec: sec })}
                      >
                        {sec}s
                      </button>
                    ))}
                  </div>
                </div>

                <div className="opt-control">
                  <span className="opt-label">WIN TARGET</span>
                  <div className="seg-group">
                    {[3, 5, 7].map((pts) => (
                      <button
                        key={pts}
                        type="button"
                        className={`seg-btn ${dd.options.target_score === pts ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { target_score: pts })}
                      >
                        {pts} pts
                      </button>
                    ))}
                  </div>
                </div>

                <div className="opt-control">
                  <span className="opt-label">SIGNALS</span>
                  <div className="seg-group">
                    <button
                      type="button"
                      className={`seg-btn ${dd.options.clue_mode === 'voice' ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { clue_mode: 'voice' })}
                    >
                      Spoken
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${dd.options.clue_mode === 'typed' ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { clue_mode: 'typed' })}
                    >
                      Typed
                    </button>
                  </div>
                </div>

                <div className="opt-control">
                  <span className="opt-label">SCORING RULES</span>
                  <div className="seg-group">
                    <button
                      type="button"
                      className={`seg-btn ${dd.options.scoring_rules !== 'original' ? 'active' : ''}`}
                      title="House Rules: Wrong burn = Mole +1 & gets 1 decode shot for +1 bonus (max +2); Operatives who voted for Mole always score at least +1"
                      onClick={() => void send('host.set_options', { scoring_rules: 'house' })}
                    >
                      House Rules
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${dd.options.scoring_rules === 'original' ? 'active' : ''}`}
                      title="Original Rules: Wrong burn = Mole +2 immediately (no decode guess); caught & decode = Mole +1 (Operatives 0); caught & miss = Operatives +2"
                      onClick={() => void send('host.set_options', { scoring_rules: 'original' })}
                    >
                      Original Rules
                    </button>
                  </div>
                </div>
              </div>

              <div className="opt-toggles">
                <label className="toggle-pill">
                  <input
                    type="checkbox"
                    checked={dd.options.vote_mode === 'live'}
                    onChange={(e) => void send('host.set_options', { vote_mode: e.target.checked ? 'live' : 'blind' })}
                  />
                  <span>Live Countdown Voting</span>
                </label>
                <label className="toggle-pill">
                  <input
                    type="checkbox"
                    checked={dd.options.custom_round}
                    onChange={(e) => void send('host.set_options', { custom_round: e.target.checked })}
                  />
                  <span>Crowd-Sourced Custom 4×4 Grid</span>
                </label>
                <label className="toggle-pill" title="Official 7–8 player rule: hides the 16-word grid after the final Signal so a caught Mole must decode from memory">
                  <input
                    type="checkbox"
                    checked={dd.options.strict_blackout_7_8p}
                    onChange={(e) => void send('host.set_options', { strict_blackout_7_8p: e.target.checked })}
                  />
                  <span>7–8p Grid Blackout</span>
                </label>
                <label className="toggle-pill">
                  <input
                    type="checkbox"
                    checked={dd.options.skip_intro}
                    onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                  />
                  <span>Skip Briefing Intro</span>
                </label>
              </div>
            </div>

            <div className="lobby-launch-bar">
              <div className="player-count-note">
                {dd.players.length < 3
                  ? `Need ${3 - dd.players.length} more operative${3 - dd.players.length === 1 ? '' : 's'} to launch`
                  : dd.players.length === 3
                    ? `3-Player Mode: 1 Final Decode try · ${dd.options.scoring_rules === 'original' ? 'Original Rules' : 'House Rules'}`
                    : dd.players.length >= 7
                      ? dd.options.strict_blackout_7_8p
                        ? `${dd.players.length}-Player Mode: Cover Grid redacts after final Signal · ${dd.options.scoring_rules === 'original' ? 'Original Rules' : 'House Rules'}`
                        : `${dd.players.length}-Player Mode: Cover Grid stays visible (Blackout off) · ${dd.options.scoring_rules === 'original' ? 'Original Rules' : 'House Rules'}`
                      : `${dd.players.length} Operatives ready · ${dd.options.scoring_rules === 'original' ? 'Original Rules (Wrong burn = Mole +2)' : 'House Rules (Escape +1 / Decode +1 / Mole-voters +1)'}`}
              </div>
              <div className="lobby-launch-actions">
                {ddMeta?.briefing_video && (
                  <button
                    type="button"
                    className="btn-ghost btn-lg"
                    onClick={() => void send('party.briefing_control', { action: 'open', game_id: 'deaddrop' })}
                  >
                    🎬 Watch Briefing
                  </button>
                )}
                <button
                  type="button"
                  className="btn-primary btn-xl"
                  disabled={dd.players.length < 3}
                  onClick={() => void send('host.start_game')}
                >
                  LAUNCH OPERATION ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING INTRO (PLAYS ON TV, CONTROLLED FROM PHONE) */}
      {dd.phase === 'intro' && (
        ddMeta?.briefing_video ? (
          <div className="intro-stage sa-video-intro-stage">
            <TVBriefingPlayer party={party} game={ddMeta} mode="intro" send={send} />
          </div>
        ) : (
          <TVIntro
            state={dd}
            onAdvance={() => void send('host.advance_intro')}
            onSkip={() => void send('host.skip_intro')}
          />
        )
      )}

      {/* CUSTOM GRID BUILDER PHASE */}
      {dd.phase === 'custom_grid' && dd.custom_grid && (
        <main className="tv-stage-centered">
          <div className="custom-grid-banner">
            <span className="intro-kicker">CROWD-SOURCED BRIEFING MATRIX</span>
            <h1>{dd.custom_grid.category}</h1>
            <p className="muted">
              Every player submits {dd.custom_grid.words_per_player} words on their phone to assemble a 16-word Cover Grid.
            </p>
            <div className="custom-progress-ring">
              <strong>{dd.custom_grid.total_unique_words}</strong> / 16 WORDS LOCKED
            </div>
          </div>
          <SeatStrip players={dd.players} phase={dd.phase} targetScore={dd.options.target_score} />
        </main>
      )}

      {/* ACTIVE GAME TABLE */}
      {dd.phase !== 'lobby' && dd.phase !== 'intro' && dd.phase !== 'custom_grid' && (
        <main className="tv-game-layout">
          <section className={`phase-director phase-${dd.phase} ${urgentVote ? 'urgent' : ''}`}>
            <div className="director-text">
              {dd.phase === 'role_reveal' && (
                <>
                  <span className="director-kicker">CLEARANCE CHECK // HOLD TO REVEAL ON YOUR PHONE</span>
                  <h1>Check your secret dossier — confirm when ready ({dd.players.filter((p) => p.ready_role).length}/{dd.players.length})</h1>
                </>
              )}
              {dd.phase === 'clue_turn' && (
                <>
                  <span className="director-kicker">
                    SIGNAL TRANSMISSION // {dd.options.clue_mode === 'voice' ? 'SAY 1 WORD OUT LOUD' : 'TYPE 1 WORD ON PHONE'}
                  </span>
                  <h1>
                    <span className="highlight-amber">{speakerName}&apos;S TURN</span> — Give ONE clue word
                  </h1>
                </>
              )}
              {dd.phase === 'debate' && (
                <>
                  <span className="director-kicker">
                    {dd.grid_redacted ? 'INTERROGATION // 7–8P GRID BLACKOUT ACTIVE' : 'INTERROGATION // OPEN DEBATE'}
                  </span>
                  <h1>Who sounded like the Mole? Discuss aloud before the Burn Vote!</h1>
                </>
              )}
              {dd.phase === 'vote' && (
                <>
                  <span className="director-kicker">
                    {dd.options.vote_mode === 'live'
                      ? 'LIVE BURN VOTE // MOVE YOUR VOTE UNTIL 0s'
                      : 'BLIND BURN VOTE // LOCK IN YOUR SUSPECT'}
                  </span>
                  <h1>
                    {dd.options.vote_mode === 'live'
                      ? urgentVote
                        ? `FINAL SECONDS — LOCK YOUR TARGET (${voteSecLeft}s)`
                        : `TAP ANY SUSPECT ON YOUR PHONE — ${voteSecLeft}s REMAINING`
                      : `Waiting for votes (${dd.players.filter((p) => p.has_voted).length}/${dd.players.length})`}
                  </h1>
                </>
              )}
              {dd.phase === 'tie_break' && (
                <>
                  <span className="director-kicker">DEADLOCK AT THE BUZZER // CELL LEAD DECIDES</span>
                  <h1>
                    TIE VOTE! <span className="highlight-amber">{leadName}</span> breaks the tie between tied suspects
                  </h1>
                </>
              )}
              {dd.phase === 'mole_guess' && (() => {
                const moleEscaped = Boolean(dd.mole_player_id && dd.accused_player_id && dd.accused_player_id !== dd.mole_player_id);
                const remShots = (dd.guesses_allowed ?? 1) - (dd.mole_guesses?.length ?? 0);
                return (
                  <>
                    <span className="director-kicker">
                      {moleEscaped
                        ? `MOLE ESCAPED (+1 PT)! // ${dd.grid_redacted ? 'MEMORY DECODE' : `${remShots} BONUS SHOT(S)`}`
                        : `MOLE CAUGHT! // ${dd.grid_redacted ? 'MEMORY DECODE' : `${remShots} SHOT(S) TO DECODE`}`}
                    </span>
                    <h1>
                      {moleEscaped ? (
                        <>
                          WRONG BURN ({accusedName} was innocent)! <span className="highlight-crimson">{moleName}</span> is THE MOLE — Name the Target for +1 bonus pt!
                        </>
                      ) : (
                        <>
                          <span className="highlight-crimson">{moleName || accusedName}</span> is THE MOLE — Name the Target for +1 pt!
                        </>
                      )}
                    </h1>
                  </>
                );
              })()}
              {dd.phase === 'round_summary' && (
                <>
                  <span className="director-kicker">OPERATION DEBRIEF // TARGET WAS “{dd.target_word}”</span>
                  <h1>
                    {dd.round_outcome === 'mole_escaped_decoded' && (
                      <>
                        TOTAL HEIST! <span className="highlight-crimson">{moleName}</span> escaped &amp; decoded “{dd.target_word}” (+2 pts)
                        {Object.entries(dd.score_deltas ?? {}).some(([id, d]) => id !== dd.mole_player_id && d > 0) && (
                          <> · <span className="highlight-emerald">+1 pt</span> to Mole voters!</>
                        )}
                      </>
                    )}
                    {dd.round_outcome === 'mole_escaped_undetected' && (
                      <>
                        MOLE ESCAPED! <span className="highlight-crimson">{moleName}</span>{' '}
                        {dd.options.scoring_rules === 'original'
                          ? 'escaped undetected (+2 pts)'
                          : 'escaped (+1 pt, missed decode)'}
                        {Object.entries(dd.score_deltas ?? {}).some(([id, d]) => id !== dd.mole_player_id && d > 0) && (
                          <> · <span className="highlight-emerald">+1 pt</span> to Mole voters!</>
                        )}
                      </>
                    )}
                    {dd.round_outcome === 'mole_decoded_target' && (
                      <>
                        TARGET COMPROMISED! <span className="highlight-amber">{moleName}</span> decoded “{dd.target_word}” (+1 pt)
                        {Object.entries(dd.score_deltas ?? {}).some(([id, d]) => id !== dd.mole_player_id && d > 0) && (
                          <> · <span className="highlight-emerald">+1 pt</span> to Mole voters!</>
                        )}
                      </>
                    )}
                    {dd.round_outcome === 'operatives_contained' && (
                      <>MOLE CONTAINED! Every Operative scores <span className="highlight-emerald">+2 points</span></>
                    )}
                  </h1>
                </>
              )}
              {dd.phase === 'game_over' && (
                <>
                  <span className="director-kicker">MISSION COMPLETE // RECORDED IN HALL OF FAME</span>
                  <h1>
                    VICTORY: <span className="highlight-amber">
                      {(dd.winner_ids ?? [])
                        .map((id) => dd.players.find((p) => p.id === id)?.name)
                        .filter(Boolean)
                        .join(' & ')}
                    </span>
                  </h1>
                </>
              )}
            </div>

            <div className="director-actions">
              {dd.phase === 'clue_turn' && dd.options.clue_mode === 'voice' && (
                <button type="button" className="btn-primary" onClick={() => void send('host.advance_clue')}>
                  {speakerName} Spoke ▸
                </button>
              )}
              {dd.phase === 'debate' && (
                <button type="button" className="btn-danger btn-lg" onClick={() => void send('host.start_vote')}>
                  START BURN VOTE ▸
                </button>
              )}
              {dd.phase === 'vote' && dd.options.vote_mode === 'live' && (
                <div className="vote-timer-box">
                  <div className={`vote-clock ${urgentVote ? 'urgent' : ''}`}>{voteSecLeft}s</div>
                  <button
                    type="button"
                    className="btn-ghost"
                    disabled={!dd.votes || Object.keys(dd.votes).length === 0}
                    onClick={() => void send('host.lock_vote')}
                  >
                    Lock Now
                  </button>
                </div>
              )}
              {dd.phase === 'round_summary' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                  {dd.overtime ? 'LAUNCH OVERTIME ROUND ▸' : 'NEXT ROUND ▸'}
                </button>
              )}
              {dd.phase === 'game_over' && (
                <div className="play-again-row">
                  <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.play_again', { keep_seats: true })}>
                    Play Again
                  </button>
                  <button type="button" className="btn-ghost" onClick={() => void send('party.return_home')}>
                    PartyBox Home
                  </button>
                </div>
              )}
            </div>

            {dd.phase === 'vote' && dd.options.vote_mode === 'live' && (
              <div className="vote-progress-track" aria-hidden="true">
                <div
                  className={`vote-progress-fill ${urgentVote ? 'urgent' : ''}`}
                  style={{ width: `${voteProgressPct}%` }}
                />
              </div>
            )}
          </section>

          <div className="tv-grid-stage">
            <CoverGrid
              category={dd.category}
              words={dd.grid_words}
              redacted={dd.grid_redacted}
              targetIndex={dd.target_index}
              missedIndices={dd.missed_word_indices}
            />
          </div>

          <SeatStrip
            players={dd.players}
            phase={dd.phase}
            targetScore={dd.options.target_score}
            clues={dd.clues}
            votes={dd.votes}
            voteTallies={dd.vote_tallies}
            scoreDeltas={dd.score_deltas}
            molePlayerId={dd.mole_player_id}
          />
        </main>
      )}

      {dd.paused && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <span className="intro-kicker">OPERATION STANDBY</span>
            <h2>GAME PAUSED</h2>
            <p className="muted">All timers are frozen. Resume from TV or Host Phone Remote.</p>
            <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.resume')}>
              Resume Operation
            </button>
          </div>
        </div>
      )}

      {party.tv_overlay === 'history' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>MISSION LOG ({dd.history?.length ?? 0} ROUNDS)</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <div className="history-list">
              {(dd.history ?? []).slice().reverse().map((r) => (
                <div key={r.round_number} className="history-item">
                  <div className="history-top">
                    <strong>Round {r.round_number}: {r.category}</strong>
                    <span className="history-target">Target: {r.target_word}</span>
                  </div>
                  <div className="history-meta">
                    Lead: {r.lead_name} · Mole: <strong>{r.mole_name}</strong> · Burned: {r.accused_name}
                    {r.tie_broken ? ' (Tie Broken)' : ''}
                  </div>
                  <div className="history-outcome">{r.outcome.replaceAll('_', ' ').toUpperCase()}</div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {party.tv_overlay === 'takeover' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>SEAT TAKEOVER QR</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <p className="muted">Battery died? Select a player to generate a one-time phone takeover QR.</p>
            <div className="takeover-buttons">
              {dd.players.map((p) => (
                <button key={p.id} type="button" className="btn-ghost" onClick={() => void send('host.create_takeover', { player_id: p.id })}>
                  {p.name}
                </button>
              ))}
            </div>
            {party.active_takeover && (
              <div className="takeover-qr-box">
                <h4>Scan to take over {party.active_takeover.player_name}&apos;s seat</h4>
                <img
                  src={`/api/rooms/${party.room_code}/qr.svg?takeover=${encodeURIComponent(party.active_takeover.token)}${selectedIP ? `&ip=${encodeURIComponent(selectedIP)}` : ''}`}
                  alt="Takeover QR"
                  className="qr-img small"
                />
              </div>
            )}
          </div>
        </div>
      )}
      {upgradeOverlay}
    </div>
  );
}
