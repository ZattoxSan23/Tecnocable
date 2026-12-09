export type TrailerEventKind = 'OPEN' | 'START' | 'END' | 'ERROR';

export class TrailerLifecycle {
  private opened = false;
  private started = false;
  private terminal = false;
  private queue: Promise<void> = Promise.resolve();

  constructor(private readonly emit: (kind: TrailerEventKind, errorCode?: string) => Promise<unknown>) {}

  private send(kind: TrailerEventKind, errorCode?: string): Promise<void> {
    this.queue = this.queue.then(() => this.emit(kind, errorCode)).then(() => {}, () => {});
    return this.queue;
  }

  open(): Promise<void> { if (this.opened) return this.queue; this.opened = true; return this.send('OPEN'); }
  start(): Promise<void> { if (!this.opened || this.started || this.terminal) return this.queue; this.started = true; return this.send('START'); }
  end(): Promise<void> { if (!this.started || this.terminal) return this.queue; this.terminal = true; return this.send('END'); }
  error(code: string): Promise<void> { if (!this.opened || this.terminal) return this.queue; this.terminal = true; return this.send('ERROR', code); }
  close(): Promise<void> { return this.error('EXIT'); }
}

export function trailerSessionID(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}
