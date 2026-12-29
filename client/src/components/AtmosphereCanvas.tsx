import { useEffect, useRef } from 'react';
import type { Phase } from '../types';

interface AtmosphereCanvasProps {
  phase: Phase;
  redacted: boolean;
  urgentVote: boolean;
}

interface Mote {
  x: number;
  y: number;
  vx: number;
  vy: number;
  r: number;
  alpha: number;
}

export function AtmosphereCanvas({ phase, redacted, urgentVote }: AtmosphereCanvasProps) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const stateRef = useRef({ phase, redacted, urgentVote });
  stateRef.current = { phase, redacted, urgentVote };

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const reducedMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    let raf = 0;
    let width = 0;
    let height = 0;
    const motes: Mote[] = [];

    const resize = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      width = window.innerWidth;
      height = window.innerHeight;
      canvas.width = Math.floor(width * dpr);
      canvas.height = Math.floor(height * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    };
    resize();
    window.addEventListener('resize', resize);

    for (let i = 0; i < 42; i++) {
      motes.push({
        x: Math.random() * width,
        y: Math.random() * height,
        vx: (Math.random() - 0.5) * 0.24,
        vy: -0.12 - Math.random() * 0.28,
        r: 1 + Math.random() * 2.1,
        alpha: 0.16 + Math.random() * 0.45,
      });
    }

    let t = 0;
    const draw = () => {
      t += reducedMotion ? 0.002 : 0.012;
      const { phase: ph, redacted: red, urgentVote: urg } = stateRef.current;
      ctx.clearRect(0, 0, width, height);

      const isBurn = ph === 'vote' || ph === 'tie_break' || ph === 'mole_guess';
      const isDebate = ph === 'debate' || red;

      // Espionage palette interpolation: Emerald Briefing -> Tungsten Amber -> Crimson Alert
      let r = 16, g = 185, b = 129;
      if (isBurn) {
        r = 239; g = 68; b = 68;
      } else if (isDebate) {
        r = 245; g = 158; b = 11;
      }

      const speed = urg ? 5.2 : isBurn ? 2.4 : 1.0;
      const pulse = (isBurn ? 0.16 : 0.11) + (urg ? 0.08 : 0.03) * Math.sin(t * speed);

      const cx = width * 0.5;
      const cy = height * 0.48;
      const maxR = Math.max(width, height) * 0.56;

      // Ambient briefing-table radial glow
      const grad = ctx.createRadialGradient(cx, cy, 30, cx, cy, maxR);
      grad.addColorStop(0, `rgba(${r}, ${g}, ${b}, ${pulse})`);
      grad.addColorStop(0.5, `rgba(${r}, ${g}, ${b}, ${pulse * 0.24})`);
      grad.addColorStop(1, 'rgba(6, 10, 14, 0)');
      ctx.fillStyle = grad;
      ctx.fillRect(0, 0, width, height);

      // Subtle espionage radar sweep rings behind the Cover Grid
      const radarR = Math.min(width, height) * 0.41;
      ctx.save();
      ctx.strokeStyle = `rgba(${r}, ${g}, ${b}, ${isBurn ? 0.12 : 0.08})`;
      ctx.lineWidth = 1;
      for (const mult of [0.55, 0.82, 1.05]) {
        ctx.beginPath();
        ctx.arc(cx, cy, radarR * mult, 0, Math.PI * 2);
        ctx.stroke();
      }
      if (!reducedMotion) {
        const sweep = (t * (isBurn ? 1.2 : 0.45)) % (Math.PI * 2);
        ctx.beginPath();
        ctx.moveTo(cx, cy);
        ctx.arc(cx, cy, radarR * 1.05, sweep - 0.35, sweep);
        ctx.closePath();
        const sweepGrad = ctx.createRadialGradient(cx, cy, 10, cx, cy, radarR * 1.05);
        sweepGrad.addColorStop(0, `rgba(${r}, ${g}, ${b}, 0.01)`);
        sweepGrad.addColorStop(1, `rgba(${r}, ${g}, ${b}, ${isBurn ? 0.12 : 0.07})`);
        ctx.fillStyle = sweepGrad;
        ctx.fill();
      }
      ctx.restore();

      // Warm tungsten dust motes
      for (const m of motes) {
        if (!reducedMotion) {
          m.x += m.vx;
          m.y += m.vy * (urg ? 1.8 : 1);
          if (m.y < -10) {
            m.y = height + 10;
            m.x = Math.random() * width;
          }
          if (m.x < -10) m.x = width + 10;
          if (m.x > width + 10) m.x = -10;
        }
        ctx.fillStyle = isBurn
          ? `rgba(251, 146, 60, ${m.alpha})`
          : `rgba(251, 191, 36, ${m.alpha * 0.75})`;
        ctx.beginPath();
        ctx.arc(m.x, m.y, m.r, 0, Math.PI * 2);
        ctx.fill();
      }

      if (!reducedMotion) {
        raf = window.requestAnimationFrame(draw);
      }
    };

    raf = window.requestAnimationFrame(draw);
    return () => {
      window.cancelAnimationFrame(raf);
      window.removeEventListener('resize', resize);
    };
  }, []);

  const isAlert = phase === 'vote' || phase === 'tie_break' || phase === 'mole_guess';

  return (
    <div
      className={`atmosphere-layer ${isAlert ? 'alert-active' : ''} ${urgentVote ? 'urgent-pulse' : ''}`}
      aria-hidden="true"
    >
      <img className="atmosphere-backdrop" src="/art/backdrop.jpg" alt="" />
      <canvas ref={canvasRef} className="atmosphere-canvas" />
      <div className="atmosphere-vignette" />
    </div>
  );
}
