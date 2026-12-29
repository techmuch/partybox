// Shared Requirements Overlay & Mockup Switcher for PartyBox Landing Page Redesign

window.PARTYBOX_REQUIREMENTS = {
  'REQ-SCALE-01': 'Scalable Game Library (8 → 30+ Games): Must cleanly browse 16–30+ games without clipping below the 1440×900 / 1080p TV fold or shrinking cover art into unreadable thumbnails.',
  'REQ-DISCO-02': 'Group-Size & Genre Discovery: Must help a living-room group immediately see which games fit their current player count (e.g., 5 players) and filter by duration or genre.',
  'REQ-HERO-03': 'Meaningful Game Spotlight: Must showcase bespoke cover art, tagline, clear description, player-count fit indicator, How to Play, and direct Launch CTA.',
  'REQ-ZERO-04': 'Zero-Keyboard Raspberry Pi Remote Control: Every focus move, filter switch, overlay, and game launch must be 100% drivable from the Host Phone Remote with zero keyboard/mouse.',
  'REQ-JOIN-05': 'Persistent Party QR & Roster Dock: Latecomers must always see the room code, scannable QR, and live party roster (with 👑 Host badge) without interrupting browsing.',
  'REQ-HOF-06': 'Hall of Fame & Top Players Access: Must provide quick access to persistent top winning players overall and per-game.',
  'REQ-AUDIO-07': 'TV Console Audio & Lounge Controls: Must expose mute/volume control on the TV HUD and Host Remote.',
  'REQ-SURPRISE-08': 'Indecision Breaker ("Surprise Us"): Bonus living-room helper that picks a random game matching the current group size and active filter.',
};

(function initCoordinationOverlay() {
  const page = location.pathname.split('/').pop() || 'coordination.html';

  // Floating navigation & Requirements Overlay toggle pill
  const nav = document.createElement('div');
  nav.className = 'mockup-nav-bar';
  const links = [
    ['coordination.html', 'Matrix'],
    ['concept-a-cinema-rail.html', 'A · Cinema Rail'],
    ['concept-b-console-shelves.html', 'B · Console Shelves'],
    ['concept-c-arcade-wall.html', 'C · Arcade Wall'],
    ['concept-d-phone-remote.html', 'D · Phone Remote'],
  ];

  links.forEach(([href, label]) => {
    const a = document.createElement('a');
    a.href = href;
    a.textContent = label;
    if (page === href) a.classList.add('active');
    nav.appendChild(a);
  });

  const btn = document.createElement('button');
  btn.type = 'button';
  btn.className = 'req-toggle-btn';
  btn.textContent = '◈ Reqs Overlay';
  nav.appendChild(btn);

  document.body.appendChild(nav);

  // Floating tooltip
  const tooltip = document.createElement('div');
  tooltip.className = 'req-tooltip';
  document.body.appendChild(tooltip);

  let badges = [];
  function renderBadges() {
    badges.forEach((b) => b.remove());
    badges = [];
    if (!document.body.classList.contains('req-overlay-on')) return;
    document.querySelectorAll('[data-requirement]').forEach((el) => {
      const code = el.getAttribute('data-requirement');
      const badge = document.createElement('span');
      badge.className = 'req-badge-float';
      badge.textContent = code;
      badge.addEventListener('mouseenter', (ev) => {
        const desc = window.PARTYBOX_REQUIREMENTS[code] || 'PartyBox Landing Page Requirement';
        tooltip.innerHTML = `<strong>${code}</strong>${desc}`;
        tooltip.style.display = 'block';
        tooltip.style.left = Math.min(window.innerWidth - 320, Math.max(12, ev.clientX + 12)) + 'px';
        tooltip.style.top = Math.min(window.innerHeight - 130, Math.max(12, ev.clientY + 14)) + 'px';
      });
      badge.addEventListener('mouseleave', () => {
        tooltip.style.display = 'none';
      });
      el.appendChild(badge);
      badges.push(badge);
    });
  }

  btn.addEventListener('click', () => {
    const on = document.body.classList.toggle('req-overlay-on');
    btn.classList.toggle('active', on);
    btn.textContent = on ? '◈ Reqs: ON' : '◈ Reqs Overlay';
    renderBadges();
  });
})();
