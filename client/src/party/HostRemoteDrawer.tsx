import { useEffect, useState } from 'react';
import type { CipherPacksInfo, LastCluePacksInfo, PartyView, SpectrumPacksInfo, TopicsInfo, WiretapPacksInfo } from '../types';
import { PhoneSettingsPanel } from './ConsoleSettingsModals';

interface HostRemoteDrawerProps {
  party: PartyView;
  topicsInfo: TopicsInfo | null;
  spectrumPacksInfo?: SpectrumPacksInfo | null;
  cipherPacksInfo?: CipherPacksInfo | null;
  wiretapPacksInfo?: WiretapPacksInfo | null;
  lastCluePacksInfo?: LastCluePacksInfo | null;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

export function HostRemoteDrawer({
  party,
  topicsInfo,
  spectrumPacksInfo,
  cipherPacksInfo,
  wiretapPacksInfo,
  lastCluePacksInfo,
  send,
}: HostRemoteDrawerProps) {
  const dd = party.deaddrop;
  const sa = party.secretai;
  const sp = party.spectrum;
  const cg = party.ciphergrid;
  const wt = party.wiretap;
  const rs = party.rowsix;
  const xl = party.xline;
  const ch = party.cancelhearts;
  const lc = party.lastclue;
  const ms = party.midnightswap;
  const hs = party.highstakes;
  const phase = dd?.phase ?? sa?.phase ?? sp?.phase ?? cg?.phase ?? wt?.phase ?? rs?.phase ?? xl?.phase ?? ch?.phase ?? lc?.phase ?? ms?.phase ?? hs?.phase ?? 'lobby';
  const isPaused = dd?.paused ?? sa?.paused ?? sp?.paused ?? cg?.paused ?? wt?.paused ?? rs?.paused ?? xl?.paused ?? ch?.paused ?? lc?.paused ?? ms?.paused ?? hs?.paused ?? false;

  // Auto-open during lobby, intro (except video-briefing intros that render their own full remote),
  // round_summary, round_reveal, hand_summary, reveal, or game_over so a zero-keyboard
  // Raspberry Pi TV can be operated with zero extra taps!
  const hasVideoBriefing = Boolean(
    party.games.find((g) => g.id === party.active_game_id)?.briefing_video
  );
  const shouldAutoOpen =
    phase === 'lobby' ||
    (phase === 'intro' && !hasVideoBriefing) ||
    phase === 'round_summary' ||
    phase === 'round_reveal' ||
    phase === 'round_result' ||
    phase === 'hand_summary' ||
    phase === 'reveal' ||
    phase === 'game_over';
  const [open, setOpen] = useState(shouldAutoOpen);
  const [showSettings, setShowSettings] = useState(false);

  useEffect(() => {
    setOpen(shouldAutoOpen);
  }, [shouldAutoOpen]);

  if (!party.self_is_host) return null;

  const moveSeat = (index: number, delta: number) => {
    const ids = party.players.map((p) => p.id);
    const target = index + delta;
    if (target < 0 || target >= ids.length) return;
    [ids[index], ids[target]] = [ids[target], ids[index]];
    void send('host.set_seat_order', { player_ids: ids });
  };

  const togglePack = (packId: string) => {
    if (!dd) return;
    const set = new Set(dd.options.topic_packs);
    if (set.has(packId)) {
      if (set.size <= 1) return;
      set.delete(packId);
    } else {
      set.add(packId);
    }
    void send('host.set_options', { topic_packs: Array.from(set) });
  };

  const toggleSpectrumPack = (packId: string) => {
    if (!sp) return;
    const set = new Set(sp.options.packs);
    if (set.has(packId)) {
      if (set.size <= 1) return;
      set.delete(packId);
    } else {
      set.add(packId);
    }
    void send('host.set_options', { spectrum_packs: Array.from(set) });
  };

  const toggleCipherPack = (packId: string) => {
    if (!cg) return;
    const set = new Set(cg.options.packs);
    if (set.has(packId)) {
      if (set.size <= 1) return;
      set.delete(packId);
    } else {
      set.add(packId);
    }
    void send('host.set_options', { cipher_packs: Array.from(set) });
  };

  const toggleWiretapPack = (packId: string) => {
    if (!wt) return;
    const set = new Set(wt.options.packs);
    if (set.has(packId)) {
      if (set.size <= 1) return;
      set.delete(packId);
    } else {
      set.add(packId);
    }
    void send('host.set_options', { wiretap_packs: Array.from(set) });
  };

  const toggleLastCluePack = (packId: string) => {
    if (!lc) return;
    const set = new Set(lc.options.packs);
    if (set.has(packId)) {
      if (set.size <= 1) return;
      set.delete(packId);
    } else {
      set.add(packId);
    }
    void send('host.set_options', { lastclue_packs: Array.from(set) });
  };

  return (
    <section className={`host-remote-dock ${open ? 'open' : ''}`}>
      <button type="button" className="host-remote-bar" onClick={() => setOpen((v) => !v)}>
        <span>👑 HOST TV REMOTE</span>
        <span>{open ? 'Hide ▴' : 'Controls ▾'}</span>
      </button>

      {open && (
        <div className="host-remote-body">
          {/* LOBBY CONTROLS */}
          {phase === 'lobby' && (
            <>
              <div className="remote-section">
                <div className="remote-row-between">
                  <span className="opt-label">CLOCKWISE SEATING ({party.players.length})</span>
                  {party.players.length >= 2 && (
                    <button type="button" className="btn-mini" onClick={() => void send('host.randomize_seats')}>
                      Shuffle
                    </button>
                  )}
                </div>
                <div className="remote-seat-list">
                  {party.players.map((p, idx) => (
                    <div key={p.id} className="remote-seat-row">
                      <span>#{idx + 1} {p.name}</span>
                      <div className="lobby-seat-actions">
                        <button type="button" className="btn-mini" disabled={idx === 0} onClick={() => moveSeat(idx, -1)}>↑</button>
                        <button type="button" className="btn-mini" disabled={idx === party.players.length - 1} onClick={() => moveSeat(idx, 1)}>↓</button>
                        {p.id !== party.self_player_id && (
                          <button type="button" className="btn-mini danger" onClick={() => void send('host.kick_player', { player_id: p.id })}>✕</button>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              </div>

              {/* Dead Drop Options */}
              {dd && (
                <div className="remote-section">
                  <span className="opt-label">DEAD DROP OPTIONS</span>
                  <div className="pack-chips">
                    {(topicsInfo?.packs ?? []).map((pk) => (
                      <button
                        key={pk.id}
                        type="button"
                        className={`pack-chip ${dd.options.topic_packs.includes(pk.id) ? 'active' : ''}`}
                        onClick={() => togglePack(pk.id)}
                      >
                        {pk.label}
                      </button>
                    ))}
                  </div>
                  <div className="remote-inline-controls">
                    <div className="seg-group">
                      {[15, 20, 30, 45].map((sec) => (
                        <button
                          key={sec}
                          type="button"
                          className={`seg-btn ${dd.options.vote_timer_sec === sec ? 'active' : ''}`}
                          onClick={() => void send('host.set_options', { vote_timer_sec: sec })}
                        >
                          {sec}s
                        </button>
                      ))}
                    </div>
                    <div className="seg-group">
                      <button
                        type="button"
                        className={`seg-btn ${dd.options.clue_mode === 'voice' ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { clue_mode: 'voice' })}
                      >
                        Spoken
                      </button>
                      <button
                        type="button"
                        className={`seg-btn ${dd.options.clue_mode === 'typed' ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { clue_mode: 'typed' })}
                      >
                        Typed
                      </button>
                    </div>
                  </div>
                  <div className="remote-inline-controls">
                    <div className="seg-group" style={{ width: '100%' }}>
                      <button
                        type="button"
                        className={`seg-btn ${dd.options.scoring_rules !== 'original' ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { scoring_rules: 'house' })}
                      >
                        House Rules
                      </button>
                      <button
                        type="button"
                        className={`seg-btn ${dd.options.scoring_rules === 'original' ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { scoring_rules: 'original' })}
                      >
                        Original Rules
                      </button>
                    </div>
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={dd.options.vote_mode === 'live'}
                        onChange={(e) => void send('host.set_options', { vote_mode: e.target.checked ? 'live' : 'blind' })}
                      />
                      <span>Live Vote</span>
                    </label>
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={dd.options.custom_round}
                        onChange={(e) => void send('host.set_options', { custom_round: e.target.checked })}
                      />
                      <span>Custom Grid</span>
                    </label>
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={dd.options.strict_blackout_7_8p}
                        onChange={(e) => void send('host.set_options', { strict_blackout_7_8p: e.target.checked })}
                      />
                      <span>7–8p Blackout</span>
                    </label>
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={dd.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'deaddrop',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing'
                      ? '✕ Close Video Briefing on TV'
                      : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* Secret AI Options */}
              {sa && (
                <div className="remote-section">
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={sa.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={sa.options.allow_vote_change}
                        onChange={(e) => void send('host.set_options', { allow_vote_change: e.target.checked })}
                      />
                      <span>Allow Vote Change</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'secretai',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing'
                      ? '✕ Close Video Briefing on TV'
                      : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* Spectrum Dial Options & Teams */}
              {sp && (
                <div className="remote-section">
                  <div className="remote-row-between">
                    <span className="opt-label">SPECTRUM DIAL TEAMS &amp; OPTIONS</span>
                    {sp.effective_mode === 'teams' && (
                      <button type="button" className="btn-mini" onClick={() => void send('host.balance_teams')}>
                        ⚖ Balance
                      </button>
                    )}
                  </div>
                  {sp.effective_mode === 'teams' && (
                    <div className="remote-seat-list">
                      {sp.players.map((p) => (
                        <div key={p.id} className="remote-seat-row">
                          <span>{p.team === 'solar' ? '☀' : '⚡'} {p.name}</span>
                          <button
                            type="button"
                            className="btn-mini"
                            onClick={() =>
                              void send('host.switch_team', {
                                player_id: p.id,
                                team: p.team === 'solar' ? 'pulse' : 'solar',
                              })
                            }
                          >
                            Move → {p.team === 'solar' ? 'Pulse' : 'Solar'}
                          </button>
                        </div>
                      ))}
                    </div>
                  )}
                  <div className="pack-chips">
                    {(spectrumPacksInfo?.packs ?? []).map((pk) => (
                      <button
                        key={pk.id}
                        type="button"
                        className={`pack-chip ${sp.options.packs.includes(pk.id) ? 'active' : ''}`}
                        onClick={() => toggleSpectrumPack(pk.id)}
                      >
                        {pk.label}
                      </button>
                    ))}
                  </div>
                  <div className="remote-inline-controls">
                    <div className="seg-group">
                      <button
                        type="button"
                        className={`seg-btn ${sp.options.mode === 'teams' ? 'active' : ''}`}
                        disabled={sp.players.length < 4}
                        onClick={() => void send('host.set_options', { spectrum_mode: 'teams' })}
                      >
                        Teams
                      </button>
                      <button
                        type="button"
                        className={`seg-btn ${sp.options.mode === 'coop' ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { spectrum_mode: 'coop' })}
                      >
                        Co-op
                      </button>
                    </div>
                    {sp.effective_mode === 'teams' && (
                      <div className="seg-group">
                        {[7, 10, 12].map((pts) => (
                          <button
                            key={pts}
                            type="button"
                            className={`seg-btn ${sp.options.target_score === pts ? 'active' : ''}`}
                            onClick={() => void send('host.set_options', { target_score: pts })}
                          >
                            {pts}p
                          </button>
                        ))}
                      </div>
                    )}
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={sp.options.typed_clues}
                        onChange={(e) => void send('host.set_options', { typed_clues: e.target.checked })}
                      />
                      <span>Typed Clues</span>
                    </label>
                    {sp.effective_mode === 'teams' && (
                      <label className="toggle-pill">
                        <input
                          type="checkbox"
                          checked={sp.options.catch_up_rule}
                          onChange={(e) => void send('host.set_options', { catch_up_rule: e.target.checked })}
                        />
                        <span>Catch-Up</span>
                      </label>
                    )}
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={sp.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'spectrum',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing'
                      ? '✕ Close Video Briefing on TV'
                      : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* Cipher Grid Teams, Handlers & Options */}
              {cg && (
                <div className="remote-section">
                  <div className="remote-row-between">
                    <span className="opt-label">CIPHER GRID CELLS &amp; HANDLERS</span>
                    {cg.effective_mode === 'teams' && (
                      <button type="button" className="btn-mini" onClick={() => void send('host.balance_teams')}>
                        ⚖ Balance
                      </button>
                    )}
                  </div>
                  <div className="remote-seat-list">
                    {cg.players.map((p) => (
                      <div key={p.id} className="remote-seat-row">
                        <span>
                          {p.team === 'crimson' ? '🔴' : '🔵'} {p.name}{' '}
                          {p.role === 'handler' ? '🕵️' : ''}
                        </span>
                        <div className="lobby-seat-actions">
                          {p.role !== 'handler' && (
                            <button
                              type="button"
                              className="btn-mini"
                              onClick={() => void send('host.set_handler', { player_id: p.id })}
                            >
                              🕵️
                            </button>
                          )}
                          {cg.effective_mode === 'teams' && (
                            <button
                              type="button"
                              className="btn-mini"
                              onClick={() =>
                                void send('host.switch_team', {
                                  player_id: p.id,
                                  team: p.team === 'crimson' ? 'cobalt' : 'crimson',
                                })
                              }
                            >
                              ↔ {p.team === 'crimson' ? 'Cobalt' : 'Crimson'}
                            </button>
                          )}
                        </div>
                      </div>
                    ))}
                  </div>
                  <div className="pack-chips">
                    {(cipherPacksInfo?.packs ?? []).map((pk) => (
                      <button
                        key={pk.id}
                        type="button"
                        className={`pack-chip ${cg.options.packs.includes(pk.id) ? 'active' : ''}`}
                        onClick={() => toggleCipherPack(pk.id)}
                      >
                        {pk.label}
                      </button>
                    ))}
                  </div>
                  <div className="remote-inline-controls">
                    <div className="seg-group">
                      <button
                        type="button"
                        className={`seg-btn ${cg.options.mode === 'teams' ? 'active' : ''}`}
                        disabled={cg.players.length < 4}
                        onClick={() => void send('host.set_options', { cipher_mode: 'teams' })}
                      >
                        Teams
                      </button>
                      <button
                        type="button"
                        className={`seg-btn ${cg.options.mode === 'coop' ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { cipher_mode: 'coop' })}
                      >
                        Co-op
                      </button>
                    </div>
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={cg.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'ciphergrid',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing' ? '⏹ Close TV Briefing' : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* Wiretap Stations & Options */}
              {wt && (
                <div className="remote-section">
                  <div className="remote-row-between">
                    <span className="opt-label">WIRETAP STATIONS &amp; PACKS</span>
                    {wt.players.length >= 3 && (
                      <button type="button" className="btn-mini" onClick={() => void send('host.balance_teams')}>
                        ⚖ Balance
                      </button>
                    )}
                  </div>
                  <div className="remote-seat-list">
                    {wt.players.map((p) => (
                      <div key={p.id} className="remote-seat-row">
                        <span>{p.team === 'amber' ? '🟡' : '🟢'} {p.name}</span>
                        <button
                          type="button"
                          className="btn-mini"
                          onClick={() =>
                            void send('host.switch_team', {
                              player_id: p.id,
                              team: p.team === 'amber' ? 'emerald' : 'amber',
                            })
                          }
                        >
                          ↔ {p.team === 'amber' ? 'Emerald' : 'Amber'}
                        </button>
                      </div>
                    ))}
                  </div>
                  <div className="pack-chips">
                    {(wiretapPacksInfo?.packs ?? []).map((pk) => (
                      <button
                        key={pk.id}
                        type="button"
                        className={`pack-chip ${wt.options.packs.includes(pk.id) ? 'active' : ''}`}
                        onClick={() => toggleWiretapPack(pk.id)}
                      >
                        {pk.label}
                      </button>
                    ))}
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={wt.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'wiretap',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing'
                      ? '✕ Close Video Briefing on TV'
                      : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* Row Six (Take 5) Options */}
              {rs && (
                <div className="remote-section">
                  <span className="opt-label">ROW SIX OPTIONS</span>
                  <div className="remote-inline-controls">
                    <div className="seg-group">
                      <button
                        type="button"
                        className={`seg-btn ${rs.options.target_bolts === 0 ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { target_bolts: 0 })}
                      >
                        1-Hand
                      </button>
                      <button
                        type="button"
                        className={`seg-btn ${rs.options.target_bolts === 33 ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { target_bolts: 33 })}
                      >
                        33 ⚡
                      </button>
                      <button
                        type="button"
                        className={`seg-btn ${rs.options.target_bolts === 66 ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { target_bolts: 66 })}
                      >
                        66 ⚡
                      </button>
                    </div>
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={rs.options.tactical_deck}
                        onChange={(e) => void send('host.set_options', { tactical_deck: e.target.checked })}
                      />
                      <span>Tactical Deck</span>
                    </label>
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={rs.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'rowsix',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing' ? '⏹ Close TV Briefing' : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* X-Line (Take a Number) Options */}
              {xl && (
                <div className="remote-section">
                  <span className="opt-label">X-LINE OPTIONS</span>
                  <div className="remote-inline-controls">
                    <div className="seg-group">
                      {[1, 2, 3].map((r) => (
                        <button
                          key={r}
                          type="button"
                          className={`seg-btn ${xl.options.total_rounds === r ? 'active' : ''}`}
                          onClick={() => void send('host.set_options', { total_rounds: r })}
                        >
                          {r}R
                        </button>
                      ))}
                    </div>
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={xl.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'xline',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing' ? '⏹ Close TV Briefing' : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* Cancellation Hearts Options */}
              {ch && (
                <div className="remote-section">
                  <span className="opt-label">CANCELLATION HEARTS OPTIONS</span>
                  <div className="remote-inline-controls">
                    <div className="seg-group">
                      <button
                        type="button"
                        className={`seg-btn ${ch.options.target_score === 0 ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { target_score: 0 })}
                      >
                        1-Hand
                      </button>
                      <button
                        type="button"
                        className={`seg-btn ${ch.options.target_score === 50 ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { target_score: 50 })}
                      >
                        50 pts
                      </button>
                      <button
                        type="button"
                        className={`seg-btn ${ch.options.target_score === 100 ? 'active' : ''}`}
                        onClick={() => void send('host.set_options', { target_score: 100 })}
                      >
                        100 pts
                      </button>
                    </div>
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={ch.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'cancelhearts',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing' ? '⏹ Close TV Briefing' : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* Last Clue Standing (Just One) Options */}
              {lc && (
                <div className="remote-section">
                  <span className="opt-label">LAST CLUE STANDING OPTIONS</span>
                  <div className="pack-chips">
                    {(lastCluePacksInfo?.packs ?? []).map((pk) => (
                      <button
                        key={pk.id}
                        type="button"
                        className={`pack-chip ${lc.options.packs.includes(pk.id) ? 'active' : ''}`}
                        onClick={() => toggleLastCluePack(pk.id)}
                      >
                        {pk.label}
                      </button>
                    ))}
                  </div>
                  <div className="remote-inline-controls">
                    <div className="seg-group">
                      {[5, 7, 13].map((sz) => (
                        <button
                          key={sz}
                          type="button"
                          className={`seg-btn ${lc.options.deck_size === sz ? 'active' : ''}`}
                          onClick={() => void send('host.set_options', { deck_size: sz })}
                        >
                          {sz} Cards
                        </button>
                      ))}
                    </div>
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={lc.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'lastclue',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing' ? '⏹ Close TV Briefing' : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* Midnight Swap (One Night) Options */}
              {ms && (
                <div className="remote-section">
                  <span className="opt-label">MIDNIGHT SWAP PRESET &amp; TIMER</span>
                  <div className="remote-inline-controls">
                    <div className="seg-group">
                      {[
                        ['classic', 'Classic'],
                        ['full_moon', 'Full Moon'],
                        ['twilight', 'Twilight'],
                      ].map(([id, label]) => (
                        <button
                          key={id}
                          type="button"
                          className={`seg-btn ${ms.options.preset === id ? 'active' : ''}`}
                          onClick={() => void send('host.set_options', { ms_preset: id })}
                        >
                          {label}
                        </button>
                      ))}
                    </div>
                    <div className="seg-group">
                      {[
                        [180, '3m'],
                        [240, '4m'],
                        [300, '5m'],
                        [0, '∞'],
                      ].map(([sec, label]) => (
                        <button
                          key={String(sec)}
                          type="button"
                          className={`seg-btn ${ms.options.debate_timer_sec === sec ? 'active' : ''}`}
                          onClick={() => void send('host.set_options', { debate_timer_sec: sec })}
                        >
                          {label}
                        </button>
                      ))}
                    </div>
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={ms.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'midnightswap',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing' ? '⏹ Close TV Briefing' : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              {/* HIGH STAKES LOBBY OPTIONS */}
              {hs && (
                <div className="remote-section">
                  <span className="opt-label">HIGH STAKES OPTIONS</span>
                  <div className="remote-opt-row">
                    <div className="seg-group">
                      {[
                        [5, '5Q'],
                        [7, '7Q'],
                        [10, '10Q'],
                      ].map(([rounds, label]) => (
                        <button
                          key={String(rounds)}
                          type="button"
                          className={`seg-btn ${hs.options.total_rounds === rounds ? 'active' : ''}`}
                          onClick={() => void send('host.set_options', { total_rounds: rounds })}
                        >
                          {label}
                        </button>
                      ))}
                    </div>
                    <div className="seg-group">
                      {[
                        [25, '25s'],
                        [35, '35s'],
                        [0, '∞'],
                      ].map(([sec, label]) => (
                        <button
                          key={String(sec)}
                          type="button"
                          className={`seg-btn ${hs.options.guess_timer_sec === sec ? 'active' : ''}`}
                          onClick={() => void send('host.set_options', { hs_guess_timer_sec: sec })}
                        >
                          {label}
                        </button>
                      ))}
                    </div>
                  </div>
                  <div className="opt-toggles">
                    <label className="toggle-pill">
                      <input
                        type="checkbox"
                        checked={hs.options.skip_intro}
                        onChange={(e) => void send('host.set_options', { skip_intro: e.target.checked })}
                      />
                      <span>Skip Briefing Video</span>
                    </label>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost btn-block"
                    onClick={() =>
                      void send('party.briefing_control', {
                        action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                        game_id: 'highstakes',
                      })
                    }
                  >
                    {party.tv_overlay === 'briefing'
                      ? '✕ Close Video Briefing on TV'
                      : '🎬 Play Video Briefing on TV'}
                  </button>
                </div>
              )}

              <button
                type="button"
                className="btn-primary btn-block btn-lg"
                disabled={
                  (dd && dd.players.length < 3) ||
                  (sa && sa.players.length < 5) ||
                  (sp && sp.players.length < 2) ||
                  (cg && cg.players.length < 2) ||
                  (wt && wt.players.length < 3) ||
                  (rs && rs.players.length < 2) ||
                  (xl && xl.players.length < 2) ||
                  (ch && ch.players.length < 4) ||
                  (lc && lc.players.length < 3) ||
                  (ms && ms.players.length < 3) ||
                  (hs && hs.players.length < 3)
                }
                onClick={() => void send('host.start_game')}
              >
                {dd && dd.players.length < 3
                  ? `Need ${3 - dd.players.length} More to Start`
                  : sa && sa.players.length < 5
                    ? `Need ${5 - sa.players.length} More to Start`
                    : sp && sp.players.length < 2
                      ? `Need ${2 - sp.players.length} More to Start`
                      : cg && cg.players.length < 2
                        ? `Need ${2 - cg.players.length} More to Start`
                        : wt && wt.players.length < 3
                          ? `Need ${3 - wt.players.length} More to Start`
                          : rs && rs.players.length < 2
                            ? `Need ${2 - rs.players.length} More to Start`
                            : xl && xl.players.length < 2
                              ? `Need ${2 - xl.players.length} More to Start`
                              : ch && ch.players.length < 4
                                ? `Need ${4 - ch.players.length} More to Start`
                                : lc && lc.players.length < 3
                                  ? `Need ${3 - lc.players.length} More to Start`
                                  : ms && ms.players.length < 3
                                    ? `Need ${3 - ms.players.length} More to Start`
                                    : hs && hs.players.length < 3
                                      ? `Need ${3 - hs.players.length} More to Start`
                                      : 'LAUNCH MATCH ▸'}
              </button>
            </>
          )}

          {/* INTRO CONTROLS */}
          {phase === 'intro' && !hasVideoBriefing && (
            <div className="remote-overlay-row">
              <button type="button" className="btn-ghost btn-block" onClick={() => void send('host.skip_intro')}>
                Skip Intro
              </button>
              <button type="button" className="btn-primary btn-block" onClick={() => void send('host.advance_intro')}>
                Next Slide ▸
              </button>
            </div>
          )}
          {phase === 'intro' && hasVideoBriefing && (
            <div className="remote-overlay-row">
              <button
                type="button"
                className="btn-ghost btn-block"
                onClick={() => void send('party.briefing_control', { action: 'toggle' })}
              >
                {party.briefing?.playing ? '⏸ Pause TV Video' : '▶ Play TV Video'}
              </button>
              <button type="button" className="btn-primary btn-block" onClick={() => void send('host.skip_intro')}>
                Skip Briefing ▸
              </button>
            </div>
          )}

          {/* DEAD DROP PHASE-SPECIFIC HOST ACTIONS */}
          {dd && dd.phase === 'clue_turn' && dd.options.clue_mode === 'voice' && (
            <button type="button" className="btn-primary btn-block" onClick={() => void send('host.advance_clue')}>
              Advance Spoken Turn ▸
            </button>
          )}
          {dd && dd.phase === 'debate' && (
            <button type="button" className="btn-danger btn-block btn-lg" onClick={() => void send('host.start_vote')}>
              START BURN VOTE ON TV ▸
            </button>
          )}
          {dd && dd.phase === 'vote' && dd.options.vote_mode === 'live' && (
            <button
              type="button"
              className="btn-ghost btn-block"
              disabled={!dd.votes || Object.keys(dd.votes).length === 0}
              onClick={() => void send('host.lock_vote')}
            >
              Lock Live Votes Early
            </button>
          )}
          {dd && dd.phase === 'round_summary' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              {dd.overtime ? 'LAUNCH OVERTIME ROUND ▸' : 'START NEXT ROUND ▸'}
            </button>
          )}

          {/* SPECTRUM DIAL PHASE-SPECIFIC HOST ACTIONS */}
          {sp && sp.phase === 'psychic_clue' && !sp.options.typed_clues && (
            <button type="button" className="btn-primary btn-block" onClick={() => void send('host.advance_clue')}>
              Broadcaster Spoke — Open Dial ▸
            </button>
          )}
          {sp && sp.phase === 'dial_turn' && (
            <button type="button" className="btn-primary btn-block" onClick={() => void send('host.lock_dial')}>
              Lock Dial Now ▸
            </button>
          )}
          {sp && sp.phase === 'rival_bet' && (
            <div className="remote-overlay-row">
              <button type="button" className="btn-ghost btn-block" onClick={() => void send('host.bet_side', { side: 'left' })}>
                ◀ Override Bet Left
              </button>
              <button type="button" className="btn-ghost btn-block" onClick={() => void send('host.bet_side', { side: 'right' })}>
                Override Bet Right ▶
              </button>
            </div>
          )}
          {sp && sp.phase === 'round_reveal' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              {sp.catch_up_triggered ? 'LAUNCH CATCH-UP TURN ▸' : 'NEXT TURN ▸'}
            </button>
          )}

          {/* CIPHER GRID PHASE-SPECIFIC HOST ACTIONS */}
          {cg && cg.phase === 'guess_turn' && (
            <button type="button" className="btn-ghost btn-block" onClick={() => void send('host.pass_turn')}>
              End Current Guessing Turn ▸
            </button>
          )}

          {/* WIRETAP PHASE-SPECIFIC HOST ACTIONS */}
          {wt && wt.phase === 'round_reveal' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              START ROUND {wt.round_number + 1} ▸
            </button>
          )}

          {/* ROW SIX PHASE-SPECIFIC HOST ACTIONS */}
          {rs && rs.phase === 'hand_summary' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              DEAL HAND {rs.hand_number + 1} ▸
            </button>
          )}

          {/* X-LINE PHASE-SPECIFIC HOST ACTIONS */}
          {xl && xl.phase === 'round_summary' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              DEAL ROUND {xl.round_number + 1} ▸
            </button>
          )}

          {/* CANCELLATION HEARTS PHASE-SPECIFIC HOST ACTIONS */}
          {ch && ch.phase === 'trick_result' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              {ch.trick_number >= ch.total_tricks ? 'SCORE HAND ▸' : 'NEXT TRICK ▸'}
            </button>
          )}
          {ch && ch.phase === 'hand_summary' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              DEAL HAND {ch.hand_number + 1} ▸
            </button>
          )}

          {/* LAST CLUE STANDING PHASE-SPECIFIC HOST ACTIONS */}
          {lc && lc.phase === 'review_clues' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.lc_approve_review')}>
              SEND SURVIVORS TO TV ▸
            </button>
          )}
          {lc && lc.phase === 'guess' && (
            <button type="button" className="btn-ghost btn-block" onClick={() => void send('host.lc_pass_guess')}>
              ✋ Override Pass Safely
            </button>
          )}
          {lc && lc.phase === 'round_result' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              {lc.deck_remaining === 0 ? 'VIEW FINAL SCORE ▸' : 'NEXT MYSTERY CARD ▸'}
            </button>
          )}

          {/* MIDNIGHT SWAP PHASE-SPECIFIC HOST ACTIONS */}
          {ms && (ms.phase === 'deal_peek' || ms.phase === 'night') && (
            <button type="button" className="btn-ghost btn-block" onClick={() => void send('host.ms_advance_night')}>
              {ms.phase === 'deal_peek' ? 'Begin Night Now ▸' : 'Skip / Advance Night Step ▸'}
            </button>
          )}
          {ms && ms.phase === 'day_debate' && (
            <button type="button" className="btn-danger btn-block btn-lg" onClick={() => void send('host.start_vote')}>
              START FINAL VOTE ▸
            </button>
          )}

          {/* HIGH STAKES PHASE-SPECIFIC HOST ACTIONS */}
          {hs && hs.phase === 'guess' && (
            <button type="button" className="btn-ghost btn-block" onClick={() => void send('host.hs_lock_guesses')}>
              Deal Payout Mat Now ▸
            </button>
          )}
          {hs && hs.phase === 'wager' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.hs_lock_wagers')}>
              REVEAL ANSWER NOW ▸
            </button>
          )}
          {hs && hs.phase === 'round_result' && (
            <button type="button" className="btn-primary btn-block btn-lg" onClick={() => void send('host.next_round')}>
              {hs.is_final_round ? 'FINAL STANDINGS ▸' : `DEAL QUESTION ${hs.round_number + 1} ▸`}
            </button>
          )}

          {/* GAME OVER / REVEAL ACTIONS */}
          {(phase === 'game_over' || phase === 'reveal') && (
            <div className="remote-overlay-row">
              <button type="button" className="btn-primary btn-block" onClick={() => void send('host.play_again', { keep_seats: true })}>
                Play Again
              </button>
              <button type="button" className="btn-ghost btn-block" onClick={() => void send('party.return_home')}>
                PartyBox Home
              </button>
            </div>
          )}

          {/* UNIVERSAL TV APPLIANCE CONTROLS */}
          <div className="remote-utility-grid">
            {hasVideoBriefing && phase !== 'intro' && (
              <button
                type="button"
                className={`btn-mini ${party.tv_overlay === 'briefing' ? 'active-pill' : ''}`}
                onClick={() =>
                  void send('party.briefing_control', {
                    action: party.tv_overlay === 'briefing' ? 'close' : 'open',
                    game_id: party.active_game_id,
                  })
                }
              >
                🎬 {party.tv_overlay === 'briefing' ? 'Close Video' : 'TV Briefing'}
              </button>
            )}
            {phase !== 'lobby' && phase !== 'game_over' && (
              <button type="button" className="btn-mini" onClick={() => void send(isPaused ? 'host.resume' : 'host.pause')}>
                {isPaused ? '▶ Resume' : '⏸ Pause'}
              </button>
            )}
            <button
              type="button"
              className="btn-mini"
              onClick={() => void send('party.set_audio', { muted: !party.audio_muted })}
            >
              {party.audio_muted ? '🔇 Unmute TV' : '🔊 Mute TV'}
            </button>
            {phase !== 'lobby' && (
              <button
                type="button"
                className="btn-mini"
                onClick={() =>
                  void send('party.set_tv_overlay', {
                    overlay: party.tv_overlay === 'history' ? 'none' : 'history',
                  })
                }
              >
                📜 {party.tv_overlay === 'history' ? 'Hide Log' : 'TV Log'}
              </button>
            )}
            {phase !== 'lobby' && (
              <button
                type="button"
                className="btn-mini"
                onClick={() =>
                  void send('party.set_tv_overlay', {
                    overlay: party.tv_overlay === 'takeover' ? 'none' : 'takeover',
                  })
                }
              >
                📱 Takeover QR
              </button>
            )}
            <button
              type="button"
              className="btn-mini"
              onClick={() =>
                void send('party.set_tv_overlay', {
                  overlay: party.tv_overlay === 'wifi' ? 'none' : 'wifi',
                })
              }
            >
              📶 {party.tv_overlay === 'wifi' ? 'Hide Wi-Fi' : 'Wi-Fi QR'}
            </button>
            <button
              type="button"
              className={`btn-mini ${showSettings ? 'active-pill' : ''}`}
              onClick={() => setShowSettings((v) => !v)}
            >
              ⚙️ Settings
            </button>
            <button type="button" className="btn-mini danger" onClick={() => void send('party.return_home')}>
              ⌂ PartyBox Home
            </button>
          </div>

          {showSettings && (
            <PhoneSettingsPanel
              party={party}
              send={send}
              onClose={() => setShowSettings(false)}
            />
          )}

          {party.tv_overlay === 'takeover' && (
            <div className="remote-section">
              <span className="opt-label">DISPLAY TAKEOVER QR ON TV FOR:</span>
              <div className="pack-chips">
                {party.players.map((p) => (
                  <button
                    key={p.id}
                    type="button"
                    className="btn-mini"
                    onClick={() => void send('host.create_takeover', { player_id: p.id })}
                  >
                    {p.name}
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </section>
  );
}
