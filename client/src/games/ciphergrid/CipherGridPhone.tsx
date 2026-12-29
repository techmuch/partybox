import { useEffect, useState } from 'react';
import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { CipherGridGameView, PartyView } from '../../types';

interface CipherGridPhoneProps {
  party: PartyView;
  state: CipherGridGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const COUNT_CHOICES: { val: number; label: string }[] = [
  { val: 1, label: '1' },
  { val: 2, label: '2' },
  { val: 3, label: '3' },
  { val: 4, label: '4' },
  { val: 5, label: '5' },
  { val: 6, label: '6' },
  { val: 7, label: '7' },
  { val: 8, label: '8' },
  { val: 9, label: '9' },
  { val: 0, label: '0' },
  { val: -1, label: '∞' },
];

export function CipherGridPhone({ party, state, isHost, send }: CipherGridPhoneProps) {
  const self = state.self;
  const [holdingKey, setHoldingKey] = useState(false);
  const [clueWord, setClueWord] = useState('');
  const [clueCount, setClueCount] = useState<number>(2);
  const [selectedTileIdx, setSelectedTileIdx] = useState<number | null>(null);

  useEffect(() => {
    setHoldingKey(false);
    setClueWord('');
    setSelectedTileIdx(null);
  }, [state.turn_number, state.phase]);

  if (!self) return null;

  const isHandler = self.role === 'handler';
  const isCoop = state.effective_mode === 'coop';
  const teamLabel = isCoop
    ? '🔴 CRIMSON CO-OP'
    : self.team === 'crimson'
      ? '🔴 CRIMSON CELL'
      : '🔵 COBALT CELL';

  const handleClueSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    void send('player.cipher_clue', { word: clueWord.trim(), count: clueCount }).then((res) => {
      if (res !== undefined) setClueWord('');
    });
  };

  const handleTileTap = (index: number) => {
    if (!self.can_mark_tile) return;
    setSelectedTileIdx((prev) => (prev === index ? null : index));
    void send('player.mark_tile', { tile_index: index });
  };

  const handleConfirmReveal = () => {
    if (selectedTileIdx === null) return;
    const idx = selectedTileIdx;
    setSelectedTileIdx(null);
    void send('player.reveal_tile', { tile_index: idx });
  };

  const selectedTile =
    selectedTileIdx !== null && state.tiles ? state.tiles[selectedTileIdx] : null;

  return (
    <>
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Team & Role Status Ribbon */}
      <div className={`cg-phone-strip ${self.team}`}>
        <span>
          {teamLabel} · {isHandler ? '🕵️ HANDLER' : 'FIELD AGENT'}
        </span>
        <strong>
          🔴 {state.crimson_remaining} — {state.cobalt_remaining} 🔵
        </strong>
      </div>

      {/* LOBBY */}
      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">CIPHER GRID LOBBY ({state.players.length}/10)</span>
          <h2>{isHandler ? '🕵️ You Are Team Handler' : 'Field Agent Ready'}</h2>
          <p className="muted">
            {isHandler
              ? 'You will secretly see the 5×5 Key Matrix and send single-word clues.'
              : isHost
                ? 'Use the Host TV Remote above to adjust teams, packs, and launch!'
                : 'You will mark & reveal codenames from your Handler’s clues.'}
          </p>
          {!isHandler && (
            <button
              type="button"
              className="btn-ghost btn-block"
              style={{ marginTop: '0.75rem' }}
              onClick={() => void send('player.claim_handler')}
            >
              🕵️ Claim Handler (Spymaster) Role
            </button>
          )}
        </section>
      )}

      {/* INTRO — TV Video Briefing Remote */}
      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* HANDLER SECRET 5x5 KEY MATRIX (Press-and-Hold Privacy Shield!) */}
      {(state.phase === 'clue_turn' || state.phase === 'guess_turn') &&
        isHandler &&
        self.key_colors &&
        state.tiles && (
          <section className="dossier-shield-wrap primary">
            <div
              className={`hold-shield ${holdingKey ? 'revealed' : ''}`}
              onPointerDown={(e) => {
                e.currentTarget.setPointerCapture(e.pointerId);
                setHoldingKey(true);
              }}
              onPointerUp={() => setHoldingKey(false)}
              onPointerCancel={() => setHoldingKey(false)}
              onPointerLeave={() => setHoldingKey(false)}
              role="button"
              tabIndex={0}
            >
              {!holdingKey ? (
                <div className="hold-shield-locked">
                  <div className="shield-icon">🕵️</div>
                  <strong>PRESS &amp; HOLD FOR SECRET 5×5 KEY MATRIX</strong>
                  <span>Keep shielded from Field Agents &amp; neighbors!</span>
                </div>
              ) : (
                <div className="cg-key-shield-inner">
                  <div className="cg-key-legend-mini">
                    <span className="k-crimson">● Crimson ({state.crimson_remaining})</span>
                    <span className="k-cobalt">● Cobalt ({state.cobalt_remaining})</span>
                    <span className="k-blackout">☠ Blackout</span>
                  </div>
                  <div className="cg-phone-grid key-mode">
                    {state.tiles.map((t, i) => {
                      const secretColor = self.key_colors![i];
                      return (
                        <div
                          key={t.index}
                          className={`cg-mini-tile color-${secretColor} ${t.revealed ? 'done' : ''}`}
                        >
                          <span>{t.word}</span>
                          {t.revealed && <em>✓</em>}
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>
          </section>
        )}

      {/* CLUE TURN */}
      {state.phase === 'clue_turn' && (
        self.can_submit_clue ? (
          <section className="phone-card">
            <span className="intro-kicker">YOUR TURN // TRANSMIT ENCRYPTED CLUE</span>
            <h2>Send 1 Word + Number</h2>
            <form onSubmit={handleClueSubmit} className="join-form">
              <label className="field">
                <span>SINGLE CLUE WORD (NO SPACES OR BOARD WORDS)</span>
                <input
                  type="text"
                  maxLength={24}
                  value={clueWord}
                  onChange={(e) => setClueWord(e.target.value.replace(/\s+/g, ''))}
                  placeholder="e.g. OCEAN"
                  autoComplete="off"
                  required
                />
              </label>

              <div className="field">
                <span>MATCHING COUNT (AGENTS GET COUNT + 1 GUESSES)</span>
                <div className="cg-count-picker">
                  {COUNT_CHOICES.map((c) => (
                    <button
                      key={c.val}
                      type="button"
                      className={`cg-count-btn ${clueCount === c.val ? 'active' : ''}`}
                      onClick={() => setClueCount(c.val)}
                    >
                      {c.label}
                    </button>
                  ))}
                </div>
              </div>

              <button
                type="submit"
                className="btn-primary btn-block btn-xl"
                disabled={!clueWord.trim()}
              >
                TRANSMIT “{clueWord.trim().toUpperCase() || 'CLUE'} · {clueCount === -1 ? '∞' : clueCount}” ▸
              </button>
            </form>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">AWAITING TRANSMISSION</span>
            <h2>🕵️ {state.active_handler_name} is thinking…</h2>
            <p className="muted">
              {state.active_team === self.team
                ? 'Your Handler is linking your codenames on the 5×5 Key Matrix!'
                : 'Opposing Handler is composing their clue.'}
            </p>
          </section>
        )
      )}

      {/* FIELD AGENT GUESS TURN */}
      {state.phase === 'guess_turn' && (
        self.can_reveal_tile && state.tiles ? (
          <section className="phone-card cg-agent-deck">
            <div className="cg-phone-clue-banner">
              <div>
                <span className="intro-kicker">ACTIVE CLUE</span>
                <h2>
                  “{state.current_clue_word}” ·{' '}
                  {state.current_clue_count === -1 ? '∞' : state.current_clue_count}
                </h2>
              </div>
              <span className="cg-guess-pill">
                {state.guesses_allowed === -1
                  ? `${state.guesses_made} / ∞`
                  : `${state.guesses_made} / ${state.guesses_allowed}`}
              </span>
            </div>

            <p className="muted" style={{ marginTop: 0 }}>
              Tap a tile to mark it live on the TV, then tap <strong>REVEAL</strong> below to flip it!
            </p>

            <div className="cg-phone-grid">
              {state.tiles.map((t) => {
                const isSelected = selectedTileIdx === t.index;
                const marked = (t.marked_by?.length ?? 0) > 0;
                return (
                  <button
                    key={t.index}
                    type="button"
                    disabled={t.revealed}
                    className={[
                      'cg-mini-tile',
                      `color-${t.color}`,
                      t.revealed ? 'done' : '',
                      isSelected ? 'selected' : '',
                      marked && !t.revealed ? 'marked' : '',
                    ]
                      .filter(Boolean)
                      .join(' ')}
                    onClick={() => handleTileTap(t.index)}
                  >
                    <span>{t.word}</span>
                  </button>
                );
              })}
            </div>

            <div className="cg-action-bar">
              <button
                type="button"
                className="btn-primary btn-block btn-lg"
                disabled={!selectedTile || selectedTile.revealed}
                onClick={handleConfirmReveal}
              >
                {selectedTile && !selectedTile.revealed
                  ? `REVEAL “${selectedTile.word}” ▸`
                  : 'TAP A TILE ABOVE TO SELECT'}
              </button>

              {self.can_pass_turn && (
                <button
                  type="button"
                  className="btn-ghost btn-block"
                  onClick={() => void send('player.pass_turn')}
                >
                  END TURN / PASS
                </button>
              )}
            </div>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">
              CLUE: “{state.current_clue_word}” · {state.current_clue_count === -1 ? '∞' : state.current_clue_count}
            </span>
            <h2>
              {isHandler && state.active_team === self.team
                ? 'Poker Face! Watch Your Agents Decode'
                : `${state.active_team === 'crimson' ? 'Crimson' : 'Cobalt'} Field Agents Are Guessing…`}
            </h2>
            <p className="muted">Watch the 5×5 matrix on the TV as they mark and flip tiles!</p>
          </section>
        )
      )}

      {/* GAME OVER */}
      {state.phase === 'game_over' && (
        <section className="phone-card centered">
          <span className="intro-kicker">OPERATION COMPLETE</span>
          <h2>
            {isCoop
              ? state.coop_won
                ? `🏆 ${state.coop_rating}!`
                : '☠ MISSION COMPROMISED'
              : state.winner_team === 'crimson'
                ? '🔴 CRIMSON CELL WINS!'
                : '🔵 COBALT CELL WINS!'}
          </h2>
          <p className="muted">
            The full 5×5 Key Matrix is now revealed on the TV!
          </p>
        </section>
      )}
    </>
  );
}
