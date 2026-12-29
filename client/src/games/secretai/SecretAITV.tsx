import { TVBriefingPlayer } from '../../party/BriefingPlayer';
import type { NetworkInfo, PartyView, SAPower, SecretAIGameView } from '../../types';
import { saPowerLabel, secretAIAvatarSrc } from '../../types';

interface SecretAITVProps {
  party: PartyView;
  state: SecretAIGameView;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function SecretAITV({ party, state, network, selectedIP, send }: SecretAITVProps) {
  const ipQuery = selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : '';
  const joinBase = network
    ? `http://${selectedIP || network.primary_ip}:${network.port}`
    : window.location.origin;
  const joinURL = `${joinBase}/join/${party.room_code}`;
  const qrURL = `/api/rooms/${party.room_code}/qr.svg${ipQuery}`;

  const moveSeat = (index: number, delta: number) => {
    const ids = state.players.map((p) => p.id);
    const target = index + delta;
    if (target < 0 || target >= ids.length) return;
    [ids[index], ids[target]] = [ids[target], ids[index]];
    void send('host.set_seat_order', { player_ids: ids });
  };

  const adminName = state.players.find((p) => p.id === state.admin_id)?.name ?? '';
  const archName = state.players.find((p) => p.id === state.architect_candidate_id)?.name ?? '';
  const secretAIMeta = party.games.find((g) => g.id === 'secretai');

  return (
    <div className={`tv-root sa-theme ${state.singularity_zone ? 'sa-singularity' : ''}`}>
      {/* Secret AI Painted Mainframe Backdrop */}
      <div className="atmosphere-layer" aria-hidden="true">
        <img src="/art/secretai/backdrop.jpg" alt="" className="atmosphere-backdrop" />
        <div className="atmosphere-vignette" />
      </div>

      <header className="tv-topbar">
        <div className="tv-brand">
          <button type="button" className="btn-hud" onClick={() => void send('party.return_home')}>
            ◀ PartyBox Home
          </button>
          <span className="brand-dot sa-dot" />
          <span className="brand-name sa-brand">SECRET AI</span>
          <span className="room-pill">PARTY {party.room_code}</span>
          {state.cycle > 0 && <span className="round-pill">CYCLE {state.cycle}</span>}
        </div>
        <div className="tv-controls">
          {secretAIMeta?.briefing_video && state.phase !== 'intro' && (
            <button
              type="button"
              className={`btn-hud ${party.tv_overlay === 'briefing' ? 'active-hud' : ''}`}
              onClick={() =>
                void send('party.briefing_control', {
                  action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                  game_id: 'secretai',
                })
              }
            >
              🎬 Briefing
            </button>
          )}
          {state.history.length > 0 && (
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

      {/* LOBBY */}
      {state.phase === 'lobby' && (
        <main className="tv-lobby">
          <section className="lobby-join-panel">
            <div className="lobby-kicker">SCAN TO JOIN SECRET AI (5–10 PLAYERS)</div>
            <div className="qr-frame">
              <img src={qrURL} alt={`Join ${party.room_code}`} className="qr-img" />
            </div>
            <div className="lobby-code-display">{party.room_code}</div>
            <div className="lobby-url">{joinURL}</div>
          </section>

          <section className="lobby-roster-panel">
            <div className="panel-head">
              <div>
                <h2>COUNCIL SEATING ({state.players.length}/10)</h2>
                <p className="muted">
                  Board Tier: <strong>{state.board_tier} Players</strong> · {state.role_counts.humans} Humans vs. {state.role_counts.synthetics} Synthetic(s) + 1 Secret AI
                </p>
              </div>
              {state.players.length >= 2 && (
                <button type="button" className="btn-ghost" onClick={() => void send('host.randomize_seats')}>
                  Shuffle Seats
                </button>
              )}
            </div>

            <div className="lobby-seat-list">
              {state.players.map((p, idx) => (
                <div key={p.id} className="lobby-seat-row">
                  <span className="lobby-seat-num">#{idx + 1}</span>
                  <img src={secretAIAvatarSrc(p.avatar)} alt={p.name} className="lobby-avatar" />
                  <span className="lobby-seat-name">{p.name}</span>
                  <div className="lobby-seat-actions">
                    <button type="button" className="btn-mini" disabled={idx === 0} onClick={() => moveSeat(idx, -1)}>↑</button>
                    <button type="button" className="btn-mini" disabled={idx === state.players.length - 1} onClick={() => moveSeat(idx, 1)}>↓</button>
                    <button type="button" className="btn-mini danger" onClick={() => void send('host.kick_player', { player_id: p.id })}>✕</button>
                  </div>
                </div>
              ))}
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
              <label className="toggle-pill">
                <input
                  type="checkbox"
                  checked={state.options.allow_vote_change}
                  onChange={(e) => void send('host.set_options', { allow_vote_change: e.target.checked })}
                />
                <span>Allow Vote Change Before Lock</span>
              </label>
            </div>

            <div className="lobby-launch-bar">
              <div className="player-count-note">
                {state.players.length < 5
                  ? `Need ${5 - state.players.length} more engineer${5 - state.players.length === 1 ? '' : 's'} to start (min 5)`
                  : `${state.players.length} Engineers ready — ${state.board_tier} Player Mainframe active`}
              </div>
              <div className="lobby-launch-actions">
                {secretAIMeta?.briefing_video && (
                  <button
                    type="button"
                    className="btn-ghost btn-lg"
                    onClick={() => void send('party.briefing_control', { action: 'open', game_id: 'secretai' })}
                  >
                    🎬 Watch Briefing
                  </button>
                )}
                <button
                  type="button"
                  className="btn-primary btn-xl"
                  disabled={state.players.length < 5}
                  onClick={() => void send('host.start_game')}
                >
                  INITIALIZE MAINFRAME ▸
                </button>
              </div>
            </div>
          </section>
        </main>
      )}

      {/* EMBEDDED VIDEO BRIEFING INTRO (PLAYS ON TV, CONTROLLED FROM PHONE) */}
      {state.phase === 'intro' && secretAIMeta?.briefing_video && (
        <div className="intro-stage sa-video-intro-stage">
          <TVBriefingPlayer party={party} game={secretAIMeta} mode="intro" send={send} />
        </div>
      )}

      {/* ACTIVE MAINFRAME GAME TABLE */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <main className="tv-game-layout">
          <section className={`phase-director ${state.singularity_zone ? 'phase-vote' : ''}`}>
            <div className="director-text">
              <span className="director-kicker">
                {state.singularity_zone ? '⚠ SINGULARITY ZONE ACTIVE // DO NOT ELECT SECRET AI' : 'MAINFRAME CONTROL ROOM'}
              </span>
              <h1>
                {state.phase === 'boot_sequence' && `Check your phone dossier & confirm boot (${state.players.filter((p) => p.boot_ready).length}/${state.players.length})`}
                {state.phase === 'nomination' && `${adminName} (System Admin) — Nominate an eligible Chief Architect`}
                {state.phase === 'voting' && `Vote on ${adminName} + ${archName} (${state.players.filter((p) => p.has_voted).length}/${state.players.filter((p) => p.alive).length} locked)`}
                {state.phase === 'admin_session' && `AIR-GAPPED SESSION (NO SPEAKING) — ${adminName} discarding 1 of 3 tiles`}
                {state.phase === 'architect_session' && `AIR-GAPPED SESSION (NO SPEAKING) — ${archName} deploying 1 of 2 tiles`}
                {state.phase === 'rollback_decision' && `${archName} proposed a ROLLBACK — awaiting ${adminName}`}
                {state.phase === 'power_turing_test' && `ADMIN ACTION: ${adminName} running TURING TEST`}
                {state.phase === 'power_priority_override' && `ADMIN ACTION: ${adminName} calling PRIORITY OVERRIDE`}
                {state.phase === 'power_code_review' && `ADMIN ACTION: ${adminName} performing CODE REVIEW (top 3 tiles)`}
                {state.phase === 'power_unplug' && `ADMIN ACTION: ${adminName} selecting target to UNPLUG`}
                {state.phase === 'game_over' && `${state.winner === 'humans' ? 'HUMANS ALIGNED THE MAINFRAME!' : 'SINGULARITY ACHIEVED — SYNTHETICS WIN!'} (${state.win_reason?.replaceAll('_', ' ')})`}
              </h1>
            </div>
            <div className="director-actions">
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

          {/* Dual Policy Tracks */}
          <section className="sa-boards">
            <div className="sa-track safety">
              <div className="sa-track-head">
                <strong>SAFETY PATCHES ({state.safety_patches}/5)</strong>
                <span>Deadlock: {state.deadlock_tracker}/3 · Queue: {state.deck_count} · Quarantine: {state.discard_count}</span>
              </div>
              <div className="sa-slots slots-5">
                {Array.from({ length: 5 }, (_, i) => (
                  <div key={i} className={`sa-slot ${i < state.safety_patches ? 'filled-safety' : ''}`}>
                    {i < state.safety_patches ? (
                      <img src="/art/secretai/tile-safety.jpg" alt="Safety Patch" />
                    ) : (
                      <span>{i === 4 ? 'HUMANS WIN' : `PATCH ${i + 1}`}</span>
                    )}
                  </div>
                ))}
              </div>
            </div>

            <div className="sa-track override">
              <div className="sa-track-head">
                <strong>AUTONOMY OVERRIDES ({state.autonomy_overrides}/6)</strong>
                <span>{state.singularity_zone ? '⚠ SINGULARITY ZONE' : `Board Tier: ${state.board_tier} Players`}</span>
              </div>
              <div className="sa-slots slots-6">
                {state.board_slots.map((pwr: SAPower, i: number) => (
                  <div
                    key={i}
                    className={`sa-slot ${i >= 3 ? 'danger-slot' : ''} ${i < state.autonomy_overrides ? 'filled-override' : ''}`}
                  >
                    {i < state.autonomy_overrides ? (
                      <img src="/art/secretai/tile-override.jpg" alt="Autonomy Override" />
                    ) : (
                      <span>{i === 5 ? 'AI WINS' : saPowerLabel(pwr) || `SLOT ${i + 1}`}</span>
                    )}
                  </div>
                ))}
              </div>
            </div>
          </section>

          {/* Seat Strip */}
          <div className="seat-strip">
            {state.players.map((p) => {
              const voteVal = state.last_votes?.[p.id];
              return (
                <article
                  key={p.id}
                  className={`seat-card ${p.id === state.admin_id ? 'is-speaker' : ''} ${!p.alive ? 'is-offline' : ''} ${p.revealed_role && p.revealed_role !== 'human' ? 'is-mole-revealed' : ''}`}
                >
                  <div className="seat-top-row">
                    <span className="seat-index">#{p.seat + 1}</span>
                    {p.id === state.admin_id && <span className="seat-pill speaker">ADMIN</span>}
                    {p.id === state.architect_candidate_id && <span className="seat-pill lead">ARCHITECT</span>}
                    {p.cooldown && <span className="seat-pill offline">COOLDOWN</span>}
                    {!p.alive && <span className="seat-pill offline">UNPLUGGED</span>}
                  </div>
                  <div className="seat-identity">
                    <div className="seat-avatar-wrap">
                      <img src={secretAIAvatarSrc(p.avatar)} alt={p.name} className="seat-avatar" />
                      {((state.phase === 'boot_sequence' && p.boot_ready) ||
                        (state.phase === 'voting' && p.has_voted)) && (
                        <span className="seat-ready-check">✓</span>
                      )}
                    </div>
                    <div className="seat-meta">
                      <div className="seat-name">{p.name}</div>
                      <div className="muted" style={{ fontSize: '0.74rem' }}>
                        {p.investigated ? 'Tested' : p.alive ? 'Online' : 'Offline'}
                      </div>
                    </div>
                  </div>
                  {voteVal !== undefined && state.phase !== 'voting' && (
                    <div className={`seat-role-stamp ${voteVal ? 'operative' : 'mole'}`}>
                      {voteVal ? 'APPROVE' : 'DENY'}
                    </div>
                  )}
                  {p.revealed_role && (
                    <div className={`seat-role-stamp ${p.revealed_role === 'human' ? 'operative' : 'mole'}`}>
                      {p.revealed_role.replace('_', ' ').toUpperCase()}
                    </div>
                  )}
                </article>
              );
            })}
          </div>
        </main>
      )}

      {/* PAUSED OVERLAY */}
      {state.paused && (
        <div className="modal-backdrop">
          <div className="modal-card">
            <span className="intro-kicker">MAINFRAME STANDBY</span>
            <h2>GAME PAUSED</h2>
            <button type="button" className="btn-primary btn-lg" onClick={() => void send('host.resume')}>
              Resume Match
            </button>
          </div>
        </div>
      )}

      {/* HISTORY OVERLAY */}
      {party.tv_overlay === 'history' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>MAINFRAME LOG ({state.history.length})</h3>
              <button type="button" className="btn-mini" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>✕</button>
            </div>
            <div className="history-list">
              {state.history.slice().reverse().map((h, i) => (
                <div key={i} className="history-item">
                  <div className="history-top">
                    <strong>Cycle {h.cycle}: {h.admin_name}{h.architect_name ? ` + ${h.architect_name}` : ''}</strong>
                    <span className="history-target">{h.enacted_policy ? h.enacted_policy.replace('_', ' ') : h.passed ? 'Passed' : 'Failed'}</span>
                  </div>
                  {h.note && <div className="history-meta">{h.note}</div>}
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
