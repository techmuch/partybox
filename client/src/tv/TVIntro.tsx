import { useEffect } from 'react';
import type { GameView } from '../types';

interface TVIntroProps {
  state: GameView;
  onAdvance: () => void;
  onSkip: () => void;
}

export function TVIntro({ state, onAdvance, onSkip }: TVIntroProps) {
  const n = state.players.length;
  const operatives = Math.max(1, n - 1);
  const stage = state.intro_stage;
  const total = state.intro_total_stages || 4;

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === ' ' || e.key === 'Enter' || e.key === 'ArrowRight') {
        e.preventDefault();
        onAdvance();
      } else if (e.key === 'Escape') {
        e.preventDefault();
        onSkip();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onAdvance, onSkip]);

  return (
    <div className="intro-stage">
      <div className="intro-card">
        <div className="intro-top">
          <span className="intro-kicker">MISSION BRIEFING // STAGE {stage + 1} OF {total}</span>
          <div className="intro-dots" aria-hidden="true">
            {Array.from({ length: total }, (_, i) => (
              <span key={i} className={`intro-dot ${i === stage ? 'active' : i < stage ? 'done' : ''}`} />
            ))}
          </div>
        </div>

        {stage === 0 && (
          <div className="intro-body">
            <h1 className="intro-title">TONIGHT&apos;S CELL: {n} AGENTS</h1>
            <p className="intro-lead">
              Every round, <strong>{operatives} Operatives</strong> share one secret Target word on the 4×4 Cover Grid—while <strong>1 Mole</strong> walks in completely blind.
            </p>
            <div className="intro-role-grid">
              <div className="intro-role-box operative">
                <img src="/art/role-operative.svg" alt="Operative insignia" />
                <h3>{operatives} OPERATIVES</h3>
                <p>Prove you know the Target without giving it away, then burn the Mole.</p>
              </div>
              <div className="intro-role-box mole">
                <img src="/art/role-mole.svg" alt="Mole insignia" />
                <h3>1 MOLE</h3>
                <p>Blend in with a convincing clue, dodge the burn vote, or decode the Target if caught.</p>
              </div>
            </div>
          </div>
        )}

        {stage === 1 && (
          <div className="intro-body">
            <h1 className="intro-title">ONE WORD. ZERO GIVEAWAYS.</h1>
            <p className="intro-lead">
              Starting with the <strong>Cell Lead</strong> and moving clockwise, each player says <strong>exactly ONE word out loud</strong> relating to the secret Target.
            </p>
            <div className="intro-trio">
              <div className="intro-callout danger">
                <h4>TOO OBVIOUS</h4>
                <p>If your clue narrows the grid down to 1 word, the Mole steals the round even if caught.</p>
              </div>
              <div className="intro-callout good">
                <h4>GOLDILOCKS SIGNAL</h4>
                <p>Aim for a clever lateral clue that clicks for insiders while staying hazy to an outsider.</p>
              </div>
              <div className="intro-callout warn">
                <h4>TOO VAGUE</h4>
                <p>Sound too generic and your own cell will burn you—handing the Mole +2 points.</p>
              </div>
            </div>
          </div>
        )}

        {stage === 2 && (
          <div className="intro-body">
            <h1 className="intro-title">
              {state.options.vote_mode === 'live' ? 'LIVE COUNTDOWN BURN VOTE' : 'SIMULTANEOUS BURN VOTE'}
            </h1>
            <p className="intro-lead">
              {state.options.vote_mode === 'live'
                ? `Debate aloud, then watch votes fly LIVE on the TV during the ${state.options.vote_timer_sec}-second countdown! Move your vote freely until 0s locks it in.`
                : 'Debate aloud, then lock in your secret accusation simultaneously on your phone.'}
            </p>
            <div className="intro-rules-strip">
              <div className="intro-rule-chip">
                <strong>CELL LEAD TIE-BREAKER</strong>
                <span>If the top suspects tie at the buzzer, the Cell Lead (first speaker) chooses who gets burned.</span>
              </div>
              {n === 3 && (
                <div className="intro-rule-chip special">
                  <strong>3-PLAYER RULE: DOUBLE DECODE</strong>
                  <span>With only 3 agents, a caught Mole gets <strong>2 guesses</strong> at the Target instead of 1.</span>
                </div>
              )}
              {n >= 7 && state.options.strict_blackout_7_8p && (
                <div className="intro-rule-chip special">
                  <strong>{n}-PLAYER RULE: GRID BLACKOUT</strong>
                  <span>The instant the final Signal is spoken, all 16 words flip <strong>REDACTED</strong>—a caught Mole must decode from memory!</span>
                </div>
              )}
            </div>
          </div>
        )}

        {stage >= 3 && (
          <div className="intro-body">
            <h1 className="intro-title">FIRST TO {state.options.target_score} POINTS WINS</h1>
            <p className="intro-lead">
              Every round awards points immediately based on how the operation ends:
            </p>
            <div className="intro-score-grid">
              <div className="intro-score-card mole-big">
                <div className="intro-pts">+1 / +2</div>
                <h4>MOLE ESCAPES UNDETECTED</h4>
                <p>Wrong burn gives the Mole +1 pt AND a Final Decode shot for +1 more (max +2!). Mole voters still earn +1.</p>
              </div>
              <div className="intro-score-card mole-steal">
                <div className="intro-pts">+1</div>
                <h4>CAUGHT — TARGET DECODED</h4>
                <p>Mole is caught, but names the secret Target word for +1 point (Operatives who voted for the Mole also earn +1).</p>
              </div>
              <div className="intro-score-card op-win">
                <div className="intro-pts">+2 EACH</div>
                <h4>MOLE CONTAINED</h4>
                <p>Mole is caught and misses the Target. Every Operative scores +2 points.</p>
              </div>
            </div>
          </div>
        )}

        <div className="intro-actions">
          <button type="button" className="btn-ghost" onClick={onSkip}>
            Skip Briefing (Esc)
          </button>
          <button type="button" className="btn-primary btn-lg" onClick={onAdvance}>
            {stage + 1 >= total ? 'Begin Round 1 ▸' : 'Next Slide (Space) ▸'}
          </button>
        </div>
      </div>
    </div>
  );
}
