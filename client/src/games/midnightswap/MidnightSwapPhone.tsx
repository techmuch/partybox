import { useEffect, useState } from 'react';
import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { MidnightSwapGameView, PartyView } from '../../types';
import { avatarSrc } from '../../types';
import { roleBadgeLabel } from './MidnightSwapTV';

interface MidnightSwapPhoneProps {
  party: PartyView;
  state: MidnightSwapGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function MidnightSwapPhone({ party, state, isHost, send }: MidnightSwapPhoneProps) {
  const self = state.self;
  const [holdingCard, setHoldingCard] = useState(false);
  const [oracleMode, setOracleMode] = useState<'player' | 'center'>('player');
  const [selectedCenters, setSelectedCenters] = useState<number[]>([]);
  const [selectedPlayers, setSelectedPlayers] = useState<string[]>([]);

  useEffect(() => {
    setSelectedCenters([]);
    setSelectedPlayers([]);
    setOracleMode('player');
  }, [state.phase, state.night_step_idx]);

  if (!self) return null;

  const others = state.players.filter((p) => p.id !== self.player_id);
  const myPublic = state.players.find((p) => p.id === self.player_id);

  const toggleCenter = (idx: number, max: number) => {
    setSelectedCenters((prev) => {
      if (prev.includes(idx)) return prev.filter((v) => v !== idx);
      if (prev.length >= max) return [...prev.slice(1), idx];
      return [...prev, idx];
    });
  };

  const togglePlayer = (pid: string, max: number) => {
    setSelectedPlayers((prev) => {
      if (prev.includes(pid)) return prev.filter((v) => v !== pid);
      if (prev.length >= max) return [...prev.slice(1), pid];
      return [...prev, pid];
    });
  };

  return (
    <>
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Top Status Strip */}
      <div className="ms-phone-strip">
        <span>🌙 MIDNIGHT SWAP</span>
        <strong>
          {state.phase === 'night'
            ? `NIGHT ${state.night_step_idx + 1}/${state.night_total_steps}`
            : state.phase.replace('_', ' ').toUpperCase()}
        </strong>
      </div>

      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">VILLAGE LOBBY ({state.players.length}/10)</span>
          <h2>Ready for Midnight</h2>
          <p className="muted">
            {isHost
              ? 'Use the Host TV Remote above to pick a Role Preset & Debate Timer, then start!'
              : 'Waiting for the Host to begin Midnight Swap.'}
          </p>
        </section>
      )}

      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* STARTING ROLE PEEK */}
      {state.phase === 'deal_peek' && (
        <section className="phone-card">
          <div className={`ms-role-card team-${self.starting_meta.team}`}>
            <div className="ms-role-big-icon">{self.starting_meta.icon}</div>
            <span className="intro-kicker">YOUR STARTING ROLE ({self.starting_meta.team.toUpperCase()} TEAM)</span>
            <h2>{self.starting_meta.name}</h2>
            <p className="muted">{self.starting_meta.summary}</p>
          </div>
          {self.can_ready_night ? (
            <button
              type="button"
              className="btn-primary btn-block btn-lg"
              style={{ marginTop: '0.85rem' }}
              onClick={() => void send('player.ms_ready_night')}
            >
              ROLE MEMORIZED — ENTER NIGHT ✓
            </button>
          ) : (
            <div className="phone-status-ok" style={{ marginTop: '0.75rem' }}>
              ✓ Confirmed — waiting for village to enter Night…
            </div>
          )}
        </section>
      )}

      {/* SILENT NIGHT PHASE */}
      {state.phase === 'night' && (
        <section className="phone-card">
          {self.can_act_night && state.active_night_role ? (
            <>
              <span className="intro-kicker">
                🌙 YOUR TURN TO WAKE — {self.starting_meta.icon} {self.starting_meta.name.toUpperCase()}
              </span>

              {/* Show automatic intel if already populated (Pack Shadows, Acolyte, Twins, Night Owl) */}
              {self.night_log && self.night_log.length > 0 && (
                <div className="ms-intel-box">
                  {self.night_log.map((line, i) => (
                    <p key={i}>{line}</p>
                  ))}
                </div>
              )}

              {/* LONE SHADOW: Peek 1 Center Card */}
              {state.active_night_role === 'shadow' && self.is_lone_shadow && (
                <>
                  <h2>You Are the Lone Shadow!</h2>
                  <p className="muted">Pick 1 Center card to peek at secretly (or skip):</p>
                  <div className="ms-center-pick-row">
                    {[0, 1, 2].map((ci) => (
                      <button
                        key={ci}
                        type="button"
                        className={`ms-center-btn ${selectedCenters.includes(ci) ? 'selected' : ''}`}
                        onClick={() => toggleCenter(ci, 1)}
                      >
                        🌙 Center #{ci + 1}
                      </button>
                    ))}
                  </div>
                  <button
                    type="button"
                    className="btn-primary btn-block btn-lg"
                    disabled={selectedCenters.length !== 1}
                    onClick={() =>
                      void send('player.ms_night_action', {
                        action: 'peek_center',
                        center_indices: selectedCenters,
                      })
                    }
                  >
                    PEEK SELECTED CENTER CARD ▸
                  </button>
                </>
              )}

              {/* SHADOW PACK / ACOLYTE / TWIN / NIGHT OWL: Acknowledge intel */}
              {(state.active_night_role === 'acolyte' ||
                state.active_night_role === 'twin' ||
                state.active_night_role === 'nightowl' ||
                (state.active_night_role === 'shadow' && !self.is_lone_shadow)) && (
                <button
                  type="button"
                  className="btn-primary btn-block btn-lg"
                  onClick={() => void send('player.ms_night_action', { action: 'ack' })}
                >
                  INTEL MEMORIZED — SLEEP ✓
                </button>
              )}

              {/* ORACLE: Peek 1 Player OR 2 Center Cards */}
              {state.active_night_role === 'oracle' && (
                <>
                  <h2>Oracle Vision</h2>
                  <div className="seg-group" style={{ marginBottom: '0.75rem' }}>
                    <button
                      type="button"
                      className={`seg-btn ${oracleMode === 'player' ? 'active' : ''}`}
                      onClick={() => {
                        setOracleMode('player');
                        setSelectedCenters([]);
                      }}
                    >
                      Inspect 1 Player
                    </button>
                    <button
                      type="button"
                      className={`seg-btn ${oracleMode === 'center' ? 'active' : ''}`}
                      onClick={() => {
                        setOracleMode('center');
                        setSelectedPlayers([]);
                      }}
                    >
                      Inspect 2 Center Cards
                    </button>
                  </div>

                  {oracleMode === 'player' ? (
                    <>
                      <div className="suspect-grid">
                        {others.map((p) => (
                          <button
                            key={p.id}
                            type="button"
                            className={`suspect-btn ${selectedPlayers.includes(p.id) ? 'selected' : ''}`}
                            onClick={() => togglePlayer(p.id, 1)}
                          >
                            <img src={avatarSrc(p.avatar)} alt={p.name} />
                            <strong>{p.name}</strong>
                          </button>
                        ))}
                      </div>
                      <button
                        type="button"
                        className="btn-primary btn-block btn-lg"
                        style={{ marginTop: '0.7rem' }}
                        disabled={selectedPlayers.length !== 1}
                        onClick={() =>
                          void send('player.ms_night_action', {
                            action: 'peek_player',
                            target_ids: selectedPlayers,
                          })
                        }
                      >
                        INSPECT PLAYER ▸
                      </button>
                    </>
                  ) : (
                    <>
                      <div className="ms-center-pick-row">
                        {[0, 1, 2].map((ci) => (
                          <button
                            key={ci}
                            type="button"
                            className={`ms-center-btn ${selectedCenters.includes(ci) ? 'selected' : ''}`}
                            onClick={() => toggleCenter(ci, 2)}
                          >
                            🌙 Center #{ci + 1}
                          </button>
                        ))}
                      </div>
                      <button
                        type="button"
                        className="btn-primary btn-block btn-lg"
                        disabled={selectedCenters.length !== 2}
                        onClick={() =>
                          void send('player.ms_night_action', {
                            action: 'peek_center',
                            center_indices: selectedCenters,
                          })
                        }
                      >
                        INSPECT 2 CENTER CARDS ▸
                      </button>
                    </>
                  )}
                </>
              )}

              {/* PICKPOCKET: Steal & Peek 1 Player's Card */}
              {state.active_night_role === 'pickpocket' && (
                <>
                  <h2>Steal &amp; Swap 1 Card</h2>
                  <p className="muted">Swap with another player and see your NEW role (or keep yours):</p>
                  <div className="suspect-grid">
                    {others.map((p) => (
                      <button
                        key={p.id}
                        type="button"
                        className={`suspect-btn ${selectedPlayers.includes(p.id) ? 'selected' : ''}`}
                        onClick={() => togglePlayer(p.id, 1)}
                      >
                        <img src={avatarSrc(p.avatar)} alt={p.name} />
                        <strong>{p.name}</strong>
                      </button>
                    ))}
                  </div>
                  <button
                    type="button"
                    className="btn-primary btn-block btn-lg"
                    style={{ marginTop: '0.7rem' }}
                    disabled={selectedPlayers.length !== 1}
                    onClick={() =>
                      void send('player.ms_night_action', {
                        action: 'swap_pickpocket',
                        target_ids: selectedPlayers,
                      })
                    }
                  >
                    STEAL &amp; VIEW NEW CARD ▸
                  </button>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    style={{ marginTop: '0.45rem' }}
                    onClick={() => void send('player.ms_night_action', { action: 'skip' })}
                  >
                    Keep My Pickpocket Card
                  </button>
                </>
              )}

              {/* TRICKSTER: Blindly Swap 2 OTHER Players */}
              {state.active_night_role === 'trickster' && (
                <>
                  <h2>Blindly Swap 2 Players ({selectedPlayers.length}/2)</h2>
                  <div className="suspect-grid">
                    {others.map((p) => (
                      <button
                        key={p.id}
                        type="button"
                        className={`suspect-btn ${selectedPlayers.includes(p.id) ? 'selected' : ''}`}
                        onClick={() => togglePlayer(p.id, 2)}
                      >
                        <img src={avatarSrc(p.avatar)} alt={p.name} />
                        <strong>{p.name}</strong>
                      </button>
                    ))}
                  </div>
                  <button
                    type="button"
                    className="btn-primary btn-block btn-lg"
                    style={{ marginTop: '0.7rem' }}
                    disabled={selectedPlayers.length !== 2}
                    onClick={() =>
                      void send('player.ms_night_action', {
                        action: 'swap_trickster',
                        target_ids: selectedPlayers,
                      })
                    }
                  >
                    SWAP THESE 2 PLAYERS ▸
                  </button>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    style={{ marginTop: '0.45rem' }}
                    onClick={() => void send('player.ms_night_action', { action: 'skip' })}
                  >
                    Don&apos;t Swap Anyone
                  </button>
                </>
              )}

              {/* SLEEPWALKER: Mandatory Blind Swap with 1 Center Card */}
              {state.active_night_role === 'sleepwalker' && (
                <>
                  <h2>Blind Center Swap</h2>
                  <p className="muted">You MUST blindly swap your card with 1 Center card without peeking!</p>
                  <div className="ms-center-pick-row">
                    {[0, 1, 2].map((ci) => (
                      <button
                        key={ci}
                        type="button"
                        className={`ms-center-btn ${selectedCenters.includes(ci) ? 'selected' : ''}`}
                        onClick={() => toggleCenter(ci, 1)}
                      >
                        🌙 Center #{ci + 1}
                      </button>
                    ))}
                  </div>
                  <button
                    type="button"
                    className="btn-primary btn-block btn-lg"
                    disabled={selectedCenters.length !== 1}
                    onClick={() =>
                      void send('player.ms_night_action', {
                        action: 'swap_sleepwalker',
                        center_indices: selectedCenters,
                      })
                    }
                  >
                    SWAP BLINDLY WITH CENTER ▸
                  </button>
                </>
              )}
            </>
          ) : (
            <div className="centered">
              <span className="intro-kicker">
                🌙 SILENT NIGHT · {state.active_night_meta?.icon} {state.active_night_meta?.name}
              </span>
              <h2>Keep Your Poker Face</h2>
              <p className="muted">
                Stay looking naturally at your phone so nobody knows who is tapping right now!
              </p>
              {self.night_log && self.night_log.length > 0 && (
                <div className="ms-intel-box" style={{ textAlign: 'left', marginTop: '0.75rem' }}>
                  <strong>YOUR PRIVATE INTEL:</strong>
                  {self.night_log.map((line, i) => (
                    <p key={i}>{line}</p>
                  ))}
                </div>
              )}
            </div>
          )}
        </section>
      )}

      {/* DAY DEBATE + PRESS-AND-HOLD PRIVATE DOSSIER */}
      {(state.phase === 'day_debate' || state.phase === 'vote') && (
        <section className="dossier-shield-wrap secondary">
          <div
            className={`hold-shield ${holdingCard ? 'revealed' : ''}`}
            onPointerDown={(e) => {
              e.currentTarget.setPointerCapture(e.pointerId);
              setHoldingCard(true);
            }}
            onPointerUp={() => setHoldingCard(false)}
            onPointerCancel={() => setHoldingCard(false)}
            onPointerLeave={() => setHoldingCard(false)}
            role="button"
            tabIndex={0}
          >
            {!holdingCard ? (
              <div className="hold-shield-locked">
                <div className="shield-icon">🌙</div>
                <strong>PRESS &amp; HOLD TO VIEW YOUR NIGHT INTEL</strong>
                <span>Release to shield from neighbors</span>
              </div>
            ) : (
              <div className="ms-intel-box" style={{ margin: '0.5rem' }}>
                <strong>
                  STARTING ROLE: {self.starting_meta.icon} {self.starting_meta.name}
                </strong>
                {self.night_log && self.night_log.length > 0 ? (
                  self.night_log.map((line, i) => <p key={i}>• {line}</p>)
                ) : (
                  <p className="muted">No night power intel (passive role or skipped).</p>
                )}
              </div>
            )}
          </div>
        </section>
      )}

      {state.phase === 'day_debate' && (
        <section className="phone-card">
          <span className="intro-kicker">☀️ DAWN DEBATE</span>
          <h2>Untangle the Night Swaps Aloud!</h2>
          {self.can_ready_vote ? (
            <button
              type="button"
              className="btn-danger btn-block btn-lg"
              onClick={() => void send('player.ready_vote')}
            >
              READY FOR FINAL VOTE ▸
            </button>
          ) : (
            <div className="phone-status-ok">✓ Ready for Final Vote — waiting on village…</div>
          )}
        </section>
      )}

      {/* SECRET ELIMINATION VOTE */}
      {state.phase === 'vote' && (
        <section className="phone-card">
          <span className="intro-kicker">⚖️ SECRET ELIMINATION VOTE</span>
          <h2>Tap Who You Want Eliminated</h2>
          <div className="suspect-grid">
            {others.map((p) => {
              const picked = self.my_vote_target_id === p.id;
              return (
                <button
                  key={p.id}
                  type="button"
                  className={`suspect-btn ${picked ? 'selected' : ''}`}
                  onClick={() => void send('player.ms_vote', { target_id: p.id })}
                >
                  <img src={avatarSrc(p.avatar)} alt={p.name} />
                  <div className="suspect-info">
                    <strong>{p.name}</strong>
                    <span>{picked ? '✓ YOUR VOTE' : 'Tap to eliminate'}</span>
                  </div>
                </button>
              );
            })}
          </div>
        </section>
      )}

      {/* REVEAL SUMMARY */}
      {state.phase === 'reveal' && (
        <section className="phone-card centered">
          <span className="intro-kicker">MIDNIGHT REVEAL</span>
          <h2>{state.outcome_title}</h2>
          <p className="muted">{state.outcome_detail}</p>
          {myPublic && (
            <div className="ms-intel-box" style={{ marginTop: '0.75rem' }}>
              <strong>
                YOUR CARD: {roleBadgeLabel(myPublic.starting_role)}
                {myPublic.swapped ? ` ⇄ ${roleBadgeLabel(myPublic.current_role)}` : ' (Not Swapped)'}
              </strong>
              <p>{myPublic.won ? '🏆 YOU WON THIS ROUND!' : 'Better luck next Midnight!'}</p>
            </div>
          )}
        </section>
      )}
    </>
  );
}
