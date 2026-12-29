import type { CancelHeartsCard, CancelHeartsGameView, CancelHeartsPassDir, CancelHeartsSuit, NetworkInfo, PartyView } from '../../types';
import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import { avatarSrc } from '../../types';

interface CancelHeartsTVProps {
  party: PartyView;
  state: CancelHeartsGameView;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STEP 1 OF 4 // TWO FULL DECKS (104 CARDS)',
    title: 'Double-Deck Hearts for 4–10 Players',
    body: 'Two complete 52-card decks are shuffled together! Every Heart is 1 penalty point and BOTH Queens of Spades are worth 13 points each (52 pts in play). Leftover cards wait face-down in the Kitty for the first trick winner!',
  },
  {
    kicker: 'STEP 2 OF 4 // THE SIGNATURE CANCELLATION RULE',
    title: 'Identical Cards Played Together CANCEL OUT!',
    body: 'Whenever TWO identical cards (like two A♠ or two Q♠) hit the same trick, BOTH CANCEL OUT and cannot win the trick! The highest remaining uncancelled card of the led suit wins—and cancelled penalty cards STILL count!',
  },
  {
    kicker: 'STEP 3 OF 4 // TOTAL CANCELLATION → CARRY-OVER POT',
    title: 'If Every Led-Suit Card Cancels, the Pot Rolls Over!',
    body: 'If every card matching the led suit cancels in pairs, NO ONE wins the trick! All cards roll into a glowing Carry-Over Pot, the same leader leads again, and the next trick winner sweeps the entire pot!',
  },
  {
    kicker: 'STEP 4 OF 4 // PASS 3 & SHOOT THE MOON',
    title: 'Dodge Points—Or Take Them ALL to Shoot the Moon!',
    body: 'Pass 3 cards before each hand (Left → Right → Across → Hold). Collect every single penalty point in a hand to score 0 while every opponent eats +26 (or +52 in Classic 100). Lowest score wins!',
  },
];

export function formatRank(rank: number): string {
  if (rank === 11) return 'J';
  if (rank === 12) return 'Q';
  if (rank === 13) return 'K';
  if (rank === 14) return 'A';
  return String(rank);
}

export function suitSymbol(suit: CancelHeartsSuit): string {
  switch (suit) {
    case 'C': return '♣';
    case 'D': return '♦';
    case 'S': return '♠';
    case 'H': return '♥';
  }
}

export function suitName(suit: CancelHeartsSuit): string {
  switch (suit) {
    case 'C': return 'CLUBS';
    case 'D': return 'DIAMONDS';
    case 'S': return 'SPADES';
    case 'H': return 'HEARTS';
  }
}

export function isRedSuit(suit: CancelHeartsSuit): boolean {
  return suit === 'H' || suit === 'D';
}

export function isQueenOfSpades(card: CancelHeartsCard): boolean {
  return card.suit === 'S' && card.rank === 12;
}

export function passDirLabel(dir?: CancelHeartsPassDir): string {
  switch (dir) {
    case 'left': return '← PASS 3 LEFT';
    case 'right': return 'PASS 3 RIGHT →';
    case 'across': return '⇄ PASS 3 ACROSS';
    case 'hold': return '✋ HOLD HAND (NO PASS)';
    default: return 'PASS 3 CARDS';
  }
}

export function CancelHeartsTV({
  party,
  state,
  network,
  selectedIP,
  send,
}: CancelHeartsTVProps) {
  const ipQuery = selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : '';
  const joinBase = network
    ? `http://${selectedIP || network.primary_ip}:${network.port}`
    : window.location.origin;
  const joinURL = `${joinBase}/join/${party.room_code}`;
  const qrURL = `/api/rooms/${party.room_code}/qr.svg${ipQuery}`;

  const passedCount = state.players.filter((p) => p.has_passed).length;
  const minScore = state.players.reduce((m, p) => Math.min(m, p.total_score), Infinity);
  const winnerNames = (state.winner_ids ?? [])
    .map((id) => state.players.find((p) => p.id === id)?.name)
    .filter(Boolean)
    .join(' & ');

  const cancelledCount = (state.current_trick ?? []).filter((pc) => pc.cancelled).length;

  return (
    <div className="tv-root ch-tv-root">
      <div className="ch-backdrop" aria-hidden="true" />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot ch-dot" />
          <span className="brand-name">CANCELLATION HEARTS</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.hand_number > 0 && (
            <span className="round-pill">
              HAND {state.hand_number} · TRICK {state.trick_number}/{state.total_tricks}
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
                  game_id: 'cancelhearts',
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
                <h2>CARD TABLE ({state.players.length}/10)</h2>
                <p className="muted">Double-deck Hearts for 4–10 players! Matching pairs cancel out—lowest score wins.</p>
              </div>
              {state.players.length >= 2 && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.randomize_seats')}>
                  Shuffle Seats
                </button>
              )}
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
                  <span className="opt-label">GAME LENGTH (END THRESHOLD)</span>
                  <div className="seg-group">
                    <button
                      type="button"
                      className={`seg-btn ${state.options.target_score === 0 ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { target_score: 0 })}
                    >
                      1-Hand Blitz
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${state.options.target_score === 50 ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { target_score: 50 })}
                    >
                      50 pts (Quick)
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${state.options.target_score === 100 ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { target_score: 100 })}
                    >
                      100 pts (Classic)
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
                {state.players.length < 4
                  ? `Need ${4 - state.players.length} more player${4 - state.players.length === 1 ? '' : 's'} (4–10 players)`
                  : state.players.length === 4
                    ? '4 Players: 13 double-deck cards each · Snappy high-cancellation hands'
                    : `${state.players.length} Players: ${Math.floor(104 / state.players.length)} cards each + ${104 % state.players.length}-card Kitty`}
              </div>
              <div className="lobby-launch-actions">
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() =>
                    void send('party.briefing_control', {
                      action: 'open',
                      game_id: 'cancelhearts',
                    })
                  }
                >
                  🎬 Watch Briefing
                </button>
                <button
                  type="button"
                  className="btn-primary btn-xl"
                  disabled={state.players.length < 4}
                  onClick={() => void send('host.start_game')}
                >
                  DEAL DOUBLE DECK ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING */}
      {state.phase === 'intro' && (() => {
        const meta = party.games.find((g) => g.id === 'cancelhearts');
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
            <div className="sp-intro-card ch-intro-card">
              <span className="intro-kicker">{slide.kicker}</span>
              <h1>{slide.title}</h1>
              <p className="muted sp-intro-body">{slide.body}</p>
            </div>
          </main>
        );
      })()}

      {/* ACTIVE GAME TABLE */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="ch-tv-stage">
          {/* Status Ribbon + Director */}
          <section className={`phase-director ch-director ${state.last_trick_cancelled ? 'cancelled-alert' : ''}`}>
            <div className="director-text">
              {state.phase === 'pass' && (
                <>
                  <span className="director-kicker">
                    HAND {state.hand_number} // {passDirLabel(state.pass_dir)} ({passedCount}/{state.players.length} READY)
                  </span>
                  <h1>Select 3 cards on your phone to pass {state.pass_dir?.toUpperCase()}!</h1>
                </>
              )}

              {state.phase === 'play_trick' && (
                <>
                  <span className="director-kicker">
                    TRICK {state.trick_number} OF {state.total_tricks}
                    {state.led_suit ? ` // LED SUIT: ${suitSymbol(state.led_suit)} ${suitName(state.led_suit)}` : ' // FRESH LEAD'}
                  </span>
                  <h1>
                    <span className="highlight-amber">{state.active_player_name}&apos;S TURN</span> — Play 1 card from your phone
                  </h1>
                </>
              )}

              {state.phase === 'trick_result' && (
                <>
                  <span className="director-kicker">
                    {state.last_trick_cancelled
                      ? '✕ TOTAL CANCELLATION // NO WINNER!'
                      : cancelledCount > 0
                        ? `✕ ${cancelledCount / 2} PAIR${cancelledCount > 2 ? 'S' : ''} CANCELLED!`
                        : `TRICK ${state.trick_number} COMPLETE`}
                  </span>
                  <h1>
                    {state.last_trick_cancelled ? (
                      state.pot_cards_count > 0 ? (
                        <>EVERY LED CARD CANCELLED! <span className="highlight-amber">{state.pot_cards_count} CARDS ({state.pot_points} PTS)</span> ROLL INTO THE POT!</>
                      ) : (
                        <>FINAL TRICK CANCELLED — <span className="highlight-amber">{state.last_trick_winner_name}</span> sweeps +{state.last_trick_points} pts</>
                      )
                    ) : (
                      <>
                        <span className={state.last_trick_points > 0 ? 'highlight-crimson' : 'highlight-emerald'}>
                          {state.last_trick_winner_name}
                        </span>{' '}
                        wins the trick{state.last_trick_points > 0 ? ` (+${state.last_trick_points} pts)` : ' (clean 0 pts!)'}
                        {state.last_trick_took_kitty ? ` + KITTY (${state.last_trick_kitty_pts} pts)` : ''}
                      </>
                    )}
                  </h1>
                </>
              )}

              {state.phase === 'hand_summary' && (
                <>
                  <span className="director-kicker">
                    {state.last_moon_shooter ? `🌙 SHOOT THE MOON BY ${state.last_moon_shooter.toUpperCase()}!` : `HAND ${state.hand_number} SCORED`}
                  </span>
                  <h1>
                    {state.last_moon_shooter
                      ? `🌙 ${state.last_moon_shooter} SHOT THE MOON! 0 pts for them, penalties for everyone else!`
                      : `Target limit: ${state.options.target_score} pts — Lowest score leads!`}
                  </h1>
                </>
              )}

              {state.phase === 'game_over' && (
                <>
                  <span className="director-kicker">MATCH COMPLETE // LOWEST SCORE WINS // HALL OF FAME</span>
                  <h1>
                    🏆 WINNER: <span className="highlight-amber">{winnerNames}</span> ({minScore} pts)
                  </h1>
                </>
              )}
            </div>

            <div className="director-actions">
              {state.phase === 'trick_result' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                  {state.trick_number >= state.total_tricks ? 'SCORE HAND ▸' : 'NEXT TRICK ▸'}
                </button>
              )}
              {state.phase === 'hand_summary' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                  DEAL HAND {state.hand_number + 1} ▸
                </button>
              )}
              {state.phase === 'game_over' && (
                <div className="gameover-btns">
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

          {/* Table Status Badges: Hearts Broken, Kitty, Carry-Over Pot, Pass Dir */}
          <section className="ch-status-bar">
            <div className={`ch-stat-pill ${state.hearts_broken ? 'broken' : ''}`}>
              {state.hearts_broken ? '💔 HEARTS BROKEN' : '🔒 HEARTS UNBROKEN'}
            </div>
            <div className="ch-stat-pill">
              {passDirLabel(state.pass_dir)}
            </div>
            {state.kitty_count > 0 && (
              <div className="ch-stat-pill kitty">
                🎴 KITTY: {state.kitty_count} FACE-DOWN (CLAIMED ON 1ST WIN)
              </div>
            )}
            {state.pot_cards_count > 0 && (
              <div className="ch-stat-pill pot">
                🔥 CARRY-OVER POT: {state.pot_cards_count} CARDS ({state.pot_points} PTS)
              </div>
            )}
          </section>

          {/* Center Velvet Felt Trick Arena */}
          <section className="ch-felt-table">
            {state.phase === 'pass' ? (
              <div className="ch-pass-grid">
                {state.players.map((p) => (
                  <div key={p.id} className={`ch-pass-seat ${p.has_passed ? 'ready' : ''}`}>
                    <img src={avatarSrc(p.avatar)} alt={p.name} />
                    <strong>{p.name}</strong>
                    <span>{p.has_passed ? '✓ 3 CARDS READY' : 'Choosing 3 cards…'}</span>
                  </div>
                ))}
              </div>
            ) : (state.current_trick ?? []).length === 0 ? (
              <div className="ch-empty-felt">
                {state.phase === 'play_trick' ? (
                  <>
                    <div className="ch-empty-suit">♠ ♥ ♣ ♦</div>
                    <h2>Waiting for {state.active_player_name} to lead Trick {state.trick_number}…</h2>
                    {state.pot_cards_count > 0 && (
                      <p className="ch-pot-callout">
                        🔥 {state.pot_cards_count} cards ({state.pot_points} penalty pts) are waiting in the Carry-Over Pot!
                      </p>
                    )}
                  </>
                ) : (
                  <>
                    <div className="ch-empty-suit">🏆</div>
                    <h2>{state.phase === 'game_over' ? `${winnerNames} wins Cancellation Hearts!` : `Hand ${state.hand_number} Complete`}</h2>
                  </>
                )}
              </div>
            ) : (
              <div className="ch-trick-cards">
                {(state.current_trick ?? []).map((pc) => {
                  const red = isRedSuit(pc.card.suit);
                  const qos = isQueenOfSpades(pc.card);
                  return (
                    <div key={pc.card.id} className="ch-trick-slot">
                      <div
                        className={`ch-playing-card ${red ? 'red' : 'ink'} ${qos ? 'qos' : ''} ${
                          pc.cancelled ? 'cancelled' : ''
                        } ${pc.winner ? 'winner' : ''}`}
                      >
                        <span className="ch-corner">
                          {formatRank(pc.card.rank)}
                          {suitSymbol(pc.card.suit)}
                        </span>
                        <span className="ch-pip">{suitSymbol(pc.card.suit)}</span>
                        {qos && <span className="ch-qos-tag">13 PTS</span>}
                        {pc.cancelled && <span className="ch-cancel-stamp">✕ CANCELLED</span>}
                        {pc.winner && <span className="ch-win-stamp">👑 WINNER</span>}
                      </div>
                      <div className="ch-trick-owner">{pc.player_name}</div>
                    </div>
                  );
                })}
              </div>
            )}
          </section>

          {/* Player Score Strip */}
          <section className="ch-players-strip">
            {state.players.map((p) => {
              const isBest = p.total_score === minScore && state.hand_number > 0;
              return (
                <div
                  key={p.id}
                  className={`ch-player-pill ${p.is_turn ? 'active-turn' : ''} ${isBest ? 'best' : ''}`}
                >
                  <img src={avatarSrc(p.avatar)} alt={p.name} />
                  <div className="ch-player-meta">
                    <strong>
                      {p.name} {p.is_leader ? '★' : ''}
                    </strong>
                    <span>
                      {p.cards_left} cards · +{p.hand_points} hand
                    </span>
                  </div>
                  <div className="ch-player-total">{p.total_score}</div>
                </div>
              );
            })}
          </section>
        </main>
      )}

      {/* HISTORY OVERLAY */}
      {party.tv_overlay === 'history' && state.history && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card pb-wide-modal" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>HAND SCORE HISTORY</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <div className="history-list">
              {state.history.map((h) => (
                <div key={h.hand_number} className="history-item">
                  <div className="history-top">
                    <strong>Hand {h.hand_number}</strong>
                    {h.moon_player && <span className="history-target">🌙 {h.moon_player} SHOT THE MOON!</span>}
                  </div>
                  <div className="history-meta">
                    {state.players
                      .map((p) => `${p.name}: +${h.hand_points[p.id] ?? 0} (${h.total_score[p.id] ?? 0})`)
                      .join(' · ')}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* TAKEOVER QR OVERLAY */}
      {party.tv_overlay === 'takeover' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>SEAT TAKEOVER QR</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <p className="muted">Select a player to display a one-time phone takeover QR code.</p>
            <div className="pack-chips">
              {state.players.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  className="btn-mini"
                  onClick={() => void send('host.create_takeover', { player_id: p.id })}
                >
                  {p.name}
                </button>
              ))}
            </div>
            {party.active_takeover && (
              <div className="takeover-qr-box">
                <p>Scan to take over <strong>{party.active_takeover.player_name}</strong></p>
                <img
                  src={`/api/rooms/${party.room_code}/qr.svg?takeover=${encodeURIComponent(party.active_takeover.token)}${selectedIP ? `&ip=${encodeURIComponent(selectedIP)}` : ''}`}
                  alt="Seat Takeover QR"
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
