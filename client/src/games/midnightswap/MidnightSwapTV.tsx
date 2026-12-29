import { useEffect, useState } from 'react';
import type { MidnightSwapGameView, MSRole, NetworkInfo, PartyView } from '../../types';
import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import { avatarSrc } from '../../types';

interface MidnightSwapTVProps {
  party: PartyView;
  state: MidnightSwapGameView;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STEP 1 OF 4 // N + 3 SECRET ROLES',
    title: 'Everyone Gets a Role — Plus 3 Hidden Center Cards',
    body: 'Every player receives 1 secret role card on their phone while 3 leftover cards rest face-down in the Center. Keep your eyes open—every Night action happens silently on phones with zero card-bumping tells!',
  },
  {
    kicker: 'STEP 2 OF 4 // ONE SILENT NIGHT OF SWAPS',
    title: 'Your Final Card Determines Your Winning Team!',
    body: 'Roles wake in strict order: Shadows → Acolyte → Lantern Twins → Oracle → Pickpocket → Trickster → Sleepwalker → Night Owl. If someone swaps your card in the dark, you belong to your NEW team at Dawn!',
  },
  {
    kicker: 'STEP 3 OF 4 // FRANTIC DAWN DEBATE',
    title: 'Untangle the Lies Before the Village Votes!',
    body: 'No one dies during the Night. At Dawn, everyone debates aloud—bluffing, trading intel, and piecing together who swapped whom before locking in ONE secret elimination vote!',
  },
  {
    kicker: 'STEP 4 OF 4 // OFFICIAL ONE-NIGHT WIN RULES',
    title: 'Eliminate a Shadow—Or Spare All if Zero Shadows Exist!',
    body: 'Town wins if ≥1 Shadow dies (or if ALL Shadows were in the Center and everyone ties at 1 vote each so NO ONE dies!). Shadows win if they survive, Jester wins if voted out—then watch the full TV Night Swap Replay!',
  },
];

export function roleBadgeLabel(role?: MSRole): string {
  switch (role) {
    case 'shadow': return '🐺 Shadow';
    case 'acolyte': return '🕯️ Acolyte';
    case 'twin': return '🏮 Lantern Twin';
    case 'oracle': return '👁️ Oracle';
    case 'pickpocket': return '🧤 Pickpocket';
    case 'trickster': return '🃏 Trickster';
    case 'sleepwalker': return '🌙 Sleepwalker';
    case 'nightowl': return '🦉 Night Owl';
    case 'vigilante': return '🏹 Vigilante';
    case 'jester': return '🎭 Jester';
    case 'townsfolk': return '🛡️ Townsfolk';
    default: return '';
  }
}

function formatClock(ms: number): string {
  const totalSec = Math.max(0, Math.ceil(ms / 1000));
  const m = Math.floor(totalSec / 60);
  const s = totalSec % 60;
  return `${m}:${String(s).padStart(2, '0')}`;
}

export function MidnightSwapTV({
  party,
  state,
  network,
  selectedIP,
  send,
}: MidnightSwapTVProps) {
  const [debateMsLeft, setDebateMsLeft] = useState(state.debate_remaining_ms ?? 0);

  useEffect(() => {
    if (state.phase !== 'day_debate' || state.options.debate_timer_sec <= 0 || state.paused) {
      setDebateMsLeft(state.debate_remaining_ms ?? 0);
      return;
    }
    const baseRem = state.debate_remaining_ms ?? state.options.debate_timer_sec * 1000;
    const anchor = performance.now();
    let raf = 0;
    const tick = () => {
      const rem = Math.max(0, baseRem - (performance.now() - anchor));
      setDebateMsLeft(rem);
      if (rem > 0) raf = window.requestAnimationFrame(tick);
    };
    raf = window.requestAnimationFrame(tick);
    return () => window.cancelAnimationFrame(raf);
  }, [state.phase, state.options.debate_timer_sec, state.debate_ends_at, state.debate_remaining_ms, state.paused]);

  const ipQuery = selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : '';
  const joinBase = network
    ? `http://${selectedIP || network.primary_ip}:${network.port}`
    : window.location.origin;
  const joinURL = `${joinBase}/join/${party.room_code}`;
  const qrURL = `/api/rooms/${party.room_code}/qr.svg${ipQuery}`;

  const readyNightCount = state.players.filter((p) => p.ready_night).length;
  const readyVoteCount = state.players.filter((p) => p.ready_vote).length;
  const votedCount = state.players.filter((p) => p.has_voted).length;
  const urgentDebate = state.phase === 'day_debate' && state.options.debate_timer_sec > 0 && debateMsLeft <= 30000;

  return (
    <div className="tv-root ms-tv-root">
      <div className="ms-backdrop" aria-hidden="true" />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot ms-dot" />
          <span className="brand-name">MIDNIGHT SWAP</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.phase === 'night' && (
            <span className="round-pill">
              🌙 NIGHT STEP {state.night_step_idx + 1}/{state.night_total_steps}
            </span>
          )}
          {state.phase === 'day_debate' && (
            <span className="round-pill">☀️ DAWN DEBATE</span>
          )}
          {state.phase === 'vote' && (
            <span className="round-pill">⚖️ FINAL VOTE ({votedCount}/{state.players.length})</span>
          )}
        </div>

        <div className="tv-controls">
          {state.phase !== 'intro' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'midnightswap',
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
          {state.phase !== 'lobby' && state.phase !== 'reveal' && (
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
                <h2>VILLAGE CIRCLE ({state.players.length}/10)</h2>
                <p className="muted">Silent phone-driven Night swaps + 5-minute Dawn deduction + full TV Swap Replay!</p>
              </div>
              {state.players.length >= 2 && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.randomize_seats')}>
                  Shuffle Seats
                </button>
              )}
            </div>

            <div className="pb-player-chips" style={{ marginBottom: '1rem' }}>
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
                  <span className="opt-label">ROLE DECK PRESET (AUTO-SIZED TO N+3)</span>
                  <div className="seg-group">
                    {[
                      ['classic', 'Classic Chaos'],
                      ['full_moon', 'Full Moon (+Jester/Vigilante)'],
                      ['twilight', 'Twilight Paranoia'],
                    ].map(([id, label]) => (
                      <button
                        key={id}
                        type="button"
                        className={`seg-btn ${state.options.preset === id ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { ms_preset: id })}
                      >
                        {label}
                      </button>
                    ))}
                  </div>
                </div>

                <div className="opt-control">
                  <span className="opt-label">DAWN DEBATE TIMER</span>
                  <div className="seg-group">
                    {[
                      [180, '3m'],
                      [240, '4m'],
                      [300, '5m'],
                      [0, 'Unlimited'],
                    ].map(([sec, label]) => (
                      <button
                        key={String(sec)}
                        type="button"
                        className={`seg-btn ${state.options.debate_timer_sec === sec ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { debate_timer_sec: sec })}
                      >
                        {label}
                      </button>
                    ))}
                  </div>
                </div>
              </div>

              {state.role_pool && state.role_pool.length > 0 && (
                <div className="opt-group">
                  <span className="opt-label">ACTIVE ROLE POOL ({state.role_pool.length} CARDS = {state.players.length} PLAYERS + 3 CENTER)</span>
                  <div className="ms-role-chips">
                    {state.role_pool.map((r, i) => (
                      <span key={`${r.id}-${i}`} className={`ms-role-pill team-${r.team}`}>
                        {r.icon} {r.name}
                      </span>
                    ))}
                  </div>
                </div>
              )}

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
                  ? `Need ${3 - state.players.length} more player${3 - state.players.length === 1 ? '' : 's'} (3–10 players)`
                  : `${state.players.length} Players Ready · ${state.players.length + 3} secret cards dealt (3 in Center)`}
              </div>
              <div className="lobby-launch-actions">
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() =>
                    void send('party.briefing_control', {
                      action: 'open',
                      game_id: 'midnightswap',
                    })
                  }
                >
                  🎬 Watch Briefing
                </button>
                <button
                  type="button"
                  className="btn-primary btn-xl"
                  disabled={state.players.length < 3}
                  onClick={() => void send('host.start_game')}
                >
                  ENTER MIDNIGHT ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING */}
      {state.phase === 'intro' && (() => {
        const meta = party.games.find((g) => g.id === 'midnightswap');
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
            <div className="sp-intro-card ms-intro-card">
              <span className="intro-kicker">{slide.kicker}</span>
              <h1>{slide.title}</h1>
              <p className="muted sp-intro-body">{slide.body}</p>
            </div>
          </main>
        );
      })()}

      {/* ACTIVE GAME STAGES */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="ms-tv-stage">
          {/* Phase Director */}
          <section className={`phase-director ms-director phase-${state.phase} ${urgentDebate ? 'urgent' : ''}`}>
            <div className="director-text">
              {state.phase === 'deal_peek' && (
                <>
                  <span className="director-kicker">DUSK FALLS // CHECK YOUR STARTING ROLE ON YOUR PHONE ({readyNightCount}/{state.players.length})</span>
                  <h1>Memorize your starting card — confirm when ready for Night!</h1>
                </>
              )}

              {state.phase === 'night' && state.active_night_meta && (
                <>
                  <span className="director-kicker">
                    🌙 SILENT NIGHT // STEP {state.night_step_idx + 1} OF {state.night_total_steps} · KEEP EYES ON YOUR OWN PHONE
                  </span>
                  <h1>
                    {state.active_night_meta.icon} <span className="highlight-amber">{state.active_night_meta.name.toUpperCase()}</span> — {state.active_night_meta.summary}
                  </h1>
                </>
              )}

              {state.phase === 'day_debate' && (
                <>
                  <span className="director-kicker">
                    ☀️ DAWN BREAKS // WHO GOT SWAPPED? ({readyVoteCount}/{state.players.length} READY TO VOTE)
                  </span>
                  <h1>Expose the Shadows aloud—or spare everyone if all Shadows are in the Center!</h1>
                </>
              )}

              {state.phase === 'vote' && (
                <>
                  <span className="director-kicker">⚖️ VILLAGE EXECUTION VOTE // {votedCount} OF {state.players.length} LOCKED IN</span>
                  <h1>Secretly tap ONE suspect on your phone! (Circle vote 1-each = nobody dies!)</h1>
                </>
              )}

              {state.phase === 'reveal' && (
                <>
                  <span className="director-kicker">MIDNIGHT REVEAL // RECORDED IN HALL OF FAME</span>
                  <h1>
                    <span className="highlight-amber">{state.outcome_title}</span> — {state.outcome_detail}
                  </h1>
                </>
              )}
            </div>

            <div className="director-actions">
              {state.phase === 'deal_peek' && (
                <button type="button" className="btn-primary" onClick={() => void send('host.ms_advance_night')}>
                  Begin Night Now ▸
                </button>
              )}
              {state.phase === 'night' && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.ms_advance_night')}>
                  Skip Step ▸
                </button>
              )}
              {state.phase === 'day_debate' && (
                <div className="ms-debate-controls">
                  {state.options.debate_timer_sec > 0 && (
                    <div className={`ms-clock ${urgentDebate ? 'urgent' : ''}`}>{formatClock(debateMsLeft)}</div>
                  )}
                  <button type="button" className="btn-danger btn-lg" onClick={() => void send('host.start_vote')}>
                    START FINAL VOTE ▸
                  </button>
                </div>
              )}
              {state.phase === 'reveal' && (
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

          {/* Role Pool Reference Strip (Always visible so everyone can deduce!) */}
          {state.role_pool && state.role_pool.length > 0 && state.phase !== 'reveal' && (
            <section className="ms-pool-ribbon">
              <span className="ms-pool-label">ROLES IN THIS MATCH ({state.role_pool.length}):</span>
              <div className="ms-role-chips">
                {state.role_pool.map((r, i) => (
                  <span
                    key={`${r.id}-${i}`}
                    className={`ms-role-pill team-${r.team} ${
                      state.phase === 'night' && state.active_night_role === r.id ? 'waking' : ''
                    }`}
                  >
                    {r.icon} {r.name}
                  </span>
                ))}
              </div>
            </section>
          )}

          {/* MAIN STAGE BY PHASE */}
          {state.phase === 'night' && state.active_night_meta && (
            <section className="ms-night-stage">
              <div className="ms-moon-beacon">{state.active_night_meta.icon}</div>
              <h2>{state.active_night_meta.name} Wakes…</h2>
              <p className="muted">
                Everyone keep looking naturally at your phone—do NOT look around the room!
                Unassigned Center roles automatically advance after a few seconds.
              </p>
              <div className="ms-center-trio">
                {[1, 2, 3].map((n) => (
                  <div key={n} className="ms-center-card face-down">
                    <span>CENTER #{n}</span>
                    <strong>🌙</strong>
                  </div>
                ))}
              </div>
            </section>
          )}

          {(state.phase === 'deal_peek' || state.phase === 'day_debate' || state.phase === 'vote') && (
            <section className="ms-table-stage">
              <div className="ms-center-trio">
                {[1, 2, 3].map((n) => (
                  <div key={n} className="ms-center-card face-down">
                    <span>CENTER #{n}</span>
                    <strong>🌙</strong>
                  </div>
                ))}
              </div>
              <div className="ms-seat-grid">
                {state.players.map((p) => {
                  const statusLabel =
                    state.phase === 'deal_peek'
                      ? p.ready_night
                        ? '✓ Role Seen'
                        : 'Peeking…'
                      : state.phase === 'day_debate'
                        ? p.ready_vote
                          ? '✓ Ready to Vote'
                          : 'Debating…'
                        : p.has_voted
                          ? '✓ Vote Locked'
                          : 'Choosing suspect…';
                  const done =
                    (state.phase === 'deal_peek' && p.ready_night) ||
                    (state.phase === 'day_debate' && p.ready_vote) ||
                    (state.phase === 'vote' && p.has_voted);
                  return (
                    <div key={p.id} className={`ms-seat-card ${done ? 'done' : ''}`}>
                      <img src={avatarSrc(p.avatar)} alt={p.name} />
                      <strong>{p.name}</strong>
                      <span>{statusLabel}</span>
                    </div>
                  );
                })}
              </div>
            </section>
          )}

          {/* REVEAL PHASE: Starting -> Final Role Cards + Center Trio + Step-by-Step Night Swap Replay! */}
          {state.phase === 'reveal' && (
            <section className="ms-reveal-layout">
              <div className="ms-reveal-left">
                <div className="ms-reveal-grid">
                  {state.players.map((p) => {
                    const votedFor = state.players.find((t) => t.id === p.vote_target_id)?.name ?? '—';
                    return (
                      <div
                        key={p.id}
                        className={`ms-reveal-card ${p.eliminated ? 'eliminated' : ''} ${p.won ? 'won' : ''}`}
                      >
                        <div className="ms-reveal-head">
                          <img src={avatarSrc(p.avatar)} alt={p.name} />
                          <div>
                            <strong>{p.name}</strong>
                            <span>Voted: {votedFor} · {p.votes_against ?? 0} against</span>
                          </div>
                          {p.eliminated && <span className="ms-stamp dead">☠ OUT</span>}
                          {!p.eliminated && p.won && <span className="ms-stamp win">🏆 WON</span>}
                        </div>
                        <div className="ms-role-transition">
                          <span className="ms-start-role">{roleBadgeLabel(p.starting_role)}</span>
                          {p.swapped && (
                            <>
                              <span className="ms-swap-arrow">⇄</span>
                              <span className="ms-final-role">{roleBadgeLabel(p.current_role)}</span>
                            </>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>

                {/* 3 Revealed Center Cards */}
                {state.center_cards && (
                  <div className="ms-center-reveal-bar">
                    <span className="ms-pool-label">3 CENTER CARDS:</span>
                    {state.center_cards.map((c, idx) => (
                      <span key={idx} className={`ms-role-pill team-${c.team}`}>
                        #{idx + 1}: {c.icon} {c.name}
                      </span>
                    ))}
                  </div>
                )}
              </div>

              {/* Animated Night Swap Replay Timeline */}
              <aside className="ms-replay-panel">
                <h3>🌙 NIGHT SWAP REPLAY</h3>
                {(!state.night_replay || state.night_replay.length === 0) ? (
                  <p className="muted">Quiet night—no active role powers were triggered!</p>
                ) : (
                  <ol className="ms-replay-list">
                    {state.night_replay.map((ev) => (
                      <li key={ev.step}>
                        <div className="ms-replay-top">
                          <span>{ev.icon} {ev.role_name}</span>
                          <strong>{ev.actor_name}</strong>
                        </div>
                        <p>{ev.summary}</p>
                      </li>
                    ))}
                  </ol>
                )}
              </aside>
            </section>
          )}
        </main>
      )}

      {/* TAKEOVER QR OVERLAY */}
      {party.tv_overlay === 'takeover' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>SEAT TAKEOVER QR</h3>
              <button
                type="button"
                className="btn-mini"
                onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
              >
                ✕
              </button>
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
                <p>
                  Scan to take over <strong>{party.active_takeover.player_name}</strong>
                </p>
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
