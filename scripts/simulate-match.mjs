#!/usr/bin/env node
// Live multi-player match simulator using the compiled ./partybox binary & CLI.
// Demonstrates zero-keyboard Phone Host Remote launching Dead Drop and recording Hall of Fame!
// Usage: node scripts/simulate-match.mjs [--players 5] [--delay 0]

import { execFileSync, spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const args = process.argv.slice(2);
const getArg = (flag, fallback) => {
  const i = args.indexOf(flag);
  return i >= 0 && args[i + 1] ? args[i + 1] : fallback;
};

const playerCount = Math.max(3, Math.min(8, Number(getArg('--players', '5'))));
const delayMs = Math.max(0, Number(getArg('--delay', '0')));
const bin = path.resolve(process.cwd(), 'partybox');

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const runCLI = (cliArgs, env) =>
  JSON.parse(execFileSync(bin, cliArgs, { env: { ...process.env, ...env }, encoding: 'utf8' }));

const tmpHome = fs.mkdtempSync(path.join(os.tmpdir(), 'partybox-sim-'));
const portFile = path.join(tmpHome, 'port');
const serverProc = spawn(
  bin,
  ['serve', '-addr', '127.0.0.1:0', '-data', tmpHome, '-port-file', portFile, '-open=false'],
  { stdio: 'ignore' }
);

async function main() {
  try {
    for (let i = 0; i < 60 && !fs.existsSync(portFile); i++) await sleep(50);
    const port = fs.readFileSync(portFile, 'utf8').trim();
    const env = { PARTYBOX_SERVER: `http://127.0.0.1:${port}`, PARTYBOX_HOME: tmpHome };

    const room = runCLI(['room', 'create'], env);
    console.log(`PartyBox room ${room.room_code} ready on :${port}`);

    runCLI(['session', 'open', '--name', 'tv', '--code', room.room_code, '--role', 'tv', '--token', room.host_token], env);

    const names = ['David', 'Brennan', 'Maya', 'Rook', 'Cipher', 'Duchess', 'Bishop', 'Kestrel'];
    const sessions = [];
    for (let i = 0; i < playerCount; i++) {
      const alias = `p${i + 1}`;
      const info = runCLI(
        ['session', 'open', '--name', alias, '--code', room.room_code, '--role', 'player', '--player', names[i]],
        env
      );
      sessions.push({ alias, name: names[i], id: info.player_id });
    }

    // Player 1 (Phone Host Remote!) selects and launches Dead Drop without touching the TV!
    const host = sessions[0].alias;
    runCLI(['party', 'select-game', '--session', host, 'deaddrop'], env);
    runCLI(['host', 'set-options', '--session', host, '--skip-intro', 'true'], env);
    runCLI(['host', 'start-game', '--session', host], env);

    for (let round = 1; round <= 12; round++) {
      let tvState = runCLI(['wait', '--session', 'tv', '--phase', 'role_reveal'], env);
      if (tvState.deaddrop.phase === 'game_over') break;
      console.log(`\n--- Round ${tvState.deaddrop.round_number}: ${tvState.deaddrop.category} ---`);

      let mole = null;
      let targetWord = '';
      for (const s of sessions) {
        const pst = runCLI(['state', '--session', s.alias], env);
        if (pst.deaddrop.self.role === 'mole') mole = s;
        else targetWord = pst.deaddrop.self.target_word;
        runCLI(['player', 'ready-role', '--session', s.alias], env);
      }
      if (delayMs) await sleep(delayMs);

      let cur = runCLI(['wait', '--session', 'tv', '--phase', 'clue_turn'], env);
      for (let t = 0; t < playerCount; t++) {
        const sp = sessions.find((s) => s.id === cur.deaddrop.active_speaker_id);
        const res = runCLI(['player', 'submit-clue', '--session', sp.alias], env);
        cur = res.state;
      }

      runCLI(['wait', '--session', 'tv', '--phase', 'debate'], env);
      runCLI(['host', 'start-vote', '--session', host], env);
      runCLI(['wait', '--session', 'tv', '--phase', 'vote'], env);

      const targetSuspect = round === 2 ? sessions.find((s) => s.id !== mole.id) : mole;
      for (const s of sessions) {
        const pick = s.id === targetSuspect.id ? sessions.find((x) => x.id !== s.id) : targetSuspect;
        runCLI(['player', 'cast-vote', '--session', s.alias, pick.id], env);
      }
      runCLI(['host', 'lock-vote', '--session', host], env);

      tvState = runCLI(['state', '--session', 'tv'], env);
      if (tvState.deaddrop.phase === 'mole_guess') {
        if (tvState.deaddrop.grid_redacted) {
          runCLI(['player', 'guess-word', '--session', mole.alias, '--text', 'wrong guess'], env);
        } else {
          const wrongIndices = tvState.deaddrop.grid_words
            .map((w, i) => (w !== targetWord ? i : -1))
            .filter((i) => i >= 0);
          for (let a = 0; a < (tvState.deaddrop.guesses_allowed || 1); a++) {
            runCLI(['player', 'guess-word', '--session', mole.alias, '--index', String(wrongIndices[a])], env);
          }
        }
      }

      const endState = runCLI(['state', '--session', 'tv'], env);
      console.log(`Outcome: ${endState.deaddrop.round_outcome} | Target: ${endState.deaddrop.target_word} | Mole: ${mole.name}`);
      if (endState.deaddrop.phase === 'game_over') {
        console.log(`WINNER(S): ${endState.deaddrop.winner_ids.join(', ')}`);
        break;
      }
      runCLI(['host', 'next-round', '--session', host], env);
    }

    const lb = runCLI(['leaderboard'], env);
    console.log(`\nHall of Fame Top Player: ${lb.overall[0]?.name} (${lb.overall[0]?.wins} win, ${lb.total_matches} total match)`);

    for (const alias of ['tv', ...sessions.map((s) => s.alias)]) {
      try {
        runCLI(['session', 'close', '--session', alias], env);
      } catch {}
    }
  } finally {
    serverProc.kill();
    fs.rmSync(tmpHome, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
