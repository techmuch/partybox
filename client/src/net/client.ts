import type {
  CipherPacksInfo,
  CreateRoomResponse,
  GameMeta,
  LastCluePacksInfo,
  LeaderboardResponse,
  NetworkInfo,
  PartyView,
  SequencedEvent,
  ServerEnvelope,
  SpectrumPacksInfo,
  TopicsInfo,
  VersionInfo,
  ViewerRole,
  WiretapPacksInfo,
} from '../types';

export async function apiCreateRoom(ipOverride?: string): Promise<CreateRoomResponse> {
  const q = ipOverride ? `?ip=${encodeURIComponent(ipOverride)}` : '';
  const res = await fetch(`/api/rooms${q}`, { method: 'POST' });
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as CreateRoomResponse;
}

export async function apiRoomExists(code: string): Promise<boolean> {
  const clean = code.trim().toUpperCase();
  if (!clean) return false;
  const res = await fetch(`/api/rooms/${encodeURIComponent(clean)}`, { cache: 'no-store' });
  if (res.status === 404) return false;
  if (!res.ok) throw new Error(await readErr(res));
  return true;
}

export async function apiGetNetwork(ipOverride?: string): Promise<NetworkInfo> {
  const q = ipOverride ? `?ip=${encodeURIComponent(ipOverride)}` : '';
  const res = await fetch(`/api/network${q}`);
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as NetworkInfo;
}

export async function apiGetTopics(): Promise<TopicsInfo> {
  const res = await fetch('/api/topics');
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as TopicsInfo;
}

export async function apiGetSpectrumPacks(): Promise<SpectrumPacksInfo> {
  const res = await fetch('/api/spectrum/packs');
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as SpectrumPacksInfo;
}

export async function apiGetCipherPacks(): Promise<CipherPacksInfo> {
  const res = await fetch('/api/ciphergrid/packs');
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as CipherPacksInfo;
}

export async function apiGetWiretapPacks(): Promise<WiretapPacksInfo> {
  const res = await fetch('/api/wiretap/packs');
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as WiretapPacksInfo;
}

export async function apiGetLastCluePacks(): Promise<LastCluePacksInfo> {
  const res = await fetch('/api/lastclue/packs');
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as LastCluePacksInfo;
}

export async function apiGetGames(): Promise<{ games: GameMeta[] }> {
  const res = await fetch('/api/games');
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as { games: GameMeta[] };
}

export async function apiGetLeaderboard(): Promise<LeaderboardResponse> {
  const res = await fetch('/api/leaderboard');
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as LeaderboardResponse;
}

export async function apiGetVersion(): Promise<VersionInfo> {
  const res = await fetch('/api/version', { cache: 'no-store' });
  if (!res.ok) throw new Error(await readErr(res));
  return (await res.json()) as VersionInfo;
}

export async function apiRestartServer(): Promise<void> {
  const res = await fetch('/api/system/restart', { method: 'POST' });
  if (!res.ok) throw new Error(await readErr(res));
}

async function readErr(res: Response): Promise<string> {
  try {
    const body = (await res.json()) as { error?: string };
    return body.error || `HTTP ${res.status}`;
  } catch {
    return `HTTP ${res.status}`;
  }
}

export interface RoomConnectionCallbacks {
  onState: (state: PartyView) => void;
  onEvent?: (event: SequencedEvent) => void;
  onStatus?: (status: 'connecting' | 'connected' | 'reconnecting' | 'closed') => void;
  onError?: (msg: string) => void;
}

interface PendingReq {
  resolve: (data?: Record<string, unknown>) => void;
  reject: (err: Error) => void;
  timer: number;
}

export class RoomClient {
  private ws: WebSocket | null = null;
  private closed = false;
  private reqSeq = 0;
  private pending = new Map<string, PendingReq>();
  private reconnectTimer: number | null = null;
  private backoffMs = 400;

  constructor(
    private code: string,
    private role: ViewerRole,
    private token: string,
    private cb: RoomConnectionCallbacks,
    private onOpen?: (client: RoomClient) => void
  ) {}

  connect(): void {
    this.closed = false;
    this.openSocket(false);
  }

  private openSocket(isReconnect: boolean): void {
    if (this.closed) return;
    this.cb.onStatus?.(isReconnect ? 'reconnecting' : 'connecting');

    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const q = new URLSearchParams({
      code: this.code.toUpperCase(),
      role: this.role,
    });
    if (this.token) q.set('token', this.token);
    const url = `${proto}//${window.location.host}/ws?${q.toString()}`;

    const ws = new WebSocket(url);
    this.ws = ws;

    ws.onopen = () => {
      this.backoffMs = 400;
      this.cb.onStatus?.('connected');
      this.onOpen?.(this);
    };

    ws.onmessage = (ev) => {
      let msg: ServerEnvelope;
      try {
        msg = JSON.parse(String(ev.data)) as ServerEnvelope;
      } catch {
        return;
      }
      if (msg.type === 'state' && msg.state) {
        this.cb.onState(msg.state);
      } else if (msg.type === 'event' && msg.event) {
        this.cb.onEvent?.(msg.event);
      } else if ((msg.type === 'ack' || msg.type === 'error') && msg.id) {
        const p = this.pending.get(msg.id);
        if (p) {
          this.pending.delete(msg.id);
          window.clearTimeout(p.timer);
          if (msg.type === 'error') {
            p.reject(new Error(msg.error || 'Command failed'));
          } else {
            p.resolve(msg.data);
          }
        }
      } else if (msg.type === 'error' && msg.error) {
        this.cb.onError?.(msg.error);
      }
    };

    ws.onclose = () => {
      this.ws = null;
      for (const [id, p] of this.pending) {
        window.clearTimeout(p.timer);
        p.reject(new Error('Connection lost'));
        this.pending.delete(id);
      }
      if (this.closed) {
        this.cb.onStatus?.('closed');
        return;
      }
      this.cb.onStatus?.('reconnecting');
      const delay = this.backoffMs;
      this.backoffMs = Math.min(4000, Math.round(this.backoffMs * 1.6));
      this.reconnectTimer = window.setTimeout(() => this.openSocket(true), delay);
    };
  }

  send(type: string, payload?: unknown): Promise<Record<string, unknown> | undefined> {
    return new Promise((resolve, reject) => {
      if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
        reject(new Error('Not connected to server'));
        return;
      }
      const id = `web-${++this.reqSeq}`;
      const timer = window.setTimeout(() => {
        this.pending.delete(id);
        reject(new Error('Request timed out'));
      }, 10000);
      this.pending.set(id, { resolve, reject, timer });
      this.ws.send(JSON.stringify({ id, type, payload }));
    });
  }

  close(): void {
    this.closed = true;
    if (this.reconnectTimer !== null) {
      window.clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    this.ws?.close();
    this.ws = null;
  }
}
