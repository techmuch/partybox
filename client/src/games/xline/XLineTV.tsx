import type { NetworkInfo, PartyView, RowSixCard, XLineGameView } from '../../types';
import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import { avatarSrc } from '../../types';
import { boltTier } from '../rowsix/RowSixTV';

interface XLineTVProps {
  party: PartyView;
  state: XLineGameView;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STEP 1 OF 4 // 3 VARIABLE LANES (CAP 3 · 4 · 5)',
    title: 'Three Shrinking Center Lanes — 8 Cards in Hand',
    body: 'Unlike Row Six, X-Line has 3 center lanes with strict capacities: Row 1 holds only 3 cards, Row 2 holds 4, and Row 3 holds 5! Overflowing any lane sends those cards INTO YOUR HAND.',
  },
  {
    kicker: 'STEP 2 OF 4 // YOUR PERSONAL X-LINE',
    title: 'Take a Lane → Feed 1 Card into Your X-Line',
    body: 'Whenever you take a lane into your hand (by overflow or playing too low), you MUST place 1 card from your hand face-up into your personal ascending X-Line.',
  },
  {
    kicker: 'STEP 3 OF 4 // FEAR THE 2× SURGE BREAK',
    title: 'Breaking Your X-Line Costs DOUBLE Bolts!',
    body: 'If you place a card LOWER than the end of your personal X-Line, all cards in your X-Line shatter into your 2× Surge Pile—scoring DOUBLE Hazard Bolts at round end!',
  },
  {
    kicker: 'STEP 4 OF 4 // RACE TO EMPTY YOUR HAND',
    title: 'First Player to 0 Cards Ends the Round!',
    body: 'The round ends immediately when ANY player empties their hand! Leftover hand cards (1×), active X-Line cards (1×), and Surge Pile cards (2×) count against you. Lowest total wins!',
  },
];

function CellCard({ card, compact = false }: { card: RowSixCard; compact?: boolean }) {
  return (
    <div className={`rs-card ${boltTier(card.bolts)} ${compact ? 'xl-compact-card' : ''}`}>
      <span className="rs-card-bolts">⚡{card.bolts}</span>
      <strong className="rs-card-num">{card.number}</strong>
    </div>
  );
}

export function XLineTV({
  party,
  state,
  network,
  selectedIP,
  send,
}: XLineTVProps) {
  const ipQuery = selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : '';
  const joinBase = network
    ? `http://${selectedIP || network.primary_ip}:${network.port}`
    : window.location.origin;
  const joinURL = `${joinBase}/join/${party.room_code}`;
  const qrURL = `/api/rooms/${party.room_code}/qr.svg${ipQuery}`;

  const pickedCount = state.players.filter((p) => p.has_picked).length;
  const minBolts = state.players.reduce((m, p) => Math.min(m, p.total_bolts), Infinity);
  const winnerNames = (state.winner_ids ?? [])
    .map((id) => state.players.find((p) => p.id === id)?.name)
    .filter(Boolean)
    .join(' & ');

  return (
    <div className="tv-root xl-tv-root">
      <div className="xl-backdrop" aria-hidden="true" />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot xl-dot" />
          <span className="brand-name">X-LINE</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.round_number > 0 && (
            <span className="round-pill">
              ROUND {state.round_number}/{state.options.total_rounds} · TURN {state.turn_number}
            </span>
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
              Rounds ({state.history.length})
            </button>
          )}
          {state.phase !== 'intro' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'xline',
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
                <h2>X-LINE OPERATORS ({state.players.length}/4)</h2>
                <p className="muted">Tight 2–4 player tactical duel with 3·4·5 lanes &amp; personal X-Lines!</p>
              </div>
            </div>

            <div className="pb-player-chips" style={{ marginBottom: '1.1rem' }}>
              {state.players.map((p) => (
                <div key={p.id} className="pb-player-chip">
                  <img src={avatarSrc(p.avatar)} alt={p.name} />
                  <span>{p.name}</span>
                  {p.id === party.host_player_id && <em>👑</em>}
                </div>
              ))}
            </div>

            <div className="lobby-options">
              <div className="opt-row">
                <div className="opt-control">
                  <span className="opt-label">MATCH LENGTH</span>
                  <div className="seg-group">
                    {[1, 2, 3].map((r) => (
                      <button
                        key={r}
                        type="button"
                        className={`seg-btn ${state.options.total_rounds === r ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { total_rounds: r })}
                      >
                        {r} {r === 1 ? 'Round' : r === 2 ? 'Rounds (Classic)' : 'Rounds'}
                      </button>
                    ))}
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
                  ? `Need ${2 - state.players.length} more player to launch (2–4 players)`
                  : `${state.players.length} players ready · 8 cards each · ${state.options.total_rounds} round(s)`}
              </div>
              <div className="lobby-launch-actions">
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() =>
                    void send('party.briefing_control', {
                      action: 'open',
                      game_id: 'xline',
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
                  LAUNCH X-LINE ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING */}
      {state.phase === 'intro' && (() => {
        const meta = party.games.find((g) => g.id === 'xline');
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
            <div className="sp-intro-card xl-intro-card">
              <span className="intro-kicker">{slide.kicker}</span>
              <h1>{slide.title}</h1>
              <p className="muted sp-intro-body">{slide.body}</p>
            </div>
          </main>
        );
      })()}

      {/* ACTIVE X-LINE TABLE */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="xl-tv-stage">
          <section className={`phase-director xl-director ${state.phase === 'choose_row' || state.phase === 'feed_xrow' ? 'urgent' : ''}`}>
            <div className="director-text">
              {state.phase === 'pick_card' && (
                <>
                  <span className="director-kicker">
                    ROUND {state.round_number}/{state.options.total_rounds} · RACE TO 0 HAND CARDS
                  </span>
                  <h1>
                    Pick 1 card on your phone — <span className="highlight-amber">{pickedCount}/{state.players.length} LOCKED</span>
                  </h1>
                </>
              )}
              {state.phase === 'choose_row' && state.prompt_card && (
                <>
                  <span className="director-kicker">⚡ CARD TOO LOW FOR ALL 3 LANES!</span>
                  <h1>
                    <span className="highlight-amber">{state.prompt_player_name}</span> played #{state.prompt_card.number} — Choose which lane to take into hand!
                  </h1>
                </>
              )}
              {state.phase === 'feed_xrow' && (
                <>
                  <span className="director-kicker">PERSONAL X-LINE REQUIRED // DON&apos;T BREAK ASCENDING ORDER!</span>
                  <h1>
                    <span className="highlight-amber">{state.prompt_player_name}</span>: Place 1 card from your hand into your personal X-Line!
                  </h1>
                </>
              )}
              {state.phase === 'round_summary' && (
                <>
                  <span className="director-kicker">ROUND {state.round_number} COMPLETE // HAND + X-LINE + 2× SURGE TALLIED</span>
                  <h1>Round {state.round_number} scored — ready for Round {state.round_number + 1}!</h1>
                </>
              )}
              {state.phase === 'game_over' && (
                <>
                  <span className="director-kicker">OPERATION COMPLETE // RECORDED IN HALL OF FAME</span>
                  <h1>
                    🏆 VICTORY: <span className="highlight-amber">{winnerNames}</span> ({minBolts} ⚡)!
                  </h1>
                </>
              )}
            </div>

            <div className="director-actions">
              {state.phase === 'round_summary' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                  DEAL ROUND {state.round_number + 1} ▸
                </button>
              )}
              {state.phase === 'game_over' && (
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
          </section>

          {/* Last-Turn Ticker */}
          {state.last_turn_actions && state.last_turn_actions.length > 0 && state.phase === 'pick_card' && (
            <section className="rs-ticker">
              <span className="rs-ticker-label">LAST TURN:</span>
              {state.last_turn_actions.map((a, idx) => (
                <span key={idx} className={`rs-ticker-chip ${a.x_row_broken ? 'overload' : ''}`}>
                  #{a.card.number} {a.player_name} → L{a.row_index + 1}
                  {a.took_row ? ` (X←#${a.x_card_number}${a.x_row_broken ? ' 🔥2×!' : ''})` : ''}
                </span>
              ))}
            </section>
          )}

          {/* 3 Variable-Capacity Center Lanes (CAP 3, CAP 4, CAP 5) */}
          <section className="xl-lanes-board">
            {(state.rows ?? []).map((row) => {
              const armed = row.cards.length >= row.capacity;
              return (
                <div key={row.index} className={`xl-lane ${armed ? 'armed' : ''}`}>
                  <div className="rs-row-meta">
                    <span className="xl-cap-badge">CAP {row.capacity}</span>
                    <strong className="rs-row-bolts">⚡ {row.total_bolts}</strong>
                    {state.phase === 'choose_row' && (
                      <button
                        type="button"
                        className="btn-mini danger"
                        onClick={() => void send('host.choose_row', { row_index: row.index })}
                      >
                        Take Lane
                      </button>
                    )}
                  </div>

                  <div className="xl-lane-slots">
                    {Array.from({ length: row.capacity }).map((_, slotIdx) => {
                      const c = row.cards[slotIdx];
                      return c ? (
                        <CellCard key={slotIdx} card={c} />
                      ) : (
                        <div key={slotIdx} className="rs-empty-slot">
                          <span>{slotIdx + 1}</span>
                        </div>
                      );
                    })}
                    <div className={`rs-slot-six xl-trigger ${armed ? 'armed' : ''}`}>
                      <strong>+{row.capacity + 1}</strong>
                      <span>{armed ? 'TAKE!' : `TAKE ${row.capacity}`}</span>
                    </div>
                  </div>
                </div>
              );
            })}
          </section>

          {/* Bottom Personal X-LINE Bays (2-4 Players) */}
          <section className="xl-players-grid">
            {state.players.map((p) => (
              <div
                key={p.id}
                className={[
                  'xl-player-bay',
                  p.has_picked && state.phase === 'pick_card' ? 'picked' : '',
                  p.is_active_prompt ? 'prompting' : '',
                  (state.winner_ids ?? []).includes(p.id) ? 'winner' : '',
                ]
                  .filter(Boolean)
                  .join(' ')}
              >
                <div className="xl-bay-head">
                  <div className="xl-bay-user">
                    <img src={avatarSrc(p.avatar)} alt={p.name} />
                    <div>
                      <strong>{p.name}</strong>
                      <span>
                        🃏 {p.cards_left} left ·{' '}
                        {state.phase === 'pick_card'
                          ? p.has_picked
                            ? '✓ READY'
                            : 'Choosing…'
                          : p.is_active_prompt
                            ? '⚡ ACTING'
                            : `Total ${p.total_bolts}⚡`}
                      </span>
                    </div>
                  </div>
                  <div className="xl-bay-pills">
                    <span className="xl-pill-total">⚡{p.total_bolts}</span>
                    {p.double_bolts > 0 && (
                      <span className="xl-pill-2x" title="Broken X-Line Double Penalty Pile">
                        🔥2×: {p.double_bolts}⚡
                      </span>
                    )}
                  </div>
                </div>

                <div className="xl-xrow-track">
                  <span className="xl-xrow-tag">X-LINE</span>
                  {(p.x_row ?? []).length === 0 ? (
                    <span className="muted" style={{ fontSize: '0.78rem' }}>Empty (safe)</span>
                  ) : (
                    <div className="xl-xrow-cards">
                      {(p.x_row ?? []).map((c, ci) => (
                        <CellCard key={ci} card={c} compact />
                      ))}
                    </div>
                  )}
                </div>
              </div>
            ))}
          </section>
        </main>
      )}

      {/* PAUSE MODAL */}
      {state.paused && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <span className="intro-kicker">OPERATION STANDBY</span>
            <h2>GAME PAUSED</h2>
            <p className="muted">Resume from TV or Host Phone Remote.</p>
            <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.resume')}>
              Resume Match
            </button>
          </div>
        </div>
      )}

      {/* HISTORY LOG */}
      {party.tv_overlay === 'history' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>ROUND SCORES ({state.history?.length ?? 0} ROUNDS)</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <div className="history-list">
              {(state.history ?? []).slice().reverse().map((h) => (
                <div key={h.round_number} className="history-item">
                  <div className="history-top">
                    <strong>Round {h.round_number}</strong>
                  </div>
                  <div className="history-meta">
                    {state.players
                      .map((p) => `${p.name}: +${h.round_bolts[p.id] ?? 0}⚡ (Total ${h.total_bolts[p.id] ?? 0}⚡)`)
                      .join(' · ')}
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
