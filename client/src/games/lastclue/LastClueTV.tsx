import type { LastClueGameView, LastCluePacksInfo, NetworkInfo, PartyView } from '../../types';
import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import { avatarSrc } from '../../types';

interface LastClueTVProps {
  party: PartyView;
  state: LastClueGameView;
  packsInfo: LastCluePacksInfo | null;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STEP 1 OF 4 // CO-OP WORD GAME-SHOW',
    title: 'One Guesser. Secret Mystery Word. Zero Peeking.',
    body: 'Every card, one rotating Guesser NEVER sees the Mystery Word (eyes can stay right on the TV!). Everyone else sees it privately on their phone and enters ONE single-word clue—or TWO clues each in 3-player mode!',
  },
  {
    kicker: 'STEP 2 OF 4 // ELECTRIC COLLISION ZAP!',
    title: 'Identical or Matching-Stem Clues CANCEL OUT!',
    body: 'Think clever, not obvious! Any duplicate clues, plurals, word-family stems, or typos automatically ZAP OUT! Clue-Givers privately review on their phones to strike any sneaky variants before revealing to the TV.',
  },
  {
    kicker: 'STEP 3 OF 4 // ONE SHOT OR SAFE PASS',
    title: 'Only the Surviving Clues Hit the TV Podiums!',
    body: 'Zapped podiums lock behind crimson ⚡ ZAPPED shutters while surviving clues glow bright. The Guesser gets ONE shot to name the Mystery Word—or tap PASS safely!',
  },
  {
    kicker: 'STEP 4 OF 4 // 13-CARD DECK SCORING',
    title: 'Correct +1 · Pass 0 · Wrong Burns an Extra Card!',
    body: 'A wrong guess loses the current card AND burns the top card of the remaining deck (-2 potential points!). Score 9+/13 (70%+) to claim a Co-op victory in the PartyBox Hall of Fame!',
  },
];

export function LastClueTV({
  party,
  state,
  packsInfo,
  network,
  selectedIP,
  send,
}: LastClueTVProps) {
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
    void send('host.set_options', { lastclue_packs: Array.from(current) });
  };

  const guesser = state.players.find((p) => p.id === state.guesser_id);

  return (
    <div className="tv-root lc-tv-root">
      <div className="lc-backdrop" aria-hidden="true" />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot lc-dot" />
          <span className="brand-name">LAST CLUE STANDING</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.card_number > 0 && (
            <span className="round-pill">
              CARD {state.card_number} · {state.deck_remaining} LEFT IN DECK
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
              Cards ({state.history.length})
            </button>
          )}
          {state.phase !== 'intro' && (
            <button
              type="button"
              className="btn-hud"
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'lastclue',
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
                <h2>CO-OP STUDIO TEAM ({state.players.length}/10)</h2>
                <p className="muted">Work together across a 13-card Mystery Word deck—duplicate clues zap each other!</p>
              </div>
              {state.players.length >= 2 && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.randomize_seats')}>
                  Shuffle Order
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
              <div className="opt-group">
                <label className="opt-label">
                  MYSTERY WORD PACKS ({packsInfo?.total_words ?? 400} ORIGINAL WORDS)
                </label>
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
                  <span className="opt-label">DECK LENGTH</span>
                  <div className="seg-group">
                    {[
                      [5, '5 Cards (Sprint)'],
                      [7, '7 Cards (Quick)'],
                      [13, '13 Cards (Classic)'],
                    ].map(([sz, label]) => (
                      <button
                        key={String(sz)}
                        type="button"
                        className={`seg-btn ${state.options.deck_size === sz ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { deck_size: sz })}
                      >
                        {label}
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
                {state.players.length < 3
                  ? `Need ${3 - state.players.length} more player${3 - state.players.length === 1 ? '' : 's'} (3–10 players)`
                  : state.players.length === 3
                    ? '3-Player Variant Active: Each Clue-Giver submits 2 distinct clues (4 total)!'
                    : `${state.players.length} Players Ready: ${state.players.length - 1} Clue-Givers per card`}
              </div>
              <div className="lobby-launch-actions">
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() =>
                    void send('party.briefing_control', {
                      action: 'open',
                      game_id: 'lastclue',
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
                  START SHOW ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING */}
      {state.phase === 'intro' && (() => {
        const meta = party.games.find((g) => g.id === 'lastclue');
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
            <div className="sp-intro-card lc-intro-card">
              <span className="intro-kicker">{slide.kicker}</span>
              <h1>{slide.title}</h1>
              <p className="muted sp-intro-body">{slide.body}</p>
            </div>
          </main>
        );
      })()}

      {/* ACTIVE GAME-SHOW STAGE */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="lc-tv-stage">
          {/* Top Co-op Scoreboard & 13-Card Progress Rail */}
          <section className="lc-score-ribbon">
            <div className="lc-score-metric won">
              <span>SCORE</span>
              <strong>
                {state.score} <em>/ {state.deck_size}</em>
              </strong>
            </div>
            <div className="lc-score-metric">
              <span>DECK LEFT</span>
              <strong>{state.deck_remaining}</strong>
            </div>
            <div className="lc-score-metric streak">
              <span>STREAK</span>
              <strong>🔥 {state.streak}</strong>
            </div>
            <div className="lc-score-metric burned">
              <span>BURNED</span>
              <strong>-{state.burned_count}</strong>
            </div>
            {guesser && state.phase !== 'game_over' && (
              <div className="lc-guesser-badge">
                <img src={avatarSrc(guesser.avatar)} alt={guesser.name} />
                <div>
                  <span>ACTIVE GUESSER</span>
                  <strong>{guesser.name}</strong>
                </div>
              </div>
            )}
          </section>

          {/* Phase Director Banner */}
          <section
            className={`phase-director lc-director ${
              state.phase === 'round_result' ? `outcome-${state.last_outcome}` : ''
            }`}
          >
            <div className="director-text">
              {state.phase === 'write_clues' && (
                <>
                  <span className="director-kicker">
                    SECRET CLUE ENTRY // {state.submitted_givers} OF {state.total_givers} CLUE-GIVERS LOCKED IN
                    {state.clues_per_giver === 2 ? ' · 3P DOUBLE-CLUE MODE' : ''}
                  </span>
                  <h1>
                    <span className="highlight-amber">{state.guesser_name}</span> is guessing — Everyone else write{' '}
                    {state.clues_per_giver === 2 ? 'TWO secret clues' : 'ONE secret clue'}!
                  </h1>
                </>
              )}

              {state.phase === 'review_clues' && (
                <>
                  <span className="director-kicker">
                    PRIVATE COLLISION CHECK // {state.zapped_count} AUTO-ZAPPED · {state.surviving_count} SURVIVING
                  </span>
                  <h1>
                    Clue-Givers are checking for sneaky duplicates on their phones before sending to TV…
                  </h1>
                </>
              )}

              {state.phase === 'guess' && (
                <>
                  <span className="director-kicker">
                    {state.surviving_count === 0
                      ? '⚡ TOTAL WIPEOUT // 0 CLUES SURVIVED!'
                      : `⚡ ${state.zapped_count} ZAPPED · ${state.surviving_count} CLUE${state.surviving_count === 1 ? '' : 'S'} STANDING`}
                  </span>
                  <h1>
                    <span className="highlight-amber">{state.guesser_name}</span> — Name the Mystery Word (or PASS safely)!
                  </h1>
                </>
              )}

              {state.phase === 'round_result' && (
                <>
                  <span className="director-kicker">
                    MYSTERY WORD REVEAL // PACK: {state.pack_label?.toUpperCase()}
                  </span>
                  <h1>
                    {state.last_outcome === 'correct' && (
                      <>
                        ✓ NAILED IT! <span className="highlight-emerald">“{state.mystery_word}”</span> (+1 pt!)
                      </>
                    )}
                    {state.last_outcome === 'passed' && (
                      <>
                        ✋ SAFE PASS — Mystery Word was <span className="highlight-amber">“{state.mystery_word}”</span> (0 penalty)
                      </>
                    )}
                    {state.last_outcome === 'wrong' && (
                      <>
                        ✕ MISS (“{state.last_guess}”) — Word was{' '}
                        <span className="highlight-crimson">“{state.mystery_word}”</span>
                        {state.last_burned_extra ? ' · 🔥 1 DECK CARD BURNED!' : ''}
                      </>
                    )}
                  </h1>
                </>
              )}

              {state.phase === 'game_over' && (
                <>
                  <span className="director-kicker">
                    FINAL TEAM SCORE: {state.score} / {state.deck_size} · BEST STREAK: 🔥 {state.best_streak}
                  </span>
                  <h1>
                    {state.rating_title} — <span className="highlight-amber">{state.rating_subtitle}</span>
                  </h1>
                </>
              )}
            </div>

            <div className="director-actions">
              {state.phase === 'review_clues' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.lc_approve_review')}>
                  SEND SURVIVORS TO TV ▸
                </button>
              )}
              {state.phase === 'guess' && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.lc_pass_guess')}>
                  Pass Safely
                </button>
              )}
              {state.phase === 'round_result' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                  {state.deck_remaining === 0 ? 'VIEW FINAL SCORE ▸' : 'NEXT MYSTERY CARD ▸'}
                </button>
              )}
              {state.phase === 'game_over' && (
                <div className="gameover-btns">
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

          {/* Center Studio Podium Arena */}
          <section className="lc-podium-arena">
            {state.phase === 'write_clues' && (
              <div className="lc-waiting-grid">
                {state.players
                  .filter((p) => !p.is_guesser)
                  .map((p) => (
                    <div key={p.id} className={`lc-podium-wait ${p.has_submitted ? 'locked' : ''}`}>
                      <img src={avatarSrc(p.avatar)} alt={p.name} />
                      <strong>{p.name}</strong>
                      <span>
                        {p.has_submitted
                          ? state.clues_per_giver === 2
                            ? '✓ 2 CLUES LOCKED'
                            : '✓ CLUE LOCKED'
                          : 'Writing clue…'}
                      </span>
                    </div>
                  ))}
              </div>
            )}

            {state.phase === 'review_clues' && (
              <div className="lc-review-shield">
                <div className="lc-zap-emblem">⚡</div>
                <h2>COLLISION SCANNER ACTIVE</h2>
                <p className="muted">
                  <strong>{state.zapped_count}</strong> clue{state.zapped_count === 1 ? '' : 's'} auto-zapped ·{' '}
                  <strong>{state.surviving_count}</strong> standing. Clue-Givers are confirming on their phones (kept hidden from{' '}
                  {state.guesser_name}!).
                </p>
              </div>
            )}

            {(state.phase === 'guess' || state.phase === 'round_result') && (
              <div className="lc-podium-wrap">
                {state.phase === 'round_result' && state.mystery_word && (
                  <div className="lc-mystery-banner">
                    <span>MYSTERY WORD</span>
                    <strong>{state.mystery_word}</strong>
                  </div>
                )}

                <div className="lc-podium-grid">
                  {(state.clues ?? []).map((c) => {
                    const isZapped = c.zapped;
                    const showWord = !c.hidden && Boolean(c.word);
                    return (
                      <div
                        key={c.index}
                        className={`lc-podium ${isZapped ? 'zapped' : 'survived'} ${c.hidden ? 'shuttered' : ''}`}
                      >
                        <span className="lc-podium-tag">
                          {isZapped
                            ? c.status === 'invalid_target'
                              ? '✕ INVALID WORD'
                              : '⚡ ZAPPED'
                            : '✓ SURVIVED'}
                        </span>
                        <strong className="lc-podium-word">
                          {showWord ? c.word : '⚡ COLLISION'}
                        </strong>
                        <span className="lc-podium-author">{c.player_name}</span>
                      </div>
                    );
                  })}
                </div>
              </div>
            )}

            {state.phase === 'game_over' && (
              <div className="lc-gameover-summary">
                <div className="lc-final-score-big">
                  {state.score} <span>/ {state.deck_size}</span>
                </div>
                <div className="lc-final-pills">
                  <span className="pill-good">✓ {state.score} Correct</span>
                  <span className="pill-neutral">✋ {state.passed_count} Passed</span>
                  <span className="pill-bad">✕ {state.wrong_count} Wrong (-{state.burned_count} Burned)</span>
                </div>
                <div className="lc-final-words">
                  {(state.history ?? []).map((h) => (
                    <span key={h.card_number} className={`lc-word-chip outcome-${h.outcome}`}>
                      {h.outcome === 'correct' ? '✓' : h.outcome === 'passed' ? '✋' : '✕'} {h.mystery_word}
                    </span>
                  ))}
                </div>
              </div>
            )}
          </section>
        </main>
      )}

      {/* HISTORY OVERLAY */}
      {party.tv_overlay === 'history' && state.history && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card pb-wide-modal" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>CARD LOG ({state.history.length})</h3>
              <button
                type="button"
                className="btn-mini"
                onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
              >
                ✕
              </button>
            </div>
            <div className="history-list">
              {state.history.map((h) => (
                <div key={h.card_number} className="history-item">
                  <div className="history-top">
                    <strong>
                      #{h.card_number} · {h.mystery_word}
                    </strong>
                    <span className="history-target">
                      {h.guesser_name}: {h.outcome.toUpperCase()}
                      {h.guess_text ? ` (“${h.guess_text}”)` : ''}
                    </span>
                  </div>
                  <div className="history-meta">
                    {h.clues
                      .map((c) => `${c.player_name}: ${c.status === 'valid' ? c.word : `⚡${c.word}`}`)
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
