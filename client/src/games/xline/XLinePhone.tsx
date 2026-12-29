import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { PartyView, XLineGameView } from '../../types';
import { boltTier } from '../rowsix/RowSixTV';

interface XLinePhoneProps {
  party: PartyView;
  state: XLineGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function XLinePhone({ party, state, isHost, send }: XLinePhoneProps) {
  const self = state.self;
  if (!self) return null;

  const mePub = state.players.find((p) => p.id === self.player_id);
  const myXRow = self.x_row ?? [];
  const lastXNum = myXRow.length > 0 ? myXRow[myXRow.length - 1].number : -1;

  return (
    <>
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Personal Status Strip */}
      <div className="xl-phone-strip">
        <span>
          R{state.round_number || 0}/{state.options.total_rounds} · 🃏 {self.hand?.length ?? 0} CARDS
        </span>
        <strong>
          ⚡{mePub?.total_bolts ?? 0}
          {(mePub?.double_bolts ?? 0) > 0 ? ` (🔥2×:${mePub!.double_bolts})` : ''}
        </strong>
      </div>

      {/* LOBBY */}
      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">X-LINE LOBBY ({state.players.length}/4)</span>
          <h2>Ready for Take a Number</h2>
          <p className="muted">
            {isHost
              ? 'Use the Host TV Remote above to pick round count and launch!'
              : 'Waiting for the Host to deal Round 1 (8 cards each)!'}
          </p>
        </section>
      )}

      {/* INTRO — TV Video Briefing Remote */}
      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* LIVE 3-LANE & PERSONAL X-LINE SUMMARY */}
      {(state.phase === 'pick_card' || state.phase === 'choose_row' || state.phase === 'feed_xrow') && state.rows && (
        <section className="phone-card rs-mini-rows-card">
          <span className="opt-label">CENTER LANES (CAP 3 · 4 · 5)</span>
          <div className="xl-mini-lanes">
            {state.rows.map((r) => {
              const last = r.cards[r.cards.length - 1];
              const armed = r.cards.length >= r.capacity;
              return (
                <div key={r.index} className={`rs-mini-row ${armed ? 'armed' : ''}`}>
                  <span className="rs-mr-id">C{r.capacity}</span>
                  <strong>#{last?.number}</strong>
                  <span className="rs-mr-cnt">{r.cards.length}/{r.capacity}</span>
                </div>
              );
            })}
          </div>
          <div className="xl-phone-xrow-bar">
            <span>YOUR X-LINE:</span>
            <strong>
              {myXRow.length === 0 ? 'Empty (any card safe)' : myXRow.map((c) => `#${c.number}`).join(' → ')}
            </strong>
          </div>
        </section>
      )}

      {/* SIMULTANEOUS CARD PICK */}
      {state.phase === 'pick_card' && (
        <section className="phone-card">
          <span className="intro-kicker">YOUR HAND ({self.hand?.length ?? 0} CARDS) — RACE TO 0!</span>
          <h2>{self.my_picked_card ? `Locked #${self.my_picked_card} — Tap to Switch` : 'Tap 1 Card to Play'}</h2>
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

      {/* CHOOSE CENTER ROW (TOO LOW) */}
      {state.phase === 'choose_row' && (
        self.can_choose_row && state.rows ? (
          <section className="phone-card">
            <span className="intro-kicker">⚡ CARD #{state.prompt_card?.number} IS TOO LOW!</span>
            <h2>Choose Which Lane to Take Into Hand</h2>
            <p className="muted">All cards in your chosen lane enter your hand, then you feed 1 card to your X-Line!</p>
            <div className="rs-choose-grid">
              {state.rows.map((r) => (
                <button
                  key={r.index}
                  type="button"
                  className="rs-choose-btn"
                  onClick={() => void send('player.choose_row', { row_index: r.index })}
                >
                  <div className="rs-choose-top">
                    <strong>TAKE CAP-{r.capacity} LANE ({r.cards.length} cards)</strong>
                    <span className="rs-choose-cost">⚡{r.total_bolts}</span>
                  </div>
                  <span className="rs-choose-cards">{r.cards.map((c) => `#${c.number}`).join(' → ')}</span>
                </button>
              ))}
            </div>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">TOO LOW</span>
            <h2>{state.prompt_player_name} is choosing a lane…</h2>
          </section>
        )
      )}

      {/* FEED PERSONAL X-LINE! */}
      {state.phase === 'feed_xrow' && (
        self.can_feed_xrow ? (
          <section className="phone-card">
            <span className="intro-kicker">FEED YOUR PERSONAL X-LINE</span>
            <h2>Pick 1 Card to Place Face-Up</h2>
            <p className="muted">
              {lastXNum < 0
                ? 'Your X-Line is empty—any card starts it cleanly!'
                : `Keep ascending (> #${lastXNum}) to avoid breaking your X-Line for DOUBLE (2×) bolts!`}
            </p>
            <div className="rs-phone-hand">
              {(self.hand ?? []).map((card) => {
                const breaks = lastXNum >= 0 && card.number < lastXNum;
                return (
                  <button
                    key={card.number}
                    type="button"
                    className={`rs-hand-btn ${boltTier(card.bolts)} ${breaks ? 'xl-breaks' : 'xl-safe'}`}
                    onClick={() => void send('player.feed_xrow', { card_number: card.number })}
                  >
                    <span className="rs-hb-bolts">⚡{card.bolts}</span>
                    <strong>{card.number}</strong>
                    <em className={breaks ? 'warn' : ''}>{breaks ? '🔥 2× BREAK' : '✓ SAFE'}</em>
                  </button>
                );
              })}
            </div>
          </section>
        ) : (
          <section className="phone-card centered">
            <span className="intro-kicker">X-LINE FEED</span>
            <h2>{state.prompt_player_name} is feeding their X-Line…</h2>
          </section>
        )
      )}

      {/* ROUND SUMMARY & GAME OVER */}
      {(state.phase === 'round_summary' || state.phase === 'game_over') && (
        <section className="phone-card centered">
          <span className="intro-kicker">
            {state.phase === 'game_over' ? 'MATCH COMPLETE' : `ROUND ${state.round_number} COMPLETE`}
          </span>
          <h2>
            {state.phase === 'game_over'
              ? (state.winner_ids ?? []).includes(self.player_id)
                ? '🏆 YOU WON!'
                : 'Match Complete!'
              : `Round Penalty: +${mePub?.round_bolts ?? 0} ⚡`}
          </h2>
          <p className="muted">Total Bolts: <strong>{mePub?.total_bolts ?? 0} ⚡</strong> (lowest wins!)</p>
        </section>
      )}
    </>
  );
}
