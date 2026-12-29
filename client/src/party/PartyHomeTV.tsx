import { useEffect, useRef } from 'react';
import type { GameMeta, LeaderboardTab, NetworkInfo, PartyFilter, PartyView } from '../types';
import { avatarSrc } from '../types';

interface PartyHomeTVProps {
  party: PartyView;
  network: NetworkInfo | null;
  selectedIP: string;
  onSelectIP: (ip: string) => void;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

const FILTERS: { id: PartyFilter; label: string }[] = [
  { id: 'all', label: 'All' },
  { id: 'fits_group', label: 'Fits Group' },
  { id: 'quick', label: 'Quick' },
  { id: 'word', label: 'Word' },
  { id: 'deduction', label: 'Deduction' },
  { id: 'card', label: 'Cards' },
];

export function PartyHomeTV({
  party,
  network,
  selectedIP,
  onSelectIP,
  send,
}: PartyHomeTVProps) {
  const playerCount = party.players.length;
  const wallGridRef = useRef<HTMLDivElement | null>(null);

  const matchesFilter = (g: GameMeta): boolean => {
    switch (party.filter) {
      case 'fits_group':
        return playerCount === 0 || (playerCount >= g.min_players && playerCount <= g.max_players);
      case 'quick':
        return g.quick_play;
      case 'word':
        return g.category === 'word';
      case 'deduction':
        return g.category === 'deduction';
      case 'card':
        return g.category === 'card';
      default:
        return true;
    }
  };

  const visibleGames = party.games.filter(matchesFilter);
  const focused =
    party.games.find((g) => g.id === party.focused_game_id) ??
    visibleGames[0] ??
    party.games[0];

  // Auto-scroll the focused game card into view when the Host Phone Remote browses!
  useEffect(() => {
    const grid = wallGridRef.current;
    if (!grid || !focused) return;
    const card = grid.querySelector<HTMLElement>(`[data-game-id="${focused.id}"]`);
    if (card) {
      card.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }
  }, [focused?.id, party.filter]);

  const handleSurpriseUs = () => {
    const pool = party.games.filter(
      (g) => playerCount === 0 || (playerCount >= g.min_players && playerCount <= g.max_players)
    );
    const candidates = pool.length > 1 ? pool.filter((g) => g.id !== focused?.id) : pool;
    const source = candidates.length > 0 ? candidates : party.games;
    const pick = source[Math.floor(Math.random() * source.length)];
    if (!pick) return;
    if (party.filter !== 'all' && !matchesFilter(pick)) {
      void send('party.set_filter', { filter: 'fits_group' });
    }
    void send('party.focus_game', { game_id: pick.id });
  };

  const hostName = party.players.find((p) => p.id === party.host_player_id)?.name;
  const ipQuery = selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : '';
  const joinBase = network
    ? `http://${selectedIP || network.primary_ip}:${network.port}`
    : window.location.origin;
  const joinURL = `${joinBase}/join/${party.room_code}`;
  const qrURL = `/api/rooms/${party.room_code}/qr.svg${ipQuery}`;

  const fitStatus = (() => {
    if (!focused) return { ok: true, label: '' };
    if (playerCount === 0) {
      return { ok: true, label: `${focused.min_players}–${focused.max_players} players` };
    }
    if (playerCount < focused.min_players) {
      const need = focused.min_players - playerCount;
      return { ok: false, label: `Needs ${need} more (min ${focused.min_players})` };
    }
    if (playerCount > focused.max_players) {
      return { ok: false, label: `Max ${focused.max_players}p (${playerCount} in party)` };
    }
    return { ok: true, label: `✓ Ready for ${playerCount}p` };
  })();

  const lb = party.leaderboard;
  const focusedChamp = focused ? lb?.by_game?.[focused.id]?.[0] : undefined;
  const activeTab: LeaderboardTab = party.leaderboard_tab || 'overall';
  const activeRows =
    activeTab === 'overall'
      ? lb?.overall ?? []
      : activeTab === 'deaddrop'
        ? lb?.by_game?.deaddrop ?? []
        : activeTab === 'secretai'
          ? lb?.by_game?.secretai ?? []
          : activeTab === 'spectrum'
            ? lb?.by_game?.spectrum ?? []
            : activeTab === 'ciphergrid'
              ? lb?.by_game?.ciphergrid ?? []
              : activeTab === 'wiretap'
                ? lb?.by_game?.wiretap ?? []
                : activeTab === 'rowsix'
                  ? lb?.by_game?.rowsix ?? []
                  : activeTab === 'xline'
                    ? lb?.by_game?.xline ?? []
                    : activeTab === 'cancelhearts'
                      ? lb?.by_game?.cancelhearts ?? []
                      : activeTab === 'lastclue'
                        ? lb?.by_game?.lastclue ?? []
                        : activeTab === 'midnightswap'
                          ? lb?.by_game?.midnightswap ?? []
                          : activeTab === 'highstakes'
                            ? lb?.by_game?.highstakes ?? []
                            : [];

  return (
    <div
      className="pb-home-root pb-concept-c"
      style={{ '--hero-accent': focused?.accent_color ?? '#f59e0b' } as React.CSSProperties}
    >
      {/* Full-Bleed Subtle Crossfading Ambient Backdrop */}
      <div className="pb-hero-bg" aria-hidden="true">
        {party.games.map((g) => (
          <img
            key={g.id}
            src={g.hero_backdrop}
            alt=""
            className={`pb-hero-bg-img ${g.id === focused?.id ? 'active' : ''}`}
          />
        ))}
        <div className="pb-hero-scrim" />
      </div>

      {/* Single-Line Console Top Bar */}
      <header className="pb-topbar">
        <div className="pb-brand">
          <div className="pb-logo-badge">PB</div>
          <div>
            <div className="pb-brand-title">PARTYBOX</div>
            <div className="pb-brand-sub">
              LIVING-ROOM CONSOLE{party.version ? ` · v${party.version}` : ''}
            </div>
          </div>
          <span className="room-pill">PARTY {party.room_code}</span>
          <span className="round-pill">
            {playerCount} IN PARTY{hostName ? ` · HOST: ${hostName.toUpperCase()}` : ''}
          </span>
        </div>

        <nav className="pb-filters" aria-label="Filter games">
          {FILTERS.map((f) => (
            <button
              key={f.id}
              type="button"
              className={`pb-filter-pill ${party.filter === f.id ? 'active' : ''}`}
              onClick={() => void send('party.set_filter', { filter: f.id })}
            >
              {f.id === 'fits_group' && playerCount > 0 ? `Fits ${playerCount}p` : f.label}
            </button>
          ))}
        </nav>

        <div className="tv-controls pb-topbar-controls">
          <button type="button" className="btn-hud" onClick={handleSurpriseUs}>
            🎲 Surprise
          </button>
          <button
            type="button"
            className={`btn-hud ${party.tv_overlay === 'hall_of_fame' ? 'active-hud' : ''}`}
            onClick={() =>
              void send('party.set_tv_overlay', {
                overlay: party.tv_overlay === 'hall_of_fame' ? 'none' : 'hall_of_fame',
              })
            }
          >
            🏆 Top
          </button>
          <button
            type="button"
            className={`btn-hud ${party.tv_overlay === 'settings' ? 'active-hud' : ''}`}
            title="Console Settings & Guest Wi-Fi QR"
            onClick={() =>
              void send('party.set_tv_overlay', {
                overlay: party.tv_overlay === 'settings' ? 'none' : 'settings',
              })
            }
          >
            ⚙️ Settings
          </button>
          <button
            type="button"
            className="btn-hud"
            onClick={() => void send('party.set_audio', { muted: !party.audio_muted })}
          >
            {party.audio_muted ? '🔇' : `🔊 ${party.audio_volume}%`}
          </button>
        </div>
      </header>

      {/* Concept C: Asymmetric Split Stage (62% Library Wall + 38% Sticky Inspector & QR Strip) */}
      <main className="pb-wall-stage">
        {/* Left 62%: Scrollable 3-Column Visual Library Wall */}
        <section className="pb-wall-pane" aria-label="Game library">
          <div className="pb-wall-meta">
            <span>
              GAME LIBRARY ({visibleGames.length} OF {party.games.length})
            </span>
            <span className="muted">Browse with Host Phone Remote · Tap any card to inspect or launch</span>
          </div>

          {visibleGames.length === 0 ? (
            <div className="pb-wall-empty">
              <h3>No games match this filter for {playerCount} players</h3>
              <button
                type="button"
                className="btn-ghost"
                onClick={() => void send('party.set_filter', { filter: 'all' })}
              >
                Show All {party.games.length} Games
              </button>
            </div>
          ) : (
            <div className="pb-wall-grid" ref={wallGridRef}>
              {visibleGames.map((g) => {
                const isFocused = g.id === focused?.id;
                const fits =
                  playerCount === 0 || (playerCount >= g.min_players && playerCount <= g.max_players);
                return (
                  <button
                    key={g.id}
                    type="button"
                    data-game-id={g.id}
                    className={`pb-wall-card ${isFocused ? 'focused' : ''} ${!fits ? 'no-fit' : ''}`}
                    style={{ '--card-accent': g.accent_color } as React.CSSProperties}
                    onClick={() => {
                      if (isFocused) {
                        void send('party.select_game', { game_id: g.id });
                      } else {
                        void send('party.focus_game', { game_id: g.id });
                      }
                    }}
                  >
                    <img src={g.cover_art} alt={g.title} className="pb-wall-cover" />
                    <span className={`pb-wall-fit-dot ${fits ? 'ok' : 'warn'}`}>
                      {playerCount > 0 && fits ? `✓ ${playerCount}p` : `${g.min_players}–${g.max_players}p`}
                    </span>
                    <div className="pb-wall-card-foot">
                      <strong>{g.title}</strong>
                      <span>{g.duration_label}</span>
                    </div>
                  </button>
                );
              })}
            </div>
          )}
        </section>

        {/* Right 38%: Sticky Live Game Inspector + Persistent Party QR & Roster Strip */}
        <aside className="pb-inspector-col">
          {focused && (
            <section className="pb-inspector-card">
              <img src={focused.cover_art} alt={focused.title} className="pb-inspector-hero" />
              <div className="pb-inspector-body">
                <div className="pb-spotlight-meta">
                  <span className="pb-badge accent">
                    {focused.min_players}–{focused.max_players} PLAYERS
                  </span>
                  <span className="pb-badge">{focused.duration_label}</span>
                  <span className={`pb-badge ${fitStatus.ok ? 'fit-pill-ok' : 'fit-pill-warn'}`}>
                    {fitStatus.label}
                  </span>
                </div>

                <h1 className="pb-inspector-title">{focused.title}</h1>
                <p className="pb-inspector-tagline">{focused.tagline}</p>
                <p className="pb-inspector-desc">{focused.description}</p>

                <div className="pb-spotlight-meta">
                  {focused.tags.slice(0, 3).map((t) => (
                    <span key={t} className="pb-badge ghost">{t}</span>
                  ))}
                </div>

                <div className="pb-champ-strip">
                  <span>
                    🏆 <strong>{focused.title} Champion</strong>
                  </span>
                  <strong>
                    {focusedChamp
                      ? `${focusedChamp.name} · ${focusedChamp.wins}W (${focusedChamp.win_rate_pct}%)`
                      : 'Unclaimed Crown'}
                  </strong>
                </div>

                <div className="pb-inspector-actions">
                  <button
                    type="button"
                    className="btn-primary btn-block btn-lg"
                    onClick={() => void send('party.select_game', { game_id: focused.id })}
                  >
                    PLAY {focused.title} ▸
                  </button>
                  <div className="pb-inspector-sub-actions">
                    {focused.briefing_video && (
                      <button
                        type="button"
                        className="btn-ghost btn-block pb-briefing-cta"
                        onClick={() =>
                          void send('party.briefing_control', { action: 'open', game_id: focused.id })
                        }
                      >
                        🎬 Watch Briefing
                      </button>
                    )}
                    <button
                      type="button"
                      className="btn-ghost btn-block"
                      onClick={() => void send('party.set_tv_overlay', { overlay: 'how_to_play' })}
                    >
                      📖 How to Play
                    </button>
                    <button
                      type="button"
                      className="btn-ghost btn-block"
                      onClick={() =>
                        void send('party.set_tv_overlay', {
                          overlay: 'hall_of_fame',
                          leaderboard_tab: focused.id,
                        })
                      }
                    >
                      🏆 Leaderboard
                    </button>
                  </div>
                </div>
              </div>
            </section>
          )}

          {/* Persistent Compact Join QR & Party Roster Strip */}
          <section className="pb-party-strip">
            <div className="qr-frame pb-strip-qr">
              <img src={qrURL} alt={`Join PartyBox ${party.room_code}`} className="qr-img" />
            </div>
            <div className="pb-party-strip-info">
              <div className="pb-strip-head-row">
                <div className="pb-strip-kicker">SCAN ONCE TO JOIN &amp; CONTROL TV</div>
                <button
                  type="button"
                  className={`pb-strip-wifi-btn ${party.settings?.wifi_configured ? 'configured' : ''}`}
                  onClick={() =>
                    void send('party.set_tv_overlay', {
                      overlay: party.settings?.wifi_configured ? 'wifi' : 'settings',
                    })
                  }
                >
                  {party.settings?.wifi_configured
                    ? `📶 Wi-Fi: ${party.settings.wifi.ssid}`
                    : '⚙️ Setup Wi-Fi QR'}
                </button>
              </div>
              <div className="pb-strip-code-row">
                <strong className="pb-strip-code">{party.room_code}</strong>
                <span className="pb-strip-url">{joinURL.replace(/^https?:\/\//, '')}</span>
              </div>

              {network && network.ips.length > 1 && (
                <label className="ip-picker pb-strip-ip">
                  <span>IP</span>
                  <select value={selectedIP} onChange={(e) => onSelectIP(e.target.value)}>
                    {network.ips.map((ip) => (
                      <option key={ip} value={ip}>{ip}</option>
                    ))}
                  </select>
                </label>
              )}

              {party.players.length === 0 ? (
                <div className="pb-strip-tip">
                  📱 First phone in becomes <strong>TV Host Remote</strong>!
                </div>
              ) : (
                <div className="pb-strip-roster">
                  {party.players.map((p) => (
                    <span
                      key={p.id}
                      className={`pb-strip-chip ${p.is_host ? 'is-host' : ''} ${!p.connected ? 'offline' : ''}`}
                    >
                      <img src={avatarSrc(p.avatar)} alt={p.name} />
                      {p.name}
                      {p.is_host ? ' 👑' : ''}
                    </span>
                  ))}
                </div>
              )}
            </div>
          </section>
        </aside>
      </main>

      {/* HOW TO PLAY PREVIEW OVERLAY */}
      {party.tv_overlay === 'how_to_play' && focused && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card pb-wide-modal" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <h3>HOW TO PLAY — {focused.title}</h3>
              <button
                type="button"
                className="btn-mini"
                onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
              >
                ✕
              </button>
            </div>
            <img src={focused.cover_art} alt={focused.title} className="pb-modal-cover" />
            <ol className="pb-howto-list">
              {focused.how_to_play.map((step, i) => (
                <li key={i}>{step}</li>
              ))}
            </ol>
            <div className="pb-modal-foot">
              <button
                type="button"
                className="btn-ghost"
                onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
              >
                Back
              </button>
              {focused.briefing_video && (
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() =>
                    void send('party.briefing_control', { action: 'open', game_id: focused.id })
                  }
                >
                  🎬 Watch Video Briefing
                </button>
              )}
              <button
                type="button"
                className="btn-primary btn-lg"
                onClick={() => void send('party.select_game', { game_id: focused.id })}
              >
                LAUNCH {focused.title} ▸
              </button>
            </div>
          </div>
        </div>
      )}

      {/* HALL OF FAME (TOP WINNING PLAYERS) OVERLAY */}
      {party.tv_overlay === 'hall_of_fame' && (
        <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
          <div className="drawer-card pb-wide-modal hof-modal" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-head">
              <div>
                <span className="intro-kicker">PERSISTENT LIVING-ROOM LEADERBOARD</span>
                <h3>🏆 HALL OF FAME ({lb?.total_matches ?? 0} MATCHES)</h3>
              </div>
              <button
                type="button"
                className="btn-mini"
                onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
              >
                ✕
              </button>
            </div>

            <div className="hof-tabs">
              {(
                [
                  ['overall', 'Overall MVP'],
                  ['deaddrop', 'Dead Drop'],
                  ['secretai', 'Secret AI'],
                  ['spectrum', 'Spectrum Dial'],
                  ['ciphergrid', 'Cipher Grid'],
                  ['wiretap', 'Wiretap'],
                  ['rowsix', 'Row Six'],
                  ['xline', 'X-Line'],
                  ['cancelhearts', 'Cancellation Hearts'],
                  ['lastclue', 'Last Clue Standing'],
                  ['midnightswap', 'Midnight Swap'],
                  ['highstakes', 'High Stakes'],
                  ['recent', 'Recent Matches'],
                ] as [LeaderboardTab, string][]
              ).map(([tabId, label]) => (
                <button
                  key={tabId}
                  type="button"
                  className={`seg-btn ${activeTab === tabId ? 'active' : ''}`}
                  onClick={() =>
                    void send('party.set_tv_overlay', { overlay: 'hall_of_fame', leaderboard_tab: tabId })
                  }
                >
                  {label}
                </button>
              ))}
            </div>

            {activeTab === 'recent' ? (
              <div className="history-list">
                {(lb?.recent_matches ?? []).length === 0 ? (
                  <p className="muted centered-pad">
                    No completed matches yet. Play a round to claim the first crown!
                  </p>
                ) : (
                  (lb?.recent_matches ?? []).map((m) => (
                    <div key={m.id} className="history-item">
                      <div className="history-top">
                        <strong>{m.game_title}</strong>
                        <span className="history-target">Winners: {m.winners.join(', ')}</span>
                      </div>
                      <div className="history-meta">{m.summary}</div>
                    </div>
                  ))
                )}
              </div>
            ) : activeRows.length === 0 ? (
              <p className="muted centered-pad">
                No recorded wins yet for this board. Finish a match and your top winners will appear here automatically!
              </p>
            ) : (
              <>
                <div className="hof-podium">
                  {activeRows.slice(0, 3).map((row) => (
                    <div key={row.name} className={`hof-podium-card rank-${row.rank}`}>
                      <div className="hof-medal">
                        {row.rank === 1 ? '🥇' : row.rank === 2 ? '🥈' : '🥉'}
                      </div>
                      <strong>{row.name}</strong>
                      <div className="hof-wins">
                        {row.wins} {row.wins === 1 ? 'WIN' : 'WINS'}
                      </div>
                      <span>
                        {row.win_rate_pct}% WR · {row.games_played} played
                      </span>
                    </div>
                  ))}
                </div>

                <div className="hof-table">
                  {activeRows.map((row) => (
                    <div key={row.name} className="hof-row">
                      <span className="hof-rank">#{row.rank}</span>
                      <strong className="hof-name">{row.name}</strong>
                      <span className="hof-stat">
                        {row.wins}W / {row.games_played}G
                      </span>
                      <span className="hof-rate">{row.win_rate_pct}%</span>
                      <span className="hof-streak">🔥 {row.best_streak}</span>
                    </div>
                  ))}
                </div>
              </>
            )}

            <div className="pb-modal-foot">
              <button
                type="button"
                className="btn-mini danger"
                onClick={() => void send('party.reset_stats')}
              >
                Reset Season Stats
              </button>
              <button
                type="button"
                className="btn-primary"
                onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
              >
                Close
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
