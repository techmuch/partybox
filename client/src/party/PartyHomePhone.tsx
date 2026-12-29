import { useState } from 'react';
import type { GameMeta, LeaderboardTab, PartyFilter, PartyView } from '../types';
import { AVATARS, avatarSrc } from '../types';
import { PhoneSettingsPanel } from './ConsoleSettingsModals';

interface PartyHomePhoneProps {
  party: PartyView;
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

export function PartyHomePhone({ party, send }: PartyHomePhoneProps) {
  const [searchQuery, setSearchQuery] = useState('');
  const [showHostTools, setShowHostTools] = useState(false);
  const [showSettings, setShowSettings] = useState(false);

  const me = party.players.find((p) => p.id === party.self_player_id);
  const focused = party.games.find((g) => g.id === party.focused_game_id) ?? party.games[0];
  const count = party.players.length;

  const matchesFilter = (g: GameMeta): boolean => {
    if (party.filter === 'fits_group' && (count < g.min_players || count > g.max_players)) return false;
    if (party.filter === 'quick' && !g.quick_play) return false;
    if (party.filter === 'word' && g.category !== 'word') return false;
    if (party.filter === 'deduction' && g.category !== 'deduction') return false;
    if (party.filter === 'card' && g.category !== 'card') return false;
    const q = searchQuery.trim().toLowerCase();
    if (q) {
      const hay = `${g.title} ${g.tagline} ${g.tags.join(' ')} ${g.category}`.toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  };

  const visibleGames = party.games.filter(matchesFilter);

  const handleSurpriseUs = () => {
    const pool = party.games.filter((g) => count === 0 || (count >= g.min_players && count <= g.max_players));
    const candidates = pool.length > 1 ? pool.filter((g) => g.id !== focused?.id) : pool;
    const source = candidates.length > 0 ? candidates : party.games;
    const pick = source[Math.floor(Math.random() * source.length)];
    if (!pick) return;
    setSearchQuery('');
    void send('party.focus_game', { game_id: pick.id });
  };

  return (
    <>
      {party.self_is_host ? (
        <section className="phone-card host-remote-card pb-remote-v2">
          <div className="remote-head">
            <div>
              <span className="intro-kicker">👑 TV HOST REMOTE · {party.room_code}</span>
              <h2>Browse &amp; Launch ({party.games.length} Games)</h2>
            </div>
            <button
              type="button"
              className="btn-mini"
              onClick={() => void send('party.set_audio', { muted: !party.audio_muted })}
            >
              {party.audio_muted ? '🔇 Off' : `🔊 ${party.audio_volume}%`}
            </button>
          </div>

          {/* Search Bar + Surprise Us Dice */}
          <div className="pb-phone-search-row">
            <input
              type="search"
              className="pb-phone-search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder={`Search ${party.games.length} games (e.g. Hearts, bluff)…`}
              autoComplete="off"
            />
            <button
              type="button"
              className="btn-mini pb-surprise-btn"
              title="Pick a random game for this group"
              onClick={handleSurpriseUs}
            >
              🎲
            </button>
          </div>

          {/* Swipeable Horizontal Category Chips (Synced with TV!) */}
          <div className="pb-phone-chip-rail">
            {FILTERS.map((f) => (
              <button
                key={f.id}
                type="button"
                className={`pack-chip ${party.filter === f.id ? 'active' : ''}`}
                onClick={() => void send('party.set_filter', { filter: f.id })}
              >
                {f.id === 'fits_group' && count > 0 ? `Fits ${count}p` : f.label}
              </button>
            ))}
          </div>

          {/* Scalable 2-Column Visual Game Picker */}
          {visibleGames.length === 0 ? (
            <div className="pb-phone-empty">
              <p className="muted">No games match “{searchQuery || party.filter}”.</p>
              <button
                type="button"
                className="btn-mini"
                onClick={() => {
                  setSearchQuery('');
                  void send('party.set_filter', { filter: 'all' });
                }}
              >
                Reset Filters
              </button>
            </div>
          ) : (
            <div className="pb-phone-game-grid">
              {visibleGames.map((g) => {
                const isFocused = g.id === focused?.id;
                const fits = count >= g.min_players && count <= g.max_players;
                return (
                  <button
                    key={g.id}
                    type="button"
                    className={`pb-phone-tile ${isFocused ? 'focused' : ''}`}
                    style={{ '--card-accent': g.accent_color } as React.CSSProperties}
                    onClick={() => void send('party.focus_game', { game_id: g.id })}
                  >
                    <img src={g.cover_art} alt={g.title} />
                    <div className="pb-phone-tile-foot">
                      <strong>{g.title}</strong>
                      <span className={fits ? 'fit-ok' : 'fit-warn'}>
                        {g.min_players}–{g.max_players}p · {fits ? '✓ Fits' : g.duration_label}
                      </span>
                    </div>
                  </button>
                );
              })}
            </div>
          )}

          {/* Sticky Bottom Launch & Quick TV Dock */}
          <div className="pb-phone-sticky-dock">
            {focused && (
              <button
                type="button"
                className="btn-primary btn-block btn-lg"
                onClick={() => void send('party.select_game', { game_id: focused.id })}
              >
                OPEN {focused.title} ▸
              </button>
            )}

            <div className="pb-phone-dock-tools">
              {focused?.briefing_video && (
                <button
                  type="button"
                  className={`btn-mini ${party.tv_overlay === 'briefing' ? 'active-pill' : ''}`}
                  onClick={() =>
                    void send('party.briefing_control', {
                      action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                      game_id: focused.id,
                    })
                  }
                >
                  🎬 {party.tv_overlay === 'briefing' ? 'Close' : 'Briefing'}
                </button>
              )}
              <button
                type="button"
                className={`btn-mini ${party.tv_overlay === 'how_to_play' ? 'active-pill' : ''}`}
                onClick={() =>
                  void send('party.set_tv_overlay', {
                    overlay: party.tv_overlay === 'how_to_play' ? 'none' : 'how_to_play',
                  })
                }
              >
                📖 {party.tv_overlay === 'how_to_play' ? 'Hide' : 'Rules'}
              </button>
              <button
                type="button"
                className={`btn-mini ${party.tv_overlay === 'hall_of_fame' ? 'active-pill' : ''}`}
                onClick={() =>
                  void send('party.set_tv_overlay', {
                    overlay: party.tv_overlay === 'hall_of_fame' ? 'none' : 'hall_of_fame',
                  })
                }
              >
                🏆 {party.tv_overlay === 'hall_of_fame' ? 'Close' : 'Top'}
              </button>
              <button
                type="button"
                className={`btn-mini ${party.tv_overlay === 'wifi' ? 'active-pill' : ''}`}
                onClick={() =>
                  void send('party.set_tv_overlay', {
                    overlay: party.tv_overlay === 'wifi' ? 'none' : 'wifi',
                  })
                }
              >
                📶 {party.tv_overlay === 'wifi' ? 'Hide' : 'Wi-Fi'}
              </button>
              <button
                type="button"
                className={`btn-mini ${showSettings ? 'active-pill' : ''}`}
                onClick={() => setShowSettings((v) => !v)}
              >
                ⚙️ Settings
              </button>
              <button
                type="button"
                className={`btn-mini ${showHostTools ? 'active-pill' : ''}`}
                onClick={() => setShowHostTools((v) => !v)}
              >
                👑 Tools
              </button>
            </div>
          </div>

          {showSettings && (
            <PhoneSettingsPanel
              party={party}
              send={send}
              onClose={() => setShowSettings(false)}
            />
          )}

          {party.tv_overlay === 'hall_of_fame' && (
            <div className="remote-section">
              <span className="opt-label">HALL OF FAME TAB ON TV</span>
              <div className="pack-chips">
                {(
                  [
                    ['overall', 'Overall'],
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
                    ['recent', 'Recent'],
                  ] as [LeaderboardTab, string][]
                ).map(([tab, label]) => (
                  <button
                    key={tab}
                    type="button"
                    className={`pack-chip ${party.leaderboard_tab === tab ? 'active' : ''}`}
                    onClick={() =>
                      void send('party.set_tv_overlay', { overlay: 'hall_of_fame', leaderboard_tab: tab })
                    }
                  >
                    {label}
                  </button>
                ))}
              </div>
              <button
                type="button"
                className="btn-mini danger"
                style={{ marginTop: '0.5rem' }}
                onClick={() => void send('party.reset_stats')}
              >
                Reset Season Stats
              </button>
            </div>
          )}

          {showHostTools && (
            <div className="remote-section">
              <label className="opt-label">
                TV AUDIO VOLUME ({party.audio_muted ? 'MUTED' : `${party.audio_volume}%`})
              </label>
              <input
                type="range"
                min={0}
                max={100}
                value={party.audio_volume}
                onChange={(e) => void send('party.set_audio', { muted: false, volume: Number(e.target.value) })}
                className="remote-slider"
              />

              {party.players.length > 1 && (
                <div style={{ marginTop: '0.65rem' }}>
                  <span className="opt-label">PASS TV HOST CROWN</span>
                  <div className="pack-chips" style={{ marginTop: '0.35rem' }}>
                    {party.players
                      .filter((p) => p.id !== party.self_player_id)
                      .map((p) => (
                        <button
                          key={p.id}
                          type="button"
                          className="btn-mini"
                          onClick={() => void send('party.transfer_host', { player_id: p.id })}
                        >
                          👑 Give to {p.name}
                        </button>
                      ))}
                  </div>
                </div>
              )}
            </div>
          )}
        </section>
      ) : (
        <section className="phone-card centered">
          <span className="intro-kicker">CONNECTED TO PARTYBOX // {party.room_code}</span>
          <h2>Ready for Game Night!</h2>
          <p className="muted">
            <strong>{party.players.find((p) => p.is_host)?.name ?? 'The Host'}</strong> is browsing the TV console.
            {focused ? ` Currently inspecting ${focused.title}.` : ''}
          </p>
        </section>
      )}

      {/* Avatar Picker for all players while on PartyBox Home */}
      {me && (
        <section className="phone-card">
          <span className="opt-label">YOUR PORTRAIT</span>
          <div className="avatar-picker-grid compact">
            {AVATARS.map((av) => (
              <button
                key={av.id}
                type="button"
                className={`avatar-pick-btn ${me.avatar === av.id ? 'selected' : ''}`}
                onClick={() => void send('player.update_profile', { avatar: av.id })}
              >
                <img src={av.src} alt={av.codename} />
              </button>
            ))}
          </div>
        </section>
      )}

      {/* Party Roster Preview */}
      <section className="phone-card">
        <span className="opt-label">IN THIS PARTY ({party.players.length})</span>
        <div className="pb-player-chips">
          {party.players.map((p) => (
            <div key={p.id} className={`pb-player-chip ${p.is_host ? 'is-host' : ''}`}>
              <img src={avatarSrc(p.avatar)} alt={p.name} />
              <span>{p.name}</span>
              {p.is_host && <em>👑</em>}
            </div>
          ))}
        </div>
        {party.version && (
          <div className="pb-phone-version">PartyBox v{party.version}</div>
        )}
      </section>
    </>
  );
}
