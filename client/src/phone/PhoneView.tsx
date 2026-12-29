import { useCallback, useEffect, useRef, useState } from 'react';
import { CoverGrid } from '../components/CoverGrid';
import { UpgradeBanner } from '../components/UpgradeBanner';
import { CancelHeartsPhone } from '../games/cancelhearts/CancelHeartsPhone';
import { CipherGridPhone } from '../games/ciphergrid/CipherGridPhone';
import { LastCluePhone } from '../games/lastclue/LastCluePhone';
import { MidnightSwapPhone } from '../games/midnightswap/MidnightSwapPhone';
import { HighStakesPhone } from '../games/highstakes/HighStakesPhone';
import { RowSixPhone } from '../games/rowsix/RowSixPhone';
import { SecretAIPhone } from '../games/secretai/SecretAIPhone';
import { SpectrumPhone } from '../games/spectrum/SpectrumPhone';
import { WiretapPhone } from '../games/wiretap/WiretapPhone';
import { XLinePhone } from '../games/xline/XLinePhone';
import { RoomClient, apiGetCipherPacks, apiGetLastCluePacks, apiGetSpectrumPacks, apiGetTopics, apiGetVersion, apiGetWiretapPacks, apiRestartServer, apiRoomExists } from '../net/client';
import { PhoneBriefingRemote } from '../party/BriefingPlayer';
import { HostRemoteDrawer } from '../party/HostRemoteDrawer';
import { PartyHomePhone } from '../party/PartyHomePhone';
import { AVATARS, avatarSrc, type CipherPacksInfo, type LastCluePacksInfo, type PartyView, type SpectrumPacksInfo, type TopicsInfo, type WiretapPacksInfo } from '../types';

interface PhoneViewProps {
  initialCode?: string;
  takeoverToken?: string;
}

function tokenStorageKey(code: string): string {
  return `partybox.reconnect.${code.toUpperCase()}`;
}

export function PhoneView({ initialCode = '', takeoverToken = '' }: PhoneViewProps) {
  const [roomCode, setRoomCode] = useState(initialCode.toUpperCase());
  const [name, setName] = useState('');
  const [avatar, setAvatar] = useState(AVATARS[0].id);
  const [joined, setJoined] = useState(false);
  const [party, setParty] = useState<PartyView | null>(null);
  const [topicsInfo, setTopicsInfo] = useState<TopicsInfo | null>(null);
  const [spectrumPacksInfo, setSpectrumPacksInfo] = useState<SpectrumPacksInfo | null>(null);
  const [cipherPacksInfo, setCipherPacksInfo] = useState<CipherPacksInfo | null>(null);
  const [wiretapPacksInfo, setWiretapPacksInfo] = useState<WiretapPacksInfo | null>(null);
  const [lastCluePacksInfo, setLastCluePacksInfo] = useState<LastCluePacksInfo | null>(null);
  const [status, setStatus] = useState<'connecting' | 'connected' | 'reconnecting' | 'closed'>('closed');
  const [errorMsg, setErrorMsg] = useState('');
  const [serverVersion, setServerVersion] = useState('');
  const [restarting, setRestarting] = useState(false);
  const [restartingVersion, setRestartingVersion] = useState('');

  // Dead Drop private phone states
  const [holdingSecret, setHoldingSecret] = useState(false);
  const [showRules, setShowRules] = useState(false);
  const [typedClue, setTypedClue] = useState('');
  const [selectedGuessIdx, setSelectedGuessIdx] = useState<number | null>(null);
  const [memoryGuess, setMemoryGuess] = useState('');
  const [customCategory, setCustomCategory] = useState('');
  const [customInput, setCustomInput] = useState('');
  const [voteSecLeft, setVoteSecLeft] = useState(0);

  const clientRef = useRef<RoomClient | null>(null);
  const bootIdRef = useRef<string>('');

  useEffect(() => {
    void apiGetVersion().then((v) => setServerVersion(v.version)).catch(() => {});
    void apiGetTopics().then(setTopicsInfo).catch(() => {});
    void apiGetSpectrumPacks().then(setSpectrumPacksInfo).catch(() => {});
    void apiGetCipherPacks().then(setCipherPacksInfo).catch(() => {});
    void apiGetWiretapPacks().then(setWiretapPacksInfo).catch(() => {});
    void apiGetLastCluePacks().then(setLastCluePacksInfo).catch(() => {});
  }, []);

  const connectAndJoin = useCallback(
    (code: string, playerName: string, playerAvatar: string, reconnectTok: string, takeoverTok: string) => {
      const cleanCode = code.trim().toUpperCase();
      if (!cleanCode) {
        setErrorMsg('Enter the 4-letter Party Code shown on the TV');
        return;
      }
      clientRef.current?.close();
      setErrorMsg('');

      const client = new RoomClient(
        cleanCode,
        'player',
        '',
        {
          onState: (next) => {
            if (bootIdRef.current && next.boot_id && bootIdRef.current !== next.boot_id) {
              window.location.replace('/join');
              return;
            }
            if (next.boot_id) {
              bootIdRef.current = next.boot_id;
            }
            if (next.version) {
              setServerVersion(next.version);
            }
            setParty(next);
            if (next.self_player_id) {
              setJoined(true);
            }
          },
          onEvent: (ev) => {
            if (ev.kind === 'server_restarting') {
              setRestartingVersion(typeof ev.data?.new_version === 'string' ? ev.data.new_version : '');
              setRestarting(true);
            }
          },
          onStatus: (nextStatus) => {
            setStatus(nextStatus);
            if (nextStatus === 'reconnecting') {
              void apiRoomExists(cleanCode)
                .then((exists) => {
                  if (!exists) {
                    localStorage.removeItem(tokenStorageKey(cleanCode));
                    clientRef.current?.close();
                    clientRef.current = null;
                    setParty(null);
                    setJoined(false);
                    setRoomCode('');
                    setErrorMsg('That party room ended (server restarted). Scan the new TV QR code or enter the new 4-letter code.');
                  }
                })
                .catch(() => {});
            }
          },
          onError: setErrorMsg,
        },
        (c) => {
          const savedTok = reconnectTok || localStorage.getItem(tokenStorageKey(cleanCode)) || '';
          void c
            .send('player.join', {
              name: playerName,
              avatar: playerAvatar,
              reconnect_token: takeoverTok ? '' : savedTok,
              takeover_token: takeoverTok,
            })
            .then((data) => {
              if (data && typeof data.reconnect_token === 'string') {
                localStorage.setItem(tokenStorageKey(cleanCode), data.reconnect_token);
              }
              setJoined(true);
              setErrorMsg('');
            })
            .catch((err: unknown) => {
              if (savedTok && !takeoverTok) {
                localStorage.removeItem(tokenStorageKey(cleanCode));
              }
              setJoined(false);
              setErrorMsg(err instanceof Error ? err.message : 'Unable to join party');
            });
        }
      );

      clientRef.current = client;
      client.connect();
    },
    []
  );

  useEffect(() => {
    const clean = initialCode.trim().toUpperCase();
    if (!clean) return;
    let cancelled = false;
    void apiRoomExists(clean)
      .then((exists) => {
        if (cancelled) return;
        if (!exists) {
          localStorage.removeItem(tokenStorageKey(clean));
          setRoomCode('');
          setErrorMsg('That party room no longer exists. Scan the new TV QR code or enter the 4-letter code shown on TV.');
          return;
        }
        if (takeoverToken) {
          connectAndJoin(clean, '', '', '', takeoverToken);
          return;
        }
        const saved = localStorage.getItem(tokenStorageKey(clean));
        if (saved) {
          connectAndJoin(clean, '', '', saved, '');
        }
      })
      .catch(() => {});
    return () => {
      cancelled = true;
      clientRef.current?.close();
      clientRef.current = null;
    };
  }, [initialCode, takeoverToken, connectAndJoin]);

  const dd = party?.deaddrop;

  useEffect(() => {
    setTypedClue('');
    setSelectedGuessIdx(null);
    setMemoryGuess('');
    setHoldingSecret(false);
  }, [dd?.round_number, dd?.phase, party?.active_game_id]);

  // Clock-skew-proof live countdown anchored to server's vote_remaining_ms!
  useEffect(() => {
    if (!dd || dd.phase !== 'vote' || dd.options.vote_mode !== 'live' || dd.paused) {
      setVoteSecLeft(Math.ceil((dd?.vote_remaining_ms ?? 0) / 1000));
      return;
    }
    const baseRemaining = dd.vote_remaining_ms ?? dd.options.vote_timer_sec * 1000;
    const anchorPerf = performance.now();
    let raf = 0;
    const tick = () => {
      const rem = Math.max(0, baseRemaining - (performance.now() - anchorPerf));
      setVoteSecLeft(Math.ceil(rem / 1000));
      if (rem > 0) raf = window.requestAnimationFrame(tick);
    };
    raf = window.requestAnimationFrame(tick);
    return () => window.cancelAnimationFrame(raf);
  }, [dd?.phase, dd?.options.vote_mode, dd?.options.vote_timer_sec, dd?.vote_ends_at, dd?.vote_remaining_ms, dd?.paused]);

  const send = useCallback(async (type: string, payload?: unknown) => {
    try {
      setErrorMsg('');
      return await clientRef.current?.send(type, payload);
    } catch (err: unknown) {
      setErrorMsg(err instanceof Error ? err.message : 'Action failed');
      return undefined;
    }
  }, []);

  const handleJoinSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) {
      setErrorMsg('Enter your name');
      return;
    }
    connectAndJoin(roomCode, name.trim(), avatar, '', '');
  };

  const handleConfirmRestart = useCallback(() => {
    setRestartingVersion(party?.upgrade?.new_version ?? '');
    setRestarting(true);
    void send('party.restart_server').catch(() => {
      void apiRestartServer().catch(() => {});
    });
  }, [party?.upgrade?.new_version, send]);

  // --- JOIN SCREEN ---
  if (!joined || !party?.self_player_id) {
    return (
      <div className="phone-root">
        <div className="phone-shell join-card">
          <div className="phone-brand">
            PARTYBOX CONSOLE{serverVersion ? ` · v${serverVersion}` : ''}
          </div>
          <h1>JOIN LIVING ROOM</h1>
          <p className="muted">Scan once to play every game—first phone in becomes the TV Remote Host!</p>

          {errorMsg && <div className="phone-error">{errorMsg}</div>}

          <form onSubmit={handleJoinSubmit} className="join-form">
            <label className="field">
              <span>PARTY CODE</span>
              <input
                type="text"
                maxLength={4}
                value={roomCode}
                onChange={(e) => setRoomCode(e.target.value.toUpperCase())}
                placeholder="ABCD"
                autoCapitalize="characters"
                required
              />
            </label>

            <label className="field">
              <span>YOUR NAME</span>
              <input
                type="text"
                maxLength={18}
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Your name"
                autoComplete="off"
                required
              />
            </label>

            <div className="field">
              <span>SELECT PORTRAIT</span>
              <div className="avatar-picker-grid">
                {AVATARS.map((av) => (
                  <button
                    key={av.id}
                    type="button"
                    className={`avatar-pick-btn ${avatar === av.id ? 'selected' : ''}`}
                    onClick={() => setAvatar(av.id)}
                  >
                    <img src={av.src} alt={av.codename} />
                    <span>{av.codename}</span>
                  </button>
                ))}
              </div>
            </div>

            <button type="submit" className="btn-primary btn-block btn-lg">
              JOIN PARTYBOX ▸
            </button>
          </form>
        </div>
      </div>
    );
  }

  const me = party.players.find((p) => p.id === party.self_player_id);
  const activeGameMeta = party.games.find((g) => g.id === party.active_game_id);

  // Dead Drop specific handlers
  const handleCustomSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const words = customInput
      .split(/[\n,]+/)
      .map((s) => s.trim())
      .filter(Boolean);
    void send('player.submit_custom_words', { category: customCategory.trim(), words }).then((res) => {
      if (res !== undefined) setCustomInput('');
    });
  };

  const handleTypedClueSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    void send('player.submit_clue', { word: typedClue.trim() }).then((res) => {
      if (res !== undefined) setTypedClue('');
    });
  };

  const handleGuessSubmit = () => {
    if (!dd?.self) return;
    if (dd.self.guess_from_memory) {
      void send('player.guess_word', { word_text: memoryGuess.trim() });
    } else if (selectedGuessIdx !== null) {
      void send('player.guess_word', { word_index: selectedGuessIdx }).then(() => setSelectedGuessIdx(null));
    }
  };

  return (
    <div className="phone-root">
      <header className="phone-header">
        <div className="phone-me">
          <img src={avatarSrc(me?.avatar ?? 'op-1')} alt={me?.name ?? 'Player'} className="phone-mini-avatar" />
          <div>
            <div className="phone-me-name">
              {me?.name} {party.self_is_host ? '👑' : ''}
            </div>
            <div className="phone-me-sub">
              {activeGameMeta ? activeGameMeta.title : 'PartyBox Home'}
              {dd?.self ? ` · ${dd.self.score}/${dd.options.target_score} pts` : ''}
              {status !== 'connected' ? ` · ${status}` : ''}
            </div>
          </div>
        </div>
        {activeGameMeta && (
          <button type="button" className="btn-mini" onClick={() => setShowRules(true)}>
            ? Rules
          </button>
        )}
      </header>

      {errorMsg && <div className="phone-error">{errorMsg}</div>}

      <main className="phone-main">
        {/* 0. ACTIVE TV VIDEO BRIEFING REMOTE (Overlay mode from Home or Game Lobby!) */}
        {party.tv_overlay === 'briefing' && (
          <PhoneBriefingRemote party={party} mode="overlay" send={send} />
        )}

        {/* 1. PARTYBOX CONSOLE HOME (Host Remote OR Guest Lounge) */}
        {!party.active_game_id && <PartyHomePhone party={party} send={send} />}

        {/* 2. IN-GAME HOST TV REMOTE (Zero-Keyboard Raspberry Pi Control!) */}
        {party.active_game_id && (
          <HostRemoteDrawer
            party={party}
            topicsInfo={topicsInfo}
            spectrumPacksInfo={spectrumPacksInfo}
            cipherPacksInfo={cipherPacksInfo}
            wiretapPacksInfo={wiretapPacksInfo}
            lastCluePacksInfo={lastCluePacksInfo}
            send={send}
          />
        )}

        {/* 3. SECRET AI PHONE CONTROLLER */}
        {party.active_game_id === 'secretai' && party.secretai && (
          <SecretAIPhone party={party} state={party.secretai} send={send} />
        )}

        {/* 4. SPECTRUM DIAL PHONE CONTROLLER */}
        {party.active_game_id === 'spectrum' && party.spectrum && (
          <SpectrumPhone party={party} state={party.spectrum} isHost={party.self_is_host} send={send} />
        )}

        {/* 5. CIPHER GRID PHONE CONTROLLER */}
        {party.active_game_id === 'ciphergrid' && party.ciphergrid && (
          <CipherGridPhone party={party} state={party.ciphergrid} isHost={party.self_is_host} send={send} />
        )}

        {/* 6. WIRETAP PHONE CONTROLLER */}
        {party.active_game_id === 'wiretap' && party.wiretap && (
          <WiretapPhone party={party} state={party.wiretap} isHost={party.self_is_host} send={send} />
        )}

        {/* 7. ROW SIX (TAKE 5) PHONE CONTROLLER */}
        {party.active_game_id === 'rowsix' && party.rowsix && (
          <RowSixPhone party={party} state={party.rowsix} isHost={party.self_is_host} send={send} />
        )}

        {/* 8. X-LINE (TAKE A NUMBER) PHONE CONTROLLER */}
        {party.active_game_id === 'xline' && party.xline && (
          <XLinePhone party={party} state={party.xline} isHost={party.self_is_host} send={send} />
        )}

        {/* 9. CANCELLATION HEARTS PHONE CONTROLLER */}
        {party.active_game_id === 'cancelhearts' && party.cancelhearts && (
          <CancelHeartsPhone party={party} state={party.cancelhearts} isHost={party.self_is_host} send={send} />
        )}

        {/* 10. LAST CLUE STANDING PHONE CONTROLLER */}
        {party.active_game_id === 'lastclue' && party.lastclue && (
          <LastCluePhone party={party} state={party.lastclue} isHost={party.self_is_host} send={send} />
        )}

        {/* 11. MIDNIGHT SWAP PHONE CONTROLLER */}
        {party.active_game_id === 'midnightswap' && party.midnightswap && (
          <MidnightSwapPhone party={party} state={party.midnightswap} isHost={party.self_is_host} send={send} />
        )}

        {/* 12. HIGH STAKES (WITS & WAGERS) PHONE CONTROLLER */}
        {party.active_game_id === 'highstakes' && party.highstakes && (
          <HighStakesPhone party={party} state={party.highstakes} isHost={party.self_is_host} send={send} />
        )}

        {/* 12. DEAD DROP PHONE CONTROLLER */}
        {party.active_game_id === 'deaddrop' && dd && dd.self && (() => {
          const self = dd.self;
          const isMole = self.role === 'mole';
          const canPeekDossier =
            dd.phase === 'role_reveal' ||
            dd.phase === 'clue_turn' ||
            dd.phase === 'debate' ||
            dd.phase === 'vote' ||
            dd.phase === 'tie_break';

          return (
            <>
              {dd.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

              {dd.phase === 'lobby' && (
                <section className="phone-card centered">
                  <span className="intro-kicker">DEAD DROP LOBBY ({dd.players.length}/8)</span>
                  <h2>Operative Standing By</h2>
                  <p className="muted">
                    {party.self_is_host
                      ? 'Use the Host TV Remote above to adjust options and launch!'
                      : 'Waiting for the Host to launch Dead Drop.'}
                  </p>
                </section>
              )}

              {dd.phase === 'intro' && (
                <PhoneBriefingRemote party={party} mode="intro" send={send} />
              )}

              {dd.phase === 'custom_grid' && dd.custom_grid && (
                <section className="phone-card">
                  <span className="intro-kicker">CUSTOM 4×4 MATRIX ({dd.custom_grid.total_unique_words}/16)</span>
                  <h2>Submit {dd.custom_grid.words_per_player} Words</h2>
                  <form onSubmit={handleCustomSubmit} className="join-form">
                    <label className="field">
                      <span>CATEGORY TITLE (OPTIONAL)</span>
                      <input
                        type="text"
                        maxLength={32}
                        value={customCategory}
                        onChange={(e) => setCustomCategory(e.target.value)}
                        placeholder={dd.custom_grid.category}
                      />
                    </label>
                    <label className="field">
                      <span>WORDS (COMMA OR NEWLINE SEPARATED)</span>
                      <textarea
                        rows={3}
                        value={customInput}
                        onChange={(e) => setCustomInput(e.target.value)}
                        placeholder="Word 1, Word 2, Word 3..."
                      />
                    </label>
                    <button type="submit" className="btn-primary btn-block">
                      SUBMIT WORDS ▸
                    </button>
                  </form>
                </section>
              )}

              {canPeekDossier && (
                <section className={`dossier-shield-wrap ${dd.phase === 'role_reveal' ? 'primary' : 'secondary'}`}>
                  <div
                    className={`hold-shield ${holdingSecret ? 'revealed' : ''}`}
                    onPointerDown={(e) => {
                      e.currentTarget.setPointerCapture(e.pointerId);
                      setHoldingSecret(true);
                    }}
                    onPointerUp={() => setHoldingSecret(false)}
                    onPointerCancel={() => setHoldingSecret(false)}
                    onPointerLeave={() => setHoldingSecret(false)}
                    role="button"
                    tabIndex={0}
                  >
                    {!holdingSecret ? (
                      <div className="hold-shield-locked">
                        <div className="shield-icon">◉</div>
                        <strong>PRESS &amp; HOLD TO VIEW SECRET DOSSIER</strong>
                        <span>Release immediately to shield from neighbors</span>
                      </div>
                    ) : (
                      <div className={`dossier-unlocked ${isMole ? 'mole' : 'operative'}`}>
                        <div className="dossier-role-banner">
                          <img src={isMole ? '/art/role-mole.svg' : '/art/role-operative.svg'} alt={isMole ? 'Mole' : 'Operative'} />
                          <div>
                            <span className="dossier-kicker">ROUND {dd.round_number} CLEARANCE</span>
                            <h3>{isMole ? 'YOU ARE THE MOLE' : 'OPERATIVE'}</h3>
                            <p>
                              {dd.grid_redacted
                                ? '7–8P Blackout active — grid is redacted!'
                                : isMole
                                  ? 'No Target highlighted. Blend in and decode it!'
                                  : `Secret Target: ${self.target_word}`}
                            </p>
                          </div>
                        </div>
                        <CoverGrid
                          category={dd.category}
                          words={dd.grid_words}
                          redacted={dd.grid_redacted}
                          targetIndex={self.target_index}
                          compact
                        />
                      </div>
                    )}
                  </div>

                  {dd.phase === 'role_reveal' && (
                    self.can_ready_role ? (
                      <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('player.ready_role')}>
                        CLEARANCE CONFIRMED — READY ✓
                      </button>
                    ) : (
                      <div className="phone-status-ok">✓ Confirmed — waiting on other operatives…</div>
                    )
                  )}
                </section>
              )}

              {dd.phase === 'clue_turn' && (
                <section className="phone-card">
                  {self.can_submit_clue ? (
                    dd.options.clue_mode === 'voice' ? (
                      <>
                        <span className="intro-kicker">YOUR TURN — SPEAK ALOUD</span>
                        <h2>Say ONE Clue Word Out Loud</h2>
                        <button type="button" className="btn-primary btn-block btn-xl" onClick={() => void send('player.submit_clue', {})}>
                          SIGNAL SPOKEN — PASS TURN ▸
                        </button>
                      </>
                    ) : (
                      <>
                        <span className="intro-kicker">YOUR TURN — TYPED SIGNAL</span>
                        <h2>Transmit ONE Word</h2>
                        <form onSubmit={handleTypedClueSubmit} className="join-form">
                          <input
                            type="text"
                            maxLength={28}
                            value={typedClue}
                            onChange={(e) => setTypedClue(e.target.value)}
                            placeholder="Single word (no spaces)"
                            autoComplete="off"
                            required
                          />
                          <button type="submit" className="btn-primary btn-block btn-lg">
                            TRANSMIT SIGNAL ▸
                          </button>
                        </form>
                      </>
                    )
                  ) : (
                    <>
                      <span className="intro-kicker">LISTEN CLOSELY</span>
                      <h2>{dd.players.find((p) => p.id === dd.active_speaker_id)?.name ?? 'Agent'} is speaking…</h2>
                    </>
                  )}
                </section>
              )}

              {dd.phase === 'debate' && (
                <section className="phone-card">
                  <span className="intro-kicker">{dd.grid_redacted ? 'INTERROGATION // GRID REDACTED' : 'INTERROGATION'}</span>
                  <h2>Expose the Mole Aloud</h2>
                  {self.can_ready_vote ? (
                    <button type="button" className="btn-danger btn-block btn-lg" onClick={() => void send('player.ready_vote')}>
                      READY FOR BURN VOTE ▸
                    </button>
                  ) : (
                    <div className="phone-status-ok">✓ Ready for Burn Vote — waiting on room…</div>
                  )}
                </section>
              )}

              {dd.phase === 'vote' && (
                <section className="phone-card vote-card">
                  <div className="phone-vote-head">
                    <div>
                      <span className="intro-kicker">
                        {dd.options.vote_mode === 'live' ? 'LIVE BURN VOTE — SWITCH FREELY' : 'SECRET BURN VOTE'}
                      </span>
                      <h2>Tap Who You Accuse</h2>
                    </div>
                    {dd.options.vote_mode === 'live' && (
                      <div className={`phone-vote-clock ${voteSecLeft <= 5 ? 'urgent' : ''}`}>{voteSecLeft}s</div>
                    )}
                  </div>
                  <div className="suspect-grid">
                    {dd.players
                      .filter((p) => p.id !== self.player_id)
                      .map((p) => {
                        const selected = self.my_vote_target_id === p.id;
                        const liveCount = dd.vote_tallies?.[p.id] ?? 0;
                        return (
                          <button
                            key={p.id}
                            type="button"
                            className={`suspect-btn ${selected ? 'selected' : ''}`}
                            disabled={!self.can_vote}
                            onClick={() => void send('player.cast_vote', { suspect_id: p.id })}
                          >
                            <img src={avatarSrc(p.avatar)} alt={p.name} />
                            <div className="suspect-info">
                              <strong>{p.name}</strong>
                              <span>{selected ? 'YOUR LIVE VOTE' : liveCount > 0 ? `${liveCount} live` : 'Tap to accuse'}</span>
                            </div>
                            {dd.options.vote_mode === 'live' && liveCount > 0 && (
                              <span className="suspect-tally">{liveCount}</span>
                            )}
                          </button>
                        );
                      })}
                  </div>
                </section>
              )}

              {dd.phase === 'tie_break' && (
                <section className="phone-card">
                  {self.can_break_tie ? (
                    <>
                      <span className="intro-kicker">YOU ARE CELL LEAD // TIE-BREAKER</span>
                      <h2>Break the Tie!</h2>
                      <div className="suspect-grid">
                        {dd.players
                          .filter((p) => (self.tied_suspect_ids ?? []).includes(p.id))
                          .map((p) => (
                            <button key={p.id} type="button" className="suspect-btn tie-pick" onClick={() => void send('player.break_tie', { suspect_id: p.id })}>
                              <img src={avatarSrc(p.avatar)} alt={p.name} />
                              <div className="suspect-info">
                                <strong>BURN {p.name.toUpperCase()}</strong>
                                <span>Final tie-breaking call</span>
                              </div>
                            </button>
                          ))}
                      </div>
                    </>
                  ) : (
                    <h2>Cell Lead is breaking the tie…</h2>
                  )}
                </section>
              )}

              {dd.phase === 'mole_guess' && (() => {
                const moleEscaped = Boolean(dd.mole_player_id && dd.accused_player_id && dd.accused_player_id !== dd.mole_player_id);
                return (
                  <section className="phone-card">
                    {self.can_guess_word ? (
                      <>
                        <span className="intro-kicker">
                          {moleEscaped
                            ? `YOU ESCAPED (+1 PT)! // ${self.guesses_remaining} BONUS ATTEMPT${(self.guesses_remaining ?? 1) > 1 ? 'S' : ''}`
                            : `YOU WERE CAUGHT! // ${self.guesses_remaining} ATTEMPT${(self.guesses_remaining ?? 1) > 1 ? 'S' : ''} LEFT`}
                        </span>
                        <h2>{moleEscaped ? 'Decode the Target (+1 Bonus Pt)' : 'Decode the Target (+1 pt)'}</h2>
                      {self.guess_from_memory ? (
                        <div className="join-form">
                          <input
                            type="text"
                            value={memoryGuess}
                            onChange={(e) => setMemoryGuess(e.target.value)}
                            placeholder="Type the secret Target word…"
                            autoComplete="off"
                          />
                          <button type="button" className="btn-danger btn-block btn-lg" disabled={!memoryGuess.trim()} onClick={handleGuessSubmit}>
                            LOCK IN FINAL DECODE ▸
                          </button>
                        </div>
                      ) : (
                        <>
                          <CoverGrid
                            category={dd.category}
                            words={dd.grid_words}
                            missedIndices={self.missed_word_indices}
                            interactive
                            compact
                            selectedIndex={selectedGuessIdx}
                            onSelectWord={setSelectedGuessIdx}
                          />
                          <button type="button" className="btn-danger btn-block btn-lg" disabled={selectedGuessIdx === null} onClick={handleGuessSubmit}>
                            {selectedGuessIdx !== null && dd.grid_words ? `DECODE “${dd.grid_words[selectedGuessIdx]}” ▸` : 'SELECT A CELL ABOVE'}
                          </button>
                        </>
                      )}
                    </>
                  ) : (
                    <h2>
                      {moleEscaped
                        ? `${dd.players.find((p) => p.id === dd.mole_player_id)?.name ?? 'The Mole'} escaped (+1 pt) and is attempting a bonus Final Decode…`
                        : 'Mole is making their Final Decode…'}
                    </h2>
                  )}
                </section>
                );
              })()}

              {(dd.phase === 'round_summary' || dd.phase === 'game_over') && (
                <section className="phone-card centered">
                  <span className="intro-kicker">
                    {dd.phase === 'game_over' ? 'MISSION COMPLETE' : `ROUND ${dd.round_number} COMPLETE`}
                  </span>
                  <h2>Target: {dd.target_word}</h2>
                  <p className="muted">
                    The Mole was <strong>{dd.players.find((p) => p.id === dd.mole_player_id)?.name}</strong>.
                  </p>
                  {(() => {
                    const myDelta = dd.score_deltas?.[self.player_id] ?? 0;
                    if (myDelta <= 0) return null;
                    const spottedBonus = !isMole && myDelta === 1;
                    return (
                      <div className="phone-status-ok" style={{ marginTop: '0.55rem' }}>
                        +{myDelta} pt{myDelta === 1 ? '' : 's'} earned
                        {spottedBonus ? ' — You spotted the Mole!' : '!'}
                      </div>
                    );
                  })()}
                </section>
              )}
            </>
          );
        })()}
      </main>

      {/* ? RULES MODAL */}
      {showRules && activeGameMeta && (
        <div className="modal-backdrop" onClick={() => setShowRules(false)}>
          <div className="drawer-card phone-rules" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>{activeGameMeta.title} RULES</h3>
              <button type="button" className="btn-mini" onClick={() => setShowRules(false)}>✕</button>
            </div>
            <ol className="rules-list">
              {activeGameMeta.how_to_play.map((step, i) => (
                <li key={i}>{step}</li>
              ))}
            </ol>
          </div>
        </div>
      )}

      {/* UPGRADE RESTART POPUP & AUTO-RELOAD OVERLAY */}
      <UpgradeBanner
        upgrade={party.upgrade}
        currentVersion={party.version || serverVersion}
        bootId={party.boot_id}
        restarting={restarting}
        restartingVersion={restartingVersion}
        onConfirmRestart={handleConfirmRestart}
      />
    </div>
  );
}
