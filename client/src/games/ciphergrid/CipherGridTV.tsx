import type {
  CipherGridGameView,
  CipherPacksInfo,
  NetworkInfo,
  PartyView,
} from '../../types';
import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import { avatarSrc } from '../../types';

interface CipherGridTVProps {
  party: PartyView;
  state: CipherGridGameView;
  packsInfo: CipherPacksInfo | null;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STEP 1 OF 4 // SECRET 5×5 KEY MATRIX',
    title: 'Two Handlers Hold the Classified Key',
    body: 'Each team has 1 Handler who holds their phone to privately view which 25 codenames belong to Crimson Cell (9 or 8), Cobalt Cell (8 or 9), Bystanders (7), and the fatal Blackout (1).',
  },
  {
    kicker: 'STEP 2 OF 4 // ONE WORD + NUMBER',
    title: 'Link Multiple Codenames with ONE Clue',
    body: 'On their turn, the Handler transmits ONE single-word clue plus a count (1–9, 0, or ∞ Unlimited). Field Agents earn count + 1 guesses so they can catch up on earlier clues!',
  },
  {
    kicker: 'STEP 3 OF 4 // LIVE FIELD AGENT MARKING',
    title: 'Mark Tiles Live on TV — Then Confirm Reveal',
    body: 'Field Agents tap tiles on their phones to display live suggestion badges on the TV, debate aloud across the couch, then REVEAL TILE—or END TURN after at least 1 guess.',
  },
  {
    kicker: 'STEP 4 OF 4 // AVOID THE BLACKOUT',
    title: 'Clear Your Cell First — Never Hit the Skull',
    body: 'Own agent = keep going! Bystander or enemy agent = turn ends immediately! Tapping The Blackout tile triggers an INSTANT LOSS. Playing 2–3p? Co-op Black Ops pits you against an automated rival cell!',
  },
];

const COORDS_5X5 = [
  'A1', 'B1', 'C1', 'D1', 'E1',
  'A2', 'B2', 'C2', 'D2', 'E2',
  'A3', 'B3', 'C3', 'D3', 'E3',
  'A4', 'B4', 'C4', 'D4', 'E4',
  'A5', 'B5', 'C5', 'D5', 'E5',
];

function formatClueCount(n: number): string {
  if (n === -1) return '∞';
  return String(n);
}

export function CipherGridTV({
  party,
  state,
  packsInfo,
  network,
  selectedIP,
  send,
}: CipherGridTVProps) {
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
    void send('host.set_options', { cipher_packs: Array.from(current) });
  };

  const crimsonPlayers = state.players.filter((p) => p.team === 'crimson');
  const cobaltPlayers = state.players.filter((p) => p.team === 'cobalt');
  const isCoop = state.effective_mode === 'coop';
  const activeTeamName = state.active_team === 'crimson' ? 'CRIMSON CELL' : 'COBALT CELL';

  const playerInitials = (id: string) => {
    const p = state.players.find((pl) => pl.id === id);
    return (p?.name ?? '?').slice(0, 2).toUpperCase();
  };

  return (
    <div className="tv-root cg-tv-root">
      <div className="cg-backdrop" aria-hidden="true" />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot cg-dot" />
          <span className="brand-name">CIPHER GRID</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.turn_number > 0 && (
            <span className="round-pill">TURN {state.turn_number}</span>
          )}
        </div>

        <div className="tv-controls">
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
              Clue Log ({state.history.length})
            </button>
          )}
          {state.phase !== 'intro' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'ciphergrid',
                })
              }
            >
              🎬 Briefing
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
                  {state.effective_mode === 'coop'
                    ? `CO-OP BLACK OPS CELL (${state.players.length}/10)`
                    : `CRIMSON CELL vs COBALT CELL (${state.players.length}/10)`}
                </h2>
                <p className="muted">
                  {state.players.length < 4
                    ? '2–3 players automatically run Co-op Black Ops (1 Handler + Field Agents vs automated Cobalt).'
                    : 'Each team needs 1 Handler (Spymaster) + Field Agents. Tap 🕵️ to assign Handler or ↔ to swap team!'}
                </p>
              </div>
              {state.effective_mode === 'teams' && state.players.length >= 2 && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.balance_teams')}>
                  ⚖ Balance Teams
                </button>
              )}
            </div>

            {state.effective_mode === 'teams' ? (
              <div className="cg-team-columns">
                <div className="cg-team-box crimson">
                  <div className="cg-team-head">
                    <strong>🔴 CRIMSON CELL</strong>
                    <span>{crimsonPlayers.length}</span>
                  </div>
                  <div className="sp-team-list">
                    {crimsonPlayers.map((p) => (
                      <div key={p.id} className="cg-roster-row">
                        <img src={avatarSrc(p.avatar)} alt={p.name} />
                        <div className="cg-roster-meta">
                          <strong>{p.name} {p.id === party.host_player_id ? '👑' : ''}</strong>
                          <span className={p.role === 'handler' ? 'handler-tag' : ''}>
                            {p.role === 'handler' ? '🕵️ HANDLER' : 'Field Agent'}
                          </span>
                        </div>
                        <div className="lobby-seat-actions">
                          {p.role !== 'handler' && (
                            <button
                              type="button"
                              className="btn-mini"
                              onClick={() => void send('host.set_handler', { player_id: p.id })}
                              title="Make Handler"
                            >
                              🕵️
                            </button>
                          )}
                          <button
                            type="button"
                            className="btn-mini"
                            onClick={() => void send('host.switch_team', { player_id: p.id, team: 'cobalt' })}
                            title="Move to Cobalt Cell"
                          >
                            →
                          </button>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>

                <div className="cg-team-box cobalt">
                  <div className="cg-team-head">
                    <strong>🔵 COBALT CELL</strong>
                    <span>{cobaltPlayers.length}</span>
                  </div>
                  <div className="sp-team-list">
                    {cobaltPlayers.map((p) => (
                      <div key={p.id} className="cg-roster-row">
                        <img src={avatarSrc(p.avatar)} alt={p.name} />
                        <div className="cg-roster-meta">
                          <strong>{p.name} {p.id === party.host_player_id ? '👑' : ''}</strong>
                          <span className={p.role === 'handler' ? 'handler-tag' : ''}>
                            {p.role === 'handler' ? '🕵️ HANDLER' : 'Field Agent'}
                          </span>
                        </div>
                        <div className="lobby-seat-actions">
                          {p.role !== 'handler' && (
                            <button
                              type="button"
                              className="btn-mini"
                              onClick={() => void send('host.set_handler', { player_id: p.id })}
                              title="Make Handler"
                            >
                              🕵️
                            </button>
                          )}
                          <button
                            type="button"
                            className="btn-mini"
                            onClick={() => void send('host.switch_team', { player_id: p.id, team: 'crimson' })}
                            title="Move to Crimson Cell"
                          >
                            ←
                          </button>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            ) : (
              <div className="sp-team-list" style={{ marginBottom: '1rem' }}>
                {state.players.map((p) => (
                  <div key={p.id} className="cg-roster-row">
                    <img src={avatarSrc(p.avatar)} alt={p.name} />
                    <div className="cg-roster-meta">
                      <strong>{p.name} {p.id === party.host_player_id ? '👑' : ''}</strong>
                      <span className={p.role === 'handler' ? 'handler-tag' : ''}>
                        {p.role === 'handler' ? '🕵️ HANDLER (SPYMASTER)' : 'Field Agent'}
                      </span>
                    </div>
                    {p.role !== 'handler' && (
                      <button
                        type="button"
                        className="btn-mini"
                        onClick={() => void send('host.set_handler', { player_id: p.id })}
                      >
                        Make Handler 🕵️
                      </button>
                    )}
                  </div>
                ))}
              </div>
            )}

            <div className="lobby-options">
              <div className="opt-group">
                <label className="opt-label">CODENAME PACKS ({packsInfo?.total_words ?? 400} ORIGINAL WORDS)</label>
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

              <div className="opt-row">
                <div className="opt-control">
                  <span className="opt-label">MODE</span>
                  <div className="seg-group">
                    <button
                      type="button"
                      className={`seg-btn ${state.options.mode === 'teams' ? 'active' : ''}`}
                      disabled={state.players.length < 4}
                      onClick={() => void send('host.set_options', { cipher_mode: 'teams' })}
                    >
                      Team Clash (4+)
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${state.options.mode === 'coop' ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { cipher_mode: 'coop' })}
                    >
                      Co-op Black Ops
                    </button>
                  </div>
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
                {state.players.length < 2
                  ? `Need ${2 - state.players.length} more agent to launch`
                  : state.effective_mode === 'coop'
                    ? `${state.players.length} agents ready for Co-op Black Ops (9 targets vs automated Cobalt)`
                    : `Crimson (${crimsonPlayers.length}) vs Cobalt (${cobaltPlayers.length}) · 5×5 Key Matrix ready`}
              </div>
              <div className="lobby-launch-actions">
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() =>
                    void send('party.briefing_control', {
                      action: 'open',
                      game_id: 'ciphergrid',
                    })
                  }
                >
                  🎬 Watch Briefing
                </button>
                <button
                  type="button"
                  className="btn-primary btn-xl"
                  disabled={state.players.length < 2}
                  onClick={() => void send('host.start_game')}
                >
                  LAUNCH CIPHER GRID ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING */}
      {state.phase === 'intro' && (() => {
        const meta = party.games.find((g) => g.id === 'ciphergrid');
        if (meta?.briefing_video) {
          return (
            <div className="intro-stage sa-video-intro-stage">
              <TVBriefingPlayer party={party} game={meta} mode="intro" send={send} />
            </div>
          );
        }
        const slide = INTRO_SLIDES[Math.min(state.intro_stage, INTRO_SLIDES.length - 1)];
        return (
          <main className="tv-stage-centered">
            <div className="sp-intro-card cg-intro-card">
              <span className="intro-kicker">{slide.kicker}</span>
              <h1>{slide.title}</h1>
              <p className="muted sp-intro-body">{slide.body}</p>
            </div>
          </main>
        );
      })()}

      {/* ACTIVE 5x5 COMMAND TABLE */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="cg-tv-stage">
          {/* Top Dual-Faction Remaining Counters */}
          <section className="cg-scoreboard">
            <div className={`cg-score-card crimson ${state.active_team === 'crimson' && state.phase !== 'game_over' ? 'active' : ''}`}>
              <div className="cg-score-head">
                <div>
                  <span className="cg-team-kicker">
                    🔴 {isCoop ? 'CRIMSON CO-OP CELL' : 'CRIMSON CELL'}
                  </span>
                  <div className="sp-score-roster">
                    {crimsonPlayers.map((p) => (
                      <span key={p.id} className={p.role === 'handler' ? 'psychic-pill' : ''}>
                        {p.role === 'handler' ? '🕵️ ' : ''}{p.name}
                      </span>
                    ))}
                  </div>
                </div>
                <div className="cg-rem-box">
                  <strong>{state.crimson_remaining}</strong>
                  <span>LEFT</span>
                </div>
              </div>
            </div>

            {/* Central Clue / Turn Status Banner */}
            <div className={`cg-director-center team-${state.active_team ?? 'crimson'}`}>
              {state.phase === 'clue_turn' && (
                <>
                  <span className="director-kicker">{activeTeamName} // HANDLER ENCODING</span>
                  <h2>
                    🕵️ <span className="highlight-amber">{state.active_handler_name}</span> is composing a clue…
                  </h2>
                </>
              )}
              {state.phase === 'guess_turn' && (
                <>
                  <span className="director-kicker">
                    {activeTeamName} GUESSING //{' '}
                    {state.guesses_allowed === -1
                      ? `${state.guesses_made} GUESSED · UNLIMITED`
                      : `${state.guesses_made} / ${state.guesses_allowed} GUESSES USED`}
                  </span>
                  <div className="cg-clue-display">
                    <span className="cg-clue-word">{state.current_clue_word}</span>
                    <span className="cg-clue-num">{formatClueCount(state.current_clue_count)}</span>
                    {state.guesses_made >= 1 && (
                      <button
                        type="button"
                        className="btn-ghost"
                        onClick={() => void send('host.pass_turn')}
                      >
                        End Turn ▸
                      </button>
                    )}
                  </div>
                </>
              )}
              {state.phase === 'game_over' && (
                <>
                  <span className="director-kicker">
                    {state.win_reason === 'blackout_triggered'
                      ? '☠ BLACKOUT TRIGGERED — INSTANT LOSS'
                      : 'OPERATION COMPLETE // RECORDED IN HALL OF FAME'}
                  </span>
                  <div className="cg-gameover-bar">
                    <h2>
                      {isCoop ? (
                        state.coop_won
                          ? `🏆 CO-OP VICTORY — ${state.coop_rating}!`
                          : `☠ MISSION COMPROMISED`
                      ) : (
                        state.winner_team === 'crimson'
                          ? '🔴 CRIMSON CELL WINS!'
                          : '🔵 COBALT CELL WINS!'
                      )}
                    </h2>
                    <div className="play-again-row">
                      <button
                        type="button"
                        className="btn-primary"
                        onClick={() => void send('host.play_again', { keep_seats: true })}
                      >
                        Play Again (Rotate Handlers)
                      </button>
                      <button
                        type="button"
                        className="btn-ghost"
                        onClick={() => void send('party.return_home')}
                      >
                        PartyBox Home
                      </button>
                    </div>
                  </div>
                </>
              )}
            </div>

            <div className={`cg-score-card cobalt ${state.active_team === 'cobalt' && state.phase !== 'game_over' ? 'active' : ''}`}>
              <div className="cg-score-head">
                <div className="cg-rem-box">
                  <strong>{state.cobalt_remaining}</strong>
                  <span>LEFT</span>
                </div>
                <div style={{ textAlign: 'right' }}>
                  <span className="cg-team-kicker">
                    {isCoop ? 'AUTOMATED COBALT 🔵' : 'COBALT CELL 🔵'}
                  </span>
                  <div className="sp-score-roster" style={{ justifyContent: 'flex-end' }}>
                    {isCoop ? (
                      <span>Uncovers 1 agent each turn</span>
                    ) : (
                      cobaltPlayers.map((p) => (
                        <span key={p.id} className={p.role === 'handler' ? 'psychic-pill' : ''}>
                          {p.role === 'handler' ? '🕵️ ' : ''}{p.name}
                        </span>
                      ))
                    )}
                  </div>
                </div>
              </div>
            </div>
          </section>

          {/* 5x5 Codename Board */}
          <section className="cg-board-grid" aria-label="5 by 5 Cipher Grid">
            {(state.tiles ?? []).map((tile) => {
              const postGameUnrevealed = state.phase === 'game_over' && !tile.revealed;
              const isLast = state.last_reveal?.index === tile.index;
              return (
                <div
                  key={tile.index}
                  className={[
                    'cg-tile',
                    `color-${tile.color}`,
                    tile.revealed ? 'revealed' : 'unrevealed',
                    postGameUnrevealed ? 'postgame-peek' : '',
                    isLast ? 'last-revealed' : '',
                    (tile.marked_by?.length ?? 0) > 0 ? 'marked' : '',
                  ]
                    .filter(Boolean)
                    .join(' ')}
                >
                  <div className="cg-tile-top">
                    <span className="cg-tile-coord">{COORDS_5X5[tile.index]}</span>
                    {tile.revealed && (
                      <span className="cg-tile-stamp">
                        {tile.color === 'crimson'
                          ? 'CRIMSON'
                          : tile.color === 'cobalt'
                            ? 'COBALT'
                            : tile.color === 'blackout'
                              ? '☠ BLACKOUT'
                              : 'BYSTANDER'}
                      </span>
                    )}
                    {postGameUnrevealed && (
                      <span className="cg-tile-stamp subtle">
                        {tile.color === 'blackout' ? '☠' : tile.color.toUpperCase()}
                      </span>
                    )}
                  </div>

                  <div className="cg-tile-word">{tile.word}</div>

                  {(tile.marked_by?.length ?? 0) > 0 && !tile.revealed && (
                    <div className="cg-tile-marks">
                      {tile.marked_by!.map((pid) => (
                        <span key={pid} className="cg-mark-chip">
                          {playerInitials(pid)}
                        </span>
                      ))}
                    </div>
                  )}
                </div>
              );
            })}
          </section>
        </main>
      )}

      {/* PAUSE MODAL */}
      {state.paused && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <span className="intro-kicker">OPERATION STANDBY</span>
            <h2>GAME PAUSED</h2>
            <p className="muted">Resume from the TV or Host Phone Remote.</p>
            <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.resume')}>
              Resume Operation
            </button>
          </div>
        </div>
      )}

      {/* CLUE HISTORY LOG */}
      {party.tv_overlay === 'history' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>CLUE LOG ({state.history?.length ?? 0} TURNS)</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <div className="history-list">
              {(state.history ?? []).slice().reverse().map((r) => (
                <div key={r.turn_number} className="history-item">
                  <div className="history-top">
                    <strong>
                      {r.team === 'crimson' ? '🔴' : '🔵'} {r.word} · {formatClueCount(r.count)}
                    </strong>
                    <span className="history-target">Handler: {r.handler_name}</span>
                  </div>
                  <div className="history-meta">
                    {(r.reveals ?? []).length === 0
                      ? 'No tiles revealed'
                      : r.reveals!.map((rv) => `${rv.word} (${rv.color})`).join(' · ')}
                  </div>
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
