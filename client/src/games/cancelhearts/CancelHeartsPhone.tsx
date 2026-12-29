import { useEffect, useState } from 'react';
import { PhoneBriefingRemote } from '../../party/BriefingPlayer';
import type { CancelHeartsGameView, PartyView } from '../../types';
import { formatRank, isQueenOfSpades, isRedSuit, passDirLabel, suitName, suitSymbol } from './CancelHeartsTV';

interface CancelHeartsPhoneProps {
  party: PartyView;
  state: CancelHeartsGameView;
  isHost: boolean;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function CancelHeartsPhone({ party, state, isHost, send }: CancelHeartsPhoneProps) {
  const self = state.self;
  const [passSelection, setPassSelection] = useState<number[]>([]);
  const [selectedPlayId, setSelectedPlayId] = useState<number | null>(null);

  useEffect(() => {
    setPassSelection(self?.pending_pass_ids ?? []);
    setSelectedPlayId(null);
  }, [state.hand_number, state.trick_number, state.phase]);

  if (!self) return null;

  const myPublic = state.players.find((p) => p.id === self.player_id);
  const hand = self.hand ?? [];
  const legalSet = new Set(self.legal_card_ids ?? []);
  const passedInSet = new Set(self.passed_in_ids ?? []);
  const hasSubmittedPass = (self.pending_pass_ids?.length ?? 0) === 3;

  const togglePassCard = (cardId: number) => {
    setPassSelection((prev) => {
      if (prev.includes(cardId)) return prev.filter((id) => id !== cardId);
      if (prev.length >= 3) return prev;
      return [...prev, cardId];
    });
  };

  const selectedPlayCard = hand.find((c) => c.id === selectedPlayId) ?? null;

  return (
    <>
      {state.paused && <div className="phone-banner warn">GAME PAUSED BY HOST</div>}

      {/* Top Score Strip */}
      <div className="ch-phone-strip">
        <span>
          ♥ HAND {state.hand_number || '—'} · TRICK {state.trick_number}/{state.total_tricks || '—'}
        </span>
        <strong>
          +{myPublic?.hand_points ?? 0} · {myPublic?.total_score ?? 0} PTS
        </strong>
      </div>

      {state.phase === 'lobby' && (
        <section className="phone-card centered">
          <span className="intro-kicker">CANCELLATION HEARTS LOBBY ({state.players.length}/10)</span>
          <h2>Ready at the Card Table</h2>
          <p className="muted">
            {isHost
              ? 'Use the Host TV Remote above to pick Classic 100 / Quick 50 / 1-Hand Blitz and deal!'
              : 'Waiting for the Host to deal the double deck.'}
          </p>
        </section>
      )}

      {state.phase === 'intro' && (
        <PhoneBriefingRemote party={party} mode="intro" send={send} />
      )}

      {/* PASS 3 CARDS PHASE */}
      {state.phase === 'pass' && (
        <section className="phone-card">
          <span className="intro-kicker">{passDirLabel(state.pass_dir)}</span>
          <h2>
            {hasSubmittedPass
              ? '✓ 3 Cards Locked — Waiting on Table…'
              : `Tap 3 Cards to Pass (${passSelection.length}/3)`}
          </h2>

          {passSelection.length === 3 && !hasSubmittedPass && (
            <button
              type="button"
              className="btn-primary btn-block btn-lg"
              style={{ marginBottom: '0.7rem' }}
              onClick={() => void send('player.pass_cards', { card_ids: passSelection })}
            >
              LOCK IN 3 CARDS ({state.pass_dir?.toUpperCase()}) ▸
            </button>
          )}

          <div className="ch-phone-hand">
            {hand.map((card) => {
              const selected = passSelection.includes(card.id);
              const red = isRedSuit(card.suit);
              const qos = isQueenOfSpades(card);
              return (
                <button
                  key={card.id}
                  type="button"
                  className={`ch-hand-card ${red ? 'red' : 'ink'} ${qos ? 'qos' : ''} ${selected ? 'selected' : ''}`}
                  disabled={hasSubmittedPass && !selected}
                  onClick={() => !hasSubmittedPass && togglePassCard(card.id)}
                >
                  <strong>{formatRank(card.rank)}</strong>
                  <span>{suitSymbol(card.suit)}</span>
                  {qos && <em className="ch-hand-tag">13</em>}
                  {card.suit === 'H' && <em className="ch-hand-tag">1</em>}
                </button>
              );
            })}
          </div>
        </section>
      )}

      {/* ACTIVE TRICK PLAY & TRICK RESULT */}
      {(state.phase === 'play_trick' || state.phase === 'trick_result') && (
        <section className="phone-card">
          {state.phase === 'trick_result' ? (
            <>
              <span className="intro-kicker">
                {state.last_trick_cancelled ? '✕ TOTAL CANCELLATION' : `TRICK ${state.trick_number} COMPLETE`}
              </span>
              <h2>
                {state.last_trick_cancelled
                  ? state.pot_cards_count > 0
                    ? `Pot Rollover! ${state.pot_cards_count} cards (${state.pot_points} pts)`
                    : `${state.last_trick_winner_name} takes final pot (+${state.last_trick_points})`
                  : `${state.last_trick_winner_name} won (+${state.last_trick_points} pts)`}
              </h2>
              {isHost && (
                <button
                  type="button"
                  className="btn-primary btn-block btn-lg"
                  style={{ marginBottom: '0.75rem' }}
                  onClick={() => void send('host.next_round')}
                >
                  {state.trick_number >= state.total_tricks ? 'SCORE HAND ▸' : 'NEXT TRICK ▸'}
                </button>
              )}
            </>
          ) : self.can_play_card ? (
            <>
              <span className="intro-kicker">
                YOUR TURN!
                {state.led_suit ? ` · FOLLOW ${suitSymbol(state.led_suit)} ${suitName(state.led_suit)}` : ' · YOU LEAD'}
              </span>
              <h2>Tap a Legal Card to Play</h2>

              {selectedPlayCard && (
                <button
                  type="button"
                  className="btn-primary btn-block btn-lg"
                  style={{ marginBottom: '0.7rem' }}
                  onClick={() =>
                    void send('player.play_card', { card_number: selectedPlayCard.id }).then(() =>
                      setSelectedPlayId(null)
                    )
                  }
                >
                  PLAY {formatRank(selectedPlayCard.rank)}
                  {suitSymbol(selectedPlayCard.suit)} ▸
                </button>
              )}
            </>
          ) : (
            <>
              <span className="intro-kicker">
                {state.led_suit ? `LED: ${suitSymbol(state.led_suit)} ${suitName(state.led_suit)}` : `TRICK ${state.trick_number}`}
                {state.pot_cards_count > 0 ? ` · 🔥 POT ${state.pot_points} PTS` : ''}
              </span>
              <h2>Waiting for {state.active_player_name}…</h2>
            </>
          )}

          {/* Always show player's own sorted hand */}
          <div className="ch-phone-hand">
            {hand.map((card) => {
              const red = isRedSuit(card.suit);
              const qos = isQueenOfSpades(card);
              const isLegal = self.can_play_card && legalSet.has(card.id);
              const isSelected = selectedPlayId === card.id;
              const isNew = passedInSet.has(card.id);
              return (
                <button
                  key={card.id}
                  type="button"
                  className={`ch-hand-card ${red ? 'red' : 'ink'} ${qos ? 'qos' : ''} ${
                    isSelected ? 'selected' : ''
                  } ${self.can_play_card && !isLegal ? 'illegal' : ''}`}
                  disabled={!isLegal}
                  onClick={() => isLegal && setSelectedPlayId(card.id)}
                >
                  <strong>{formatRank(card.rank)}</strong>
                  <span>{suitSymbol(card.suit)}</span>
                  {isNew && <em className="ch-hand-new">NEW</em>}
                  {qos && <em className="ch-hand-tag">13</em>}
                </button>
              );
            })}
          </div>
        </section>
      )}

      {/* HAND SUMMARY / GAME OVER */}
      {(state.phase === 'hand_summary' || state.phase === 'game_over') && (
        <section className="phone-card centered">
          <span className="intro-kicker">
            {state.phase === 'game_over' ? 'MATCH COMPLETE' : `HAND ${state.hand_number} COMPLETE`}
          </span>
          <h2>
            {state.last_moon_shooter
              ? `🌙 ${state.last_moon_shooter} Shot the Moon!`
              : `Your Total: ${myPublic?.total_score ?? 0} pts`}
          </h2>
          <p className="muted">Check the TV for full standings—lowest score wins!</p>
        </section>
      )}
    </>
  );
}
