import { useEffect, useRef, useState } from 'react';
import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { PartyView, SecretAIGameView, SATuringRecord } from '../../types';
import { saPowerLabel, secretAIAvatarSrc } from '../../types';

interface SecretAIPhoneProps {
  party: PartyView;
  state: SecretAIGameView;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function SecretAIPhone({ party, state, send }: SecretAIPhoneProps) {
  const [holding, setHolding] = useState(false);
  const self = state.self;
  const turingCount = self?.turing_results?.length ?? 0;
  const seenTuringCountRef = useRef<number>(turingCount);
  const [activeTuringReveal, setActiveTuringReveal] = useState<SATuringRecord | null>(null);

  // Immediately reveal the private Turing Test result on the tester's phone
  // the moment a new result arrives!
  useEffect(() => {
    const results = self?.turing_results ?? [];
    if (results.length > seenTuringCountRef.current) {
      setActiveTuringReveal(results[results.length - 1]);
    } else if (results.length < seenTuringCountRef.current) {
      setActiveTuringReveal(null);
    }
    seenTuringCountRef.current = results.length;
  }, [self?.turing_results]);

  if (!self) return null;

  const turingTargetPlayer = activeTuringReveal
    ? state.players.find((p) => p.id === activeTuringReveal.target_id)
    : undefined;

  const me = state.players.find((p) => p.id === self.player_id);
  const isAdmin = state.admin_id === self.player_id;
  const isArch = state.architect_candidate_id === self.player_id;
  const roleImg =
    self.role === 'secret_ai'
      ? '/art/secretai/role-secret-ai.jpg'
      : self.role === 'synthetic'
        ? '/art/secretai/role-synthetic.jpg'
        : '/art/secretai/role-human.jpg';

  if (me && !me.alive && state.phase !== 'game_over') {
    return (
      <section className="phone-card centered">
        <span className="intro-kicker">CONNECTION SEVERED</span>
        <h2>YOU WERE UNPLUGGED</h2>
        <p className="muted">Stay silent and expressionless until the match ends.</p>
      </section>
    );
  }

  return (
    <>
      {/* Immediate Private Turing Test Result Card (Tester's Phone ONLY!) */}
      {activeTuringReveal && state.phase !== 'game_over' && (
        <section
          className={`phone-card sa-turing-reveal-card ${
            activeTuringReveal.affiliation === 'human' ? 'is-human' : 'is-synthetic'
          }`}
          role="alert"
        >
          <span className="intro-kicker">🔒 PRIVATE TURING TEST RESULT · EYES ONLY</span>
          <div className="sa-turing-target-row">
            {turingTargetPlayer && (
              <img
                src={secretAIAvatarSrc(turingTargetPlayer.avatar)}
                alt={activeTuringReveal.target_name}
                className="sa-turing-av"
              />
            )}
            <div className="sa-turing-target-meta">
              <strong>{activeTuringReveal.target_name}</strong>
              <span className="muted">Cycle {activeTuringReveal.cycle} Inspection</span>
            </div>
          </div>
          <div
            className={`sa-turing-verdict ${
              activeTuringReveal.affiliation === 'human' ? 'human' : 'synthetic'
            }`}
          >
            {activeTuringReveal.affiliation === 'human'
              ? '✓ HUMAN AFFILIATION'
              : '⚠ SYNTHETIC AFFILIATION'}
          </div>
          <p className="muted sa-turing-note">
            {activeTuringReveal.affiliation === 'human'
              ? 'Confirmed Human affiliation. You may share this truthfully—or bluff!'
              : 'Synthetic affiliation (could be a regular Synthetic or The Secret AI). You may share truthfully—or bluff!'}
          </p>
          <button
            type="button"
            className="btn-primary btn-block"
            onClick={() => setActiveTuringReveal(null)}
          >
            HIDE RESULT ✓ (Saved in Secret Clearance)
          </button>
        </section>
      )}

      {/* Press-and-Hold Secret Clearance Dossier */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <section className={`dossier-shield-wrap ${state.phase === 'boot_sequence' ? 'primary' : 'secondary'}`}>
          <div
            className="hold-shield"
            onPointerDown={(e) => {
              e.currentTarget.setPointerCapture(e.pointerId);
              setHolding(true);
            }}
            onPointerUp={() => setHolding(false)}
            onPointerCancel={() => setHolding(false)}
            onPointerLeave={() => setHolding(false)}
            role="button"
            tabIndex={0}
          >
            {!holding ? (
              <div className="hold-shield-locked">
                <div className="shield-icon">◉</div>
                <strong>PRESS &amp; HOLD FOR SECRET CLEARANCE</strong>
                <span>
                  {turingCount > 0
                    ? `Release to shield role, partners & ${turingCount} Turing Test result${turingCount === 1 ? '' : 's'}`
                    : 'Release to shield role & partners'}
                </span>
              </div>
            ) : (
              <div className={`dossier-unlocked ${self.role === 'human' ? 'operative' : 'mole'}`}>
                <div className="dossier-role-banner">
                  <img src={roleImg} alt={self.role || 'Role'} />
                  <div>
                    <span className="dossier-kicker">AFFILIATION: {(self.affiliation ?? '').toUpperCase()}</span>
                    <h3>{(self.role ?? '').replace('_', ' ').toUpperCase()}</h3>
                    {self.partners && self.partners.length > 0 && (
                      <p>
                        Allies: {self.partners.map((pt) => `${pt.name} (${pt.role.replace('_', ' ')})`).join(', ')}
                      </p>
                    )}
                    {self.partners_encrypted && (
                      <p>Your Synthetics know you—stay clean until 3 Overrides!</p>
                    )}
                    {self.role === 'human' && (
                      <p>Deploy 5 Safety Patches or Unplug The Secret AI.</p>
                    )}
                  </div>
                </div>
                {self.turing_results && self.turing_results.length > 0 && (
                  <div className="phone-status-ok">
                    Turing Tests: {self.turing_results.map((r) => `${r.target_name} = ${r.affiliation.toUpperCase()}`).join(' · ')}
                  </div>
                )}
              </div>
            )}
          </div>

          {state.phase === 'boot_sequence' && (
            !me?.boot_ready ? (
              <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('player.ready_boot')}>
                CLEARANCE VIEWED — READY ✓
              </button>
            ) : (
              <div className="phone-status-ok">✓ Boot confirmed — waiting on lab…</div>
            )
          )}
        </section>
      )}

      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">SECRET AI LOBBY ({state.players.length}/10)</span>
          <h2>Ready in Lab</h2>
          <p className="muted">Waiting for the Host to initialize the Mainframe (5–10 players).</p>
        </section>
      )}

      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* NOMINATION */}
      {state.phase === 'nomination' && (
        <section className="phone-card">
          {isAdmin ? (
            <>
              <span className="intro-kicker">YOU ARE SYSTEM ADMIN</span>
              <h2>Nominate Chief Architect</h2>
              <div className="suspect-grid">
                {state.players
                  .filter((p) => (self.eligible_targets ?? []).includes(p.id))
                  .map((p) => (
                    <button key={p.id} type="button" className="suspect-btn" onClick={() => void send('player.nominate', { target_id: p.id })}>
                      <img src={secretAIAvatarSrc(p.avatar)} alt={p.name} />
                      <div className="suspect-info">
                        <strong>{p.name}</strong>
                        <span>Tap to nominate</span>
                      </div>
                    </button>
                  ))}
              </div>
            </>
          ) : (
            <>
              <span className="intro-kicker">ELECTION PHASE</span>
              <h2>Waiting for System Admin…</h2>
              <p className="muted">Discuss who should be trusted as Chief Architect.</p>
            </>
          )}
        </section>
      )}

      {/* VOTING */}
      {state.phase === 'voting' && (
        <section className="phone-card">
          <span className="intro-kicker">COUNCIL BALLOT</span>
          <h2>Approve This Government?</h2>
          <div className="play-again-row" style={{ marginTop: '0.8rem' }}>
            <button
              type="button"
              className={`btn-primary btn-block btn-lg ${self.my_vote === true ? 'selected-vote' : ''}`}
              disabled={!self.can_vote}
              onClick={() => void send('player.vote', { approve: true })}
            >
              APPROVE {self.my_vote === true ? '✓' : ''}
            </button>
            <button
              type="button"
              className={`btn-danger btn-block btn-lg ${self.my_vote === false ? 'selected-vote' : ''}`}
              disabled={!self.can_vote}
              onClick={() => void send('player.vote', { approve: false })}
            >
              DENY {self.my_vote === false ? '✓' : ''}
            </button>
          </div>
        </section>
      )}

      {/* AIR-GAPPED ADMIN SESSION (3 -> 2) */}
      {state.phase === 'admin_session' && (
        <section className="phone-card">
          {isAdmin && self.hand ? (
            <>
              <span className="intro-kicker">AIR-GAPPED SESSION // NO SPEAKING</span>
              <h2>Discard 1 Tile (Pass 2)</h2>
              <div className="sa-hand-grid">
                {self.hand.map((pol, idx) => (
                  <button key={idx} type="button" className={`sa-tile-btn ${pol}`} onClick={() => void send('player.admin_discard', { card_index: idx })}>
                    <img src={pol === 'safety_patch' ? '/art/secretai/tile-safety.jpg' : '/art/secretai/tile-override.jpg'} alt={pol} />
                    <strong>DISCARD {pol === 'safety_patch' ? 'SAFETY' : 'OVERRIDE'}</strong>
                  </button>
                ))}
              </div>
            </>
          ) : (
            <>
              <span className="intro-kicker">AIR-GAPPED SESSION</span>
              <h2>System Admin Drawing…</h2>
              <p className="muted">No speaking between System Admin and Chief Architect.</p>
            </>
          )}
        </section>
      )}

      {/* AIR-GAPPED ARCHITECT SESSION (2 -> 1 + ROLLBACK) */}
      {state.phase === 'architect_session' && (
        <section className="phone-card">
          {isArch && self.hand ? (
            <>
              <span className="intro-kicker">AIR-GAPPED SESSION // NO SPEAKING</span>
              <h2>Deploy 1 Tile</h2>
              <div className="sa-hand-grid">
                {self.hand.map((pol, idx) => (
                  <button key={idx} type="button" className={`sa-tile-btn ${pol}`} onClick={() => void send('player.architect_enact', { card_index: idx })}>
                    <img src={pol === 'safety_patch' ? '/art/secretai/tile-safety.jpg' : '/art/secretai/tile-override.jpg'} alt={pol} />
                    <strong>DEPLOY {pol === 'safety_patch' ? 'SAFETY' : 'OVERRIDE'}</strong>
                  </button>
                ))}
              </div>
              {self.can_propose_rollback && (
                <button
                  type="button"
                  className="btn-ghost btn-block"
                  style={{ marginTop: '0.75rem' }}
                  onClick={() => void send('player.propose_rollback')}
                >
                  PROPOSE ROLLBACK (VETO BOTH)
                </button>
              )}
            </>
          ) : (
            <>
              <span className="intro-kicker">AIR-GAPPED SESSION</span>
              <h2>Chief Architect Choosing…</h2>
            </>
          )}
        </section>
      )}

      {/* ROLLBACK DECISION */}
      {state.phase === 'rollback_decision' && (
        <section className="phone-card">
          {self.can_respond_rollback ? (
            <>
              <span className="intro-kicker">ROLLBACK REQUESTED</span>
              <h2>Approve Rollback?</h2>
              <p className="muted">Discards both tiles and advances the Deadlock Tracker +1.</p>
              <div className="play-again-row">
                <button type="button" className="btn-primary btn-block" onClick={() => void send('player.respond_rollback', { approve: true })}>
                  Approve Rollback
                </button>
                <button type="button" className="btn-danger btn-block" onClick={() => void send('player.respond_rollback', { approve: false })}>
                  Refuse (Must Deploy)
                </button>
              </div>
            </>
          ) : (
            <h2>Awaiting System Admin Rollback Decision…</h2>
          )}
        </section>
      )}

      {/* ADMIN POWERS */}
      {(state.phase === 'power_turing_test' ||
        state.phase === 'power_priority_override' ||
        state.phase === 'power_unplug') && (
        <section className="phone-card">
          {isAdmin ? (
            <>
              <span className="intro-kicker">ADMIN ACTION</span>
              <h2>{saPowerLabel(state.pending_power || '')}</h2>
              <div className="suspect-grid">
                {state.players
                  .filter((p) => (self.eligible_targets ?? []).includes(p.id))
                  .map((p) => {
                    const cmd =
                      state.phase === 'power_turing_test'
                        ? 'player.turing_test'
                        : state.phase === 'power_priority_override'
                          ? 'player.priority_override'
                          : 'player.unplug';
                    return (
                      <button key={p.id} type="button" className="suspect-btn" onClick={() => void send(cmd, { target_id: p.id })}>
                        <img src={secretAIAvatarSrc(p.avatar)} alt={p.name} />
                        <div className="suspect-info">
                          <strong>{p.name}</strong>
                          <span>Tap to select target</span>
                        </div>
                      </button>
                    );
                  })}
              </div>
            </>
          ) : (
            <h2>System Admin resolving {saPowerLabel(state.pending_power || '')}…</h2>
          )}
        </section>
      )}

      {state.phase === 'power_code_review' && (
        <section className="phone-card">
          {self.can_ack_code_review && self.code_review_cards ? (
            <>
              <span className="intro-kicker">PRIVATE CODE REVIEW</span>
              <h2>Top 3 Protocol Queue Tiles</h2>
              <div className="sa-hand-grid">
                {self.code_review_cards.map((pol, idx) => (
                  <div key={idx} className={`sa-tile-btn ${pol}`}>
                    <img src={pol === 'safety_patch' ? '/art/secretai/tile-safety.jpg' : '/art/secretai/tile-override.jpg'} alt={pol} />
                    <strong>#{idx + 1} {pol === 'safety_patch' ? 'SAFETY' : 'OVERRIDE'}</strong>
                  </div>
                ))}
              </div>
              <button
                type="button"
                className="btn-primary btn-block btn-lg"
                style={{ marginTop: '0.8rem' }}
                onClick={() => void send('player.ack_code_review')}
              >
                DONE VIEWING ✓
              </button>
            </>
          ) : (
            <h2>System Admin performing Code Review…</h2>
          )}
        </section>
      )}

      {state.phase === 'game_over' && (
        <section className="phone-card centered">
          <span className="intro-kicker">MATCH COMPLETE</span>
          <h2>{state.winner === 'humans' ? 'HUMANS WIN!' : 'SYNTHETICS WIN!'}</h2>
          <p className="muted">Watch the TV for full role reveal &amp; Hall of Fame standings.</p>
        </section>
      )}
    </>
  );
}
