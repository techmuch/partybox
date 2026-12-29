import { avatarAccent, avatarSrc, type ClueEntry, type Phase, type PlayerPublicView } from '../types';

interface SeatStripProps {
  players: PlayerPublicView[];
  phase: Phase;
  targetScore: number;
  clues?: ClueEntry[];
  votes?: Record<string, string>;
  voteTallies?: Record<string, number>;
  scoreDeltas?: Record<string, number>;
  molePlayerId?: string;
}

export function SeatStrip({
  players,
  phase,
  targetScore,
  clues = [],
  votes = {},
  voteTallies = {},
  scoreDeltas = {},
  molePlayerId,
}: SeatStripProps) {
  const clueByPlayer = new Map<string, string>();
  for (const c of clues) {
    if (c.word) clueByPlayer.set(c.player_id, c.word);
  }

  const nameById = new Map(players.map((p) => [p.id, p.name]));
  const isReveal = phase === 'round_summary' || phase === 'game_over';
  const showLiveVotes =
    phase === 'vote' || phase === 'tie_break' || phase === 'mole_guess' || isReveal;

  // Group voters pointing at each suspect so every player card visibly shows
  // live incoming accusation badges as players move votes around!
  const votersFor = new Map<string, PlayerPublicView[]>();
  if (showLiveVotes) {
    for (const [voterId, suspectId] of Object.entries(votes)) {
      const voter = players.find((p) => p.id === voterId);
      if (!voter) continue;
      const list = votersFor.get(suspectId) ?? [];
      list.push(voter);
      votersFor.set(suspectId, list);
    }
  }

  return (
    <div className="seat-strip" role="list" aria-label="Operatives clockwise order">
      {players.map((p) => {
        const accent = avatarAccent(p.avatar);
        const clueWord = clueByPlayer.get(p.id);
        const tally = voteTallies[p.id] ?? 0;
        const incoming = votersFor.get(p.id) ?? [];
        const myLiveTarget = votes[p.id] ? nameById.get(votes[p.id]) : undefined;
        const delta = scoreDeltas[p.id] ?? 0;
        const isMoleRevealed = (isReveal || phase === 'mole_guess') && (p.role_reveal === 'mole' || p.id === molePlayerId);

        const cardClasses = [
          'seat-card',
          p.is_speaker ? 'is-speaker' : '',
          p.is_tied ? 'is-tied' : '',
          p.is_accused ? 'is-accused' : '',
          isMoleRevealed ? 'is-mole-revealed' : '',
          !p.connected ? 'is-offline' : '',
        ]
          .filter(Boolean)
          .join(' ');

        return (
          <article
            key={p.id}
            role="listitem"
            className={cardClasses}
            style={{ '--seat-accent': accent } as React.CSSProperties}
          >
            <div className="seat-top-row">
              <span className="seat-index">#{p.seat + 1}</span>
              {p.is_lead && <span className="seat-pill lead">CELL LEAD</span>}
              {p.is_speaker && <span className="seat-pill speaker">SPEAKING</span>}
              {!p.connected && <span className="seat-pill offline">OFFLINE</span>}
            </div>

            <div className="seat-identity">
              <div className="seat-avatar-wrap">
                <img className="seat-avatar" src={avatarSrc(p.avatar)} alt={p.name} />
                {phase === 'role_reveal' && p.ready_role && (
                  <span className="seat-ready-check" title="Dossier confirmed">✓</span>
                )}
                {phase === 'clue_turn' && p.has_spoken && !p.is_speaker && (
                  <span className="seat-ready-check spoken" title="Signal spoken">✓</span>
                )}
                {phase === 'debate' && p.ready_vote && (
                  <span className="seat-ready-check" title="Ready to vote">✓</span>
                )}
              </div>

              <div className="seat-meta">
                <div className="seat-name">{p.name}</div>
                <div className="seat-pips" aria-label={`Score ${p.score} of ${targetScore}`}>
                  {Array.from({ length: targetScore }, (_, idx) => (
                    <span
                      key={idx}
                      className={`score-pip ${idx < p.score ? 'filled' : ''}`}
                    />
                  ))}
                  <span className="score-num">{p.score}</span>
                  {isReveal && delta > 0 && (
                    <span className="score-delta">+{delta}</span>
                  )}
                </div>
              </div>
            </div>

            {/* Optional typed clue chip (shown when typed clue mode is enabled) */}
            {clueWord && (
              <div className="seat-clue-chip">“{clueWord}”</div>
            )}

            {/* Live vote beam summary: who this player is currently accusing + incoming votes */}
            {showLiveVotes && (
              <div className="seat-vote-box">
                {myLiveTarget ? (
                  <div className="seat-voting-for">
                    <span className="vote-arrow">▸</span> {myLiveTarget}
                  </div>
                ) : phase === 'vote' ? (
                  <div className="seat-voting-for undecided">Choosing…</div>
                ) : null}

                {tally > 0 && (
                  <div className="seat-incoming-votes">
                    <span className="tally-pill">{tally} {tally === 1 ? 'VOTE' : 'VOTES'}</span>
                    <div className="voter-chips">
                      {incoming.map((v) => (
                        <img
                          key={v.id}
                          src={avatarSrc(v.avatar)}
                          alt={v.name}
                          title={`Accused by ${v.name}`}
                          className="voter-mini-avatar"
                        />
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )}

            {isReveal && (
              <div className={`seat-role-stamp ${isMoleRevealed ? 'mole' : 'operative'}`}>
                {isMoleRevealed ? 'THE MOLE' : 'OPERATIVE'}
              </div>
            )}
          </article>
        );
      })}
    </div>
  );
}
