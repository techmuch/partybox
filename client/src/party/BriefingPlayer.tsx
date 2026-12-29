import { useEffect, useMemo, useRef, useState } from 'react';
import type { BriefingChapter, GameMeta, PartyView } from '../types';

export function formatBriefingTime(sec: number): string {
  const safe = Math.max(0, Math.floor(Number.isFinite(sec) ? sec : 0));
  const m = Math.floor(safe / 60);
  const s = safe % 60;
  return `${m}:${String(s).padStart(2, '0')}`;
}

export function currentChapterFor(game: GameMeta | undefined, sec: number): BriefingChapter | null {
  const chapters = game?.briefing_chapters ?? [];
  if (chapters.length === 0) return null;
  let active = chapters[0];
  for (const ch of chapters) {
    if (sec + 0.4 >= ch.start_sec) {
      active = ch;
    } else {
      break;
    }
  }
  return active;
}

interface TVBriefingPlayerProps {
  party: PartyView;
  game: GameMeta;
  mode: 'intro' | 'overlay';
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

/**
 * TV-ONLY embedded video briefing player.
 * Plays the game's embedded MP4 on the TV screen while staying tightly
 * synchronized with remote playback commands sent from the Host's phone.
 */
export function TVBriefingPlayer({ party, game, mode, send }: TVBriefingPlayerProps) {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const lastSeqRef = useRef<number>(-1);
  const lastSyncMsRef = useRef<number>(0);

  const [localTime, setLocalTime] = useState(0);
  const [localDuration, setLocalDuration] = useState(game.briefing_duration_sec ?? 0);
  const [localPlaying, setLocalPlaying] = useState(true);
  const [autoplayMutedFallback, setAutoplayMutedFallback] = useState(false);
  const [ended, setEnded] = useState(false);

  const briefing = party.briefing;
  const videoSrc = game.briefing_video;

  // Apply TV volume / mute from shared PartyBox console audio settings.
  useEffect(() => {
    const v = videoRef.current;
    if (!v) return;
    v.volume = Math.max(0, Math.min(1, party.audio_volume / 100));
    if (party.audio_muted) {
      v.muted = true;
    } else if (!autoplayMutedFallback) {
      v.muted = false;
    }
  }, [party.audio_muted, party.audio_volume, autoplayMutedFallback]);

  // Apply authoritative remote playback commands (play/pause/seek/restart) from Phone or TV.
  useEffect(() => {
    const v = videoRef.current;
    if (!v || !briefing) return;

    const seqChanged = briefing.command_seq !== lastSeqRef.current;
    if (!seqChanged) return;
    lastSeqRef.current = briefing.command_seq;
    setEnded(false);

    const targetPos = Math.max(0, briefing.position_sec || 0);
    if (Math.abs(v.currentTime - targetPos) > 0.45) {
      try {
        v.currentTime = targetPos;
      } catch {
        // Video metadata may still be loading; onLoadedMetadata will sync position.
      }
      setLocalTime(targetPos);
    }

    if (briefing.playing) {
      v.muted = party.audio_muted;
      v.volume = Math.max(0, Math.min(1, party.audio_volume / 100));
      const p = v.play();
      if (p && typeof p.catch === 'function') {
        p.then(() => {
          setLocalPlaying(true);
          if (!party.audio_muted) setAutoplayMutedFallback(false);
        }).catch(() => {
          // Browser autoplay policy blocked unmuted playback before a TV click:
          // start muted immediately and offer a 1-click Unmute pill on TV.
          v.muted = true;
          setAutoplayMutedFallback(true);
          void v
            .play()
            .then(() => setLocalPlaying(true))
            .catch(() => setLocalPlaying(false));
        });
      }
    } else {
      v.pause();
      setLocalPlaying(false);
    }
  }, [briefing, party.audio_muted, party.audio_volume]);

  const handleLoadedMetadata = () => {
    const v = videoRef.current;
    if (!v) return;
    const dur = Number.isFinite(v.duration) && v.duration > 0 ? v.duration : (game.briefing_duration_sec ?? 0);
    setLocalDuration(dur);

    if (briefing) {
      const targetPos = Math.max(0, briefing.position_sec || 0);
      if (Math.abs(v.currentTime - targetPos) > 0.45) {
        v.currentTime = targetPos;
      }
      if (briefing.playing && v.paused) {
        v.muted = party.audio_muted;
        void v.play().catch(() => {
          v.muted = true;
          setAutoplayMutedFallback(true);
          void v.play().catch(() => {});
        });
      }
    }

    void send('party.briefing_control', {
      action: 'sync',
      duration_sec: dur,
      position_sec: v.currentTime,
      playing: !v.paused,
    });
  };

  const handleTimeUpdate = () => {
    const v = videoRef.current;
    if (!v) return;
    setLocalTime(v.currentTime);
    const now = Date.now();
    if (now - lastSyncMsRef.current >= 2000) {
      lastSyncMsRef.current = now;
      void send('party.briefing_control', {
        action: 'sync',
        position_sec: v.currentTime,
        duration_sec: Number.isFinite(v.duration) && v.duration > 0 ? v.duration : localDuration,
        playing: !v.paused,
      });
    }
  };

  const handleEnded = () => {
    setLocalPlaying(false);
    setEnded(true);
    if (mode === 'intro') {
      void send('host.skip_intro');
    } else {
      void send('party.briefing_control', {
        action: 'sync',
        position_sec: localDuration,
        playing: false,
      });
    }
  };

  const handleUnmuteClick = () => {
    const v = videoRef.current;
    if (!v) return;
    setAutoplayMutedFallback(false);
    v.muted = false;
    v.volume = Math.max(0, Math.min(1, party.audio_volume / 100));
    if (party.audio_muted) {
      void send('party.set_audio', { muted: false });
    }
    if (v.paused) {
      void v.play().catch(() => {});
    }
  };

  const activeChapter = currentChapterFor(game, localTime);
  const effectiveDuration = localDuration || briefing?.duration_sec || game.briefing_duration_sec || 1;
  const pct = Math.max(0, Math.min(100, (localTime / effectiveDuration) * 100));
  const hostName = party.players.find((p) => p.id === party.host_player_id)?.name;

  if (!videoSrc) return null;

  return (
    <div className={`tv-briefing-shell ${mode === 'overlay' ? 'is-overlay' : 'is-intro'}`}>
      <div className="tv-briefing-topbar">
        <div className="tv-briefing-title-group">
          <span className="tv-briefing-badge">🎬 OFFICIAL BRIEFING</span>
          <strong>{game.title}</strong>
          {activeChapter && <span className="tv-briefing-chapter">· {activeChapter.title}</span>}
        </div>
        <div className="tv-briefing-meta-right">
          <span className="tv-briefing-remote-hint">
            📱 Controlled by {hostName ? `${hostName}'s Phone` : 'Host Phone Remote'}
          </span>
          <span className="tv-briefing-clock">
            {formatBriefingTime(localTime)} / {formatBriefingTime(effectiveDuration)}
          </span>
        </div>
      </div>

      <div className="tv-briefing-viewport">
        <video
          ref={videoRef}
          src={videoSrc}
          className="tv-briefing-video"
          playsInline
          preload="auto"
          onLoadedMetadata={handleLoadedMetadata}
          onTimeUpdate={handleTimeUpdate}
          onPlay={() => setLocalPlaying(true)}
          onPause={() => setLocalPlaying(false)}
          onEnded={handleEnded}
        />

        {autoplayMutedFallback && (
          <button type="button" className="tv-briefing-unmute-pill" onClick={handleUnmuteClick}>
            🔇 Click TV Once to Enable Briefing Audio
          </button>
        )}

        {!localPlaying && !ended && (
          <div className="tv-briefing-paused-scrim">
            <div className="tv-briefing-paused-badge">⏸ BRIEFING PAUSED</div>
            <span>Resume from Host Phone Remote or click Play below</span>
          </div>
        )}

        {ended && mode === 'overlay' && (
          <div className="tv-briefing-paused-scrim">
            <div className="tv-briefing-paused-badge">✓ BRIEFING COMPLETE</div>
            <div className="tv-briefing-end-actions">
              <button
                type="button"
                className="btn-ghost btn-lg"
                onClick={() => void send('party.briefing_control', { action: 'restart' })}
              >
                ⏮ Replay Briefing
              </button>
              <button
                type="button"
                className="btn-primary btn-lg"
                onClick={() => void send('party.briefing_control', { action: 'close' })}
              >
                Close Briefing ▸
              </button>
            </div>
          </div>
        )}
      </div>

      {/* Subtle cinema progress bar + TV fallback controls */}
      <div className="tv-briefing-footer">
        <div
          className="tv-briefing-progress-track"
          onClick={(e) => {
            const rect = e.currentTarget.getBoundingClientRect();
            const frac = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
            void send('party.briefing_control', {
              action: 'seek',
              position_sec: frac * effectiveDuration,
            });
          }}
        >
          <div className="tv-briefing-progress-fill" style={{ width: `${pct}%` }} />
        </div>

        <div className="tv-briefing-controls-row">
          <div className="tv-briefing-transport">
            <button
              type="button"
              className="btn-hud"
              onClick={() => void send('party.briefing_control', { action: 'restart' })}
            >
              ⏮ Restart
            </button>
            <button
              type="button"
              className="btn-hud"
              onClick={() => void send('party.briefing_control', { action: 'seek_delta', delta_sec: -15 })}
            >
              ⏪ -15s
            </button>
            <button
              type="button"
              className="btn-primary"
              onClick={() => void send('party.briefing_control', { action: 'toggle' })}
            >
              {localPlaying ? '⏸ Pause' : '▶ Play'}
            </button>
            <button
              type="button"
              className="btn-hud"
              onClick={() => void send('party.briefing_control', { action: 'seek_delta', delta_sec: 15 })}
            >
              +15s ⏩
            </button>
          </div>

          {mode === 'intro' ? (
            <button
              type="button"
              className="btn-primary btn-lg"
              onClick={() => void send('host.skip_intro')}
            >
              {({
                secretai: 'Skip Briefing → Start Boot Sequence ▸',
                spectrum: 'Skip Briefing → Start Broadcast ▸',
                ciphergrid: 'Skip Briefing → Enter Grid ▸',
                wiretap: 'Skip Briefing → Open Frequencies ▸',
                rowsix: 'Skip Briefing → Charge Grid ▸',
                xline: 'Skip Briefing → Arm Vault ▸',
                cancelhearts: 'Skip Briefing → Deal Double Deck ▸',
                lastclue: 'Skip Briefing → Lights Up ▸',
                midnightswap: 'Skip Briefing → Strike Midnight ▸',
                highstakes: 'Skip Briefing → Deal Question 1 ▸',
              } as Record<string, string>)[game.id] ?? 'Skip Briefing → Start Operation ▸'}
            </button>
          ) : (
            <button
              type="button"
              className="btn-ghost"
              onClick={() => void send('party.briefing_control', { action: 'close' })}
            >
              ✕ Close Briefing
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

interface BriefingVideoOverlayProps {
  party: PartyView;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

/**
 * Full-screen TV overlay when the briefing video is launched on-demand
 * from PartyBox Home or a game Lobby.
 */
export function BriefingVideoOverlay({ party, send }: BriefingVideoOverlayProps) {
  if (party.tv_overlay !== 'briefing') return null;
  const targetID = party.briefing?.game_id || party.active_game_id || party.focused_game_id;
  const game = party.games.find((g) => g.id === targetID);
  if (!game?.briefing_video) return null;

  return (
    <div className="modal-backdrop briefing-modal-backdrop">
      <TVBriefingPlayer party={party} game={game} mode="overlay" send={send} />
    </div>
  );
}

interface PhoneBriefingRemoteProps {
  party: PartyView;
  mode: 'intro' | 'overlay';
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

/**
 * PHONE-ONLY remote control panel for the TV video briefing.
 * Never renders a <video> element — playback occurs exclusively on the TV!
 */
export function PhoneBriefingRemote({ party, mode, send }: PhoneBriefingRemoteProps) {
  const briefing = party.briefing;
  const targetID = briefing?.game_id || party.active_game_id || party.focused_game_id;
  const game = useMemo(
    () => party.games.find((g) => g.id === targetID),
    [party.games, targetID]
  );

  const duration = briefing?.duration_sec || game?.briefing_duration_sec || 351.6;
  const [displayPos, setDisplayPos] = useState<number>(briefing?.position_sec ?? 0);
  const [dragging, setDragging] = useState(false);

  // Smoothly interpolate live TV playhead on the phone without WebSocket spam.
  useEffect(() => {
    if (dragging) return;
    if (!briefing) {
      setDisplayPos(0);
      return;
    }
    const computePos = () => {
      if (!briefing.playing) return Math.max(0, Math.min(duration, briefing.position_sec));
      const elapsed = Math.max(0, (Date.now() - briefing.updated_at_unix_ms) / 1000);
      return Math.max(0, Math.min(duration, briefing.position_sec + elapsed));
    };
    setDisplayPos(computePos());
    if (!briefing.playing) return;
    const id = window.setInterval(() => setDisplayPos(computePos()), 250);
    return () => window.clearInterval(id);
  }, [briefing, duration, dragging]);

  if (!game?.briefing_video) return null;

  const isPlaying = briefing?.playing ?? false;
  const activeChapter = currentChapterFor(game, displayPos);
  const chapters = game.briefing_chapters ?? [];
  const hostName = party.players.find((p) => p.id === party.host_player_id)?.name ?? 'The Host';

  if (!party.self_is_host) {
    return (
      <section className="phone-card phone-briefing-card centered">
        <span className="intro-kicker">📺 VIDEO BRIEFING ON TV</span>
        <h2>{game.title} BRIEFING</h2>
        <div className="phone-briefing-guest-pill">
          <span>{isPlaying ? '▶ PLAYING ON TV' : '⏸ PAUSED ON TV'}</span>
          <strong>
            {formatBriefingTime(displayPos)} / {formatBriefingTime(duration)}
          </strong>
        </div>
        {activeChapter && (
          <div className="phone-briefing-chapter-now">Now: {activeChapter.title}</div>
        )}
        <p className="muted" style={{ marginTop: '0.45rem' }}>
          Watch the big screen — <strong>{hostName}</strong> controls briefing playback on the TV.
        </p>
      </section>
    );
  }

  return (
    <section className="phone-card phone-briefing-card">
      <div className="phone-briefing-head">
        <div>
          <span className="intro-kicker">📺 TV BRIEFING REMOTE</span>
          <h2>{game.title} BRIEFING</h2>
        </div>
        <span className={`phone-briefing-live-pill ${isPlaying ? 'playing' : 'paused'}`}>
          {isPlaying ? '● PLAYING ON TV' : '⏸ PAUSED'}
        </span>
      </div>

      {/* Live Timeline Scrubber */}
      <div className="phone-briefing-scrubber-box">
        <div className="phone-briefing-time-row">
          <span className="phone-briefing-chapter-label">
            {activeChapter ? activeChapter.title : 'Briefing Video'}
          </span>
          <strong className="phone-briefing-time">
            {formatBriefingTime(displayPos)} / {formatBriefingTime(duration)}
          </strong>
        </div>
        <input
          type="range"
          min={0}
          max={Math.max(1, Math.round(duration))}
          step={1}
          value={Math.min(Math.round(duration), Math.round(displayPos))}
          className="phone-briefing-range"
          aria-label="Seek TV briefing video"
          onPointerDown={() => setDragging(true)}
          onChange={(e) => setDisplayPos(Number(e.target.value))}
          onPointerUp={(e) => {
            const target = Number((e.target as HTMLInputElement).value);
            setDragging(false);
            void send('party.briefing_control', { action: 'seek', position_sec: target });
          }}
          onMouseUp={(e) => {
            const target = Number((e.target as HTMLInputElement).value);
            setDragging(false);
            void send('party.briefing_control', { action: 'seek', position_sec: target });
          }}
          onTouchEnd={() => {
            setDragging(false);
            void send('party.briefing_control', { action: 'seek', position_sec: displayPos });
          }}
        />
      </div>

      {/* Primary Transport Buttons */}
      <div className="phone-briefing-transport">
        <button
          type="button"
          className="btn-ghost"
          title="Restart from beginning"
          onClick={() => void send('party.briefing_control', { action: 'restart' })}
        >
          ⏮
        </button>
        <button
          type="button"
          className="btn-ghost"
          onClick={() => void send('party.briefing_control', { action: 'seek_delta', delta_sec: -15 })}
        >
          ⏪ -15s
        </button>
        <button
          type="button"
          className="btn-primary phone-briefing-play-btn"
          onClick={() => void send('party.briefing_control', { action: 'toggle' })}
        >
          {isPlaying ? '⏸ PAUSE' : '▶ PLAY'}
        </button>
        <button
          type="button"
          className="btn-ghost"
          onClick={() => void send('party.briefing_control', { action: 'seek_delta', delta_sec: 15 })}
        >
          +15s ⏩
        </button>
      </div>

      {/* Chapter Quick-Jump Chips */}
      {chapters.length > 0 && (
        <div className="phone-briefing-chapters">
          <span className="opt-label">JUMP TO CHAPTER ON TV</span>
          <div className="phone-briefing-chapter-grid">
            {chapters.map((ch) => {
              const isCurrent = activeChapter?.title === ch.title;
              return (
                <button
                  key={ch.title}
                  type="button"
                  className={`pack-chip ${isCurrent ? 'active' : ''}`}
                  onClick={() =>
                    void send('party.briefing_control', {
                      action: 'seek',
                      position_sec: ch.start_sec,
                    })
                  }
                >
                  <span>{ch.title}</span>
                  <em>{formatBriefingTime(ch.start_sec)}</em>
                </button>
              );
            })}
          </div>
        </div>
      )}

      {/* TV Volume & Mute */}
      <div className="phone-briefing-audio-row">
        <button
          type="button"
          className="btn-mini"
          onClick={() => void send('party.set_audio', { muted: !party.audio_muted })}
        >
          {party.audio_muted ? '🔇 Unmute TV' : `🔊 ${party.audio_volume}%`}
        </button>
        <input
          type="range"
          min={0}
          max={100}
          value={party.audio_volume}
          aria-label="TV briefing audio volume"
          onChange={(e) =>
            void send('party.set_audio', { muted: false, volume: Number(e.target.value) })
          }
          className="remote-slider"
        />
      </div>

      {/* Primary Exit / Continue CTA */}
      {mode === 'intro' ? (
        <button
          type="button"
          className="btn-primary btn-block btn-lg"
          onClick={() => void send('host.skip_intro')}
        >
          {({
            secretai: 'SKIP BRIEFING → START BOOT SEQUENCE ▸',
            spectrum: 'SKIP BRIEFING → START BROADCAST ▸',
            ciphergrid: 'SKIP BRIEFING → ENTER GRID ▸',
            wiretap: 'SKIP BRIEFING → OPEN FREQUENCIES ▸',
            rowsix: 'SKIP BRIEFING → CHARGE GRID ▸',
            xline: 'SKIP BRIEFING → ARM VAULT ▸',
            cancelhearts: 'SKIP BRIEFING → DEAL DOUBLE DECK ▸',
            lastclue: 'SKIP BRIEFING → LIGHTS UP ▸',
            midnightswap: 'SKIP BRIEFING → STRIKE MIDNIGHT ▸',
            highstakes: 'SKIP BRIEFING → DEAL QUESTION 1 ▸',
          } as Record<string, string>)[game.id] ?? 'SKIP BRIEFING → START OPERATION ▸'}
        </button>
      ) : (
        <button
          type="button"
          className="btn-danger btn-block"
          onClick={() => void send('party.briefing_control', { action: 'close' })}
        >
          ✕ CLOSE BRIEFING ON TV
        </button>
      )}
    </section>
  );
}
