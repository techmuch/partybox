import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { PartyView, RowSixGameView } from '../../types';
import { boltTier } from './RowSixTV';

interface RowSixPhoneProps {
  party: PartyView;
  state: RowSixGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function RowSixPhone({ party, state, isHost, send }: RowSixPhoneProps) {
  const self = state.self;
  if (!self) return null;

  return (
    <>
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Personal Bolt Score Ribbon */}
      <div className="rs-phone-strip">
        <span>
          HAND {state.hand_number || 0} · TURN {state.turn_number || 0}/10
        </span>
        <strong>
          ⚡ {self.total_bolts}
          {state.options.target_bolts > 0 ? ` / ${state.options.target_bolts}` : ''}
        </strong>
      </div>

      {/* LOBBY */}
      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">ROW SIX LOBBY ({state.players.length}/10)</span>
          <h2>Ready to Play</h2>
          <p className="muted">
            {isHost
              ? 'Use the Host TV Remote above to pick match length, Tactical Deck, and launch!'
              : 'Waiting for the Host to deal Hand 1!'}
          </p>
        </section>
      )}

      {/* INTRO — TV Video Briefing Remote */}
      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* COMPACT LIVE 4-ROW SUMMARY ON PHONE */}
      {(state.phase === 'pick_card' || state.phase === 'choose_row') && state.rows && (
        <section className="phone-card rs-mini-rows-card">
          <span className="opt-label">LIVE TV ROWS (RIGHTMOST CARD · COUNT · BOLTS)</span>
          <div className="rs-mini-rows">
            {state.rows.map((r) => {
              const last = r.cards[r.cards.length - 1];
              const armed = r.cards.length >= 5;
              return (
                <div key={r.index} className={`rs-mini-row ${armed ? 'armed' : ''}`}>
                  <span className="rs-mr-id">R{r.index + 1}</span>
                  <strong>#{last?.number}</strong>
                  <span className="rs-mr-cnt">{r.cards.length}/5</span>
                  <span className="rs-mr-bolts">⚡{r.total_bolts}</span>
                </div>
              );
            })}
          </div>
        </section>
      )}

      {/* SIMULTANEOUS CARD PICK */}
      {state.phase === 'pick_card' && (
        <section className="phone-card">
          <div className="rs-hand-head">
            <div>
              <span className="intro-kicker">YOUR SECRET HAND ({self.hand?.length ?? 0} CARDS)</span>
              <h2>{self.my_picked_card ? `Locked #${self.my_picked_card} — Tap to Switch` : 'Tap 1 Card to Play'}</h2>
            </div>
          </div>

          <div className="rs-phone-hand">
            {(self.hand ?? []).map((card) => {
              const selected = self.my_picked_card === card.number;
              return (
                <button
                  key={card.number}
                  type="button"
                  disabled={!self.can_pick_card}
                  className={`rs-hand-btn ${boltTier(card.bolts)} ${selected ? 'selected' : ''}`}
                  onClick={() => void send('player.play_card', { card_number: card.number })}
                >
                  <span className="rs-hb-bolts">⚡{card.bolts}</span>
                  <strong>{card.number}</strong>
                  {selected && <em>LOCKED</em>}
                </button>
              );
            })}
          </div>
        </section>
      )}

      {/* LOW CARD — CHOOSE WHICH ROW TO TAKE! */}
      {state.phase === 'choose_row' && (
        self.can_choose_row && state.rows ? (
          <section className="phone-card rs-choose-card">
            <span className="intro-kicker">⚡ CARD #{state.chooser_card?.number} IS TOO LOW!</span>
            <h2>Choose Which Row to Take</h2>
            <p className="muted">You absorb all Hazard Bolts in the row you tap, and #{state.chooser_card?.number} starts it fresh!</p>
            <div className="rs-choose-grid">
              {state.rows.map((r) => (
                <button
                  key={r.index}
                  type="button"
                  className="rs-choose-btn"
                  onClick={() => void send('player.choose_row', { row_index: r.index })}
                >
                  <div className="rs-choose-top">
                    <strong>TAKE ROW {r.index + 1}</strong>
                    <span className="rs-choose-cost">+⚡{r.total_bolts}</span>
                  </div>
                  <span className="rs-choose-cards">
                    {r.cards.map((c) => `#${c.number}`).join(' → ')}
                  </span>
                </button>
              ))}
            </div>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">CARD #{state.chooser_card?.number} TOO LOW</span>
            <h2>{state.chooser_name} is choosing a row to take…</h2>
            <p className="muted">Watch the TV as remaining cards resolve in ascending order!</p>
          </section>
        )
      )}

      {/* HAND SUMMARY & GAME OVER */}
      {(state.phase === 'hand_summary' || state.phase === 'game_over') && (
        <section className="phone-card centered">
          <span className="intro-kicker">
            {state.phase === 'game_over' ? 'MATCH COMPLETE' : `HAND ${state.hand_number} COMPLETE`}
          </span>
          <h2>
            {state.phase === 'game_over'
              ? (state.winner_ids ?? []).includes(self.player_id)
                ? '🏆 YOU WON!'
                : 'Match Complete!'
              : `You took +${self.hand_bolts} ⚡ this hand`}
          </h2>
          <p className="muted">Your total: <strong>{self.total_bolts} ⚡</strong> (lowest wins!)</p>
        </section>
      )}
    </>
  );
}
