import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import type {
  NetworkInfo,
  PartyView,
  WiretapGameView,
  WiretapPacksInfo,
  WiretapStationScoreboard,
  WiretapTransmission,
} from '../../types';
import { avatarSrc } from '../../types';

interface WiretapTVProps {
  party: PartyView;
  state: WiretapGameView;
  packsInfo: WiretapPacksInfo | null;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STEP 1 OF 4 // 4 SECRET KEYWORDS PER STATION',
    title: 'Guard Your Station’s 4 Numbered Keywords',
    body: 'Amber Station and Emerald Station each share 4 secret Keywords (#1–#4) visible ONLY on their own phones behind a Press-and-Hold shield. Never say them out loud!',
  },
  {
    kicker: 'STEP 2 OF 4 // SECRET 3-DIGIT CODE CARDS',
    title: 'Encode 3 Clues — Clear to Allies, Cryptic to Rivals',
    body: 'Each round, rotating Encryptors privately receive a 3-digit code (like 4·1·3) and transmit 3 clues simultaneously—one for each digit in exact order.',
  },
  {
    kicker: 'STEP 3 OF 4 // THE 4-COLUMN DOSSIER WALL',
    title: 'Decode Your Own & Intercept Your Rivals (Round 2+)',
    body: 'Round 1 has NO interceptions so stations build clue history first. From Round 2 onward, every resolved clue files into columns #1–#4 on the TV so rivals can deduce patterns and INTERCEPT!',
  },
  {
    kicker: 'STEP 4 OF 4 // 2 INTERCEPTS TO WIN · 2 FAULTS TO LOSE',
    title: 'Crack Their Code Before Your Signal Breaks',
    body: 'Crack the opposing code twice = 2 Intercept Tokens = WIN! Miss your own code twice = 2 Static Faults = LOSS! At 3 players, 1 Solo Wiretapper hunts 2 Intercepts in 5 rounds.',
  },
];

function formatCode(code?: number[]): string {
  if (!code || code.length !== 3) return '? · ? · ?';
  return code.join(' · ');
}

export function WiretapTV({
  party,
  state,
  packsInfo,
  network,
  selectedIP,
  send,
}: WiretapTVProps) {
  const ipQuery = selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : '';
  const joinBase = network
    ? `http://${selectedIP || network.primary_ip}:${network.port}`
    : window.location.origin;
  const joinURL = `${joinBase}/join/${party.room_code}`;
  const qrURL = `/api/rooms/${party.room_code}/qr.svg${ipQuery}`;

  const togglePack = (packId: string) => {
    const current = new Set(state.options.packs);
    if (current.has(packId)) {
      if (current.size <= 1) return;
      current.delete(packId);
    } else {
      current.add(packId);
    }
    void send('host.set_options', { wiretap_packs: Array.from(current) });
  };

  const amberPlayers = state.players.filter((p) => p.team === 'amber');
  const emeraldPlayers = state.players.filter((p) => p.team === 'emerald');
  const isSolo = state.effective_mode === 'solo';
  const wtMeta = party.games.find((g) => g.id === 'wiretap');

  const renderStationPanel = (
    station: WiretapStationScoreboard,
    tx: WiretapTransmission | undefined,
    stationPlayers: typeof amberPlayers,
    label: string,
    accent: 'amber' | 'emerald'
  ) => (
    <section className={`wt-station-panel ${accent}`}>
      <div className="wt-station-header">
        <div>
          <span className="wt-station-kicker">{label}</span>
          <div className="sp-score-roster">
            {stationPlayers.map((p) => (
              <span key={p.id} className={p.is_encryptor ? 'psychic-pill' : ''}>
                {p.is_encryptor ? '📡 ' : ''}{p.name}
              </span>
            ))}
          </div>
        </div>
        <div className="wt-tokens-row">
          <div className="wt-token-pill intercept" title="Intercept Tokens (2 to Win)">
            <span>🎯 INT</span>
            <strong>{station.intercepts}/2</strong>
          </div>
          {!isSolo && (
            <div className="wt-token-pill fault" title="Miscommunication Faults (2 to Lose)">
              <span>⚡ FLT</span>
              <strong>{station.faults}/2</strong>
            </div>
          )}
        </div>
      </div>

      {/* Active Round Transmission Box */}
      {tx && (
        <div className={`wt-tx-box ${state.phase}`}>
          {state.phase === 'encrypt' && (
            <div className="wt-tx-status">
              <span>📡 Encryptor: <strong>{tx.encryptor_name}</strong></span>
              <span className={`wt-badge ${tx.submitted ? 'ok' : 'wait'}`}>
                {tx.submitted ? '✓ 3 CLUES LOCKED' : 'ENCODING…'}
              </span>
            </div>
          )}

          {state.phase === 'decode' && (
            <>
              <div className="wt-tx-clues">
                {(tx.clues ?? []).map((clue, idx) => (
                  <div key={idx} className="wt-clue-chip">
                    <span>{['A', 'B', 'C'][idx]}</span>
                    <strong>{clue}</strong>
                  </div>
                ))}
              </div>
              <div className="wt-tx-locks">
                <span className={`wt-badge ${tx.decode_locked ? 'ok' : 'wait'}`}>
                  {tx.decode_locked ? '✓ OWN DECODE LOCKED' : 'AWAITING DECODE…'}
                </span>
                {state.round_number >= 2 ? (
                  <span className={`wt-badge ${tx.intercept_locked ? 'ok' : 'wait'}`}>
                    {tx.intercept_locked ? '✓ RIVAL INTERCEPT LOCKED' : 'AWAITING INTERCEPT…'}
                  </span>
                ) : (
                  <span className="wt-badge muted-b">ROUND 1: NO INTERCEPT</span>
                )}
              </div>
            </>
          )}

          {(state.phase === 'round_reveal' || state.phase === 'keyword_tiebreak' || state.phase === 'game_over') && (
            <>
              <div className="wt-reveal-top">
                <span className="wt-true-code">CODE: <strong>{formatCode(tx.code)}</strong></span>
                <div className="wt-tx-locks">
                  <span className={`wt-badge ${tx.decode_correct ? 'ok' : 'fail'}`}>
                    {tx.decode_correct
                      ? `✓ DECODED (${formatCode(tx.decode_guess)})`
                      : `✕ FAULT (${formatCode(tx.decode_guess)})`}
                  </span>
                  {state.round_number >= 2 && tx.intercept_locked && (
                    <span className={`wt-badge ${tx.intercept_right ? 'intercept-hit' : 'muted-b'}`}>
                      {tx.intercept_right
                        ? `🎯 INTERCEPTED! (${formatCode(tx.intercept_guess)})`
                        : `RIVAL MISSED (${formatCode(tx.intercept_guess)})`}
                    </span>
                  )}
                </div>
              </div>
              <div className="wt-tx-clues compact">
                {(tx.clues ?? []).map((clue, idx) => (
                  <div key={idx} className="wt-clue-chip">
                    <span>#{tx.code?.[idx] ?? '?'}</span>
                    <strong>{clue}</strong>
                  </div>
                ))}
              </div>
            </>
          )}
        </div>
      )}

      {/* Permanent 4-Column Clue Dossier Wall (#1..#4) */}
      <div className="wt-dossier-wall">
        {[0, 1, 2, 3].map((colIdx) => {
          const entries = station.dossier_columns[colIdx] ?? [];
          const revealedKeyword = station.keywords?.[colIdx];
          return (
            <div key={colIdx} className="wt-dossier-col">
              <div className="wt-col-head">
                <span className="wt-col-num">#{colIdx + 1}</span>
                {revealedKeyword && <strong className="wt-col-kw">{revealedKeyword}</strong>}
              </div>
              <div className="wt-col-list">
                {entries.length === 0 ? (
                  <span className="wt-col-empty">—</span>
                ) : (
                  entries.map((word, wi) => (
                    <div key={wi} className="wt-col-clue">{word}</div>
                  ))
                )}
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );

  return (
    <div className="tv-root wt-tv-root">
      <div className="wt-backdrop" aria-hidden="true" />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot wt-dot" />
          <span className="brand-name">WIRETAP</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.round_number > 0 && (
            <span className="round-pill">
              ROUND {state.round_number} / {state.max_rounds}
            </span>
          )}
        </div>

        <div className="tv-controls">
          {wtMeta?.briefing_video && state.phase !== 'intro' && (
            <button
              type="button"
              className={`btn-hud ${party.tv_overlay === 'briefing' ? 'active-hud' : ''}`}
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'wiretap',
                })
              }
            >
              🎬 Briefing
            </button>
          )}
          {state.history && state.history.length > 0 && (
            <button
              type="button"
              className="btn-hud"
              onClick={() =>
                void send('party.set_tv_overlay', {
                  overlay: party.tv_overlay === 'history' ? 'none' : 'history',
                })
              }
            >
              Log ({state.history.length})
            </button>
          )}
          {state.phase !== 'lobby' && (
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
          {state.phase !== 'lobby' && state.phase !== 'game_over' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() => void send(state.paused ? 'host.resume' : 'host.pause')}
            >
              {state.paused ? 'Resume' : 'Pause'}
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

      {/* LOBBY PHASE */}
      {state.phase === 'lobby' && (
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
                <h2>
                  {state.effective_mode === 'solo'
                    ? `3P SOLO WIRETAPPER MODE (${state.players.length}/8)`
                    : `AMBER STATION vs EMERALD STATION (${state.players.length}/8)`}
                </h2>
                <p className="muted">
                  {state.players.length === 3
                    ? '2 players form Amber Station vs 1 Solo Wiretapper hunting 2 Intercepts in 5 rounds!'
                    : 'Click any player to switch stations, or tap Balance Stations (3–8 players).'}
                </p>
              </div>
              {state.players.length >= 3 && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.balance_teams')}>
                  ⚖ Balance Stations
                </button>
              )}
            </div>

            <div className="wt-team-columns">
              <div className="wt-team-box amber">
                <div className="sp-team-head">
                  <strong>🟡 AMBER STATION</strong>
                  <span>{amberPlayers.length}</span>
                </div>
                <div className="sp-team-list">
                  {amberPlayers.map((p) => (
                    <button
                      key={p.id}
                      type="button"
                      className="sp-team-player"
                      onClick={() => void send('host.switch_team', { player_id: p.id, team: 'emerald' })}
                    >
                      <img src={avatarSrc(p.avatar)} alt={p.name} />
                      <span>{p.name} {p.id === party.host_player_id ? '👑' : ''}</span>
                      <em>→ {isSolo ? 'Wiretapper' : 'Emerald'}</em>
                    </button>
                  ))}
                </div>
              </div>

              <div className="wt-team-box emerald">
                <div className="sp-team-head">
                  <strong>🟢 {isSolo ? 'SOLO WIRETAPPER' : 'EMERALD STATION'}</strong>
                  <span>{emeraldPlayers.length}</span>
                </div>
                <div className="sp-team-list">
                  {emeraldPlayers.map((p) => (
                    <button
                      key={p.id}
                      type="button"
                      className="sp-team-player"
                      onClick={() => void send('host.switch_team', { player_id: p.id, team: 'amber' })}
                    >
                      <img src={avatarSrc(p.avatar)} alt={p.name} />
                      <span>{p.name} {p.id === party.host_player_id ? '👑' : ''}</span>
                      <em>← Amber</em>
                    </button>
                  ))}
                </div>
              </div>
            </div>

            <div className="lobby-options">
              <div className="opt-group">
                <label className="opt-label">KEYWORD PACKS ({packsInfo?.total_words ?? 400} ORIGINAL KEYWORDS)</label>
                <div className="pack-chips">
                  {(packsInfo?.packs ?? []).map((pack) => {
                    const active = state.options.packs.includes(pack.id);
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

              <div className="opt-toggles">
                <label className="toggle-pill">
                  <input
                    type="checkbox"
                    checked={state.options.skip_intro}
                    onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                  />
                  <span>Skip Briefing Intro</span>
                </label>
              </div>
            </div>

            <div className="lobby-launch-bar">
              <div className="player-count-note">
                {state.players.length < 3
                  ? `Need ${3 - state.players.length} more agent${3 - state.players.length === 1 ? '' : 's'} to launch (3–8 players)`
                  : isSolo
                    ? '3-Player Solo Wiretapper: Amber Station (2) vs Wiretapper (1) over 5 rounds'
                    : `Amber (${amberPlayers.length}) vs Emerald (${emeraldPlayers.length}) · 2 Intercepts to Win`}
              </div>
              <div className="lobby-launch-actions">
                {wtMeta?.briefing_video && (
                  <button
                    type="button"
                    className="btn-ghost btn-lg"
                    onClick={() => void send('party.briefing_control', { action: 'open', game_id: 'wiretap' })}
                  >
                    🎬 Watch Briefing
                  </button>
                )}
                <button
                  type="button"
                  className="btn-primary btn-xl"
                  disabled={state.players.length < 3}
                  onClick={() => void send('host.start_game')}
                >
                  LAUNCH WIRETAP ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING INTRO (PLAYS ON TV, CONTROLLED FROM PHONE) */}
      {state.phase === 'intro' && (
        wtMeta?.briefing_video ? (
          <div className="intro-stage sa-video-intro-stage">
            <TVBriefingPlayer party={party} game={wtMeta} mode="intro" send={send} />
          </div>
        ) : (() => {
          const slide = INTRO_SLIDES[Math.min(state.intro_stage, INTRO_SLIDES.length - 1)];
          return (
            <main className="tv-stage-centered">
              <div className="sp-intro-card wt-intro-card">
                <span className="intro-kicker">{slide.kicker}</span>
                <h1>{slide.title}</h1>
                <p className="muted sp-intro-body">{slide.body}</p>
                <div className="cg-intro-legend">
                  <span className="wt-legend-pill amber">🟡 4 SECRET KEYWORDS</span>
                  <span className="wt-legend-pill code">3-DIGIT CODE (4·1·3)</span>
                  <span className="wt-legend-pill emerald">🎯 2 INTERCEPTS = WIN</span>
                  <span className="wt-legend-pill fault">⚡ 2 FAULTS = LOSS</span>
                </div>
                <div className="play-again-row" style={{ justifyContent: 'center', marginTop: '1.25rem' }}>
                  <button type="button" className="btn-ghost" onClick={() => void send('host.skip_intro')}>
                    Skip Intro
                  </button>
                  <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.advance_intro')}>
                    {state.intro_stage >= INTRO_SLIDES.length - 1 ? 'OPEN FREQUENCIES ▸' : 'NEXT ▸'}
                  </button>
                </div>
              </div>
            </main>
          );
        })()
      )}

      {/* ACTIVE CRYPTOLOGY WALL */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="wt-tv-stage">
          <section className="phase-director wt-director">
            <div className="director-text">
              {state.phase === 'encrypt' && (
                <>
                  <span className="director-kicker">ROUND {state.round_number} // SIMULTANEOUS ENCRYPTION</span>
                  <h1>
                    Encryptors: hold your phone to see your 3-digit code &amp; transmit 3 clues!
                  </h1>
                </>
              )}
              {state.phase === 'decode' && (
                <>
                  <span className="director-kicker">
                    ROUND {state.round_number} // {state.round_number === 1 ? 'ROUND 1 — OWN DECODE ONLY (NO INTERCEPT)' : 'DECODE YOUR OWN & INTERCEPT YOUR RIVALS'}
                  </span>
                  <h1>
                    {state.round_number === 1
                      ? 'Teammates: crack your Encryptor’s 3-digit code on your phone!'
                      : 'Check the 4-Column Dossier Wall — submit your Decode & Intercept guesses!'}
                  </h1>
                </>
              )}
              {state.phase === 'round_reveal' && (
                <>
                  <span className="director-kicker">ROUND {state.round_number} DECRYPTED // DOSSIER WALL UPDATED</span>
                  <h1>Codes revealed &amp; clues permanently filed into Columns #1–#4!</h1>
                </>
              )}
              {state.phase === 'keyword_tiebreak' && (
                <>
                  <span className="director-kicker">DEADLOCKED SCORE // OFFICIAL KEYWORD CRACK TIEBREAKER</span>
                  <h1>Both stations: submit your guesses for the opponent’s 4 Secret Keywords (#1–#4)!</h1>
                </>
              )}
              {state.phase === 'game_over' && (
                <>
                  <span className="director-kicker">
                    TRANSMISSION COMPLETE // ALL SECRET KEYWORDS DECLASSIFIED
                  </span>
                  <h1>
                    {state.shared_victory
                      ? '🤝 SHARED VICTORY — DEADLOCKED AFTER TIEBREAKER!'
                      : state.winner_team === 'amber'
                        ? '🟡 AMBER STATION WINS!'
                        : isSolo
                          ? '🟢 SOLO WIRETAPPER CRACKED THE FREQUENCY!'
                          : '🟢 EMERALD STATION WINS!'}
                  </h1>
                </>
              )}
            </div>

            <div className="director-actions">
              {state.phase === 'round_reveal' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                  ROUND {state.round_number + 1} ▸
                </button>
              )}
              {state.phase === 'game_over' && (
                <div className="play-again-row">
                  <button
                    type="button"
                    className="btn-primary btn-lg"
                    onClick={() => void send('host.play_again', { keep_seats: true })}
                  >
                    Play Again
                  </button>
                  <button type="button" className="btn-ghost" onClick={() => void send('party.return_home')}>
                    PartyBox Home
                  </button>
                </div>
              )}
            </div>
          </section>

          {/* Dual-Station (or 3p Solo) Dossier Wall */}
          <div className={`wt-stations-grid ${isSolo ? 'solo' : 'dual'}`}>
            {renderStationPanel(state.amber, state.amber_tx, amberPlayers, '🟡 AMBER STATION', 'amber')}
            {!isSolo ? (
              renderStationPanel(state.emerald, state.emerald_tx, emeraldPlayers, '🟢 EMERALD STATION', 'emerald')
            ) : (
              <section className="wt-station-panel emerald solo-panel">
                <div className="wt-station-header">
                  <div>
                    <span className="wt-station-kicker">🟢 SOLO WIRETAPPER</span>
                    <div className="sp-score-roster">
                      {emeraldPlayers.map((p) => (
                        <span key={p.id} className="psychic-pill">🎧 {p.name}</span>
                      ))}
                    </div>
                  </div>
                  <div className="wt-token-pill intercept">
                    <span>🎯 INT</span>
                    <strong>{state.emerald.intercepts}/2</strong>
                  </div>
                </div>
                <p className="muted" style={{ marginTop: '0.75rem' }}>
                  Reach <strong>2 Intercept Tokens</strong> before Round 5 ends to win! Any Amber miscommunication hands +1 Intercept straight to the Wiretapper.
                </p>
              </section>
            )}
          </div>
        </main>
      )}

      {/* PAUSE MODAL */}
      {state.paused && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <span className="intro-kicker">FREQUENCY STANDBY</span>
            <h2>GAME PAUSED</h2>
            <p className="muted">Resume from TV or Host Phone Remote.</p>
            <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.resume')}>
              Resume Broadcast
            </button>
          </div>
        </div>
      )}

      {/* LOG */}
      {party.tv_overlay === 'history' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>TRANSMISSION LOG ({state.history?.length ?? 0} ROUNDS)</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <div className="history-list">
              {(state.history ?? []).slice().reverse().map((r) => (
                <div key={r.round_number} className="history-item">
                  <div className="history-top">
                    <strong>Round {r.round_number}</strong>
                    <span className="history-target">
                      {r.amber ? `Amber ${formatCode(r.amber.code)}` : ''}
                      {r.emerald ? ` · Emerald ${formatCode(r.emerald.code)}` : ''}
                    </span>
                  </div>
                  {r.amber && (
                    <div className="history-meta">
                      🟡 Amber ({r.amber.encryptor_name}): {(r.amber.clues ?? []).join(' / ')}
                    </div>
                  )}
                  {r.emerald && (
                    <div className="history-meta">
                      🟢 Emerald ({r.emerald.encryptor_name}): {(r.emerald.clues ?? []).join(' / ')}
                    </div>
                  )}
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* TAKEOVER QR */}
      {party.tv_overlay === 'takeover' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>SEAT TAKEOVER QR</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <p className="muted">Select a player to generate a one-time phone takeover QR.</p>
            <div className="takeover-buttons">
              {state.players.map((p) => (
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
    </div>
  );
}
