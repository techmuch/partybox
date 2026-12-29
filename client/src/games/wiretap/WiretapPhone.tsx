import { useEffect, useState } from 'react';
import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { PartyView, WiretapGameView, WiretapTeam } from '../../types';

interface WiretapPhoneProps {
  party: PartyView;
  state: WiretapGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

function CodePicker({
  clues,
  value,
  onChange,
  submitLabel,
  onSubmit,
  accent,
}: {
  clues: string[];
  value: [number | null, number | null, number | null];
  onChange: (next: [number | null, number | null, number | null]) => void;
  submitLabel: string;
  onSubmit: () => void;
  accent: 'decode' | 'intercept';
}) {
  const ready = value[0] !== null && value[1] !== null && value[2] !== null;
  const pickDigit = (slot: 0 | 1 | 2, digit: number) => {
    const next: [number | null, number | null, number | null] = [...value] as [
      number | null,
      number | null,
      number | null,
    ];
    // Prevent duplicate digits across the 3 slots by clearing any other slot holding `digit`
    for (let i = 0; i < 3; i++) {
      if (i !== slot && next[i] === digit) next[i] = null;
    }
    next[slot] = next[slot] === digit ? null : digit;
    onChange(next);
  };

  return (
    <div className="wt-code-picker">
      {([0, 1, 2] as const).map((slot) => (
        <div key={slot} className="wt-code-row">
          <div className="wt-code-clue-label">
            <span>{['A', 'B', 'C'][slot]}</span>
            <strong>{clues[slot] ?? '—'}</strong>
          </div>
          <div className="wt-digit-group">
            {[1, 2, 3, 4].map((d) => (
              <button
                key={d}
                type="button"
                className={`wt-digit-btn ${value[slot] === d ? 'active' : ''}`}
                onClick={() => pickDigit(slot, d)}
              >
                {d}
              </button>
            ))}
          </div>
        </div>
      ))}
      <button
        type="button"
        className={`btn-block btn-lg ${accent === 'intercept' ? 'btn-danger' : 'btn-primary'}`}
        disabled={!ready}
        onClick={onSubmit}
      >
        {ready ? `${submitLabel} (${value.join(' · ')}) ▸` : 'SELECT 3 DISTINCT DIGITS (1–4)'}
      </button>
    </div>
  );
}

export function WiretapPhone({ party, state, isHost, send }: WiretapPhoneProps) {
  const self = state.self;
  const [holdingSecret, setHoldingSecret] = useState(false);
  const [clues, setClues] = useState<[string, string, string]>(['', '', '']);
  const [decodeVal, setDecodeVal] = useState<[number | null, number | null, number | null]>([null, null, null]);
  const [interceptVal, setInterceptVal] = useState<[number | null, number | null, number | null]>([null, null, null]);
  const [tiebreakVal, setTiebreakVal] = useState<[string, string, string, string]>(['', '', '', '']);

  useEffect(() => {
    setHoldingSecret(false);
    setClues(['', '', '']);
    setDecodeVal([null, null, null]);
    setInterceptVal([null, null, null]);
  }, [state.round_number, state.phase]);

  if (!self) return null;

  const isSolo = state.effective_mode === 'solo';
  const stationLabel =
    self.team === 'amber'
      ? '🟡 AMBER STATION'
      : isSolo
        ? '🟢 SOLO WIRETAPPER'
        : '🟢 EMERALD STATION';

  const ownTx = self.team === 'amber' ? state.amber_tx : state.emerald_tx;
  const rivalTeam: WiretapTeam = self.team === 'amber' ? 'emerald' : 'amber';
  const rivalTx = self.team === 'amber' ? state.emerald_tx : state.amber_tx;

  const handleCluesSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    void send('player.wiretap_clues', { clues: clues.map((c) => c.trim()) });
  };

  const handleTiebreakSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    void send('player.wiretap_tiebreak', { guesses: tiebreakVal.map((g) => g.trim()) });
  };

  return (
    <>
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Station Status Strip */}
      <div className={`wt-phone-strip ${self.team}`}>
        <span>
          {stationLabel} {self.is_encryptor ? '· 📡 ENCRYPTOR' : ''}
        </span>
        <strong>
          R{state.round_number || 0}/{state.max_rounds}
        </strong>
      </div>

      {/* LOBBY */}
      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">WIRETAP LOBBY ({state.players.length}/8)</span>
          <h2>Station Ready</h2>
          <p className="muted">
            {isHost
              ? 'Use the Host TV Remote above to balance stations, pick packs, and launch!'
              : `Assigned to ${stationLabel}. Waiting for the Host to open frequencies!`}
          </p>
        </section>
      )}

      {/* INTRO — VIDEO BRIEFING REMOTE ON PHONE, PLAYBACK ON TV */}
      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* PRESS-AND-HOLD SECRET KEYWORDS (& ENCRYPTOR CODE) SHIELD */}
      {state.phase !== 'lobby' &&
        state.phase !== 'intro' &&
        self.own_keywords &&
        self.own_keywords.length === 4 && (
          <section className="dossier-shield-wrap primary">
            <div
              className={`hold-shield ${holdingSecret ? 'revealed' : ''}`}
              onPointerDown={(e) => {
                e.currentTarget.setPointerCapture(e.pointerId);
                setHoldingSecret(true);
              }}
              onPointerUp={() => setHoldingSecret(false)}
              onPointerCancel={() => setHoldingSecret(false)}
              onPointerLeave={() => setHoldingSecret(false)}
              role="button"
              tabIndex={0}
            >
              {!holdingSecret ? (
                <div className="hold-shield-locked">
                  <div className="shield-icon">🔐</div>
                  <strong>
                    {self.secret_code && self.secret_code.length === 3
                      ? 'PRESS & HOLD FOR SECRET KEYWORDS + 3-DIGIT CODE'
                      : 'PRESS & HOLD FOR YOUR 4 SECRET KEYWORDS'}
                  </strong>
                  <span>Keep shielded from rival station players!</span>
                </div>
              ) : (
                <div className="wt-secret-unlocked">
                  {self.secret_code && self.secret_code.length === 3 && (
                    <div className="wt-secret-code-card">
                      <span>YOUR SECRET CODE THIS ROUND</span>
                      <strong>{self.secret_code.join(' · ')}</strong>
                    </div>
                  )}
                  <div className="wt-keywords-grid">
                    {self.own_keywords.map((kw, i) => (
                      <div key={i} className="wt-kw-box">
                        <span>#{i + 1}</span>
                        <strong>{kw}</strong>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          </section>
        )}

      {/* ENCRYPT PHASE */}
      {state.phase === 'encrypt' && (
        self.can_submit_clues && self.secret_code ? (
          <section className="phone-card">
            <span className="intro-kicker">YOU ARE ENCRYPTOR // ROUND {state.round_number}</span>
            <h2>Transmit 3 Clues in Code Order</h2>
            <p className="muted">
              Hold the shield above to check your 3-digit code ({self.secret_code.join(' · ')}). Give 1 clue per digit without naming your keywords!
            </p>
            <form onSubmit={handleCluesSubmit} className="join-form">
              {([0, 1, 2] as const).map((i) => (
                <label key={i} className="field">
                  <span>CLUE {['A', 'B', 'C'][i]} (FOR DIGIT #{self.secret_code![i]})</span>
                  <input
                    type="text"
                    maxLength={32}
                    value={clues[i]}
                    onChange={(e) => {
                      const next: [string, string, string] = [...clues] as [string, string, string];
                      next[i] = e.target.value;
                      setClues(next);
                    }}
                    placeholder={`Clue for keyword #${self.secret_code![i]}…`}
                    autoComplete="off"
                    required
                  />
                </label>
              ))}
              <button
                type="submit"
                className="btn-primary btn-block btn-xl"
                disabled={clues.some((c) => !c.trim())}
              >
                TRANSMIT 3 CLUES ▸
              </button>
            </form>
          </section>
        ) : self.my_clues_submitted ? (
          <section className="phone-card centered">
            <div className="phone-status-ok">✓ Clues Transmitted — waiting on rival Encryptor…</div>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">ROUND {state.round_number} // ENCRYPTING</span>
            <h2>Stand By for Incoming Clues</h2>
            <p className="muted">
              {self.team === 'emerald' && isSolo
                ? 'Amber Station is encoding 3 clues. Study the TV Dossier Wall!'
                : 'Your station’s Encryptor is composing 3 clues right now.'}
            </p>
          </section>
        )
      )}

      {/* DECODE & INTERCEPT PHASE */}
      {state.phase === 'decode' && (
        <>
          {self.can_submit_decode && ownTx?.clues && (
            <section className="phone-card">
              <span className="intro-kicker">DECODE YOUR STATION // PREVENT STATIC FAULT</span>
              <h2>Crack {ownTx.encryptor_name}&apos;s Code</h2>
              <CodePicker
                clues={ownTx.clues}
                value={decodeVal}
                onChange={setDecodeVal}
                submitLabel="LOCK DECODE"
                accent="decode"
                onSubmit={() => {
                  if (decodeVal[0] && decodeVal[1] && decodeVal[2]) {
                    void send('player.wiretap_code', {
                      target_team: self.team,
                      code: [decodeVal[0], decodeVal[1], decodeVal[2]],
                    });
                  }
                }}
              />
            </section>
          )}

          {self.my_decode_submitted && !self.is_encryptor && (
            <div className="phone-status-ok">✓ Your station&apos;s Decode is locked!</div>
          )}

          {self.can_submit_intercept && rivalTx?.clues && (
            <section className="phone-card">
              <span className="intro-kicker">🎯 INTERCEPT RIVAL STATION (+1 INTERCEPT TOKEN)</span>
              <h2>Wiretap {rivalTx.encryptor_name}&apos;s Clues</h2>
              <p className="muted">Cross-reference the 4-Column Dossier Wall on the TV!</p>
              <CodePicker
                clues={rivalTx.clues}
                value={interceptVal}
                onChange={setInterceptVal}
                submitLabel="LOCK INTERCEPT"
                accent="intercept"
                onSubmit={() => {
                  if (interceptVal[0] && interceptVal[1] && interceptVal[2]) {
                    void send('player.wiretap_code', {
                      target_team: rivalTeam,
                      code: [interceptVal[0], interceptVal[1], interceptVal[2]],
                    });
                  }
                }}
              />
            </section>
          )}

          {self.my_intercept_submitted && (
            <div className="phone-status-ok">🎯 Your Intercept guess is locked!</div>
          )}

          {!self.can_submit_decode && !self.can_submit_intercept && (
            <section className="phone-card centered">
              <span className="intro-kicker">ROUND {state.round_number} // DECODING</span>
              <h2>Awaiting Remaining Station Locks…</h2>
              <p className="muted">Watch the TV as codes lock in for decryption!</p>
            </section>
          )}
        </>
      )}

      {/* OFFICIAL KEYWORD TIEBREAKER */}
      {state.phase === 'keyword_tiebreak' && (
        self.can_submit_tiebreak ? (
          <section className="phone-card">
            <span className="intro-kicker">OFFICIAL TIEBREAKER // CRACK RIVAL KEYWORDS</span>
            <h2>Guess Rival&apos;s 4 Secret Keywords</h2>
            <p className="muted">Use their 4-Column Dossier Wall on the TV to guess #1–#4!</p>
            <form onSubmit={handleTiebreakSubmit} className="join-form">
              {([0, 1, 2, 3] as const).map((i) => (
                <label key={i} className="field">
                  <span>RIVAL KEYWORD #{i + 1}</span>
                  <input
                    type="text"
                    maxLength={32}
                    value={tiebreakVal[i]}
                    onChange={(e) => {
                      const next: [string, string, string, string] = [...tiebreakVal] as [
                        string,
                        string,
                        string,
                        string,
                      ];
                      next[i] = e.target.value;
                      setTiebreakVal(next);
                    }}
                    placeholder={`Guess for rival #${i + 1}…`}
                    autoComplete="off"
                  />
                </label>
              ))}
              <button type="submit" className="btn-primary btn-block btn-lg">
                SUBMIT TIEBREAKER GUESSES ▸
              </button>
            </form>
          </section>
        ) : (
          <section className="phone-card centered">
            <div className="phone-status-ok">✓ Tiebreaker guesses locked — waiting on rival station…</div>
          </section>
        )
      )}

      {/* ROUND REVEAL & GAME OVER */}
      {(state.phase === 'round_reveal' || state.phase === 'game_over') && (
        <section className="phone-card centered">
          <span className="intro-kicker">
            {state.phase === 'game_over' ? 'TRANSMISSION COMPLETE' : `ROUND ${state.round_number} DECRYPTED`}
          </span>
          <h2>
            {state.phase === 'game_over'
              ? state.shared_victory
                ? '🤝 Shared Victory!'
                : state.winner_team === 'amber'
                  ? '🟡 Amber Station Wins!'
                  : isSolo
                    ? '🟢 Solo Wiretapper Wins!'
                    : '🟢 Emerald Station Wins!'
              : 'Dossier Wall Updated on TV'}
          </h2>
          <p className="muted">
            🟡 Amber: {state.amber.intercepts} Int / {state.amber.faults} Flt · 🟢 Emerald: {state.emerald.intercepts} Int / {state.emerald.faults} Flt
          </p>
        </section>
      )}
    </>
  );
}
