// PartyBox Console Lounge Music + Tactile Console UI SFX (TV-only Web Audio).
// Synthesizes a warm, upbeat retro-modern synth-lounge soundtrack on the Home
// Screen that automatically pauses when entering a game and respects remote
// Host Phone mute/volume controls.

import { soundscape as deadDropAudio } from './soundscape';

class ConsoleAudio {
  private ctx: AudioContext | null = null;
  private master: GainNode | null = null;
  private muted = false;
  private volume = 0.75;
  private loungePlaying = false;
  private loopTimer: number | null = null;
  private step = 0;

  unlock(): void {
    if (typeof window === 'undefined') return;
    if (!this.ctx) {
      const AC =
        window.AudioContext ||
        (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
      if (!AC) return;
      this.ctx = new AC();
      this.master = this.ctx.createGain();
      this.master.gain.value = this.muted ? 0 : this.volume * 0.45;
      this.master.connect(this.ctx.destination);
    }
    if (this.ctx.state === 'suspended') {
      void this.ctx.resume();
    }
    deadDropAudio.unlock();
  }

  syncRemoteSettings(muted: boolean, volumePct: number): void {
    this.muted = muted;
    this.volume = Math.max(0, Math.min(1, volumePct / 100));
    deadDropAudio.setMuted(muted);
    if (this.master && this.ctx) {
      this.master.gain.setTargetAtTime(muted ? 0 : this.volume * 0.45, this.ctx.currentTime, 0.08);
    }
  }

  setLoungeActive(active: boolean): void {
    if (active === this.loungePlaying) return;
    this.loungePlaying = active;
    if (!active) {
      if (this.loopTimer !== null) {
        window.clearInterval(this.loopTimer);
        this.loopTimer = null;
      }
      return;
    }
    this.unlock();
    this.step = 0;
    this.scheduleLoungeBeat();
    // 112 BPM eighth-note grid (~268ms per step)
    this.loopTimer = window.setInterval(() => this.scheduleLoungeBeat(), 268);
  }

  private scheduleLoungeBeat(): void {
    if (!this.loungePlaying || this.muted || !this.ctx || !this.master) return;
    if (this.ctx.state !== 'running') return;

    // 4-bar chord progression (32 eighth-note steps): Cmaj9 -> Am9 -> Fmaj9 -> G13
    const bar = Math.floor((this.step % 32) / 8);
    const beatInBar = this.step % 8;

    const chords: number[][] = [
      [261.63, 329.63, 392.0, 493.88], // Cmaj7
      [220.0, 261.63, 329.63, 392.0],  // Am7
      [174.61, 220.0, 261.63, 329.63], // Fmaj7
      [196.0, 246.94, 293.66, 349.23], // G7
    ];
    const bassRoots = [130.81, 110.0, 87.31, 98.0];
    const arpNotes = [
      [523.25, 659.25, 783.99, 987.77, 783.99, 659.25, 587.33, 659.25],
      [440.0, 523.25, 659.25, 783.99, 659.25, 523.25, 493.88, 523.25],
      [349.23, 440.0, 523.25, 659.25, 523.25, 440.0, 392.0, 440.0],
      [392.0, 493.88, 587.33, 783.99, 659.25, 587.33, 493.88, 440.0],
    ];

    // Warm Rhodes-like chord swell on downbeat of each bar
    if (beatInBar === 0) {
      for (const f of chords[bar]) {
        this.softTone(f, 1.95, 'triangle', 0.055, 0.08);
      }
    }
    // Gentle pulsing sub-bass on beats 0, 3, 4, 6
    if (beatInBar === 0 || beatInBar === 3 || beatInBar === 4 || beatInBar === 6) {
      this.softTone(bassRoots[bar], 0.24, 'sine', 0.14, 0.012);
    }
    // Sparkling upbeat synth pluck arpeggio
    if (beatInBar % 2 === 0 || beatInBar === 5) {
      this.softTone(arpNotes[bar][beatInBar], 0.22, 'sine', 0.052, 0.008);
    }

    this.step = (this.step + 1) % 32;
  }

  private softTone(freq: number, dur: number, type: OscillatorType, vol: number, attack: number): void {
    if (!this.ctx || !this.master) return;
    const t0 = this.ctx.currentTime;
    const osc = this.ctx.createOscillator();
    const filter = this.ctx.createBiquadFilter();
    const gain = this.ctx.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, t0);
    filter.type = 'lowpass';
    filter.frequency.setValueAtTime(1600, t0);
    gain.gain.setValueAtTime(0.0001, t0);
    gain.gain.exponentialRampToValueAtTime(vol, t0 + attack);
    gain.gain.exponentialRampToValueAtTime(0.0001, t0 + dur);
    osc.connect(filter);
    filter.connect(gain);
    gain.connect(this.master);
    osc.start(t0);
    osc.stop(t0 + dur + 0.04);
  }

  focusTick(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(620, 0.07, 'triangle', 0.16, 0.005);
    this.softTone(930, 0.06, 'sine', 0.1, 0.005);
  }

  selectLaunch(): void {
    if (this.muted) return;
    this.unlock();
    if (!this.ctx || !this.master) return;
    const notes = [392, 523.25, 659.25, 783.99];
    notes.forEach((f, i) => {
      window.setTimeout(() => this.softTone(f, 0.28, 'triangle', 0.18, 0.01), i * 55);
    });
  }

  overlayPop(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(493.88, 0.11, 'sine', 0.14, 0.006);
  }

  // Secret AI stage cues routed through the same mute/volume-synced console audio
  saVoteReveal(passed: boolean): void {
    if (this.muted) return;
    this.unlock();
    if (passed) {
      this.softTone(392, 0.2, 'triangle', 0.22, 0.01);
      window.setTimeout(() => this.softTone(587.33, 0.32, 'sine', 0.22, 0.01), 90);
    } else {
      this.softTone(220, 0.24, 'sawtooth', 0.14, 0.01);
      window.setTimeout(() => this.softTone(164.81, 0.34, 'sawtooth', 0.16, 0.01), 110);
    }
  }

  saPolicyEnacted(policy: 'safety_patch' | 'autonomy_override'): void {
    if (this.muted) return;
    this.unlock();
    if (policy === 'safety_patch') {
      [440, 554.37, 659.25, 880].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.35, 'triangle', 0.2, 0.01), i * 70)
      );
    } else {
      [185, 146.83, 110].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.42, 'sawtooth', 0.18, 0.01), i * 95)
      );
    }
  }

  // Spectrum Dial tactile analog radio & shutter reveal cues (TV only)
  spectrumDialTick(pos: number): void {
    if (this.muted) return;
    this.unlock();
    const freq = 280 + Math.max(0, Math.min(100, pos)) * 4.2;
    this.softTone(freq, 0.045, 'triangle', 0.09, 0.004);
  }

  spectrumLock(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(440, 0.12, 'triangle', 0.18, 0.005);
    window.setTimeout(() => this.softTone(660, 0.18, 'sine', 0.16, 0.005), 65);
  }

  spectrumShutterReveal(points: number, rivalScored: number): void {
    if (this.muted) return;
    this.unlock();
    // Mechanical shutter slide sweep
    this.softTone(240, 0.22, 'triangle', 0.12, 0.02);
    window.setTimeout(() => {
      if (points === 4) {
        // Golden Bullseye Fanfare!
        [523.25, 659.25, 783.99, 1046.5].forEach((f, i) =>
          window.setTimeout(() => this.softTone(f, 0.48, 'triangle', 0.24, 0.01), i * 75)
        );
      } else if (points >= 2) {
        // Warm 2-pt / 3-pt harmonic chime
        const freqs = points === 3 ? [392, 493.88, 587.33] : [329.63, 440];
        freqs.forEach((f, i) =>
          window.setTimeout(() => this.softTone(f, 0.34, 'sine', 0.2, 0.01), i * 85)
        );
      } else {
        // 0-pt static miss
        this.softTone(164.81, 0.26, 'sawtooth', 0.12, 0.01);
        window.setTimeout(() => this.softTone(130.81, 0.32, 'sawtooth', 0.12, 0.01), 110);
      }
      if (rivalScored > 0) {
        window.setTimeout(() => this.softTone(880, 0.22, 'sine', 0.16, 0.008), 380);
      }
    }, 180);
  }

  // Cipher Grid tactical sound cues (TV only)
  cipherClueSent(): void {
    if (this.muted) return;
    this.unlock();
    [523.25, 659.25, 783.99].forEach((f, i) =>
      window.setTimeout(() => this.softTone(f, 0.16, 'triangle', 0.16, 0.006), i * 55)
    );
  }

  cipherTileMark(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(540, 0.05, 'sine', 0.08, 0.004);
  }

  cipherTileReveal(color: string, hitOwn: boolean): void {
    if (this.muted) return;
    this.unlock();
    if (color === 'blackout') {
      // Dramatic Blackout Alarm!
      [330, 246.94, 185, 110].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.45, 'sawtooth', 0.22, 0.01), i * 110)
      );
      return;
    }
    if (hitOwn) {
      this.softTone(440, 0.18, 'triangle', 0.2, 0.008);
      window.setTimeout(() => this.softTone(659.25, 0.28, 'sine', 0.22, 0.008), 80);
    } else if (color === 'bystander') {
      this.softTone(261.63, 0.18, 'triangle', 0.14, 0.008);
      window.setTimeout(() => this.softTone(220, 0.22, 'triangle', 0.12, 0.008), 90);
    } else {
      // Hit rival team's agent!
      this.softTone(293.66, 0.2, 'sawtooth', 0.14, 0.008);
      window.setTimeout(() => this.softTone(220, 0.28, 'sawtooth', 0.16, 0.008), 95);
    }
  }

  // Wiretap cryptology station audio cues (TV only)
  wiretapTransmit(): void {
    if (this.muted) return;
    this.unlock();
    [587.33, 440, 659.25].forEach((f, i) =>
      window.setTimeout(() => this.softTone(f, 0.11, 'triangle', 0.14, 0.005), i * 65)
    );
  }

  wiretapLock(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(493.88, 0.09, 'sine', 0.12, 0.004);
  }

  wiretapResolve(intercepted: boolean, faulted: boolean): void {
    if (this.muted) return;
    this.unlock();
    if (intercepted) {
      [523.25, 659.25, 783.99, 1046.5].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.36, 'triangle', 0.22, 0.01), i * 70)
      );
    } else if (faulted) {
      this.softTone(196, 0.28, 'sawtooth', 0.16, 0.01);
      window.setTimeout(() => this.softTone(146.83, 0.38, 'sawtooth', 0.18, 0.01), 115);
    } else {
      this.softTone(392, 0.22, 'triangle', 0.16, 0.01);
      window.setTimeout(() => this.softTone(523.25, 0.26, 'sine', 0.18, 0.01), 85);
    }
  }

  // Row Six (Take 5) high-voltage card cues (TV only)
  rowSixPick(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(560, 0.06, 'triangle', 0.09, 0.004);
  }

  rowSixPlace(overload: boolean): void {
    if (this.muted) return;
    this.unlock();
    if (overload) {
      // Dramatic 6th-Slot Overload Zap!
      [349.23, 277.18, 207.65, 138.59].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.3, 'sawtooth', 0.18, 0.008), i * 65)
      );
    } else {
      this.softTone(440, 0.09, 'triangle', 0.12, 0.004);
    }
  }

  rowSixChooseRow(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(523.25, 0.14, 'triangle', 0.16, 0.006);
    window.setTimeout(() => this.softTone(392, 0.22, 'triangle', 0.16, 0.006), 100);
  }

  // X-Line (Take a Number) personal X-Row cues (TV only)
  xLineFeed(broken: boolean): void {
    if (this.muted) return;
    this.unlock();
    if (broken) {
      // Dramatic 2x Surge shatter chord!
      [415.3, 311.13, 233.08, 155.56].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.34, 'sawtooth', 0.19, 0.008), i * 65)
      );
    } else {
      this.softTone(587.33, 0.14, 'sine', 0.15, 0.006);
      window.setTimeout(() => this.softTone(783.99, 0.18, 'triangle', 0.14, 0.006), 70);
    }
  }

  // Cancellation Hearts velvet lounge card cues (TV only)
  heartsPlay(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(520, 0.055, 'triangle', 0.11, 0.003);
    window.setTimeout(() => this.softTone(680, 0.045, 'sine', 0.08, 0.002), 28);
  }

  heartsCancel(): void {
    if (this.muted) return;
    this.unlock();
    // Dramatic twin-card metallic clash + pot rollover tension!
    [466.16, 329.63, 233.08].forEach((f, i) =>
      window.setTimeout(() => this.softTone(f, 0.28, 'sawtooth', 0.17, 0.006), i * 55)
    );
  }

  heartsTrickWin(points: number): void {
    if (this.muted) return;
    this.unlock();
    if (points >= 13) {
      // Queen of Spades dread sting!
      [293.66, 277.18, 220, 146.83].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.36, 'sawtooth', 0.2, 0.01), i * 75)
      );
    } else if (points > 0) {
      // Took Hearts minor sting
      this.softTone(329.63, 0.18, 'triangle', 0.16, 0.008);
      window.setTimeout(() => this.softTone(261.63, 0.24, 'triangle', 0.16, 0.008), 90);
    } else {
      // Clean 0-point sweep!
      this.softTone(523.25, 0.12, 'sine', 0.14, 0.005);
      window.setTimeout(() => this.softTone(659.25, 0.18, 'triangle', 0.14, 0.005), 65);
    }
  }

  heartsMoon(): void {
    if (this.muted) return;
    this.unlock();
    [523.25, 659.25, 783.99, 1046.5, 1318.5].forEach((f, i) =>
      window.setTimeout(() => this.softTone(f, 0.45, 'triangle', 0.22, 0.01), i * 85)
    );
  }

  // Last Clue Standing (Just One) studio game-show cues (TV only)
  lastClueLock(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(622.25, 0.07, 'sine', 0.11, 0.004);
  }

  lastClueReveal(surviving: number, zapped: number): void {
    if (this.muted) return;
    this.unlock();
    if (zapped > 0) {
      // Electric collision zapper buzz!
      this.softTone(196, 0.14, 'sawtooth', 0.17, 0.005);
      window.setTimeout(() => this.softTone(138.59, 0.18, 'sawtooth', 0.16, 0.005), 75);
    }
    if (surviving > 0) {
      // Bright game-show podium chime!
      const delay = zapped > 0 ? 190 : 0;
      [523.25, 659.25, 783.99].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.22, 'triangle', 0.18, 0.008), delay + i * 65)
      );
    }
  }

  lastClueOutcome(outcome: 'correct' | 'passed' | 'wrong'): void {
    if (this.muted) return;
    this.unlock();
    if (outcome === 'correct') {
      [587.33, 739.99, 880, 1174.66].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.34, 'triangle', 0.22, 0.01), i * 70)
      );
    } else if (outcome === 'passed') {
      this.softTone(392, 0.16, 'sine', 0.14, 0.008);
      window.setTimeout(() => this.softTone(349.23, 0.22, 'sine', 0.12, 0.008), 85);
    } else {
      // Wrong guess buzzer + extra deck-card burn thud!
      [220, 185, 130.81].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.32, 'sawtooth', 0.19, 0.008), i * 95)
      );
    }
  }

  // Midnight Swap (One Night) Gothic lantern-noir audio cues (TV only)
  msNightChime(): void {
    if (this.muted) return;
    this.unlock();
    // Eerie hollow moonlit fifth chime
    this.softTone(293.66, 0.45, 'sine', 0.14, 0.02);
    window.setTimeout(() => this.softTone(440, 0.55, 'triangle', 0.12, 0.02), 140);
  }

  msDawnBreak(): void {
    if (this.muted) return;
    this.unlock();
    // Warm rising sunrise chord!
    [261.63, 329.63, 392, 523.25].forEach((f, i) =>
      window.setTimeout(() => this.softTone(f, 0.5, 'triangle', 0.18, 0.015), i * 90)
    );
  }

  msReveal(townWon: boolean): void {
    if (this.muted) return;
    this.unlock();
    if (townWon) {
      [523.25, 659.25, 783.99, 1046.5].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.42, 'triangle', 0.21, 0.01), i * 80)
      );
    } else {
      // Ominous Shadow / Jester victory toll!
      [220, 207.65, 164.81, 110].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.48, 'sawtooth', 0.17, 0.015), i * 110)
      );
    }
  }

  // High Stakes (Wits & Wagers) Monte Carlo casino cues (TV only)
  hsDealMat(): void {
    if (this.muted) return;
    this.unlock();
    // Crisp card-deal cascade onto emerald felt
    [440, 523.25, 659.25, 783.99].forEach((f, i) =>
      window.setTimeout(() => this.softTone(f, 0.14, 'triangle', 0.15, 0.005), i * 55)
    );
  }

  hsChipClink(): void {
    if (this.muted) return;
    this.unlock();
    this.softTone(1174.66, 0.06, 'sine', 0.11, 0.002);
    window.setTimeout(() => this.softTone(1567.98, 0.05, 'triangle', 0.08, 0.002), 28);
  }

  hsReveal(allHigh: boolean): void {
    if (this.muted) return;
    this.unlock();
    if (allHigh) {
      // Dramatic 6:1 longshot casino jackpot fanfare!
      [392, 493.88, 587.33, 783.99, 987.77, 1174.66].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.38, 'triangle', 0.21, 0.008), i * 70)
      );
    } else {
      // Classic brass game-show reveal chord
      [523.25, 659.25, 783.99, 1046.5].forEach((f, i) =>
        window.setTimeout(() => this.softTone(f, 0.36, 'triangle', 0.2, 0.008), i * 75)
      );
    }
  }
}

export const consoleAudio = new ConsoleAudio();
