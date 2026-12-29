import React from 'react';
import type { SpectrumBetSide, SpectrumPlayerView } from '../../types';

interface SpectrumDialSVGProps {
  /** Current live needle position 0..100 (0 = full left, 50 = center, 100 = full right) */
  dialPos: number;
  /** Secret target position 0..100 — ONLY passed when revealed or on Broadcaster's private hold-peek */
  targetPos?: number;
  /** Whether the metallic privacy shutter is open to reveal the target wedges */
  shutterOpen: boolean;
  leftPole: string;
  rightPole: string;
  /** Optional teammate ghost needle picks map { playerId: pos } */
  livePicks?: Record<string, number>;
  players?: SpectrumPlayerView[];
  /** Optional rival Left/Right bet indicator */
  rivalBet?: SpectrumBetSide;
  /** Compact mode for mobile phone screens */
  compact?: boolean;
  /** Highlight score badge inside pivot on reveal */
  pointsBadge?: number | null;
}

const CX = 300;
const CY = 280;
const R_OUTER = 228;
const R_INNER = 52;

/** Convert 0..100 spectrum position to polar radians (0=PI left, 50=PI/2 top, 100=0 right) */
function posToRad(pos: number): number {
  const clamped = Math.max(0, Math.min(100, pos));
  return Math.PI * (1 - clamped / 100);
}

/** Convert 0..100 spectrum position to SVG rotation degrees around vertical (-90..+90) */
function posToDeg(pos: number): number {
  const clamped = Math.max(0, Math.min(100, pos));
  return (clamped - 50) * 1.8;
}

function polarXY(r: number, pos: number): [number, number] {
  const rad = posToRad(pos);
  return [CX + r * Math.cos(rad), CY - r * Math.sin(rad)];
}

function wedgePath(fromPos: number, toPos: number, rOuter: number, rInner = R_INNER): string {
  const a = Math.max(0, Math.min(100, fromPos));
  const b = Math.max(0, Math.min(100, toPos));
  if (b <= a + 0.05) return '';
  const [x1, y1] = polarXY(rOuter, a);
  const [x2, y2] = polarXY(rOuter, b);
  const [x3, y3] = polarXY(rInner, b);
  const [x4, y4] = polarXY(rInner, a);
  const largeArc = b - a > 50 ? 1 : 0;
  return [
    `M ${x1.toFixed(2)} ${y1.toFixed(2)}`,
    `A ${rOuter} ${rOuter} 0 ${largeArc} 1 ${x2.toFixed(2)} ${y2.toFixed(2)}`,
    `L ${x3.toFixed(2)} ${y3.toFixed(2)}`,
    `A ${rInner} ${rInner} 0 ${largeArc} 0 ${x4.toFixed(2)} ${y4.toFixed(2)}`,
    'Z',
  ].join(' ');
}

export const SpectrumDialSVG: React.FC<SpectrumDialSVGProps> = ({
  dialPos,
  targetPos,
  shutterOpen,
  leftPole,
  rightPole,
  livePicks,
  players,
  rivalBet,
  compact = false,
  pointsBadge = null,
}) => {
  const showTarget = shutterOpen && typeof targetPos === 'number';
  const needleAngle = posToDeg(dialPos);

  const playerNameMap = React.useMemo(() => {
    const m: Record<string, string> = {};
    for (const p of players ?? []) {
      m[p.id] = p.name;
    }
    return m;
  }, [players]);

  const ticks = React.useMemo(() => {
    const arr: number[] = [];
    for (let p = 0; p <= 100; p += 5) {
      arr.push(p);
    }
    return arr;
  }, []);

  const targetZones = React.useMemo(() => {
    if (typeof targetPos !== 'number') return null;
    const t = targetPos;
    return {
      outer2: wedgePath(t - 12.5, t + 12.5, R_OUTER - 8),
      inner3: wedgePath(t - 7.5, t + 7.5, R_OUTER - 8),
      bull4: wedgePath(t - 2.5, t + 2.5, R_OUTER - 8),
      labels: [
        { pos: t - 10, txt: '2', fill: '#ccfbf1' },
        { pos: t - 5, txt: '3', fill: '#451a03' },
        { pos: t, txt: '4', fill: '#422006' },
        { pos: t + 5, txt: '3', fill: '#451a03' },
        { pos: t + 10, txt: '2', fill: '#ccfbf1' },
      ].filter((z) => z.pos >= 2 && z.pos <= 98),
    };
  }, [targetPos]);

  return (
    <div className={`sp-dial-wrap ${compact ? 'compact' : ''}`}>
      <svg
        viewBox="0 0 600 326"
        className="sp-dial-svg"
        role="img"
        aria-label={`Spectrum dial between ${leftPole} and ${rightPole}`}
      >
        <defs>
          <radialGradient id="spDialFace" cx="50%" cy="92%" r="72%">
            <stop offset="0%" stopColor="#122736" />
            <stop offset="68%" stopColor="#09151f" />
            <stop offset="100%" stopColor="#050b11" />
          </radialGradient>
          <linearGradient id="spBrassRim" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stopColor="#fef08a" stopOpacity="0.8" />
            <stop offset="45%" stopColor="#f59e0b" stopOpacity="0.55" />
            <stop offset="100%" stopColor="#14b8a6" stopOpacity="0.65" />
          </linearGradient>
          <linearGradient id="spShutterMetal" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#1e293b" />
            <stop offset="50%" stopColor="#0f172a" />
            <stop offset="100%" stopColor="#090f19" />
          </linearGradient>
          <clipPath id="spDialClip">
            <path d={`M ${CX - (R_OUTER - 6)} ${CY} A ${R_OUTER - 6} ${R_OUTER - 6} 0 0 1 ${CX + (R_OUTER - 6)} ${CY} Z`} />
          </clipPath>
        </defs>

        {/* Outer Instrument Housing */}
        <path
          d={`M ${CX - R_OUTER - 12} ${CY + 8} A ${R_OUTER + 12} ${R_OUTER + 12} 0 0 1 ${CX + R_OUTER + 12} ${CY + 8} L ${CX + R_OUTER + 12} ${CY + 14} L ${CX - R_OUTER - 12} ${CY + 14} Z`}
          fill="#060c13"
          stroke="url(#spBrassRim)"
          strokeWidth="3"
        />

        {/* Dial Face Background */}
        <path
          d={`M ${CX - R_OUTER} ${CY} A ${R_OUTER} ${R_OUTER} 0 0 1 ${CX + R_OUTER} ${CY} Z`}
          fill="url(#spDialFace)"
          stroke="#1e293b"
          strokeWidth="2"
        />

        {/* Subtle Concentric Oscilloscope Rings */}
        <g fill="none" stroke="#14b8a6" strokeOpacity="0.14" strokeWidth="1.2">
          <path d={`M ${CX - 172} ${CY} A 172 172 0 0 1 ${CX + 172} ${CY}`} strokeDasharray="6 6" />
          <path d={`M ${CX - 118} ${CY} A 118 118 0 0 1 ${CX + 118} ${CY}`} strokeDasharray="3 7" />
        </g>

        {/* Clipped Interior: Target Zones + Animated Privacy Shutter */}
        <g clipPath="url(#spDialClip)">
          {/* Secret Target Wedges (rendered ONLY when shutterOpen & targetPos present) */}
          {showTarget && targetZones && (
            <g className="sp-target-group">
              <path d={targetZones.outer2} fill="#14b8a6" fillOpacity="0.72" />
              <path d={targetZones.inner3} fill="#f59e0b" fillOpacity="0.9" />
              <path d={targetZones.bull4} fill="#fde047" />
              {targetZones.labels.map((lbl, i) => {
                const [lx, ly] = polarXY(R_OUTER - 34, lbl.pos);
                return (
                  <text
                    key={i}
                    x={lx}
                    y={ly + 6}
                    fill={lbl.fill}
                    fontSize={lbl.txt === '4' ? 20 : 16}
                    fontWeight="900"
                    fontFamily="ui-monospace, monospace"
                    textAnchor="middle"
                  >
                    {lbl.txt}
                  </text>
                );
              })}
            </g>
          )}

          {/* Animated Left & Right Metallic Privacy Shutter Blades */}
          <g
            className={`sp-shutter-blade left ${shutterOpen ? 'open' : ''}`}
            style={{ transformOrigin: `${CX}px ${CY}px` }}
          >
            <path
              d={`M ${CX} ${CY} L ${CX - R_OUTER} ${CY} A ${R_OUTER} ${R_OUTER} 0 0 1 ${CX} ${CY - R_OUTER} Z`}
              fill="url(#spShutterMetal)"
              stroke="#334155"
              strokeWidth="2"
            />
            <path
              d={`M ${CX - 188} ${CY - 16} A 188 188 0 0 1 ${CX - 14} ${CY - 188}`}
              fill="none"
              stroke="#14b8a6"
              strokeOpacity="0.22"
              strokeWidth="2"
              strokeDasharray="10 8"
            />
          </g>
          <g
            className={`sp-shutter-blade right ${shutterOpen ? 'open' : ''}`}
            style={{ transformOrigin: `${CX}px ${CY}px` }}
          >
            <path
              d={`M ${CX} ${CY} L ${CX} ${CY - R_OUTER} A ${R_OUTER} ${R_OUTER} 0 0 1 ${CX + R_OUTER} ${CY} Z`}
              fill="url(#spShutterMetal)"
              stroke="#334155"
              strokeWidth="2"
            />
            <path
              d={`M ${CX + 14} ${CY - 188} A 188 188 0 0 1 ${CX + 188} ${CY - 16}`}
              fill="none"
              stroke="#f59e0b"
              strokeOpacity="0.22"
              strokeWidth="2"
              strokeDasharray="10 8"
            />
          </g>

          {!shutterOpen && (
            <text
              x={CX}
              y={CY - 122}
              fill="#64748b"
              fontSize="12"
              fontWeight="800"
              fontFamily="ui-monospace, monospace"
              letterSpacing="4"
              textAnchor="middle"
            >
              SHUTTER SEALED
            </text>
          )}
        </g>

        {/* Precision Perimeter Ticks */}
        <g>
          {ticks.map((p) => {
            const major = p % 25 === 0;
            const [x1, y1] = polarXY(R_OUTER - (major ? 16 : 9), p);
            const [x2, y2] = polarXY(R_OUTER - 2, p);
            return (
              <line
                key={p}
                x1={x1}
                y1={y1}
                x2={x2}
                y2={y2}
                stroke={major ? '#f8fafc' : '#94a3b8'}
                strokeOpacity={major ? 0.85 : 0.4}
                strokeWidth={major ? 2.4 : 1.3}
                strokeLinecap="round"
              />
            );
          })}
        </g>

        {/* Rival Team Left / Right Bet Arc Indicator */}
        {rivalBet === 'left' && (
          <path
            d={wedgePath(Math.max(0, dialPos - 26), Math.max(0, dialPos - 2), R_OUTER + 9, R_OUTER + 1)}
            fill="#38bdf8"
            opacity="0.92"
          />
        )}
        {rivalBet === 'right' && (
          <path
            d={wedgePath(Math.min(100, dialPos + 2), Math.min(100, dialPos + 26), R_OUTER + 9, R_OUTER + 1)}
            fill="#f59e0b"
            opacity="0.92"
          />
        )}

        {/* Live Teammate Ghost Pick Markers */}
        {livePicks &&
          Object.entries(livePicks).map(([pid, pos]) => {
            const [gx, gy] = polarXY(R_OUTER - 18, pos);
            const initials = (playerNameMap[pid] || '?').slice(0, 2).toUpperCase();
            return (
              <g key={pid} className="sp-ghost-pin">
                <circle cx={gx} cy={gy} r={compact ? 9 : 11} fill="#0f172a" stroke="#5eead4" strokeWidth="1.8" />
                <text
                  x={gx}
                  y={gy + 3.5}
                  fill="#ccfbf1"
                  fontSize={compact ? 8 : 9}
                  fontWeight="800"
                  fontFamily="ui-monospace, monospace"
                  textAnchor="middle"
                >
                  {initials}
                </text>
              </g>
            );
          })}

        {/* Primary Glowing Sweeping Needle */}
        <g
          className="sp-needle"
          style={{
            transform: `rotate(${needleAngle}deg)`,
            transformOrigin: `${CX}px ${CY}px`,
          }}
        >
          <line
            x1={CX}
            y1={CY}
            x2={CX}
            y2={CY - (R_OUTER + 4)}
            stroke="#fb7185"
            strokeWidth="10"
            strokeOpacity="0.28"
            strokeLinecap="round"
          />
          <polygon
            points={`${CX - 5.5},${CY} ${CX},${CY - (R_OUTER + 6)} ${CX + 5.5},${CY}`}
            fill="#f43f5e"
          />
          <polygon
            points={`${CX - 2},${CY} ${CX},${CY - (R_OUTER + 2)} ${CX + 2},${CY}`}
            fill="#fef08a"
          />
        </g>

        {/* Base Rail (drawn beneath the Brass Center Pivot Hub so +4 / dial readout stays crisp) */}
        <rect x={CX - R_OUTER - 16} y={CY + 6} width={(R_OUTER + 16) * 2} height="12" rx="6" fill="#0f172a" stroke="#334155" strokeWidth="1.5" />

        {/* Brass Center Pivot Hub */}
        <circle cx={CX} cy={CY} r={R_INNER - 16} fill="#0b131e" stroke="url(#spBrassRim)" strokeWidth="4" />
        <circle cx={CX} cy={CY} r={R_INNER - 28} fill={pointsBadge === 4 ? '#f59e0b' : '#132230'} />
        {pointsBadge !== null ? (
          <text
            x={CX}
            y={CY + 7}
            fill={pointsBadge === 4 ? '#1e1b05' : '#f8fafc'}
            fontSize="20"
            fontWeight="900"
            fontFamily="ui-monospace, monospace"
            textAnchor="middle"
          >
            +{pointsBadge}
          </text>
        ) : (
          <text
            x={CX}
            y={CY + 5}
            fill="#94a3b8"
            fontSize="13"
            fontWeight="800"
            fontFamily="ui-monospace, monospace"
            textAnchor="middle"
          >
            {Math.round(dialPos)}
          </text>
        )}
      </svg>

      {/* Left & Right Spectrum Pole Plates */}
      <div className="sp-poles-bar">
        <div className="sp-pole-card left">
          <span className="sp-pole-arrow">◀ LEFT</span>
          <span className="sp-pole-text">{leftPole}</span>
        </div>
        <div className="sp-pole-card right">
          <span className="sp-pole-arrow">RIGHT ▶</span>
          <span className="sp-pole-text">{rightPole}</span>
        </div>
      </div>
    </div>
  );
};
