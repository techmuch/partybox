import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import type { NetworkInfo, PartyView, SpectrumGameView, SpectrumPacksInfo } from '../../types';
import { avatarSrc } from '../../types';
import { SpectrumDialSVG } from './SpectrumDialSVG';

interface SpectrumTVProps {
  party: PartyView;
  state: SpectrumGameView;
  packsInfo: SpectrumPacksInfo | null;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const INTRO_SLIDES = [
  {
    kicker: 'STEP 1 OF 4 // SECRET FREQUENCY',
    title: 'One Broadcaster Sees the Hidden Target',
    body: 'Each turn, the active Broadcaster holds their phone screen to secretly view where the golden 4-point target sits along the Left ↔ Right spectrum.',
  },
  {
    kicker: 'STEP 2 OF 4 // ONE CLUE, LIVE DIAL',
    title: 'Tune the Oscilloscope Together',
    body: 'The Broadcaster speaks ONE clue out loud. Their teammates debate and slide the dial on their phones—sweeping the glowing TV needle live until they LOCK DIAL.',
  },
  {
    kicker: 'STEP 3 OF 4 // RIVAL LEFT / RIGHT BET',
    title: 'Snipe +1 Point Before the Shutter Opens',
    body: 'In Team Clash (4–10p), rivals bet whether the true target lies LEFT or RIGHT of the locked needle. Correct bet = +1 pt—unless the active team nails a 4-pt Bullseye!',
  },
  {
    kicker: 'STEP 4 OF 4 // SHUTTER REVEAL & CATCH-UP',
    title: '4 · 3 · 2 Scoring & Comeback Turns',
    body: 'First team to the Target Score wins! Trail after hitting a 4-pt Bullseye? You earn an immediate Catch-Up Bonus Turn. Playing 2–3p? Co-op Hive-Mind gives 7 cards + bonus cards on every Bullseye!',
  },
];

export function SpectrumTV({
  party,
  state,
  packsInfo,
  network,
  selectedIP,
  send,
}: SpectrumTVProps) {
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
    void send('host.set_options', { spectrum_packs: Array.from(current) });
  };

  const solarPlayers = state.players.filter((p) => p.team === 'solar');
  const pulsePlayers = state.players.filter((p) => p.team === 'pulse');
  const isCoop = state.effective_mode === 'coop';
  const activeTeamName = state.active_team === 'solar' ? 'TEAM SOLAR' : 'TEAM PULSE';
  const rivalTeamName = state.active_team === 'solar' ? 'TEAM PULSE' : 'TEAM SOLAR';
  const shutterOpen = state.phase === 'round_reveal' || state.phase === 'game_over';
  const spMeta = party.games.find((g) => g.id === 'spectrum');

  return (
    <div className="tv-root sp-tv-root">
      <div className="sp-backdrop" aria-hidden="true" />

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot sp-dot" />
          <span className="brand-name">SPECTRUM DIAL</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.round_number > 0 && (
            <span className="round-pill">
              {state.overtime ? `OVERTIME // TURN ${state.round_number}` : `TURN ${state.round_number}`}
            </span>
          )}
        </div>

        <div className="tv-controls">
          {spMeta?.briefing_video && state.phase !== 'intro' && (
            <button
              type="button"
              className={`btn-hud ${party.tv_overlay === 'briefing' ? 'active-hud' : ''}`}
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'spectrum',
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
                  {state.effective_mode === 'coop'
                    ? `CO-OP HIVE-MIND ROSTER (${state.players.length}/10)`
                    : `TEAM SOLAR vs TEAM PULSE (${state.players.length}/10)`}
                </h2>
                <p className="muted">
                  {state.players.length < 4
                    ? '2–3 players automatically play Co-op Hive-Mind (add 4+ players to unlock Team Clash).'
                    : 'Click any player to swap teams, or tap Balance Teams!'}
                </p>
              </div>
              {state.effective_mode === 'teams' && state.players.length >= 2 && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.balance_teams')}>
                  ⚖ Balance Teams
                </button>
              )}
            </div>

            {state.effective_mode === 'teams' ? (
              <div className="sp-team-columns">
                <div className="sp-team-box solar">
                  <div className="sp-team-head">
                    <strong>☀ TEAM SOLAR</strong>
                    <span>{solarPlayers.length}</span>
                  </div>
                  <div className="sp-team-list">
                    {solarPlayers.map((p) => (
                      <button
                        key={p.id}
                        type="button"
                        className="sp-team-player"
                        onClick={() => void send('host.switch_team', { player_id: p.id, team: 'pulse' })}
                        title="Click to move to Team Pulse"
                      >
                        <img src={avatarSrc(p.avatar)} alt={p.name} />
                        <span>{p.name} {p.id === party.host_player_id ? '👑' : ''}</span>
                        <em>→ Pulse</em>
                      </button>
                    ))}
                  </div>
                </div>

                <div className="sp-team-box pulse">
                  <div className="sp-team-head">
                    <strong>⚡ TEAM PULSE</strong>
                    <span>{pulsePlayers.length}</span>
                  </div>
                  <div className="sp-team-list">
                    {pulsePlayers.map((p) => (
                      <button
                        key={p.id}
                        type="button"
                        className="sp-team-player"
                        onClick={() => void send('host.switch_team', { player_id: p.id, team: 'solar' })}
                        title="Click to move to Team Solar"
                      >
                        <img src={avatarSrc(p.avatar)} alt={p.name} />
                        <span>{p.name} {p.id === party.host_player_id ? '👑' : ''}</span>
                        <em>← Solar</em>
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            ) : (
              <div className="pb-player-chips" style={{ marginBottom: '1rem' }}>
                {state.players.map((p) => (
                  <div key={p.id} className="pb-player-chip">
                    <img src={avatarSrc(p.avatar)} alt={p.name} />
                    <span>{p.name}</span>
                    {p.id === party.host_player_id && <em>👑</em>}
                  </div>
                ))}
              </div>
            )}

            <div className="lobby-options">
              <div className="opt-group">
                <label className="opt-label">SPECTRUM PACKS ({packsInfo?.total_cards ?? 120} ORIGINAL CARDS)</label>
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
                      onClick={() => void send('host.set_options', { spectrum_mode: 'teams' })}
                    >
                      Team Clash (4+)
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${state.options.mode === 'coop' ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { spectrum_mode: 'coop' })}
                    >
                      Co-op Hive-Mind
                    </button>
                  </div>
                </div>

                {state.effective_mode === 'teams' && (
                  <div className="opt-control">
                    <span className="opt-label">WIN TARGET</span>
                    <div className="seg-group">
                      {[7, 10, 12].map((pts) => (
                        <button
                          key={pts}
                          type="button"
                          className={`seg-btn ${state.options.target_score === pts ? 'active' : ''}`}
                          onClick={() => void send('host.set_options', { target_score: pts })}
                        >
                          {pts} pts
                        </button>
                      ))}
                    </div>
                  </div>
                )}

                <div className="opt-control">
                  <span className="opt-label">CLUES</span>
                  <div className="seg-group">
                    <button
                      type="button"
                      className={`seg-btn ${!state.options.typed_clues ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { typed_clues: false })}
                    >
                      Spoken
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${state.options.typed_clues ? 'active' : ''}`}
                      onClick={() => void send('host.set_options', { typed_clues: true })}
                    >
                      Typed
                    </button>
                  </div>
                </div>
              </div>

              <div className="opt-toggles">
                {state.effective_mode === 'teams' && (
                  <label className="toggle-pill">
                    <input
                      type="checkbox"
                      checked={state.options.catch_up_rule}
                      onChange={(e) => void send('host.set_options', { catch_up_rule: e.target.checked })}
                    />
                    <span>Catch-Up Bonus Turn (on 4-pt Bullseye)</span>
                  </label>
                )}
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
                  : state.effective_mode === 'coop'
                    ? `${state.players.length} players ready for 7-card Co-op Hive-Mind (18+ pts to win)`
                    : `Team Solar (${solarPlayers.length}) vs Team Pulse (${pulsePlayers.length}) · First to ${state.options.target_score} pts`}
              </div>
              <div className="lobby-launch-actions">
                {spMeta?.briefing_video && (
                  <button
                    type="button"
                    className="btn-ghost btn-lg"
                    onClick={() => void send('party.briefing_control', { action: 'open', game_id: 'spectrum' })}
                  >
                    🎬 Watch Briefing
                  </button>
                )}
                <button
                  type="button"
                  className="btn-primary btn-xl"
                  disabled={state.players.length < 2}
                  onClick={() => void send('host.start_game')}
                >
                  LAUNCH SPECTRUM DIAL ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING INTRO (PLAYS ON TV, CONTROLLED FROM PHONE) */}
      {state.phase === 'intro' && (
        spMeta?.briefing_video ? (
          <div className="intro-stage sa-video-intro-stage">
            <TVBriefingPlayer party={party} game={spMeta} mode="intro" send={send} />
          </div>
        ) : (() => {
          const slide = INTRO_SLIDES[Math.min(state.intro_stage, INTRO_SLIDES.length - 1)];
          return (
            <main className="tv-stage-centered">
              <div className="sp-intro-card">
                <span className="intro-kicker">{slide.kicker}</span>
                <h1>{slide.title}</h1>
                <p className="muted sp-intro-body">{slide.body}</p>
                <div className="sp-intro-dial-preview">
                  <SpectrumDialSVG
                    dialPos={64}
                    targetPos={66}
                    shutterOpen={state.intro_stage !== 1}
                    leftPole="Harmless"
                    rightPole="Lethal"
                    rivalBet={state.intro_stage === 2 ? 'right' : ''}
                    pointsBadge={state.intro_stage === 3 ? 4 : null}
                    compact
                  />
                </div>
                <div className="play-again-row" style={{ justifyContent: 'center', marginTop: '1rem' }}>
                  <button type="button" className="btn-ghost" onClick={() => void send('host.skip_intro')}>
                    Skip Intro
                  </button>
                  <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.advance_intro')}>
                    {state.intro_stage >= INTRO_SLIDES.length - 1 ? 'START TURN 1 ▸' : 'NEXT ▸'}
                  </button>
                </div>
              </div>
            </main>
          );
        })()
      )}

      {/* ACTIVE OSCILLOSCOPE STAGE */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="sp-tv-stage">
          {/* Scoreboard Ribbon */}
          {isCoop ? (
            <section className="sp-scoreboard coop">
              <div className="sp-score-card coop-score">
                <span className="sp-team-kicker">HIVE-MIND SCORE</span>
                <strong>{state.coop_score} <span>pts</span></strong>
                <div className="sp-score-bar">
                  <div style={{ width: `${Math.min(100, (state.coop_score / 22) * 100)}%` }} />
                </div>
              </div>
              <div className="sp-score-card coop-cards">
                <span className="sp-team-kicker">CARDS REMAINING</span>
                <strong>{state.coop_cards_left}</strong>
                <span className="muted">Bullseye = +1 Bonus Card!</span>
              </div>
            </section>
          ) : (
            <section className="sp-scoreboard teams">
              <div className={`sp-score-card solar ${state.active_team === 'solar' ? 'active' : ''}`}>
                <div className="sp-score-top">
                  <span className="sp-team-kicker">☀ TEAM SOLAR</span>
                  <strong>{state.solar_score} <span>/ {state.options.target_score}</span></strong>
                </div>
                <div className="sp-score-bar">
                  <div style={{ width: `${Math.min(100, (state.solar_score / state.options.target_score) * 100)}%` }} />
                </div>
                <div className="sp-score-roster">
                  {solarPlayers.map((p) => (
                    <span key={p.id} className={p.is_psychic ? 'psychic-pill' : ''}>
                      {p.is_psychic ? '📡 ' : ''}{p.name}
                    </span>
                  ))}
                </div>
              </div>

              <div className={`sp-score-card pulse ${state.active_team === 'pulse' ? 'active' : ''}`}>
                <div className="sp-score-top">
                  <span className="sp-team-kicker">⚡ TEAM PULSE</span>
                  <strong>{state.pulse_score} <span>/ {state.options.target_score}</span></strong>
                </div>
                <div className="sp-score-bar">
                  <div style={{ width: `${Math.min(100, (state.pulse_score / state.options.target_score) * 100)}%` }} />
                </div>
                <div className="sp-score-roster">
                  {pulsePlayers.map((p) => (
                    <span key={p.id} className={p.is_psychic ? 'psychic-pill' : ''}>
                      {p.is_psychic ? '📡 ' : ''}{p.name}
                    </span>
                  ))}
                </div>
              </div>
            </section>
          )}

          {/* Phase Director Banner */}
          <section className={`phase-director sp-director team-${state.active_team}`}>
            <div className="director-text">
              {state.phase === 'psychic_clue' && (
                <>
                  <span className="director-kicker">
                    {isCoop ? 'CO-OP HIVE-MIND' : activeTeamName} // SECRET TARGET LOCKED
                  </span>
                  <h1>
                    <span className="highlight-amber">{state.psychic_name}</span> is the Broadcaster — speak ONE clue!
                  </h1>
                </>
              )}
              {state.phase === 'dial_turn' && (
                <>
                  <span className="director-kicker">
                    {isCoop ? 'CO-OP TUNING' : `${activeTeamName} TUNING`} // BROADCASTER: {state.psychic_name}
                  </span>
                  <h1>
                    {state.clue_text
                      ? <>CLUE: <span className="highlight-amber">“{state.clue_text}”</span> — Sweep &amp; Lock the Dial!</>
                      : <>Sweep the Oscilloscope on your phones &amp; tap <span className="highlight-emerald">LOCK DIAL</span>!</>}
                  </h1>
                </>
              )}
              {state.phase === 'rival_bet' && (
                <>
                  <span className="director-kicker">DIAL LOCKED AT {Math.round(state.dial_pos)} // {rivalTeamName} SNIPE BET</span>
                  <h1>
                    <span className="highlight-amber">{rivalTeamName}</span>: Is the true target ◀ LEFT or RIGHT ▶?
                  </h1>
                </>
              )}
              {state.phase === 'round_reveal' && (
                <>
                  <span className="director-kicker">
                    SHUTTER OPEN! // {state.last_points_scored === 4 ? 'BULLSEYE (+4 PTS)' : state.last_points_scored > 0 ? `+${state.last_points_scored} POINTS` : 'OUTSIDE TARGET (0 PTS)'}
                    {state.last_rival_scored > 0 ? ` · ${rivalTeamName} SNIPE +1!` : ''}
                  </span>
                  <h1>
                    {state.last_points_scored === 4 && (
                      <><span className="highlight-amber">🎯 PURE TELEPATHY!</span> +4 Points{state.catch_up_triggered ? ' + CATCH-UP BONUS TURN!' : state.coop_bonus_card ? ' + BONUS CARD!' : '!'}</>
                    )}
                    {state.last_points_scored === 3 && (
                      <><span className="highlight-emerald">LOCKED IN!</span> +3 Points{state.last_rival_scored > 0 ? ` · ${rivalTeamName} sniped +1!` : ''}</>
                    )}
                    {state.last_points_scored === 2 && (
                      <>CLOSE SIGNAL! +2 Points{state.last_rival_scored > 0 ? ` · ${rivalTeamName} sniped +1!` : ''}</>
                    )}
                    {state.last_points_scored === 0 && (
                      <>STATIC MISS! 0 Points{state.last_rival_scored > 0 ? ` · ${rivalTeamName} sniped +1!` : ''}</>
                    )}
                  </h1>
                </>
              )}
              {state.phase === 'game_over' && (
                <>
                  <span className="director-kicker">BROADCAST COMPLETE // RECORDED IN HALL OF FAME</span>
                  <h1>
                    {isCoop ? (
                      <>HIVE-MIND RANK: <span className="highlight-amber">{state.coop_rating}</span> ({state.coop_score} pts)</>
                    ) : (
                      <>VICTORY: <span className="highlight-amber">{state.winner_team === 'solar' ? '☀ TEAM SOLAR' : '⚡ TEAM PULSE'}</span> WINS!</>
                    )}
                  </h1>
                </>
              )}
            </div>

            <div className="director-actions">
              {state.phase === 'psychic_clue' && !state.options.typed_clues && (
                <button type="button" className="btn-primary" onClick={() => void send('host.advance_clue')}>
                  Clue Spoken ▸
                </button>
              )}
              {state.phase === 'dial_turn' && (
                <button type="button" className="btn-primary" onClick={() => void send('host.lock_dial')}>
                  Lock Dial ▸
                </button>
              )}
              {state.phase === 'rival_bet' && (
                <div className="play-again-row">
                  <button type="button" className="btn-ghost" onClick={() => void send('host.bet_side', { side: 'left' })}>
                    ◀ Bet Left
                  </button>
                  <button type="button" className="btn-ghost" onClick={() => void send('host.bet_side', { side: 'right' })}>
                    Bet Right ▶
                  </button>
                </div>
              )}
              {state.phase === 'round_reveal' && (
                <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.next_round')}>
                  {state.catch_up_triggered ? 'CATCH-UP BONUS TURN ▸' : 'NEXT TURN ▸'}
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

          {/* Centerpiece 180° Mechanical Oscilloscope Dial */}
          {state.card && (
            <section className="sp-dial-stage">
              <div className="sp-card-pack-tag">{state.card.pack_label}</div>
              <SpectrumDialSVG
                dialPos={state.dial_pos}
                targetPos={state.target_pos}
                shutterOpen={shutterOpen}
                leftPole={state.card.left}
                rightPole={state.card.right}
                livePicks={state.phase === 'dial_turn' ? state.live_dial_picks : undefined}
                players={state.players}
                rivalBet={state.rival_bet}
                pointsBadge={shutterOpen ? state.last_points_scored : null}
              />
            </section>
          )}
        </main>
      )}

      {/* PAUSE MODAL */}
      {state.paused && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <span className="intro-kicker">FREQUENCY ON HOLD</span>
            <h2>GAME PAUSED</h2>
            <p className="muted">Resume from the TV or Host Phone Remote.</p>
            <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.resume')}>
              Resume Broadcast
            </button>
          </div>
        </div>
      )}

      {/* HISTORY LOG */}
      {party.tv_overlay === 'history' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>SPECTRUM LOG ({state.history?.length ?? 0} TURNS)</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <div className="history-list">
              {(state.history ?? []).slice().reverse().map((r) => (
                <div key={r.round_number} className="history-item">
                  <div className="history-top">
                    <strong>Turn {r.round_number}: {r.card.left} ↔ {r.card.right}</strong>
                    <span className="history-target">+{r.points_scored} pts</span>
                  </div>
                  <div className="history-meta">
                    Broadcaster: <strong>{r.psychic_name}</strong>
                    {r.clue_text ? ` · Clue: “${r.clue_text}”` : ''}
                    {` · Dial ${Math.round(r.dial_pos)} vs Target ${Math.round(r.target_pos)}`}
                    {r.rival_scored > 0 ? ' · Rival Snipe +1' : ''}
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
