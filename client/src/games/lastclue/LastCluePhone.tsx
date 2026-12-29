import { useEffect, useState } from 'react';
import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { LastClueGameView, PartyView } from '../../types';

interface LastCluePhoneProps {
  party: PartyView;
  state: LastClueGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function LastCluePhone({ party, state, isHost, send }: LastCluePhoneProps) {
  const self = state.self;
  const [clue1, setClue1] = useState('');
  const [clue2, setClue2] = useState('');
  const [guessText, setGuessText] = useState('');

  useEffect(() => {
    setClue1(self?.my_clues?.[0] ?? '');
    setClue2(self?.my_clues?.[1] ?? '');
    setGuessText('');
  }, [state.card_number, state.phase]);

  if (!self) return null;

  const hasSubmitted = (self.my_clues?.length ?? 0) >= state.clues_per_giver;

  const handleClueSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const words = state.clues_per_giver === 2 ? [clue1.trim(), clue2.trim()] : [clue1.trim()];
    void send('player.lc_submit_clues', { clues: words });
  };

  const handleGuessSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!guessText.trim()) return;
    void send('player.lc_guess', { guess: guessText.trim(), pass: false });
  };

  return (
    <>
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Top Co-op Score Strip */}
      <div className="lc-phone-strip">
        <span>
          ⚡ CARD {state.card_number || '—'} · {state.deck_remaining} LEFT
        </span>
        <strong>
          SCORE {state.score}/{state.deck_size}
        </strong>
      </div>

      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">LAST CLUE STANDING LOBBY ({state.players.length}/10)</span>
          <h2>Ready in the Studio</h2>
          <p className="muted">
            {isHost
              ? 'Use the Host TV Remote above to pick deck size & word packs, then start!'
              : 'Waiting for the Host to start the 13-card co-op show.'}
          </p>
        </section>
      )}

      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* PHASE 1: WRITE SECRET CLUES */}
      {state.phase === 'write_clues' && (
        <section className="phone-card">
          {self.is_guesser ? (
            <div className="centered">
              <span className="intro-kicker">YOU ARE THE ACTIVE GUESSER!</span>
              <h2>Sit Back &amp; Watch the TV</h2>
              <p className="muted">
                No need to close your eyes—the secret word is ONLY on your teammates&apos; phones ({state.submitted_givers}/
                {state.total_givers} locked in).
              </p>
            </div>
          ) : (
            <>
              <div className="lc-secret-word-box">
                <span>SECRET MYSTERY WORD ({state.pack_label})</span>
                <strong>{self.mystery_word}</strong>
              </div>

              {hasSubmitted ? (
                <div className="phone-status-ok">
                  ✓ Locked in: <strong>{(self.my_clues ?? []).join(' & ')}</strong> — waiting on teammates (
                  {state.submitted_givers}/{state.total_givers})…
                </div>
              ) : (
                <form onSubmit={handleClueSubmit} className="join-form">
                  <label className="field">
                    <span>
                      {state.clues_per_giver === 2 ? 'YOUR FIRST ONE-WORD CLUE (3P MODE)' : 'YOUR ONE-WORD CLUE'}
                    </span>
                    <input
                      type="text"
                      maxLength={26}
                      value={clue1}
                      onChange={(e) => setClue1(e.target.value)}
                      placeholder="Single word (no spaces)…"
                      autoComplete="off"
                      required
                    />
                  </label>
                  {state.clues_per_giver === 2 && (
                    <label className="field">
                      <span>YOUR SECOND ONE-WORD CLUE (3P MODE)</span>
                      <input
                        type="text"
                        maxLength={26}
                        value={clue2}
                        onChange={(e) => setClue2(e.target.value)}
                        placeholder="Second distinct word…"
                        autoComplete="off"
                        required
                      />
                    </label>
                  )}
                  <button type="submit" className="btn-primary btn-block btn-lg">
                    LOCK IN {state.clues_per_giver === 2 ? '2 CLUES' : 'CLUE'} ▸
                  </button>
                </form>
              )}
            </>
          )}
        </section>
      )}

      {/* PHASE 2: PRIVATE COLLISION REVIEW (CLUE-GIVERS ONLY!) */}
      {state.phase === 'review_clues' && (
        <section className="phone-card">
          {self.is_guesser ? (
            <div className="centered">
              <span className="intro-kicker">⚡ COLLISION SCAN IN PROGRESS</span>
              <h2>Hold Tight, {self.name}!</h2>
              <p className="muted">
                Your teammates are checking for duplicate clues &amp; word-family collisions ({state.zapped_count} zapped so
                far). Surviving clues will appear on the TV in a moment!
              </p>
            </div>
          ) : (
            <>
              <div className="lc-secret-word-box compact">
                <span>MYSTERY WORD</span>
                <strong>{self.mystery_word}</strong>
              </div>
              <span className="intro-kicker">TAP ANY CLUE TO STRIKE / RESTORE ({state.surviving_count} STANDING)</span>
              <p className="muted" style={{ fontSize: '0.82rem', marginTop: 0 }}>
                Duplicates &amp; plurals were auto-zapped. Tap any sneaky word-family or foreign variant to zap it!
              </p>

              <div className="lc-review-list">
                {(state.clues ?? []).map((c) => (
                  <button
                    key={c.index}
                    type="button"
                    className={`lc-review-item ${c.zapped ? 'zapped' : 'valid'}`}
                    onClick={() => void send('player.lc_toggle_clue', { clue_index: c.index })}
                  >
                    <div>
                      <strong>{c.word}</strong>
                      <span>by {c.player_name}</span>
                    </div>
                    <em>{c.zapped ? '⚡ ZAPPED (tap to restore)' : '✓ VALID (tap to zap)'}</em>
                  </button>
                ))}
              </div>

              <button
                type="button"
                className="btn-primary btn-block btn-lg"
                style={{ marginTop: '0.8rem' }}
                onClick={() => void send('player.lc_approve_review')}
              >
                SEND {state.surviving_count} SURVIVOR{state.surviving_count === 1 ? '' : 'S'} TO TV ▸
              </button>
            </>
          )}
        </section>
      )}

      {/* PHASE 3: ACTIVE GUESS */}
      {state.phase === 'guess' && (
        <section className="phone-card">
          {self.is_guesser ? (
            <>
              <span className="intro-kicker">
                YOUR TURN TO GUESS! ({state.surviving_count} SURVIVING CLUE{state.surviving_count === 1 ? '' : 'S'})
              </span>
              <h2>Name the Mystery Word</h2>

              <div className="lc-phone-survivors">
                {(state.clues ?? [])
                  .filter((c) => !c.zapped && c.word)
                  .map((c) => (
                    <span key={c.index} className="lc-survivor-chip">
                      {c.word}
                    </span>
                  ))}
                {state.surviving_count === 0 && (
                  <span className="lc-wipeout-chip">⚡ 0 CLUES SURVIVED — PASS RECOMMENDED!</span>
                )}
              </div>

              <form onSubmit={handleGuessSubmit} className="join-form">
                <input
                  type="text"
                  maxLength={32}
                  value={guessText}
                  onChange={(e) => setGuessText(e.target.value)}
                  placeholder="Type your 1 final guess…"
                  autoComplete="off"
                />
                <button type="submit" className="btn-primary btn-block btn-lg" disabled={!guessText.trim()}>
                  LOCK IN GUESS ▸
                </button>
              </form>

              <button
                type="button"
                className="btn-ghost btn-block"
                style={{ marginTop: '0.6rem' }}
                onClick={() => void send('player.lc_guess', { pass: true })}
              >
                ✋ PASS SAFELY (0 Penalty — Saves Deck!)
              </button>
            </>
          ) : (
            <div className="centered">
              <div className="lc-secret-word-box compact">
                <span>MYSTERY WORD (SHH!)</span>
                <strong>{self.mystery_word}</strong>
              </div>
              <h2>{state.guesser_name} is guessing…</h2>
              <p className="muted">Keep a poker face while they read the surviving clues on the TV!</p>
            </div>
          )}
        </section>
      )}

      {/* PHASE 4: ROUND RESULT / GAME OVER */}
      {(state.phase === 'round_result' || state.phase === 'game_over') && (
        <section className="phone-card centered">
          <span className="intro-kicker">
            {state.phase === 'game_over' ? 'SHOW COMPLETE' : `CARD ${state.card_number} COMPLETE`}
          </span>
          <h2>
            {state.phase === 'game_over'
              ? `${state.rating_title} (${state.score}/${state.deck_size})`
              : state.last_outcome === 'correct'
                ? `✓ Correct! “${state.mystery_word}”`
                : state.last_outcome === 'passed'
                  ? `✋ Passed — “${state.mystery_word}”`
                  : `✕ Missed — “${state.mystery_word}”`}
          </h2>
          {state.phase === 'round_result' && isHost && (
            <button
              type="button"
              className="btn-primary btn-block btn-lg"
              style={{ marginTop: '0.75rem' }}
              onClick={() => void send('host.next_round')}
            >
              {state.deck_remaining === 0 ? 'SHOW FINAL SCORE ▸' : 'NEXT MYSTERY CARD ▸'}
            </button>
          )}
        </section>
      )}
    </>
  );
}
