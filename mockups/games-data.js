// Realistic 16-Game PartyBox Catalog for Scalability Mockups:
// - 8 LIVE bundled games (using real PartyBox cover SVG artwork)
// - 8 UPCOMING expansion games from docs/game-ideas.md (custom SVG data-URI covers)

function makeCoverSVG(bg1, bg2, accent, title, subtitle, motifSVG) {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 480 300">
    <defs>
      <radialGradient id="g" cx="50%" cy="35%" r="78%">
        <stop offset="0%" stop-color="${bg1}"/>
        <stop offset="100%" stop-color="${bg2}"/>
      </radialGradient>
    </defs>
    <rect width="480" height="300" fill="url(#g)"/>
    ${motifSVG}
    <rect x="0" y="208" width="480" height="92" fill="#05070c" fill-opacity="0.88"/>
    <text x="26" y="250" fill="${accent}" font-family="system-ui,sans-serif" font-size="30" font-weight="900" letter-spacing="3">${title}</text>
    <text x="28" y="276" fill="#94a3b8" font-family="ui-monospace,monospace" font-size="11.5" font-weight="700" letter-spacing="1.6">${subtitle}</text>
  </svg>`;
  return 'data:image/svg+xml;charset=UTF-8,' + encodeURIComponent(svg);
}

window.PARTYBOX_PLAYERS = [
  { id: 'p1', name: 'David', isHost: true, color: '#f59e0b', initials: 'DA' },
  { id: 'p2', name: 'Brennan', isHost: false, color: '#10b981', initials: 'BR' },
  { id: 'p3', name: 'Maya', isHost: false, color: '#38bdf8', initials: 'MA' },
  { id: 'p4', name: 'Rook', isHost: false, color: '#fb7185', initials: 'RO' },
  { id: 'p5', name: 'Elena', isHost: false, color: '#a78bfa', initials: 'EL' },
];

window.PARTYBOX_QR_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 29 29" shape-rendering="crispEdges">
  <rect width="29" height="29" fill="#fff"/>
  <path fill="#0b101b" d="M2 2h7v7H2zM3 3v5h5V3zM4 4h3v3H4zM20 2h7v7h-7zM21 3v5h5V3zM22 4h3v3h-3zM2 20h7v7H2zM3 21v5h5v-5zM4 22h3v3H4zM11 2h2v2h-2zM15 2h2v4h-2zM11 6h2v3h-2zM14 7h4v2h-4zM11 11h3v2h-3zM16 11h3v3h-3zM21 11h2v3h-2zM25 11h2v2h-2zM2 11h4v2H2zM8 11h2v4H8zM3 15h3v3H3zM11 15h4v3h-4zM17 16h3v2h-3zM22 16h5v2h-5zM11 20h2v3h-2zM15 20h3v2h-3zM20 20h3v3h-3zM25 20h2v4h-2zM13 24h3v3h-3zM18 24h4v3h-4zM24 25h3v2h-3z"/>
</svg>`;

window.PARTYBOX_GAMES = [
  // --- 8 LIVE BUNDLED GAMES ---
  {
    id: 'deaddrop',
    title: 'DEAD DROP',
    tagline: 'One Mole. Sixteen Words. Live Countdown Burn Vote.',
    description: 'Operatives share one classified Target inside a 4×4 Cover Grid and speak a single-word Signal clockwise around the room. One hidden Mole bluffs to survive the live countdown Burn Vote—or cracks the Target to escape.',
    minPlayers: 3, maxPlayers: 8, duration: '15 min', quick: true,
    category: 'word', status: 'installed', featured: true,
    tags: ['Word Bluffing', 'Social Deduction', 'Live Vote'],
    accent: '#f59e0b',
    cover: '../client/public/art/cover-deaddrop.svg',
    champ: { name: 'Maya', wins: 6, rate: '67%' },
  },
  {
    id: 'secretai',
    title: 'SECRET AI',
    tagline: 'Align the Mainframe—Before the Rogue AI Gains Root Access.',
    description: 'Human engineers race to deploy 5 Safety Patches while hidden Synthetics maneuver in secret to push 6 Autonomy Overrides—or trick the council into electing The Secret AI as Chief Architect.',
    minPlayers: 5, maxPlayers: 10, duration: '35 min', quick: false,
    category: 'deduction', status: 'installed', featured: true,
    tags: ['Hidden Roles', 'Political Intrigue', 'Admin Powers'],
    accent: '#0ea5e9',
    cover: '../client/public/art/cover-secretai.svg',
    champ: { name: 'David', wins: 5, rate: '63%' },
  },
  {
    id: 'spectrum',
    title: 'SPECTRUM DIAL',
    tagline: 'Tune the Mind. Crack the Signal. Beat the Shutter.',
    description: 'One Broadcaster sees a hidden frequency on a 180° binary spectrum and speaks ONE clue. Teammates sweep the live oscilloscope dial on the TV while rivals bet LEFT or RIGHT before the brass shutter opens.',
    minPlayers: 2, maxPlayers: 10, duration: '20 min', quick: true,
    category: 'word', status: 'installed', featured: true,
    tags: ['Telepathy Party', 'Team Clash', '2–3p Co-op'],
    accent: '#14b8a6',
    cover: '../client/public/art/cover-spectrum.svg',
    champ: { name: 'Elena', wins: 7, rate: '70%' },
  },
  {
    id: 'ciphergrid',
    title: 'CIPHER GRID',
    tagline: 'Two Handlers. Twenty-Five Codenames. One Fatal Blackout.',
    description: 'Split into Crimson and Cobalt Cells across a 5×5 matrix of 25 codenames. Handlers transmit one clue word + count while Field Agents mark live picks on the TV without triggering The Blackout.',
    minPlayers: 2, maxPlayers: 10, duration: '20 min', quick: true,
    category: 'word', status: 'installed', featured: false,
    tags: ['Team Wordplay', '5×5 Key Matrix', 'Co-op'],
    accent: '#ef4444',
    cover: '../client/public/art/cover-ciphergrid.svg',
    champ: { name: 'Brennan', wins: 4, rate: '57%' },
  },
  {
    id: 'wiretap',
    title: 'WIRETAP',
    tagline: 'Encode to Your Allies. Crack Your Rivals. Guard the Pattern.',
    description: 'Two rival cryptology stations guard 4 secret Keywords on their phones. Encryptors transmit 3 clues for a 3-digit code—clear for teammates, cryptic enough that rivals watching the TV Dossier Wall can’t intercept.',
    minPlayers: 3, maxPlayers: 8, duration: '25 min', quick: false,
    category: 'deduction', status: 'installed', featured: false,
    tags: ['Code Cracking', 'Dossier Wall', '3p Solo'],
    accent: '#10b981',
    cover: '../client/public/art/cover-wiretap.svg',
    champ: { name: 'Rook', wins: 4, rate: '66%' },
  },
  {
    id: 'rowsix',
    title: 'ROW SIX',
    tagline: 'Play Simultaneously. Dodge the 6th Slot. Dodge the Bolts.',
    description: 'Everyone secretly picks 1 Power Cell (1–104) simultaneously. Cards flip onto 4 ascending TV rows—land in the 6th slot and OVERLOAD, absorbing all 5 cards and their Hazard Bolts. Lowest score wins!',
    minPlayers: 2, maxPlayers: 10, duration: '15 min', quick: true,
    category: 'card', status: 'installed', featured: false,
    tags: ['Simultaneous Cards', 'Take 5', 'Push Your Luck'],
    accent: '#ec4899',
    cover: '../client/public/art/cover-rowsix.svg',
    champ: { name: 'David', wins: 5, rate: '55%' },
  },
  {
    id: 'xline',
    title: 'X-LINE',
    tagline: 'Variable 3·4·5 Lanes. Personal X-Line. Fear the 2× Surge.',
    description: 'Tight 2–4 player tactical evolution of Take 5: race to empty your 8-card hand across 3 shrinking center lanes (cap 3, 4, 5). Feed your personal ascending X-Line or shatter it for DOUBLE bolts!',
    minPlayers: 2, maxPlayers: 4, duration: '15 min', quick: true,
    category: 'card', status: 'installed', featured: false,
    tags: ['Take a Number', 'Personal X-Row', '2× Surge'],
    accent: '#8b5cf6',
    cover: '../client/public/art/cover-xline.svg',
    champ: { name: 'Maya', wins: 3, rate: '75%' },
  },
  {
    id: 'cancelhearts',
    title: 'CANCELLATION HEARTS',
    tagline: 'Two Decks. Identical Cards Cancel Out. Survive the Pot.',
    description: 'Double-deck Hearts chaos for 4–10 players! Shuffle 104 cards together and pass 3—whenever two identical cards hit the same trick, BOTH CANCEL OUT (while their penalty points still hurt!).',
    minPlayers: 4, maxPlayers: 10, duration: '25 min', quick: false,
    category: 'card', status: 'installed', featured: true,
    tags: ['Double-Deck Hearts', 'Pair Cancellation', 'Carry-Over Pot'],
    accent: '#e11d48',
    cover: '../client/public/art/cover-cancelhearts.svg',
    champ: { name: 'Elena', wins: 3, rate: '60%' },
  },

  // --- 8 UPCOMING EXPANSION GAMES (from docs/game-ideas.md — demonstrating 16+ library scale!) ---
  {
    id: 'fakestroke',
    title: 'FAKE STROKE',
    tagline: 'One Brushstroke Each. One Blind Impostor on Canvas.',
    description: 'Everyone shares a secret drawing prompt except one Fake Artist. Take turns adding a single continuous phone brushstroke streamed live to the TV easel before voting out the impostor!',
    minPlayers: 4, maxPlayers: 10, duration: '15 min', quick: true,
    category: 'creative', status: 'concept', featured: false,
    tags: ['Drawing Deduction', 'Touchscreen Canvas', 'Live Vote'],
    accent: '#f97316',
    cover: makeCoverSVG('#431407', '#0c0a09', '#fb923c', 'FAKE STROKE', '4–10 PLAYERS  ·  1 STROKE EACH  ·  LIVE CANVAS',
      `<rect x="70" y="24" width="340" height="168" rx="14" fill="#1c1917" stroke="#fb923c" stroke-opacity="0.45" stroke-width="2"/>
       <path d="M115 145 C150 55, 220 55, 255 135 S345 140, 365 65" fill="none" stroke="#38bdf8" stroke-width="8" stroke-linecap="round"/>
       <path d="M170 72 Q240 160 325 96" fill="none" stroke="#f43f5e" stroke-width="7" stroke-linecap="round" stroke-dasharray="10 8"/>
       <circle cx="325" cy="96" r="10" fill="#fde047"/>`),
    champ: null,
  },
  {
    id: 'crimeboard',
    title: 'CRIME BOARD',
    tagline: 'Silent Forensics. Red String. One Perfect Alibi.',
    description: 'The hidden Murderer picks 1 Means and 1 Trace Clue from 40+ evidence tiles while the silent Forensic Scientist drops scene markers on the noir TV evidence board to expose them.',
    minPlayers: 4, maxPlayers: 12, duration: '25 min', quick: false,
    category: 'deduction', status: 'concept', featured: false,
    tags: ['Forensics Noir', 'Evidence Board', '4–12 Players'],
    accent: '#dc2626',
    cover: makeCoverSVG('#3b0a14', '#09090b', '#f87171', 'CRIME BOARD', '4–12 PLAYERS  ·  NOIR CSI  ·  EVIDENCE WALL',
      `<line x1="115" y1="68" x2="240" y2="128" stroke="#ef4444" stroke-width="3"/>
       <line x1="240" y1="128" x2="365" y2="62" stroke="#ef4444" stroke-width="3"/>
       <rect x="75" y="34" width="82" height="62" rx="8" fill="#18181b" stroke="#94a3b8"/>
       <rect x="198" y="96" width="84" height="66" rx="8" fill="#18181b" stroke="#f59e0b" stroke-width="2"/>
       <rect x="322" y="30" width="82" height="62" rx="8" fill="#18181b" stroke="#94a3b8"/>
       <circle cx="115" cy="68" r="6" fill="#ef4444"/><circle cx="240" cy="128" r="6" fill="#fde047"/><circle cx="365" cy="62" r="6" fill="#ef4444"/>`),
    champ: null,
  },
  {
    id: 'lastclue',
    title: 'LAST CLUE STANDING',
    tagline: 'Co-op Wordplay Where Duplicate Clues Zap Each Other.',
    description: 'Everyone secretly writes ONE clue word to help the active Guesser name a mystery word—but any identical or root-matching clues explode and vanish before the Guesser ever sees them!',
    minPlayers: 3, maxPlayers: 8, duration: '15 min', quick: true,
    category: 'word', status: 'concept', featured: false,
    tags: ['Co-op Word', 'Collision Zap', 'Zero Downtime'],
    accent: '#eab308',
    cover: makeCoverSVG('#3f2e06', '#09090b', '#fde047', 'LAST CLUE STANDING', '3–8 PLAYERS  ·  CO-OP  ·  DUPLICATES ZAP!',
      `<rect x="44" y="54" width="114" height="58" rx="10" fill="#1e293b" stroke="#38bdf8" stroke-width="2"/>
       <text x="101" y="90" fill="#fff" font-family="ui-monospace,monospace" font-size="18" font-weight="900" text-anchor="middle">ORBIT</text>
       <rect x="183" y="54" width="114" height="58" rx="10" fill="#450a0a" stroke="#ef4444" stroke-width="2"/>
       <text x="240" y="90" fill="#fca5a5" font-family="ui-monospace,monospace" font-size="18" font-weight="900" text-anchor="middle" text-decoration="line-through">MOON</text>
       <rect x="322" y="54" width="114" height="58" rx="10" fill="#450a0a" stroke="#ef4444" stroke-width="2"/>
       <text x="379" y="90" fill="#fca5a5" font-family="ui-monospace,monospace" font-size="18" font-weight="900" text-anchor="middle" text-decoration="line-through">MOON</text>
       <text x="240" y="158" fill="#fde047" font-family="ui-monospace,monospace" font-size="15" font-weight="900" text-anchor="middle">⚡ COLLISION ZAPPED! 1 CLUE SURVIVES</text>`),
    champ: null,
  },
  {
    id: 'midnightswap',
    title: 'MIDNIGHT SWAP',
    tagline: 'One Rapid Night. Secret Swaps. Five Minutes of Chaos.',
    description: 'Every player gets a secret role plus 3 center cards. During one silent phone-driven Night phase, Seers peek and Troublemakers swap roles—so you may not even be on the team you started on!',
    minPlayers: 3, maxPlayers: 10, duration: '10 min', quick: true,
    category: 'deduction', status: 'concept', featured: false,
    tags: ['10-Min Chaos', 'Silent Night Swap', 'Replay Map'],
    accent: '#6366f1',
    cover: makeCoverSVG('#1e1b4b', '#050714', '#a5b4fc', 'MIDNIGHT SWAP', '3–10 PLAYERS  ·  10 MIN  ·  NIGHT SWAPS',
      `<circle cx="240" cy="82" r="46" fill="#fef08a" fill-opacity="0.18" stroke="#fde047" stroke-width="2"/>
       <path d="M254 50 A34 34 0 1 0 254 114 A26 26 0 1 1 254 50Z" fill="#fde047"/>
       <path d="M110 148 Q240 105 370 148" fill="none" stroke="#818cf8" stroke-width="4" stroke-dasharray="8 6"/>
       <circle cx="110" cy="148" r="14" fill="#312e81" stroke="#a5b4fc" stroke-width="2"/>
       <circle cx="370" cy="148" r="14" fill="#312e81" stroke="#a5b4fc" stroke-width="2"/>`),
    champ: null,
  },
  {
    id: 'highroller',
    title: 'HIGH ROLLER TRIVIA',
    tagline: 'Guess the Number. Bet the Odds. Sweep the Felt.',
    description: 'Everyone secretly estimates a wild numerical trivia answer; all guesses sort onto a Vegas odds mat (2:1 to 6:1) on the TV while players bet chips against a live countdown!',
    minPlayers: 4, maxPlayers: 10, duration: '20 min', quick: true,
    category: 'creative', status: 'concept', featured: false,
    tags: ['Odds Trivia', 'Casino Betting', 'Party Classic'],
    accent: '#22c55e',
    cover: makeCoverSVG('#064e3b', '#04120e', '#4ade80', 'HIGH ROLLER TRIVIA', '4–10 PLAYERS  ·  ODDS BETTING  ·  CASINO FELT',
      `<g font-family="ui-monospace,monospace" text-anchor="middle">
         <rect x="40" y="54" width="88" height="102" rx="10" fill="#065f46" stroke="#fde047"/>
         <text x="84" y="88" fill="#fde047" font-size="14" font-weight="900">4 : 1</text>
         <text x="84" y="130" fill="#fff" font-size="22" font-weight="900">180</text>
         <rect x="144" y="42" width="192" height="114" rx="12" fill="#047857" stroke="#4ade80" stroke-width="2.5"/>
         <text x="240" y="78" fill="#fde047" font-size="16" font-weight="900">2 : 1 MEDIAN</text>
         <text x="240" y="128" fill="#fff" font-size="28" font-weight="900">206</text>
         <rect x="352" y="54" width="88" height="102" rx="10" fill="#065f46" stroke="#fde047"/>
         <text x="396" y="88" fill="#fde047" font-size="14" font-weight="900">4 : 1</text>
         <text x="396" y="130" fill="#fff" font-size="22" font-weight="900">412</text>
       </g>`),
    champ: null,
  },
  {
    id: 'twentywhispers',
    title: 'TWENTY WHISPERS',
    tagline: '20 Questions Against the Clock—Plus One Hidden Insider.',
    description: 'Race a 4-minute clock asking YES/NO questions to discover the secret word—while one hidden Insider already knows the answer and steers the room without blowing their cover!',
    minPlayers: 4, maxPlayers: 10, duration: '12 min', quick: true,
    category: 'word', status: 'concept', featured: false,
    tags: ['20 Questions', 'Hidden Guide', 'Fast Round'],
    accent: '#06b6d4',
    cover: makeCoverSVG('#083344', '#040a10', '#22d3ee', 'TWENTY WHISPERS', '4–10 PLAYERS  ·  12 MIN  ·  20 QUESTIONS',
      `<circle cx="148" cy="104" r="54" fill="none" stroke="#22d3ee" stroke-width="6"/>
       <text x="148" y="114" fill="#fff" font-family="ui-monospace,monospace" font-size="28" font-weight="900" text-anchor="middle">03:42</text>
       <rect x="236" y="56" width="186" height="36" rx="10" fill="#064e3b" stroke="#34d399"/><text x="329" y="80" fill="#6ee7b7" font-family="ui-monospace,monospace" font-size="15" font-weight="900" text-anchor="middle">✓ YES</text>
       <rect x="236" y="106" width="186" height="36" rx="10" fill="#7c2d12" stroke="#fb923c"/><text x="329" y="130" fill="#fed7aa" font-family="ui-monospace,monospace" font-size="15" font-weight="900" text-anchor="middle">🔥 SO CLOSE</text>`),
    champ: null,
  },
  {
    id: 'bluffstack',
    title: 'BLUFF STACK',
    tagline: 'Three Safe Discs. One Fatal Trap. Call Their Bluff.',
    description: 'Secretly stack ornate coasters face-down on the parlor table, escalate bids on how many safe discs you can flip, and pray you don’t turn over a trap!',
    minPlayers: 3, maxPlayers: 6, duration: '15 min', quick: true,
    category: 'card', status: 'concept', featured: false,
    tags: ['Pure Bluffing', 'Push Your Luck', 'Parlor Classic'],
    accent: '#d946ef',
    cover: makeCoverSVG('#4a044e', '#0c0512', '#e879f9', 'BLUFF STACK', '3–6 PLAYERS  ·  COASTER BLUFF  ·  HIGH STAKES',
      `<circle cx="155" cy="112" r="52" fill="#2e1065" stroke="#e879f9" stroke-width="4"/>
       <text x="155" y="126" fill="#fde047" font-size="40" text-anchor="middle">❀</text>
       <circle cx="325" cy="112" r="52" fill="#450a0a" stroke="#f43f5e" stroke-width="4"/>
       <text x="325" y="126" fill="#fda4af" font-size="40" text-anchor="middle">☠</text>
       <text x="240" y="182" fill="#f5d0fe" font-family="ui-monospace,monospace" font-size="13" font-weight="900" text-anchor="middle">CURRENT BID: FLIP 4 SAFE DISCS</text>`),
    champ: null,
  },
  {
    id: 'auctionvault',
    title: 'VAULT BID',
    tagline: 'Silent Phone Auctions. Relics, Bluffs & Secret Values.',
    description: 'Compete across 8 high-stakes auctions with hidden cash reserves on your phone—bid simultaneously for luxury relics while dodging cursed lots and tie-break wipeouts.',
    minPlayers: 3, maxPlayers: 8, duration: '20 min', quick: true,
    category: 'card', status: 'concept', featured: false,
    tags: ['Blind Auction', 'Set Collection', 'High Stakes'],
    accent: '#f59e0b',
    cover: makeCoverSVG('#3b2305', '#090806', '#fbbf24', 'VAULT BID', '3–8 PLAYERS  ·  BLIND AUCTION  ·  20 MIN',
      `<polygon points="240,28 310,92 240,164 170,92" fill="#78350f" fill-opacity="0.65" stroke="#fde047" stroke-width="3"/>
       <text x="240" y="106" fill="#fef08a" font-family="ui-monospace,monospace" font-size="28" font-weight="900" text-anchor="middle">💎 $40K</text>`),
    champ: null,
  },
];

window.PARTYBOX_CATEGORIES = [
  { id: 'all', label: 'All', icon: '✦' },
  { id: 'fits', label: 'Fits 5p', icon: '✓' },
  { id: 'quick', label: 'Quick', icon: '⚡' },
  { id: 'word', label: 'Word', icon: '💬' },
  { id: 'deduction', label: 'Deduction', icon: '🕵️' },
  { id: 'card', label: 'Cards', icon: '🃏' },
  { id: 'creative', label: 'Creative', icon: '🎨' },
];

window.filterPartyGames = function (cat, playerCount = 5, query = '') {
  const q = (query || '').trim().toLowerCase();
  return window.PARTYBOX_GAMES.filter((g) => {
    if (cat === 'fits' && (playerCount < g.minPlayers || playerCount > g.maxPlayers)) return false;
    if (cat === 'quick' && !g.quick) return false;
    if (['word', 'deduction', 'card', 'creative'].includes(cat) && g.category !== cat) return false;
    if (q) {
      const hay = `${g.title} ${g.tagline} ${g.tags.join(' ')} ${g.category}`.toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  });
};
