import { useEffect, useState } from 'react';
import { apiGetVersion } from '../net/client';
import type { UpgradeInfo } from '../types';

interface UpgradeBannerProps {
  upgrade?: UpgradeInfo;
  currentVersion?: string;
  bootId?: string;
  restarting: boolean;
  restartingVersion?: string;
  onConfirmRestart: () => void;
}

export function UpgradeBanner({
  upgrade,
  currentVersion,
  bootId,
  restarting,
  restartingVersion,
  onConfirmRestart,
}: UpgradeBannerProps) {
  const [dismissedAt, setDismissedAt] = useState<string>('');
  const [pollStatus, setPollStatus] = useState('Restarting PartyBox server…');

  // Once a restart starts (triggered by ANY screen!), poll /api/version until
  // the new server boots with a fresh boot_id, then automatically reload!
  useEffect(() => {
    if (!restarting) return;
    let cancelled = false;
    let sawDown = false;
    setPollStatus('Restarting PartyBox server…');

    const poll = async () => {
      while (!cancelled) {
        await new Promise((r) => window.setTimeout(r, 450));
        if (cancelled) return;
        try {
          const info = await apiGetVersion();
          if (cancelled) return;
          if ((bootId && info.boot_id && info.boot_id !== bootId) || sawDown) {
            setPollStatus(`Upgraded to v${info.version} — reloading screen…`);
            window.setTimeout(() => {
              if (cancelled) return;
              // After a server restart, in-memory rooms are fresh — send TV to /
              // to auto-create a fresh room and phones to /join to scan/enter it.
              if (window.location.pathname.startsWith('/tv')) {
                window.location.replace('/');
              } else if (window.location.pathname.startsWith('/join')) {
                window.location.replace('/join');
              } else {
                window.location.reload();
              }
            }, 250);
            return;
          }
        } catch {
          sawDown = true;
          setPollStatus('Waiting for upgraded PartyBox server to boot…');
        }
      }
    };
    void poll();
    return () => {
      cancelled = true;
    };
  }, [restarting, bootId]);

  // Full-screen graceful auto-reload overlay on TV and ALL Phones
  if (restarting) {
    return (
      <div className="modal-backdrop upgrade-backdrop" role="dialog" aria-modal="true">
        <div className="drawer-card upgrade-modal">
          <div className="upgrade-icon">⚡</div>
          <span className="intro-kicker">UPGRADE IN PROGRESS</span>
          <h2>Restarting PartyBox…</h2>
          <p className="muted">
            {restartingVersion
              ? `Booting PartyBox v${restartingVersion}. Every TV and phone will reload automatically.`
              : 'Every TV and connected phone will reload automatically as soon as the server is back.'}
          </p>
          <div className="upgrade-status-pill">{pollStatus}</div>
        </div>
      </div>
    );
  }

  if (!upgrade?.available) return null;

  const stamp = upgrade.detected_at || upgrade.new_version || 'detected';
  const isDismissed = dismissedAt === stamp;

  if (isDismissed) {
    return (
      <button
        type="button"
        className="upgrade-float-pill"
        onClick={() => setDismissedAt('')}
      >
        ⚡ Update Ready{upgrade.new_version ? ` (v${upgrade.new_version})` : ''} — Restart
      </button>
    );
  }

  return (
    <div className="modal-backdrop upgrade-backdrop" role="dialog" aria-modal="true">
      <div className="drawer-card upgrade-modal">
        <div className="upgrade-icon">⚡</div>
        <span className="intro-kicker">NEW PARTYBOX BINARY INSTALLED</span>
        <h2>Restart to Finish Upgrade?</h2>
        <div className="upgrade-version-compare">
          <span className="ver-old">v{upgrade.current_version || currentVersion || 'current'}</span>
          <span className="ver-arrow">→</span>
          <span className="ver-new">{upgrade.new_version ? `v${upgrade.new_version}` : 'New Version'}</span>
        </div>
        <p className="muted">
          Selecting <strong>Yes</strong> will restart the PartyBox server and automatically reload the TV and all connected phones.
        </p>
        <div className="upgrade-actions">
          <button
            type="button"
            className="btn-ghost"
            onClick={() => setDismissedAt(stamp)}
          >
            Later
          </button>
          <button
            type="button"
            className="btn-primary btn-lg"
            onClick={onConfirmRestart}
          >
            YES — RESTART ALL ▸
          </button>
        </div>
      </div>
    </div>
  );
}
