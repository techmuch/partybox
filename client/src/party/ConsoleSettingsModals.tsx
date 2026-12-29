import { useEffect, useState } from 'react';
import type { NetworkInfo, PartyView, WiFiSecurity } from '../types';

interface OverlayProps {
  party: PartyView;
  network: NetworkInfo | null;
  selectedIP: string;
  send: (type: string, payload?: unknown) => Promise<unknown>;
}

function securityLabel(sec: WiFiSecurity): string {
  if (sec === 'nopass') return 'Open Network (No Password)';
  if (sec === 'WEP') return 'WEP';
  return 'WPA / WPA2 / WPA3';
}

export function GuestWiFiOverlay({ party, network, selectedIP, send }: OverlayProps) {
  if (party.tv_overlay !== 'wifi') return null;
  const wifi = party.settings?.wifi;
  const configured = Boolean(party.settings?.wifi_configured);
  const qrBust = encodeURIComponent(party.settings?.updated_at ?? '1');
  const ipQuery = selectedIP ? `?ip=${encodeURIComponent(selectedIP)}` : '';
  const joinBase = network
    ? `http://${selectedIP || network.primary_ip}:${network.port}`
    : window.location.origin;
  const joinURL = `${joinBase}/join/${party.room_code}`;
  const joinQR = `/api/rooms/${party.room_code}/qr.svg${ipQuery}`;
  const wifiQR = `/api/wifi/qr.svg?v=${qrBust}`;

  return (
    <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
      <div className="drawer-card pb-wide-modal wifi-modal" onClick={(e) => e.stopPropagation()}>
        <div className="drawer-head">
          <div>
            <span className="intro-kicker">GUEST ONBOARDING · 2-STEP PHONE CONNECTION</span>
            <h3>📶 CONNECT TO WI-FI &amp; JOIN PARTYBOX</h3>
          </div>
          <button
            type="button"
            className="btn-mini"
            onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
          >
            ✕
          </button>
        </div>

        {!configured ? (
          <div className="wifi-unconfigured-box">
            <div className="wifi-unconfigured-icon">📶</div>
            <h4>Guest Wi-Fi QR Is Not Configured Yet</h4>
            <p className="muted">
              Set your living-room Wi-Fi network name and password once in Settings (from this screen or the Host Phone Remote) to generate an instant camera-scannable QR code for guests.
            </p>
            <button
              type="button"
              className="btn-primary btn-lg"
              onClick={() => void send('party.set_tv_overlay', { overlay: 'settings' })}
            >
              ⚙️ Open Settings to Configure Wi-Fi ▸
            </button>
          </div>
        ) : (
          <div className="wifi-dual-grid">
            <div className="wifi-step-card step-wifi">
              <span className="wifi-step-badge">STEP 1 · JOIN WI-FI</span>
              <div className="qr-frame wifi-qr-frame">
                <img src={wifiQR} alt={`Join Wi-Fi ${wifi?.ssid ?? ''}`} className="qr-img" />
              </div>
              <strong className="wifi-ssid-display">{wifi?.ssid}</strong>
              <span className="wifi-sec-pill">
                {securityLabel(wifi?.security ?? 'WPA')}
                {wifi?.hidden ? ' · Hidden SSID' : ''}
              </span>
              <p className="wifi-step-hint">
                Open your iPhone or Android camera and point at this QR code to connect to Wi-Fi automatically.
              </p>
            </div>

            <div className="wifi-step-arrow" aria-hidden="true">▸</div>

            <div className="wifi-step-card step-join">
              <span className="wifi-step-badge join">STEP 2 · JOIN PARTY</span>
              <div className="qr-frame wifi-qr-frame">
                <img src={joinQR} alt={`Join PartyBox ${party.room_code}`} className="qr-img" />
              </div>
              <strong className="wifi-code-display">{party.room_code}</strong>
              <span className="wifi-url-pill">{joinURL.replace(/^https?:\/\//, '')}</span>
              <p className="wifi-step-hint">
                Once connected to Wi-Fi, scan this code to join the live PartyBox room on your phone!
              </p>
            </div>
          </div>
        )}

        <div className="pb-modal-foot">
          <button
            type="button"
            className="btn-ghost"
            onClick={() => void send('party.set_tv_overlay', { overlay: 'settings' })}
          >
            ⚙️ Edit Wi-Fi Settings
          </button>
          <button
            type="button"
            className="btn-primary"
            onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
          >
            Done
          </button>
        </div>
      </div>
    </div>
  );
}

export function SettingsOverlay({ party, network, selectedIP, send }: OverlayProps) {
  const cur = party.settings?.wifi;
  const [enabled, setEnabled] = useState<boolean>(cur?.enabled ?? true);
  const [ssid, setSsid] = useState<string>(cur?.ssid ?? '');
  const [password, setPassword] = useState<string>(cur?.password ?? '');
  const [security, setSecurity] = useState<WiFiSecurity>(cur?.security ?? 'WPA');
  const [hidden, setHidden] = useState<boolean>(cur?.hidden ?? false);
  const [showPass, setShowPass] = useState<boolean>(false);
  const [saving, setSaving] = useState<boolean>(false);
  const [notice, setNotice] = useState<string>('');
  const [error, setError] = useState<string>('');

  useEffect(() => {
    if (party.tv_overlay === 'settings') {
      setEnabled(cur?.ssid ? Boolean(cur.enabled) : true);
      setSsid(cur?.ssid ?? '');
      setPassword(cur?.password ?? '');
      setSecurity(cur?.security ?? 'WPA');
      setHidden(Boolean(cur?.hidden));
      setNotice('');
      setError('');
    }
  }, [party.tv_overlay, cur?.enabled, cur?.ssid, cur?.password, cur?.security, cur?.hidden]);

  if (party.tv_overlay !== 'settings') return null;

  const configured = Boolean(party.settings?.wifi_configured);
  const qrBust = encodeURIComponent(party.settings?.updated_at ?? '1');

  const handleSave = async () => {
    setError('');
    setNotice('');
    setSaving(true);
    try {
      await send('party.update_settings', {
        wifi: {
          enabled,
          ssid: ssid.trim(),
          password: security === 'nopass' ? '' : password,
          security,
          hidden,
        },
      });
      setNotice(enabled ? 'Wi-Fi QR settings saved! Ready for guests to scan.' : 'Settings saved (Wi-Fi QR disabled).');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to save settings');
    } finally {
      setSaving(false);
    }
  };

  const handleClear = async () => {
    setError('');
    setNotice('');
    setSaving(true);
    try {
      await send('party.update_settings', {
        wifi: {
          enabled: false,
          ssid: '',
          password: '',
          security: 'WPA',
          hidden: false,
        },
      });
      setSsid('');
      setPassword('');
      setSecurity('WPA');
      setHidden(false);
      setEnabled(true);
      setNotice('Saved Wi-Fi credentials cleared.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to clear Wi-Fi settings');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}>
      <div className="drawer-card pb-wide-modal settings-modal" onClick={(e) => e.stopPropagation()}>
        <div className="drawer-head">
          <div>
            <span className="intro-kicker">SYSTEM OWNER CONFIGURATION · SAVED IN SETTINGS.YAML</span>
            <h3>⚙️ PARTYBOX CONSOLE SETTINGS</h3>
          </div>
          <button
            type="button"
            className="btn-mini"
            onClick={() => void send('party.set_tv_overlay', { overlay: 'none' })}
          >
            ✕
          </button>
        </div>

        <div className="settings-grid">
          {/* Left Column: Guest Wi-Fi Form */}
          <div className="settings-form-col">
            <div className="settings-section-head">
              <strong>📶 Guest Wi-Fi QR Code</strong>
              <label className="toggle-pill">
                <input
                  type="checkbox"
                  checked={enabled}
                  onChange={(e) => setEnabled(e.target.checked)}
                />
                <span>{enabled ? 'Enabled' : 'Disabled'}</span>
              </label>
            </div>
            <p className="muted settings-help">
              Configure your living-room Wi-Fi once so players can scan a QR code on the TV to connect before joining PartyBox. On a headless Raspberry Pi, you can also enter this from the Host Phone Remote!
            </p>

            <label className="settings-field">
              <span className="opt-label">WI-FI NETWORK NAME (SSID)</span>
              <input
                type="text"
                className="settings-input"
                placeholder="e.g., LivingRoom-5G"
                value={ssid}
                onChange={(e) => setSsid(e.target.value)}
                autoComplete="off"
              />
            </label>

            <div className="settings-field">
              <span className="opt-label">SECURITY TYPE</span>
              <div className="seg-group">
                {(
                  [
                    ['WPA', 'WPA / WPA2 / WPA3'],
                    ['WEP', 'WEP'],
                    ['nopass', 'Open (None)'],
                  ] as [WiFiSecurity, string][]
                ).map(([sec, label]) => (
                  <button
                    key={sec}
                    type="button"
                    className={`seg-btn ${security === sec ? 'active' : ''}`}
                    onClick={() => setSecurity(sec)}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>

            {security !== 'nopass' && (
              <label className="settings-field">
                <span className="opt-label">WI-FI PASSWORD</span>
                <div className="settings-pass-row">
                  <input
                    type={showPass ? 'text' : 'password'}
                    className="settings-input"
                    placeholder="Enter Wi-Fi passphrase"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    autoComplete="off"
                  />
                  <button
                    type="button"
                    className="btn-mini"
                    onClick={() => setShowPass((v) => !v)}
                  >
                    {showPass ? 'Hide' : 'Show'}
                  </button>
                </div>
              </label>
            )}

            <label className="toggle-pill settings-hidden-toggle">
              <input
                type="checkbox"
                checked={hidden}
                onChange={(e) => setHidden(e.target.checked)}
              />
              <span>Hidden Network (SSID is not broadcast)</span>
            </label>

            {error && <div className="settings-msg error">{error}</div>}
            {notice && <div className="settings-msg ok">{notice}</div>}

            <div className="settings-actions">
              <button
                type="button"
                className="btn-primary"
                disabled={saving}
                onClick={() => void handleSave()}
              >
                {saving ? 'Saving...' : 'Save Wi-Fi Settings'}
              </button>
              <button
                type="button"
                className="btn-ghost"
                disabled={saving}
                onClick={() => void handleClear()}
              >
                Clear Wi-Fi
              </button>
            </div>
          </div>

          {/* Right Column: Live QR Preview & System Info */}
          <div className="settings-preview-col">
            <div className="settings-preview-card">
              <span className="opt-label">LIVE WI-FI QR PREVIEW</span>
              {configured ? (
                <>
                  <div className="qr-frame settings-qr-frame">
                    <img
                      src={`/api/wifi/qr.svg?v=${qrBust}`}
                      alt="Guest Wi-Fi QR preview"
                      className="qr-img"
                    />
                  </div>
                  <strong className="settings-preview-ssid">{party.settings?.wifi.ssid}</strong>
                  <span className="wifi-sec-pill">
                    {securityLabel(party.settings?.wifi.security ?? 'WPA')}
                    {party.settings?.wifi.hidden ? ' · Hidden' : ''}
                  </span>
                  <button
                    type="button"
                    className="btn-primary btn-block"
                    onClick={() => void send('party.set_tv_overlay', { overlay: 'wifi' })}
                  >
                    📶 Show Fullscreen Wi-Fi + Join QR ▸
                  </button>
                </>
              ) : (
                <div className="settings-preview-empty">
                  <span>📶</span>
                  <p className="muted">
                    Save your Wi-Fi network details to preview the scannable Guest Wi-Fi QR code here.
                  </p>
                </div>
              )}
            </div>

            <div className="settings-sys-card">
              <span className="opt-label">CONSOLE INFO</span>
              <div className="settings-sys-row">
                <span>Version</span>
                <strong>v{party.version}</strong>
              </div>
              <div className="settings-sys-row">
                <span>LAN Address</span>
                <strong>
                  {selectedIP || network?.primary_ip || '127.0.0.1'}
                  {network?.port ? `:${network.port}` : ''}
                </strong>
              </div>
              {party.settings?.settings_path && (
                <div className="settings-sys-row path">
                  <span>Config File</span>
                  <code>{party.settings.settings_path}</code>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

interface PhoneSettingsPanelProps {
  party: PartyView;
  send: (type: string, payload?: unknown) => Promise<unknown>;
  onClose?: () => void;
}

export function PhoneSettingsPanel({ party, send, onClose }: PhoneSettingsPanelProps) {
  const cur = party.settings?.wifi;
  const [enabled, setEnabled] = useState<boolean>(cur?.ssid ? Boolean(cur.enabled) : true);
  const [ssid, setSsid] = useState<string>(cur?.ssid ?? '');
  const [password, setPassword] = useState<string>(cur?.password ?? '');
  const [security, setSecurity] = useState<WiFiSecurity>(cur?.security ?? 'WPA');
  const [hidden, setHidden] = useState<boolean>(Boolean(cur?.hidden));
  const [showPass, setShowPass] = useState<boolean>(false);
  const [saving, setSaving] = useState<boolean>(false);
  const [notice, setNotice] = useState<string>('');
  const [error, setError] = useState<string>('');

  useEffect(() => {
    setEnabled(cur?.ssid ? Boolean(cur.enabled) : true);
    setSsid(cur?.ssid ?? '');
    setPassword(cur?.password ?? '');
    setSecurity(cur?.security ?? 'WPA');
    setHidden(Boolean(cur?.hidden));
  }, [cur?.enabled, cur?.ssid, cur?.password, cur?.security, cur?.hidden]);

  const handleSave = async () => {
    setError('');
    setNotice('');
    setSaving(true);
    try {
      await send('party.update_settings', {
        wifi: {
          enabled,
          ssid: ssid.trim(),
          password: security === 'nopass' ? '' : password,
          security,
          hidden,
        },
      });
      setNotice('Saved! Guest Wi-Fi QR is ready to show on the TV.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to save settings');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="remote-section phone-settings-panel">
      <div className="remote-row-between">
        <span className="opt-label">⚙️ GUEST WI-FI QR SETTINGS</span>
        {onClose && (
          <button type="button" className="btn-mini" onClick={onClose}>
            ✕
          </button>
        )}
      </div>

      <label className="toggle-pill" style={{ marginBottom: '0.5rem' }}>
        <input
          type="checkbox"
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
        />
        <span>{enabled ? 'Wi-Fi QR Enabled' : 'Wi-Fi QR Disabled'}</span>
      </label>

      <label className="settings-field">
        <span className="opt-label">NETWORK NAME (SSID)</span>
        <input
          type="text"
          className="settings-input"
          placeholder="e.g., HomeWiFi-5G"
          value={ssid}
          onChange={(e) => setSsid(e.target.value)}
          autoComplete="off"
        />
      </label>

      <div className="settings-field">
        <span className="opt-label">SECURITY</span>
        <div className="seg-group">
          {(
            [
              ['WPA', 'WPA/2/3'],
              ['WEP', 'WEP'],
              ['nopass', 'Open'],
            ] as [WiFiSecurity, string][]
          ).map(([sec, label]) => (
            <button
              key={sec}
              type="button"
              className={`seg-btn ${security === sec ? 'active' : ''}`}
              onClick={() => setSecurity(sec)}
            >
              {label}
            </button>
          ))}
        </div>
      </div>

      {security !== 'nopass' && (
        <label className="settings-field">
          <span className="opt-label">PASSWORD</span>
          <div className="settings-pass-row">
            <input
              type={showPass ? 'text' : 'password'}
              className="settings-input"
              placeholder="Wi-Fi password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="off"
            />
            <button type="button" className="btn-mini" onClick={() => setShowPass((v) => !v)}>
              {showPass ? 'Hide' : 'Show'}
            </button>
          </div>
        </label>
      )}

      <label className="toggle-pill" style={{ marginBottom: '0.5rem' }}>
        <input
          type="checkbox"
          checked={hidden}
          onChange={(e) => setHidden(e.target.checked)}
        />
        <span>Hidden Network</span>
      </label>

      {error && <div className="settings-msg error">{error}</div>}
      {notice && <div className="settings-msg ok">{notice}</div>}

      <div className="remote-overlay-row" style={{ marginTop: '0.4rem' }}>
        <button
          type="button"
          className="btn-primary btn-block"
          disabled={saving}
          onClick={() => void handleSave()}
        >
          {saving ? 'Saving...' : 'Save Wi-Fi'}
        </button>
        {party.settings?.wifi_configured && (
          <button
            type="button"
            className="btn-ghost btn-block"
            onClick={() =>
              void send('party.set_tv_overlay', {
                overlay: party.tv_overlay === 'wifi' ? 'none' : 'wifi',
              })
            }
          >
            {party.tv_overlay === 'wifi' ? 'Hide TV QR' : '📶 Show on TV'}
          </button>
        )}
      </div>
    </div>
  );
}
