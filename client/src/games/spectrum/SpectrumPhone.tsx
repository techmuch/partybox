import { useEffect, useRef, useState } from 'react';
import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { PartyView, SpectrumGameView } from '../../types';
import { SpectrumDialSVG } from './SpectrumDialSVG';

interface SpectrumPhoneProps {
  party: PartyView;
  state: SpectrumGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function SpectrumPhone({ party, state, isHost, send }: SpectrumPhoneProps) {
  const self = state.self;
  const [holdingTarget, setHoldingTarget] = useState(false);
  const [clueInput, setClueInput] = useState('');
  const [localDial, setLocalDial] = useState<number>(state.dial_pos);
  const lastSendRef = useRef<number>(0);
  const pendingTimerRef = useRef<number | null>(null);

  useEffect(() => {
    setHoldingTarget(false);
    setClueInput('');
  }, [state.round_number, state.phase]);

  useEffect(() => {
    setLocalDial(state.dial_pos);
  }, [state.dial_pos]);

  useEffect(() => {
    return () => {
      if (pendingTimerRef.current !== null) {
        window.clearTimeout(pendingTimerRef.current);
      }
    };
  }, []);

  if (!self) return null;

  const pushDialPos = (nextPos: number, immediate = false) => {
    const clamped = Math.max(0, Math.min(100, Math.round(nextPos * 2) / 2));
    setLocalDial(clamped);
    const now = performance.now();
    if (immediate || now - lastSendRef.current >= 55) {
      lastSendRef.current = now;
      if (pendingTimerRef.current !== null) {
        window.clearTimeout(pendingTimerRef.current);
        pendingTimerRef.current = null;
      }
      void send('player.set_dial', { pos: clamped });
    } else if (pendingTimerRef.current === null) {
      pendingTimerRef.current = window.setTimeout(() => {
        pendingTimerRef.current = null;
        lastSendRef.current = performance.now();
        void send('player.set_dial', { pos: clamped });
      }, 55);
    }
  };

  const handleClueSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    void send('player.submit_clue', { word: clueInput.trim() }).then((res) => {
      if (res !== undefined) setClueInput('');
    });
  };

  const isCoop = state.effective_mode === 'coop';
  const teamLabel = isCoop
    ? 'CO-OP HIVE-MIND'
    : self.team === 'solar'
      ? '☀ TEAM SOLAR'
      : '⚡ TEAM PULSE';

  return (
    <>
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Team Affiliation Pill */}
      <div className={`sp-phone-team-strip ${isCoop ? 'coop' : self.team}`}>
        <span>{teamLabel}</span>
        {!isCoop && (
          <strong>
            ☀ {state.solar_score} — {state.pulse_score} ⚡
          </strong>
        )}
        {isCoop && (
          <strong>
            {state.coop_score} pts · {state.coop_cards_left} cards left
          </strong>
        )}
      </div>

      {/* LOBBY */}
      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">SPECTRUM DIAL LOBBY ({state.players.length}/10)</span>
          <h2>Ready to Tune In</h2>
          <p className="muted">
            {isHost
              ? 'Use the Host TV Remote above to pick teams, packs, and launch!'
              : `You are on ${teamLabel}. Waiting for the Host to launch!`}
          </p>
        </section>
      )}

      {/* INTRO — VIDEO BRIEFING REMOTE ON PHONE, PLAYBACK ON TV */}
      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* PSYCHIC CLUE PHASE */}
      {state.phase === 'psychic_clue' && state.card && (
        self.is_psychic ? (
          <section className="dossier-shield-wrap primary">
            <div
              className={`hold-shield ${holdingTarget ? 'revealed' : ''}`}
              onPointerDown={(e) => {
                e.currentTarget.setPointerCapture(e.pointerId);
                setHoldingTarget(true);
              }}
              onPointerUp={() => setHoldingTarget(false)}
              onPointerCancel={() => setHoldingTarget(false)}
              onPointerLeave={() => setHoldingTarget(false)}
              role="button"
              tabIndex={0}
            >
              {!holdingTarget ? (
                <div className="hold-shield-locked">
                  <div className="shield-icon">📡</div>
                  <strong>YOU ARE THE BROADCASTER</strong>
                  <span>Press &amp; hold to secretly view the golden Target zone</span>
                </div>
              ) : (
                <div className="sp-phone-peek">
                  <span className="intro-kicker">SECRET TARGET — DO NOT SHOW ANYONE!</span>
                  <SpectrumDialSVG
                    dialPos={self.target_pos ?? 50}
                    targetPos={self.target_pos}
                    shutterOpen
                    leftPole={state.card.left}
                    rightPole={state.card.right}
                    compact
                  />
                </div>
              )}
            </div>

            <div className="phone-card">
              <span className="intro-kicker">SPECTRUM: {state.card.left} ↔ {state.card.right}</span>
              {state.options.typed_clues ? (
                <form onSubmit={handleClueSubmit} className="join-form">
                  <h2>Type Your Clue</h2>
                  <input
                    type="text"
                    maxLength={64}
                    value={clueInput}
                    onChange={(e) => setClueInput(e.target.value)}
                    placeholder="Enter a clue for this exact spot…"
                    autoComplete="off"
                    required
                  />
                  <button type="submit" className="btn-primary btn-block btn-lg">
                    BROADCAST CLUE ▸
                  </button>
                </form>
              ) : (
                <>
                  <h2>Speak ONE Clue Out Loud</h2>
                  <p className="muted">No numbers or percentages! Once you say it aloud, tap below to unlock the dial.</p>
                  <button
                    type="button"
                    className="btn-primary btn-block btn-xl"
                    onClick={() => void send('player.submit_clue', {})}
                  >
                    CLUE SPOKEN — OPEN DIAL ▸
                  </button>
                </>
              )}
            </div>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">INCOMING TRANSMISSION</span>
            <h2>{state.psychic_name} is thinking…</h2>
            <div className="sp-phone-axis-pill">
              <span>{state.card.left}</span>
              <em>↔</em>
              <span>{state.card.right}</span>
            </div>
            <p className="muted">Listen closely for their clue!</p>
          </section>
        )
      )}

      {/* LIVE DIAL TUNING PHASE */}
      {state.phase === 'dial_turn' && state.card && (
        self.can_tune_dial ? (
          <section className="phone-card sp-tuner-card">
            <span className="intro-kicker">
              LIVE OSCILLOSCOPE TUNER {state.clue_text ? `// CLUE: “${state.clue_text}”` : ''}
            </span>
            <h2>Sweep the Dial Together</h2>

            <SpectrumDialSVG
              dialPos={localDial}
              shutterOpen={false}
              leftPole={state.card.left}
              rightPole={state.card.right}
              compact
            />

            <div className="sp-slider-box">
              <input
                type="range"
                min={0}
                max={100}
                step={0.5}
                value={localDial}
                onChange={(e) => pushDialPos(Number(e.target.value))}
                className="sp-dial-slider"
                aria-label="Tune Spectrum Dial"
              />
              <div className="sp-nudge-row">
                <button type="button" className="btn-mini" onClick={() => pushDialPos(localDial - 5, true)}>−5</button>
                <button type="button" className="btn-mini" onClick={() => pushDialPos(localDial - 1, true)}>−1</button>
                <span className="sp-pos-readout">{Math.round(localDial)}</span>
                <button type="button" className="btn-mini" onClick={() => pushDialPos(localDial + 1, true)}>+1</button>
                <button type="button" className="btn-mini" onClick={() => pushDialPos(localDial + 5, true)}>+5</button>
              </div>
            </div>

            <button
              type="button"
              className="btn-primary btn-block btn-xl"
              onClick={() => void send('player.lock_dial')}
            >
              LOCK DIAL AT {Math.round(localDial)} ▸
            </button>
          </section>
        ) : self.is_psychic ? (
          <section className="phone-card centered">
            <span className="intro-kicker">POKER FACE ACTIVE</span>
            <h2>Watch Your Team Tune!</h2>
            <p className="muted">Stay silent—no hints or facial reactions while they move the needle.</p>
            <div
              className={`hold-shield ${holdingTarget ? 'revealed' : ''}`}
              onPointerDown={(e) => {
                e.currentTarget.setPointerCapture(e.pointerId);
                setHoldingTarget(true);
              }}
              onPointerUp={() => setHoldingTarget(false)}
              onPointerCancel={() => setHoldingTarget(false)}
              onPointerLeave={() => setHoldingTarget(false)}
              role="button"
              tabIndex={0}
            >
              {!holdingTarget ? (
                <div className="hold-shield-locked">
                  <strong>HOLD TO RE-CHECK YOUR TARGET</strong>
                </div>
              ) : (
                <SpectrumDialSVG
                  dialPos={state.dial_pos}
                  targetPos={self.target_pos}
                  shutterOpen
                  leftPole={state.card.left}
                  rightPole={state.card.right}
                  compact
                />
              )}
            </div>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">RIVAL TEAM TUNING</span>
            <h2>Listen &amp; Prepare Your Snipe Bet</h2>
            <p className="muted">
              Once they lock the dial, your team will bet whether the true target is <strong>LEFT</strong> or <strong>RIGHT</strong> for +1 pt!
            </p>
          </section>
        )
      )}

      {/* RIVAL LEFT / RIGHT BET PHASE */}
      {state.phase === 'rival_bet' && state.card && (
        self.can_bet_side ? (
          <section className="phone-card sp-bet-card">
            <span className="intro-kicker">RIVAL SNIPE BET // +1 POINT</span>
            <h2>Where Is the True Target?</h2>
            <p className="muted">
              Their needle is locked at <strong>{Math.round(state.dial_pos)}</strong>. Bet which side hides the true center!
            </p>
            <SpectrumDialSVG
              dialPos={state.dial_pos}
              shutterOpen={false}
              leftPole={state.card.left}
              rightPole={state.card.right}
              compact
            />
            <div className="sp-bet-buttons">
              <button
                type="button"
                className="btn-bet left"
                onClick={() => void send('player.bet_side', { side: 'left' })}
              >
                <span>◀ TARGET IS</span>
                <strong>LEFT</strong>
                <em>Toward “{state.card.left}”</em>
              </button>
              <button
                type="button"
                className="btn-bet right"
                onClick={() => void send('player.bet_side', { side: 'right' })}
              >
                <span>TARGET IS ▶</span>
                <strong>RIGHT</strong>
                <em>Toward “{state.card.right}”</em>
              </button>
            </div>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">DIAL LOCKED AT {Math.round(state.dial_pos)}</span>
            <h2>Rivals Are Betting Left or Right…</h2>
            <p className="muted">Get ready for the brass shutter to slide open on the TV!</p>
          </section>
        )
      )}

      {/* REVEAL & GAME OVER */}
      {(state.phase === 'round_reveal' || state.phase === 'game_over') && state.card && (
        <section className="phone-card centered">
          <span className="intro-kicker">
            {state.phase === 'game_over' ? 'BROADCAST COMPLETE' : `TURN ${state.round_number} REVEALED`}
          </span>
          <h2>
            {state.phase === 'game_over'
              ? isCoop
                ? `${state.coop_rating} (${state.coop_score} pts)`
                : state.winner_team === 'solar'
                  ? '☀ TEAM SOLAR WINS!'
                  : '⚡ TEAM PULSE WINS!'
              : state.last_points_scored === 4
                ? '🎯 BULLSEYE! +4 PTS'
                : state.last_points_scored > 0
                  ? `+${state.last_points_scored} POINTS!`
                  : '0 POINTS — STATIC MISS'}
          </h2>
          {state.last_rival_scored > 0 && (
            <div className="phone-status-ok">Rival team sniped +1 pt on their Left/Right bet!</div>
          )}
          {state.catch_up_triggered && (
            <div className="phone-status-ok">⚡ Catch-Up Bonus Turn triggered!</div>
          )}
          {state.coop_bonus_card && (
            <div className="phone-status-ok">🎯 Bullseye Bonus Card added to the Co-op deck!</div>
          )}
          <SpectrumDialSVG
            dialPos={state.dial_pos}
            targetPos={state.target_pos}
            shutterOpen
            leftPole={state.card.left}
            rightPole={state.card.right}
            rivalBet={state.rival_bet}
            pointsBadge={state.last_points_scored}
            compact
          />
        </section>
      )}
    </>
  );
}
