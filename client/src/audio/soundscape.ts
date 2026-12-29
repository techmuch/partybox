// TV-only procedural Web Audio espionage soundscape.
// Zero external audio files; phones stay silent so audio projects cleanly from the TV.

import type { Phase, RoundOutcome } from '../types';

class Soundscape {
  private ctx: AudioContext | null = null;
  private muted = false;
  private master: GainNode | null = null;
  private droneOsc: OscillatorNode | null = null;
  private droneFilter: BiquadFilterNode | null = null;
  private droneGain: GainNode | null = null;

  unlock(): void {
    if (typeof window === 'undefined') return;
    if (!this.ctx) {
      const AC =
        window.AudioContext ||
        (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
      if (!AC) return;
      this.ctx = new AC();
      this.master = this.ctx.createGain();
      this.master.gain.value = this.muted ? 0 : 0.44;
      this.master.connect(this.ctx.destination);
      this.startAmbientDrone();
    }
    if (this.ctx.state === 'suspended') {
      void this.ctx.resume();
    }
  }

  isMuted(): boolean {
    return this.muted;
  }

  setMuted(muted: boolean): void {
    this.muted = muted;
    if (this.master && this.ctx) {
      this.master.gain.setTargetAtTime(muted ? 0 : 0.44, this.ctx.currentTime, 0.05);
    }
  }

  setPhaseTension(phase: Phase, redacted: boolean): void {
    if (!this.droneOsc || !this.droneFilter || !this.droneGain || !this.ctx) return;
    const now = this.ctx.currentTime;
    const highAlert = phase === 'vote' || phase === 'tie_break' || phase === 'mole_guess';
    const medium = phase === 'debate' || redacted;
    const freq = highAlert ? 49 : medium ? 55 : 61.74;
    const cutoff = highAlert ? 220 : medium ? 165 : 125;
    const vol = highAlert ? 0.075 : medium ? 0.05 : 0.032;
    this.droneOsc.frequency.setTargetAtTime(freq, now, 0.6);
    this.droneFilter.frequency.setTargetAtTime(cutoff, now, 0.6);
    this.droneGain.gain.setTargetAtTime(vol, now, 0.6);
  }

  private startAmbientDrone(): void {
    if (!this.ctx || !this.master) return;
    const osc = this.ctx.createOscillator();
    const filter = this.ctx.createBiquadFilter();
    const gain = this.ctx.createGain();
    osc.type = 'sawtooth';
    osc.frequency.value = 61.74;
    filter.type = 'lowpass';
    filter.frequency.value = 125;
    gain.gain.value = 0.032;
    osc.connect(filter);
    filter.connect(gain);
    gain.connect(this.master);
    osc.start();
    this.droneOsc = osc;
    this.droneFilter = filter;
    this.droneGain = gain;
  }

  private tone(
    freq: number,
    duration: number,
    type: OscillatorType = 'sine',
    volume = 0.24,
    delay = 0,
    endFreq?: number
  ): void {
    if (this.muted) return;
    this.unlock();
    if (!this.ctx || !this.master) return;
    const t0 = this.ctx.currentTime + delay;
    const osc = this.ctx.createOscillator();
    const gain = this.ctx.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, t0);
    if (endFreq !== undefined) {
      osc.frequency.exponentialRampToValueAtTime(Math.max(24, endFreq), t0 + duration);
    }
    gain.gain.setValueAtTime(0.0001, t0);
    gain.gain.exponentialRampToValueAtTime(volume, t0 + 0.012);
    gain.gain.exponentialRampToValueAtTime(0.0001, t0 + duration);
    osc.connect(gain);
    gain.connect(this.master);
    osc.start(t0);
    osc.stop(t0 + duration + 0.025);
  }

  private noiseBurst(duration: number, cutoffHz: number, volume: number, delay = 0): void {
    if (this.muted) return;
    this.unlock();
    if (!this.ctx || !this.master) return;
    const t0 = this.ctx.currentTime + delay;
    const len = Math.max(1, Math.floor(this.ctx.sampleRate * duration));
    const buf = this.ctx.createBuffer(1, len, this.ctx.sampleRate);
    const data = buf.getChannelData(0);
    for (let i = 0; i < len; i++) {
      data[i] = (Math.random() * 2 - 1) * Math.exp(-i / (len * 0.35));
    }
    const src = this.ctx.createBufferSource();
    src.buffer = buf;
    const filter = this.ctx.createBiquadFilter();
    filter.type = 'lowpass';
    filter.frequency.setValueAtTime(cutoffHz, t0);
    const gain = this.ctx.createGain();
    gain.gain.setValueAtTime(volume, t0);
    gain.gain.exponentialRampToValueAtTime(0.0001, t0 + duration);
    src.connect(filter);
    filter.connect(gain);
    gain.connect(this.master);
    src.start(t0);
  }

  playerJoined(): void {
    this.tone(440, 0.12, 'triangle', 0.2, 0);
    this.tone(659.25, 0.18, 'triangle', 0.22, 0.07);
  }

  roundStarted(): void {
    this.tone(110, 0.25, 'sine', 0.32, 0, 58);
    this.tone(329.63, 0.22, 'triangle', 0.18, 0.08);
    this.tone(493.88, 0.3, 'triangle', 0.2, 0.16);
    this.tone(659.25, 0.42, 'sine', 0.22, 0.24);
  }

  clueSpoken(): void {
    this.tone(740, 0.07, 'triangle', 0.16, 0, 520);
    this.tone(987.77, 0.1, 'sine', 0.14, 0.04);
  }

  gridRedacted(): void {
    // Mechanical classified shutter slam for 7-8 player blackout!
    this.noiseBurst(0.28, 900, 0.36, 0);
    this.tone(130, 0.36, 'sawtooth', 0.3, 0, 44);
    this.tone(246.94, 0.25, 'square', 0.12, 0.09, 146.83);
  }

  voteStarted(): void {
    this.tone(587.33, 0.12, 'triangle', 0.22, 0);
    this.tone(880, 0.24, 'triangle', 0.24, 0.1);
  }

  voteSwitched(): void {
    // Crisp tactical beam re-lock sound when someone moves their live vote!
    this.tone(660, 0.055, 'sine', 0.14, 0, 990);
  }

  countdownTick(urgent: boolean): void {
    if (urgent) {
      // Double-beat heartbeat + sharp clock ping in final 5 seconds
      this.tone(95, 0.11, 'sine', 0.32, 0, 52);
      this.tone(88, 0.09, 'sine', 0.22, 0.14, 48);
      this.tone(1174.66, 0.06, 'triangle', 0.16, 0);
    } else {
      this.tone(784, 0.045, 'sine', 0.08, 0);
    }
  }

  voteTie(): void {
    this.tone(293.66, 0.22, 'sawtooth', 0.18, 0);
    this.tone(311.13, 0.28, 'sawtooth', 0.18, 0.12);
    this.tone(220, 0.45, 'triangle', 0.24, 0.22, 196);
  }

  moleCaught(): void {
    this.noiseBurst(0.18, 1400, 0.25, 0);
    this.tone(220, 0.18, 'sawtooth', 0.24, 0, 440);
    this.tone(440, 0.24, 'sawtooth', 0.24, 0.15, 659.25);
    this.tone(98, 0.42, 'sine', 0.34, 0.12, 48);
  }

  moleMiss(): void {
    this.tone(240, 0.18, 'sawtooth', 0.2, 0, 175);
    this.tone(165, 0.28, 'sawtooth', 0.2, 0.14, 115);
  }

  roundOutcome(outcome: RoundOutcome): void {
    if (outcome === 'operatives_contained') {
      const notes = [329.63, 440, 554.37, 659.25];
      notes.forEach((f, i) => this.tone(f, 0.42, 'triangle', 0.22, i * 0.085));
    } else if (outcome === 'mole_decoded_target' || outcome === 'mole_escaped_decoded') {
      // Clever vault-crack heist sweep
      this.tone(293.66, 0.2, 'triangle', 0.22, 0);
      this.tone(369.99, 0.22, 'triangle', 0.22, 0.09);
      this.tone(440, 0.26, 'sawtooth', 0.18, 0.18);
      this.tone(587.33, 0.5, 'sine', 0.26, 0.28);
    } else {
      // Mole escaped undetected (missed decode): sly minor spy cadence
      const notes = [329.63, 311.13, 293.66, 220];
      notes.forEach((f, i) => this.tone(f, 0.42, 'sawtooth', 0.18, i * 0.11, f * 0.94));
    }
  }

  gameOver(): void {
    const chord = [261.63, 329.63, 392, 523.25, 659.25, 783.99];
    chord.forEach((f, i) => this.tone(f, 0.72, 'triangle', 0.22, i * 0.09));
  }
}

export const soundscape = new Soundscape();
