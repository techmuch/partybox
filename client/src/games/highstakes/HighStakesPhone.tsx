import { useEffect, useState } from 'react';
import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { HighStakesGameView, PartyView } from '../../types';

interface HighStakesPhoneProps {
  party: PartyView;
  state: HighStakesGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

function fmtNum(n: number): string {
  return n.toLocaleString('en-US');
}

export function HighStakesPhone({ party, state, isHost, send }: HighStakesPhoneProps) {
  const self = state.self;
  const [guessText, setGuessText] = useState('');
  const [activeBetIdx, setActiveBetIdx] = useState<0 | 1>(0);
  const [error, setError] = useState('');

  // Reset local inputs cleanly on each new question
  useEffect(() => {
    setGuessText('');
    setActiveBetIdx(0);
    setError('');
  }, [state.round_number, state.phase]);

  if (!self) return null;

  const submitGuess = async () => {
    const cleaned = guessText.replace(/[^0-9]/g, '');
    if (!cleaned) {
      setError('Enter a whole number first');
      return;
    }
    const val = parseInt(cleaned, 10);
    if (!Number.isFinite(val) || val < 0 || val > 999999999) {
      setError('Enter a number between 0 and 999,999,999');
      return;
    }
    setError('');
    try {
      await send('player.hs_submit_guess', { value: val });
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to submit guess');
    }
  };

  const placeOnSlot = async (slotIndex: number) => {
    if (!self.can_wager) return;
    setError('');
    const currentBet = self.my_bets[activeBetIdx];
    const extra = currentBet.placed ? currentBet.extra_chips : 0;
    try {
      await send('player.hs_place_bet', {
        bet_index: activeBetIdx,
        slot_index: slotIndex,
        extra_chips: extra,
      });
      // Auto-advance from Bet #1 to Bet #2 on first tap for 3-second mobile play!
      if (activeBetIdx === 0 && !self.my_bets[1].placed) {
        setActiveBetIdx(1);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not place bet');
    }
  };

  const adjustExtra = async (deltaOrAbsolute: number, absolute = false) => {
    if (!self.can_wager) return;
    const bet = self.my_bets[activeBetIdx];
    if (!bet.placed) {
      setError('Tap a mat slot first, then stack extra chips!');
      return;
    }
    const otherExtra = self.my_bets[1 - activeBetIdx].placed ? self.my_bets[1 - activeBetIdx].extra_chips : 0;
    const maxAllowed = Math.max(0, self.bankroll - otherExtra);
    const nextExtra = absolute
      ? Math.max(0, Math.min(maxAllowed, deltaOrAbsolute))
      : Math.max(0, Math.min(maxAllowed, bet.extra_chips + deltaOrAbsolute));
    setError('');
    try {
      await send('player.hs_place_bet', {
        bet_index: activeBetIdx,
        slot_index: bet.slot_index,
        extra_chips: nextExtra,
      });
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not update wager');
    }
  };

  const clearBet = async (betIdx: 0 | 1) => {
    if (!self.can_wager) return;
    setError('');
    try {
      await send('player.hs_place_bet', {
        bet_index: betIdx,
        slot_index: -1,
        extra_chips: 0,
      });
      setActiveBetIdx(betIdx);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not clear bet');
    }
  };

  const lockBets = async () => {
    setError('');
    try {
      await send('player.hs_lock_bets');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not lock bets');
    }
  };

  const myPlayer = state.players.find((p) => p.id === self.player_id);

  return (
    <div className="hs-phone-root">
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Bankroll Top Strip (outside lobby/intro) */}
      {state.phase !== 'lobby' && state.phase !== 'intro' && (
        <div className="hs-phone-bankbar">
          <div>
            <span className="hs-phone-kicker">
              Q{state.round_number}/{state.total_rounds}
              {state.is_final_round ? ' · 🔥 FINAL' : ''}
            </span>
          </div>
          <div className="hs-phone-bankval">
            BANKROLL <strong>${fmtNum(self.bankroll)}</strong>
          </div>
        </div>
      )}

      {/* ============================================================
          LOBBY
         ============================================================ */}
      {state.phase === 'lobby' && (
        <section className="phone-card centered hs-phone-card">
          <span className="hs-phone-kicker">HIGH STAKES LOBBY ({state.players.length}/10)</span>
          <h2>Monte Carlo Trivia</h2>
          <p className="muted">
            Guess any number, then bet your 2 Free Tokens + earned Bankroll chips on who got closest without going over!
          </p>
          {isHost && (
            <button
              type="button"
              className="btn-primary btn-block btn-lg"
              disabled={state.players.length < 3}
              onClick={() => void send('host.start_game')}
            >
              {state.players.length < 3
                ? `Waiting for ${3 - state.players.length} more player(s)...`
                : 'Deal Question 1 ▸'}
            </button>
          )}
        </section>
      )}

      {/* ============================================================
          INTRO — VIDEO BRIEFING REMOTE ON PHONE, PLAYBACK ON TV
         ============================================================ */}
      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* ============================================================
          GUESS PHASE
         ============================================================ */}
      {state.phase === 'guess' && state.question && (
        <section className="phone-card hs-phone-card">
          <div className="hs-phone-q-meta">
            <span className="hs-unit-pill sm">UNIT: {state.question.unit}</span>
          </div>
          <h3 className="hs-phone-prompt">{state.question.prompt}</h3>

          {self.has_guessed && self.my_guess !== undefined ? (
            <div className="hs-guess-locked-box">
              <span className="hs-phone-kicker">YOUR SECRET GUESS IS LOCKED</span>
              <strong className="hs-locked-num">{fmtNum(self.my_guess)}</strong>
              <span className="muted">{state.question.unit} · Waiting for everyone else...</span>
            </div>
          ) : null}

          <div className="hs-guess-input-wrap">
            <input
              type="text"
              inputMode="numeric"
              pattern="[0-9]*"
              className="hs-num-input"
              placeholder={`Enter ${state.question.unit.toLowerCase()}...`}
              value={guessText}
              onChange={(e) => setGuessText(e.target.value.replace(/[^0-9]/g, '').slice(0, 9))}
              onKeyDown={(e) => {
                if (e.key === 'Enter') void submitGuess();
              }}
              disabled={!self.can_guess}
            />
            <button
              type="button"
              className="btn-primary btn-block btn-lg"
              disabled={!self.can_guess || !guessText}
              onClick={() => void submitGuess()}
            >
              {self.has_guessed ? 'Update Secret Guess' : 'Lock Secret Guess ▸'}
            </button>
          </div>
          {error && <p className="phone-error">{error}</p>}
        </section>
      )}

      {/* ============================================================
          WAGER PHASE — 2-TOKEN CASINO BETTING PAD
         ============================================================ */}
      {state.phase === 'wager' && state.question && (
        <section className="phone-card hs-phone-card">
          <div className="hs-bet-header">
            <span className="hs-phone-kicker">PLACE YOUR 2 BETS (CLOSEST WITHOUT GOING OVER)</span>
            <p className="hs-phone-prompt sm">{state.question.prompt}</p>
          </div>

          {/* Bet Token Selector Tabs */}
          <div className="hs-bet-tabs">
            {([0, 1] as const).map((idx) => {
              const bet = self.my_bets[idx];
              const slot = bet.placed ? state.mat?.[bet.slot_index] : undefined;
              const label = !bet.placed
                ? 'Tap a slot below'
                : slot?.is_all_high
                  ? 'ALL TOO HIGH (6:1)'
                  : `${slot?.guess_value !== undefined ? fmtNum(slot.guess_value) : '—'} (${slot?.odds}:1)`;
              return (
                <div
                  key={idx}
                  className={`hs-bet-tab ${activeBetIdx === idx ? 'active' : ''} ${bet.placed ? 'placed' : ''}`}
                  onClick={() => !self.bets_locked && setActiveBetIdx(idx)}
                >
                  <div className="hs-bet-tab-top">
                    <strong>BET #{idx + 1}</strong>
                    <span>{bet.placed ? `1+${bet.extra_chips} chips` : '1 Free'}</span>
                  </div>
                  <div className="hs-bet-tab-slot">{label}</div>
                  {bet.placed && self.can_wager && (
                    <button
                      className="hs-bet-clear"
                      onClick={(e) => {
                        e.stopPropagation();
                        void clearBet(idx);
                      }}
                    >
                      ✕ Clear
                    </button>
                  )}
                </div>
              );
            })}
          </div>

          {/* Press Your Luck Bankroll Chip Adder (shown when player has bankroll > 0) */}
          {self.bankroll > 0 && self.can_wager && (
            <div className="hs-extra-bar">
              <div className="hs-extra-top">
                <span>STACK EXTRA BANKROLL ON BET #{activeBetIdx + 1}</span>
                <strong>Avail: ${fmtNum(self.available_to_risk)}</strong>
              </div>
              <div className="hs-extra-btns">
                <button className="hs-chip-btn" onClick={() => void adjustExtra(0, true)}>0</button>
                <button className="hs-chip-btn" onClick={() => void adjustExtra(1)}>+1</button>
                <button className="hs-chip-btn" onClick={() => void adjustExtra(5)}>+5</button>
                <button className="hs-chip-btn" onClick={() => void adjustExtra(10)}>+10</button>
                <button
                  className="hs-chip-btn allin"
                  onClick={() => void adjustExtra(self.bankroll, true)}
                >
                  ALL-IN
                </button>
              </div>
            </div>
          )}

          {/* Vertical Compact Payout Mat */}
          <div className="hs-phone-mat">
            {(state.mat ?? []).map((slot) => {
              const hasB0 = self.my_bets[0].placed && self.my_bets[0].slot_index === slot.index;
              const hasB1 = self.my_bets[1].placed && self.my_bets[1].slot_index === slot.index;
              return (
                <button
                  key={slot.index}
                  className={`hs-phone-slot ${slot.is_all_high ? 'all-high' : ''} ${hasB0 || hasB1 ? 'selected' : ''}`}
                  disabled={!self.can_wager}
                  onClick={() => void placeOnSlot(slot.index)}
                >
                  <span className="hs-phone-odds">{slot.odds}:1</span>
                  <div className="hs-phone-slot-mid">
                    <strong>
                      {slot.is_all_high
                        ? 'ALL TOO HIGH (< lowest)'
                        : slot.guess_value !== undefined
                          ? fmtNum(slot.guess_value)
                          : '—'}
                    </strong>
                    {!slot.is_all_high && (
                      <small>{(slot.player_names ?? []).join(', ')}</small>
                    )}
                  </div>
                  <div className="hs-phone-badges">
                    {hasB0 && <span className="hs-tok-badge">B1 ({1 + self.my_bets[0].extra_chips})</span>}
                    {hasB1 && <span className="hs-tok-badge b2">B2 ({1 + self.my_bets[1].extra_chips})</span>}
                  </div>
                </button>
              );
            })}
          </div>

          {error && <p className="phone-error">{error}</p>}

          {self.bets_locked ? (
            <div className="hs-locked-banner">
              🔒 BETS LOCKED — Waiting for table reveal...
            </div>
          ) : (
            <button
              type="button"
              className="btn-primary btn-block btn-lg"
              disabled={!self.can_lock_bets}
              onClick={() => void lockBets()}
            >
              🔒 LOCK BETS
            </button>
          )}
        </section>
      )}

      {/* ============================================================
          ROUND RESULT
         ============================================================ */}
      {state.phase === 'round_result' && state.question && (
        <section className="phone-card centered hs-phone-card">
          <span className="hs-phone-kicker">TRUE ANSWER</span>
          <div className="hs-phone-answer">
            <strong>{state.question.answer !== undefined ? fmtNum(state.question.answer) : '—'}</strong>
            <span>{state.question.unit}</span>
          </div>
          <p className="muted">{state.question.factoid}</p>

          {myPlayer && (
            <div className={`hs-phone-delta-box ${myPlayer.last_round_net > 0 ? 'gain' : myPlayer.last_round_net < 0 ? 'loss' : ''}`}>
              <span>YOUR ROUND PAYOUT</span>
              <strong>
                {myPlayer.last_round_net > 0
                  ? `+${fmtNum(myPlayer.last_round_net)} CHIPS!`
                  : `${fmtNum(myPlayer.last_round_net)} CHIPS`}
              </strong>
              {myPlayer.last_bonus > 0 && <small>★ Includes +3 Closest-Guess Bonus!</small>}
              <small>Total Bankroll: ${fmtNum(myPlayer.bankroll)} (Rank #{myPlayer.rank})</small>
            </div>
          )}

          {isHost && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              {state.is_final_round ? 'Show Final Standings ▸' : `Deal Question ${state.round_number + 1} ▸`}
            </button>
          )}
        </section>
      )}

      {/* ============================================================
          GAME OVER
         ============================================================ */}
      {state.phase === 'game_over' && (
        <section className="phone-card centered hs-phone-card">
          <span className="hs-phone-kicker">FINAL RESULT</span>
          <h2>{myPlayer?.won ? '👑 YOU WON HIGH STAKES!' : `Finished #${myPlayer?.rank ?? '—'}`}</h2>
          <div className="hs-phone-answer">
            <strong>${fmtNum(self.bankroll)}</strong>
            <span>FINAL BANKROLL</span>
          </div>
          <p className="muted">{state.outcome_headline}</p>
          {isHost && (
            <div className="hs-phone-gameover-btns">
              <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.play_again', { keep_seats: true })}>
                Play Again
              </button>
              <button type="button" className="btn-ghost btn-block" onClick={() => void send('party.return_home')}>
                PartyBox Home
              </button>
            </div>
          )}
        </section>
      )}
    </div>
  );
}
