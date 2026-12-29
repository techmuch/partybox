import type { NetworkInfo, PartyView, RowSixCard, RowSixGameView } from '../../types';
import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import { avatarSrc } from '../../types';

interface RowSixTVProps {
  party: PartyView;
  state: RowSixGameView;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STEP 1 OF 4 // 104 HIGH-VOLTAGE POWER CELLS',
    title: 'Dodge Hazard Bolts (⚡) — Lowest Score Wins!',
    body: 'Every card (1–104) carries Hazard Bolts: standard = 1 ⚡, endings in 5 = 2 ⚡, tens = 3 ⚡, doubles (11–99) = 5 ⚡, and card #55 is the 7 ⚡ Super-Hazard!',
  },
  {
    kicker: 'STEP 2 OF 4 // SIMULTANEOUS CARD PLAY',
    title: 'Everyone Picks 1 Card — Cards Land Lowest to Highest',
    body: 'On your phone, secretly pick 1 of your 10 cards. Once everyone locks in, cards flip in ascending order onto the row whose rightmost card is lower and closest in value.',
  },
  {
    kicker: 'STEP 3 OF 4 // 6TH-SLOT OVERLOAD ("TAKE 5!")',
    title: 'Never Land in the 6th Slot!',
    body: 'Each row holds at most 5 cards. If your card lands in Slot 6, you OVERLOAD—taking all 5 cards (and their Bolts!) into your score while your card starts the fresh row.',
  },
  {
    kicker: 'STEP 4 OF 4 // TOO LOW? CHOOSE YOUR ROW!',
    title: 'Under-Cutting All 4 Rows Lets You Pick Which Row to Take',
    body: 'If your card is lower than all 4 row ends, you choose which row to absorb (usually the cheapest!). When anyone crosses the Bolt limit, the player with the FEWEST Bolts wins!',
  },
];

export function boltTier(bolts: number): string {
  if (bolts >= 7) return 'tier-7';
  if (bolts >= 5) return 'tier-5';
  if (bolts >= 3) return 'tier-3';
  if (bolts >= 2) return 'tier-2';
  return 'tier-1';
}

function PowerCard({ card }: { card: RowSixCard }) {
  return (
    <div className={`rs-card ${boltTier(card.bolts)}`}>
      <span className="rs-card-bolts">⚡{card.bolts}</span>
      <strong className="rs-card-num">{card.number}</strong>
      <span className="rs-card-pips">{'⚡'.repeat(Math.min(card.bolts, 5))}{card.bolts === 7 ? '++' : ''}</span>
    </div>
  );
}

export function RowSixTV({
  party,
  state,
  network,
  selectedIP,
  send,
}: RowSixTVProps) {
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
    <div className="tv-root rs-tv-root">
      <div className="rs-backdrop" aria-hidden="true" />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot rs-dot" />
          <span className="brand-name">ROW SIX</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.hand_number > 0 && (
            <span className="round-pill">
              HAND {state.hand_number} · TURN {state.turn_number}/10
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
              Hands ({state.history.length})
            </button>
          )}
          {state.phase !== 'intro' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'rowsix',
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
                <h2>VAULT OPERATORS ({state.players.length}/10)</h2>
                <p className="muted">2–10 players play simultaneously — zero downtime between turns!</p>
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
                  <span className="opt-label">MATCH LENGTH (PENALTY LIMIT)</span>
                  <div className="seg-group">
                    <button
                      type="button"
                      className={`seg-btn ${state.options.target_bolts === 0 ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { target_bolts: 0 })}
                    >
                      1-Hand Blitz
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${state.options.target_bolts === 33 ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { target_bolts: 33 })}
                    >
                      Quick (33 ⚡)
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${state.options.target_bolts === 66 ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { target_bolts: 66 })}
                    >
                      Classic (66 ⚡)
                    </button>
                  </div>
                </div>
              </div>

              <div className="opt-toggles">
                <label className="toggle-pill">
                  <input
                    type="checkbox"
                    checked={state.options.tactical_deck}
                    onChange={(e) => void send('host.set_options', { tactical_deck: e.target.checked })}
                  />
                  <span>
                    Tactical Deck (1–{Math.min(104, Math.max(24, state.players.length * 10 + 4))} for exact card counting)
                  </span>
                </label>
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
                  ? `Need ${2 - state.players.length} more player to launch`
                  : `${state.players.length} players ready · Deck 1–${state.options.tactical_deck ? Math.min(104, state.players.length * 10 + 4) : 104}`}
              </div>
              <div className="lobby-launch-actions">
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() =>
                    void send('party.briefing_control', {
                      action: 'open',
                      game_id: 'rowsix',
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
                  LAUNCH ROW SIX ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING */}
      {state.phase === 'intro' && (() => {
        const meta = party.games.find((g) => g.id === 'rowsix');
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
            <div className="sp-intro-card rs-intro-card">
              <span className="intro-kicker">{slide.kicker}</span>
              <h1>{slide.title}</h1>
              <p className="muted sp-intro-body">{slide.body}</p>
            </div>
          </main>
        );
      })()}

      {/* ACTIVE 4-ROW POWER VAULT */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="rs-tv-stage">
          <section className={`phase-director rs-director ${state.phase === 'choose_row' ? 'urgent' : ''}`}>
            <div className="director-text">
              {state.phase === 'pick_card' && (
                <>
                  <span className="director-kicker">
                    HAND {state.hand_number} · TURN {state.turn_number}/10 · DECK 1–{state.deck_size} ·{' '}
                    {state.options.target_bolts === 0 ? '1-HAND BLITZ' : `END AT ${state.options.target_bolts} ⚡`}
                  </span>
                  <h1>
                    Pick 1 card on your phone — <span className="highlight-amber">{pickedCount}/{state.players.length} LOCKED</span>
                  </h1>
                </>
              )}
              {state.phase === 'choose_row' && state.chooser_card && (
                <>
                  <span className="director-kicker">⚡ CARD TOO LOW FOR ALL 4 ROWS!</span>
                  <h1>
                    <span className="highlight-amber">{state.chooser_name}</span> played #{state.chooser_card.number} — Choose which row to take!
                  </h1>
                </>
              )}
              {state.phase === 'hand_summary' && (
                <>
                  <span className="director-kicker">HAND {state.hand_number} COMPLETE // LOWEST BOLTS WINS</span>
                  <h1>All 10 cards played — ready to deal Hand {state.hand_number + 1}!</h1>
                </>
              )}
              {state.phase === 'game_over' && (
                <>
                  <span className="director-kicker">VAULT LOCKDOWN COMPLETE // RECORDED IN HALL OF FAME</span>
                  <h1>
                    🏆 VICTORY: <span className="highlight-amber">{winnerNames}</span> ({minBolts} ⚡)!
                  </h1>
                </>
              )}
            </div>

            <div className="director-actions">
              {state.phase === 'hand_summary' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                  DEAL HAND {state.hand_number + 1} ▸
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

          {/* Resolving Queue Strip (during choose_row) OR Last Turn Play-by-Play Ticker */}
          {state.phase === 'choose_row' && state.resolving_queue && (
            <section className="rs-ticker">
              <span className="rs-ticker-label">RESOLVING ORDER:</span>
              {state.resolving_queue.map((p) => (
                <span
                  key={p.player_id}
                  className={`rs-ticker-chip ${p.resolved ? 'done' : p.player_id === state.chooser_id ? 'active' : ''}`}
                >
                  #{p.card.number} {p.player_name}
                </span>
              ))}
            </section>
          )}

          {state.phase !== 'choose_row' && state.last_turn_actions && state.last_turn_actions.length > 0 && (
            <section className="rs-ticker">
              <span className="rs-ticker-label">LAST TURN:</span>
              {state.last_turn_actions.map((a, idx) => (
                <span key={idx} className={`rs-ticker-chip ${a.overload ? 'overload' : ''}`}>
                  #{a.card.number} {a.player_name} → R{a.row_index + 1}
                  {a.overload ? ` ⚡+${a.bolts_taken}` : ''}
                </span>
              ))}
            </section>
          )}

          {/* 4 Live Ascending Card Rows (5 Safe Slots + Slot 6 OVERLOAD!) */}
          <section className="rs-rows-board" aria-label="4 Card Rows">
            {(state.rows ?? []).map((row) => {
              const dangerFull = row.cards.length >= 5;
              return (
                <div key={row.index} className={`rs-row-lane ${dangerFull ? 'danger-5' : ''}`}>
                  <div className="rs-row-meta">
                    <span className="rs-row-id">ROW {row.index + 1}</span>
                    <strong className="rs-row-bolts">⚡ {row.total_bolts}</strong>
                    {state.phase === 'choose_row' && (
                      <button
                        type="button"
                        className="btn-mini danger"
                        onClick={() => void send('host.choose_row', { row_index: row.index })}
                      >
                        Take Row
                      </button>
                    )}
                  </div>

                  <div className="rs-row-slots">
                    {[0, 1, 2, 3, 4].map((slotIdx) => {
                      const c = row.cards[slotIdx];
                      return c ? (
                        <PowerCard key={slotIdx} card={c} />
                      ) : (
                        <div key={slotIdx} className="rs-empty-slot">
                          <span>{slotIdx + 1}</span>
                        </div>
                      );
                    })}

                    {/* Slot 6: OVERLOAD DANGER ZONE */}
                    <div className={`rs-slot-six ${dangerFull ? 'armed' : ''}`}>
                      <strong>⚡6</strong>
                      <span>{dangerFull ? 'OVERLOAD!' : 'TAKE 5'}</span>
                    </div>
                  </div>
                </div>
              );
            })}
          </section>

          {/* Bottom Player Standings & Pick Status */}
          <section className="rs-players-strip">
            {state.players.map((p) => {
              const isLeader = p.total_bolts === minBolts;
              const isWinner = (state.winner_ids ?? []).includes(p.id);
              return (
                <div
                  key={p.id}
                  className={[
                    'rs-player-tile',
                    p.has_picked && state.phase === 'pick_card' ? 'picked' : '',
                    p.is_chooser ? 'choosing' : '',
                    isWinner ? 'winner' : isLeader ? 'leader' : '',
                  ]
                    .filter(Boolean)
                    .join(' ')}
                >
                  <img src={avatarSrc(p.avatar)} alt={p.name} />
                  <div className="rs-player-info">
                    <strong>{p.name}</strong>
                    <span>
                      {state.phase === 'pick_card'
                        ? p.has_picked
                          ? '✓ READY'
                          : 'Choosing…'
                        : p.is_chooser
                          ? '⚡ PICKING ROW'
                          : `+${p.hand_bolts} this hand`}
                    </span>
                  </div>
                  <div className="rs-player-score">
                    <strong>{p.total_bolts}</strong>
                    <span>⚡</span>
                  </div>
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
            <span className="intro-kicker">VAULT STANDBY</span>
            <h2>GAME PAUSED</h2>
            <p className="muted">Resume from TV or Host Phone Remote.</p>
            <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.resume')}>
              Resume Match
            </button>
          </div>
        </div>
      )}

      {/* HAND HISTORY LOG */}
      {party.tv_overlay === 'history' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>HAND HISTORY ({state.history?.length ?? 0} HANDS)</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <div className="history-list">
              {(state.history ?? []).slice().reverse().map((h) => (
                <div key={h.hand_number} className="history-item">
                  <div className="history-top">
                    <strong>Hand {h.hand_number}</strong>
                  </div>
                  <div className="history-meta">
                    {state.players
                      .map((p) => `${p.name}: +${h.hand_bolts[p.id] ?? 0}⚡ (Total ${h.total_bolts[p.id] ?? 0}⚡)`)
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
