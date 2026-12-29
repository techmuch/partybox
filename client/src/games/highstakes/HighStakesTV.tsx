import { useEffect, useRef, useState } from 'react';
import { consoleAudio } from '../../audio/consoleAudio';
import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import { avatarSrc } from '../../types';
import type { HighStakesGameView, HSMatSlot, NetworkInfo, PartyView } from '../../types';

interface HighStakesTVProps {
  party: PartyView;
  state: HighStakesGameView;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STAGE 01 // SECRET ESTIMATION',
    title: 'GUESS ANY NUMBER',
    body: 'Every question has a numeric answer. You do NOT need to know the exact fact—just lock in your best estimate privately on your phone!',
    badge: '120 ORIGINAL QUESTIONS · 4 PACKS',
  },
  {
    kicker: 'STAGE 02 // THE CASINO PAYOUT MAT',
    title: 'LOWEST TO HIGHEST ODDS',
    body: 'All guesses flip onto the emerald Casino Payout Mat in ascending order (duplicates stack!). Middle guesses pay 2:1 or 3:1, outer longshots pay up to 6:1, and ALL TOO HIGH on the far left pays 6:1!',
    badge: 'SYMMETRIC 2:1 → 6:1 PYRAMID',
  },
  {
    kicker: 'STAGE 03 // PRESS YOUR LUCK',
    title: '2 FREE TOKENS + BONUS CHIPS',
    body: 'Each round, place your 2 permanent Free Tokens anywhere on the mat—and stack earned Bankroll chips on top to multiply your haul! Watch live chips pile onto the TV before everyone locks in.',
    badge: 'FREE TOKENS NEVER LOST · BANKROLL AT RISK',
  },
  {
    kicker: 'STAGE 04 // CLOSEST WITHOUT GOING OVER',
    title: 'BEAT THE HOUSE & CLAIM THE CROWN',
    body: 'The highest guess that does NOT exceed the true answer wins (+3 Closest-Guess Bonus + full odds payout!). If every guess goes over, ALL TOO HIGH (6:1) sweeps the pot!',
    badge: 'HIGHEST BANKROLL AFTER FINAL ROUND WINS',
  },
];

const PACK_LABELS: Record<string, string> = {
  world: '🌍 WORLD & LANDMARKS',
  science: '🔬 SCIENCE & NATURE',
  pop_culture: '🎬 MOVIES, MUSIC & GAMES',
  everyday: '🎲 EVERYDAY & QUIRKY',
};

function fmtNum(n: number): string {
  return n.toLocaleString('en-US');
}

export function HighStakesTV({
  party,
  state,
  network,
  selectedIP,
  send,
}: HighStakesTVProps) {
  const prevPhaseRef = useRef<string>(state.phase);
  const prevBetTotalRef = useRef<number>(0);

  // Smooth client-side countdown synced to authoritative server timer
  const [remSec, setRemSec] = useState<number>(() => Math.ceil((state.timer_remaining_ms ?? 0) / 1000));
  useEffect(() => {
    const update = () => {
      if (state.paused) {
        setRemSec(Math.ceil((state.timer_remaining_ms ?? 0) / 1000));
        return;
      }
      if (state.timer_ends_at) {
        const diff = new Date(state.timer_ends_at).getTime() - Date.now();
        setRemSec(Math.max(0, Math.ceil(diff / 1000)));
      } else {
        setRemSec(Math.ceil((state.timer_remaining_ms ?? 0) / 1000));
      }
    };
    update();
    const id = window.setInterval(update, 200);
    return () => window.clearInterval(id);
  }, [state.timer_ends_at, state.timer_remaining_ms, state.paused]);

  // Procedural TV casino audio cues
  useEffect(() => {
    const prev = prevPhaseRef.current;
    prevPhaseRef.current = state.phase;
    if (prev !== state.phase) {
      if (state.phase === 'wager') {
        consoleAudio.hsDealMat();
      } else if (state.phase === 'round_result') {
        consoleAudio.hsReveal(state.winning_slot_index === 0);
      } else if (state.phase === 'game_over') {
        consoleAudio.hsReveal(true);
      }
    }
  }, [state.phase, state.winning_slot_index]);

  useEffect(() => {
    const totalBets = (state.mat ?? []).reduce((acc, slot) => acc + (slot.bets?.length ?? 0), 0);
    if (state.phase === 'wager' && totalBets > prevBetTotalRef.current) {
      consoleAudio.hsChipClink();
    }
    prevBetTotalRef.current = totalBets;
  }, [state.mat, state.phase]);

  const joinBase = selectedIP && network
    ? `http://${selectedIP}:${network.port}`
    : network?.base_url ?? window.location.origin;
  const joinUrl = `${joinBase}/join/${party.room_code}`;
  const qrSrc = `/api/rooms/${party.room_code}/qr.svg${selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : ''}`;
  const hsMeta = party.games.find((g) => g.id === 'highstakes');

  const togglePack = (packId: string) => {
    const set = new Set(state.options.packs);
    if (set.has(packId)) {
      if (set.size <= 1) return;
      set.delete(packId);
    } else {
      set.add(packId);
    }
    void send('host.set_options', { hs_packs: Array.from(set) });
  };

  const sortedPlayers = [...state.players].sort((a, b) => {
    if (b.bankroll !== a.bankroll) return b.bankroll - a.bankroll;
    if (b.closest_guesses !== a.closest_guesses) return b.closest_guesses - a.closest_guesses;
    return a.seat - b.seat;
  });

  const renderMatSlot = (slot: HSMatSlot) => {
    const isWin = state.phase === 'round_result' && slot.is_winner;
    const isDim = state.phase === 'round_result' && !slot.is_winner;
    const cls = [
      'hs-mat-slot',
      slot.is_all_high ? 'all-high' : '',
      isWin ? 'winner' : '',
      isDim ? 'dimmed' : '',
    ]
      .filter(Boolean)
      .join(' ');

    return (
      <div key={slot.index} className={cls}>
        <div className="hs-slot-odds">{slot.odds} : 1</div>
        {slot.is_all_high ? (
          <div className="hs-slot-card all-high">
            <span className="hs-slot-allhigh-kicker">UNDER ALL</span>
            <strong className="hs-slot-allhigh-title">ALL TOO HIGH</strong>
          </div>
        ) : (
          <div className="hs-slot-card">
            <strong className="hs-slot-val">
              {slot.guess_value !== undefined ? fmtNum(slot.guess_value) : '—'}
            </strong>
            <div className="hs-slot-authors">
              {(slot.player_names ?? []).map((name, idx) => (
                <span key={`${slot.index}-${idx}`} className="hs-author-pill">
                  {name}
                </span>
              ))}
            </div>
          </div>
        )}

        <div className="hs-slot-chips">
          {slot.bets.length === 0 ? (
            <span className="hs-no-chips">No bets</span>
          ) : (
            slot.bets.map((chip, idx) => (
              <div
                key={`${chip.player_id}-${chip.bet_index}-${idx}`}
                className={`hs-chip-pill ${chip.locked ? 'locked' : 'live'} ${chip.extra_chips > 0 ? 'boosted' : ''}`}
              >
                <img src={avatarSrc(chip.avatar)} alt="" className="hs-chip-av" />
                <span className="hs-chip-name">{chip.player_name}</span>
                <span className="hs-chip-stake">
                  {chip.extra_chips > 0 ? `1+${chip.extra_chips}` : '1'}
                </span>
              </div>
            ))
          )}
        </div>

        {isWin && (
          <div className="hs-win-ribbon">
            {slot.is_all_high ? '🔥 6:1 LONGSHOT!' : '★ WINNING SLOT'}
          </div>
        )}
      </div>
    );
  };

  return (
    <div className="tv-root hs-tv-root">
      {/* Top Bar */}
      <header className="tv-topbar">
        <div className="tv-brand">
          <button
            type="button"
            className="btn-hud"
            onClick={() => void send('party.return_home')}
          >
            ◀ PartyBox Home
          </button>
          <span className="brand-dot hs-brand-dot" />
          <span className="brand-name">HIGH STAKES</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.round_number > 0 && state.phase !== 'lobby' && (
            <span className={`hs-round-pill ${state.is_final_round ? 'final' : ''}`}>
              {state.is_final_round
                ? `🔥 FINAL QUESTION (${state.round_number}/${state.total_rounds})`
                : `QUESTION ${state.round_number} OF ${state.total_rounds}`}
            </span>
          )}
        </div>
        <div className="tv-controls">
          {hsMeta?.briefing_video && state.phase !== 'intro' && (
            <button
              type="button"
              className={`btn-hud ${party.tv_overlay === 'briefing' ? 'active-hud' : ''}`}
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'highstakes',
                })
              }
            >
              🎬 Briefing
            </button>
          )}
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
          {state.phase !== 'lobby' && state.phase !== 'game_over' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() => void send(state.paused ? 'host.resume' : 'host.pause')}
            >
              {state.paused ? '▶ Resume' : 'Pause'}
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

      {state.paused && (
        <div className="tv-pause-banner">
          <span>⏸ MATCH PAUSED — TIMERS FROZEN</span>
          <button type="button" className="btn-primary" onClick={() => void send('host.resume')}>
            Resume Match
          </button>
        </div>
      )}

      {/* ============================================================
          PHASE 1: LOBBY
         ============================================================ */}
      {state.phase === 'lobby' && (
        <main className="hs-stage hs-lobby-grid">
          <section className="hs-panel hs-lobby-main">
            <span className="hs-kicker">MONTE CARLO TRIVIA &amp; CASINO PAYOUT MAT</span>
            <h1 className="hs-hero-title">HIGH STAKES</h1>
            <p className="hs-subtitle">
              Guess any number. Bet on who got closest without going over. Press your luck for massive 6:1 payouts!
            </p>

            {/* Match Length */}
            <div className="hs-config-group">
              <div className="hs-config-label">MATCH LENGTH</div>
              <div className="hs-chip-row">
                {[
                  { rounds: 5, label: '5 Questions (Quick)' },
                  { rounds: 7, label: '7 Questions (Classic)' },
                  { rounds: 10, label: '10 Questions (Marathon)' },
                ].map((opt) => (
                  <button
                    key={opt.rounds}
                    className={`hs-opt-btn ${state.options.total_rounds === opt.rounds ? 'active' : ''}`}
                    onClick={() => void send('host.set_options', { total_rounds: opt.rounds })}
                  >
                    {opt.label}
                  </button>
                ))}
              </div>
            </div>

            {/* Timers */}
            <div className="hs-config-row-2">
              <div className="hs-config-group">
                <div className="hs-config-label">GUESS TIMER</div>
                <div className="hs-chip-row">
                  {[0, 25, 35, 50].map((sec) => (
                    <button
                      key={sec}
                      className={`hs-opt-btn sm ${state.options.guess_timer_sec === sec ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { hs_guess_timer_sec: sec })}
                    >
                      {sec === 0 ? 'Off' : `${sec}s`}
                    </button>
                  ))}
                </div>
              </div>
              <div className="hs-config-group">
                <div className="hs-config-label">WAGER TIMER</div>
                <div className="hs-chip-row">
                  {[0, 30, 45, 60].map((sec) => (
                    <button
                      key={sec}
                      className={`hs-opt-btn sm ${state.options.wager_timer_sec === sec ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { hs_wager_timer_sec: sec })}
                    >
                      {sec === 0 ? 'Off' : `${sec}s`}
                    </button>
                  ))}
                </div>
              </div>
            </div>

            {/* Trivia Packs */}
            <div className="hs-config-group">
              <div className="hs-config-label">
                TRIVIA PACKS ({state.available_packs.reduce((a, p) => a + (state.options.packs.includes(p.id) ? p.count : 0), 0)} QUESTIONS ACTIVE)
              </div>
              <div className="hs-pack-grid">
                {state.available_packs.map((pack) => {
                  const active = state.options.packs.includes(pack.id);
                  return (
                    <button
                      key={pack.id}
                      className={`hs-pack-card ${active ? 'active' : ''}`}
                      onClick={() => togglePack(pack.id)}
                    >
                      <div className="hs-pack-top">
                        <strong>{pack.name}</strong>
                        <span>{pack.count}Q</span>
                      </div>
                      <small>{pack.description}</small>
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="hs-lobby-cta">
              {hsMeta?.briefing_video && (
                <button
                  type="button"
                  className="btn-ghost btn-lg"
                  onClick={() => void send('party.briefing_control', { action: 'open', game_id: 'highstakes' })}
                >
                  🎬 Watch Briefing
                </button>
              )}
              <button
                type="button"
                className="btn-primary btn-lg"
                disabled={state.players.length < 3}
                onClick={() => void send('host.start_game')}
              >
                {state.players.length < 3
                  ? `NEED ${3 - state.players.length} MORE PLAYER${3 - state.players.length === 1 ? '' : 'S'} (3–10)`
                  : `DEAL QUESTION 1 (${state.players.length} PLAYERS) ▸`}
              </button>
              <label className="hs-skip-toggle">
                <input
                  type="checkbox"
                  checked={state.options.skip_intro}
                  onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                />
                Skip Briefing Video
              </label>
            </div>
          </section>

          <aside className="hs-panel hs-lobby-side">
            <div className="hs-qr-box">
              <img src={qrSrc} alt="Join QR" className="hs-qr-img" />
              <div className="hs-qr-meta">
                <span className="hs-kicker">SCAN TO JOIN TABLE</span>
                <strong className="hs-code">{party.room_code}</strong>
                <span className="hs-url">{joinUrl}</span>
              </div>
            </div>
            <div className="hs-roster-header">
              <span>PLAYERS AT TABLE ({state.players.length}/10)</span>
            </div>
            <div className="hs-roster-list">
              {state.players.map((p) => (
                <div key={p.id} className={`hs-roster-item ${p.connected ? '' : 'offline'}`}>
                  <img src={avatarSrc(p.avatar)} alt="" className="hs-roster-av" />
                  <span className="hs-roster-name">
                    {p.name}
                    {party.host_player_id === p.id && ' 👑'}
                  </span>
                  <span className="hs-roster-seat">Seat {p.seat + 1}</span>
                </div>
              ))}
            </div>
          </aside>
        </main>
      )}

      {/* ============================================================
          PHASE 2: EMBEDDED VIDEO BRIEFING INTRO (PLAYS ON TV, PHONE REMOTE)
         ============================================================ */}
      {state.phase === 'intro' && (
        hsMeta?.briefing_video ? (
          <div className="intro-stage sa-video-intro-stage">
            <TVBriefingPlayer party={party} game={hsMeta} mode="intro" send={send} />
          </div>
        ) : (() => {
          const slide = INTRO_SLIDES[state.intro_stage] ?? INTRO_SLIDES[0];
          return (
            <main className="hs-stage hs-intro-stage">
              <div className="hs-intro-card">
                <span className="hs-kicker">{slide.kicker}</span>
                <h1 className="hs-intro-title">{slide.title}</h1>
                <p className="hs-intro-body">{slide.body}</p>
                <div className="hs-intro-badge">{slide.badge}</div>
                <div className="hs-intro-dots">
                  {INTRO_SLIDES.map((_, idx) => (
                    <span key={idx} className={`hs-dot ${idx === state.intro_stage ? 'active' : ''}`} />
                  ))}
                </div>
                <div className="hs-intro-actions">
                  <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.advance_intro')}>
                    {state.intro_stage + 1 < state.intro_total_stages ? 'Next Slide ▸' : 'Deal Question 1 ▸'}
                  </button>
                  <button type="button" className="btn-ghost" onClick={() => void send('host.skip_intro')}>
                    Skip Briefing
                  </button>
                </div>
              </div>
            </main>
          );
        })()
      )}

      {/* ============================================================
          PHASE 3: SECRET NUMERIC GUESS
         ============================================================ */}
      {state.phase === 'guess' && state.question && (
        <main className="hs-stage hs-guess-stage">
          <div className="hs-question-card">
            <div className="hs-q-meta">
              <span className="hs-pack-pill">
                {PACK_LABELS[state.question.pack] ?? state.question.pack.toUpperCase()}
              </span>
              <span className="hs-unit-pill">ANSWER UNIT: {state.question.unit}</span>
              {state.options.guess_timer_sec > 0 && (
                <span className={`hs-timer-pill ${remSec <= 8 ? 'urgent' : ''}`}>
                  ⏱ {remSec}s
                </span>
              )}
            </div>
            <h1 className="hs-question-prompt">{state.question.prompt}</h1>
            <p className="hs-question-sub">
              Enter your best numeric estimate privately on your phone — no guesses are shown until everyone locks in!
            </p>
          </div>

          <section className="hs-guess-status-grid">
            {state.players.map((p) => (
              <div key={p.id} className={`hs-status-chip ${p.has_guessed ? 'ready' : ''}`}>
                <img src={avatarSrc(p.avatar)} alt="" className="hs-status-av" />
                <div className="hs-status-info">
                  <strong>{p.name}</strong>
                  <span>{p.has_guessed ? '✓ Guess Locked' : 'Thinking...'}</span>
                </div>
                <span className="hs-status-bank">${fmtNum(p.bankroll)}</span>
              </div>
            ))}
          </section>

          <div className="hs-stage-footer">
            <span className="hs-footer-note">
              {state.players.filter((p) => p.has_guessed).length} of {state.players.length} guesses locked
            </span>
            <button type="button" className="btn-ghost" onClick={() => void send('host.hs_lock_guesses')}>
              Deal Payout Mat Now ▸
            </button>
          </div>
        </main>
      )}

      {/* ============================================================
          PHASE 4: LIVE CASINO PAYOUT MAT (WAGER)
         ============================================================ */}
      {state.phase === 'wager' && state.question && (
        <main className="hs-stage hs-wager-stage">
          <div className="hs-wager-header">
            <div className="hs-wager-q">
              <span className="hs-unit-pill sm">UNIT: {state.question.unit}</span>
              <h2>{state.question.prompt}</h2>
            </div>
            <div className="hs-wager-controls">
              {state.options.wager_timer_sec > 0 && (
                <span className={`hs-timer-pill ${remSec <= 10 ? 'urgent' : ''}`}>
                  ⏱ {remSec}s
                </span>
              )}
              <button type="button" className="btn-primary" onClick={() => void send('host.hs_lock_wagers')}>
                Reveal Answer ▸
              </button>
            </div>
          </div>

          <section className="hs-casino-mat">
            <div className="hs-mat-banner">
              <span>♠ CASINO PAYOUT MAT · CLOSEST WITHOUT GOING OVER WINS · BET 2 TOKENS + RISK BANKROLL CHIPS ♠</span>
            </div>
            <div className="hs-mat-columns">
              {(state.mat ?? []).map(renderMatSlot)}
            </div>
          </section>

          <footer className="hs-bankroll-strip">
            {sortedPlayers.map((p) => (
              <div key={p.id} className={`hs-bank-chip ${p.bets_locked ? 'locked' : ''}`}>
                <img src={avatarSrc(p.avatar)} alt="" className="hs-bank-av" />
                <span className="hs-bank-name">{p.name}</span>
                <strong className="hs-bank-val">${fmtNum(p.bankroll)}</strong>
                <span className="hs-bank-state">
                  {p.bets_locked ? '🔒 LOCKED' : `${p.bets_placed}/2 bets`}
                </span>
              </div>
            ))}
          </footer>
        </main>
      )}

      {/* ============================================================
          PHASE 5: ANSWER REVEAL & PAYOUT (ROUND RESULT)
         ============================================================ */}
      {state.phase === 'round_result' && state.question && (
        <main className="hs-stage hs-result-stage">
          <section className="hs-answer-showcase">
            <div className="hs-answer-left">
              <span className="hs-kicker">OFFICIAL TRUE ANSWER</span>
              <div className="hs-answer-number-row">
                <strong className="hs-answer-big">
                  {state.question.answer !== undefined ? fmtNum(state.question.answer) : '—'}
                </strong>
                <span className="hs-answer-unit">{state.question.unit}</span>
              </div>
              <p className="hs-factoid">{state.question.factoid}</p>
            </div>
            <div className="hs-answer-right">
              <div className="hs-outcome-pill">{state.outcome_headline}</div>
              <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                {state.is_final_round ? 'Final Standings ▸' : `Deal Question ${state.round_number + 1} ▸`}
              </button>
            </div>
          </section>

          <section className="hs-casino-mat compact">
            <div className="hs-mat-columns">
              {(state.mat ?? []).map(renderMatSlot)}
            </div>
          </section>

          <section className="hs-payout-strip">
            {sortedPlayers.map((p) => (
              <div
                key={p.id}
                className={`hs-payout-card ${p.last_round_net > 0 ? 'gain' : p.last_round_net < 0 ? 'loss' : ''}`}
              >
                <div className="hs-payout-top">
                  <span className="hs-rank-badge">#{p.rank}</span>
                  <img src={avatarSrc(p.avatar)} alt="" className="hs-bank-av" />
                  <strong className="hs-payout-name">{p.name}</strong>
                </div>
                <div className="hs-payout-nums">
                  <strong className="hs-payout-bank">${fmtNum(p.bankroll)}</strong>
                  <span
                    className={`hs-payout-delta ${p.last_round_net > 0 ? 'pos' : p.last_round_net < 0 ? 'neg' : 'zero'}`}
                  >
                    {p.last_round_net > 0 ? `+${fmtNum(p.last_round_net)}` : fmtNum(p.last_round_net)}
                  </span>
                </div>
                {p.last_bonus > 0 && (
                  <span className="hs-closest-tag">★ +3 Closest Guess</span>
                )}
              </div>
            ))}
          </section>
        </main>
      )}

      {/* ============================================================
          PHASE 6: GAME OVER PODIUM
         ============================================================ */}
      {state.phase === 'game_over' && (
        <main className="hs-stage hs-gameover-stage">
          <div className="hs-gameover-banner">
            <div>
              <span className="hs-kicker">MATCH COMPLETE // RECORDED IN HALL OF FAME</span>
              <h1 className="hs-gameover-title">🏆 {state.outcome_headline}</h1>
            </div>
            <div className="hs-gameover-actions">
              <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.play_again', { keep_seats: true })}>
                Play Again
              </button>
              <button type="button" className="btn-ghost btn-lg" onClick={() => void send('party.return_home')}>
                PartyBox Home
              </button>
            </div>
          </div>

          <section className="hs-podium-grid">
            {sortedPlayers.map((p) => (
              <div key={p.id} className={`hs-podium-card ${p.won ? 'champion' : ''}`}>
                <div className="hs-podium-rank">{p.won ? '👑 #1' : `#${p.rank}`}</div>
                <img src={avatarSrc(p.avatar)} alt="" className="hs-podium-av" />
                <strong className="hs-podium-name">{p.name}</strong>
                <div className="hs-podium-bank">${fmtNum(p.bankroll)}</div>
                <span className="hs-podium-sub">
                  {p.closest_guesses} Closest Guess{p.closest_guesses === 1 ? '' : 'es'}
                </span>
              </div>
            ))}
          </section>
        </main>
      )}
    </div>
  );
}
