export type PlaybackAudienceState = 'PLAYING' | 'PAUSED' | 'BUFFERING' | 'STOPPED' | 'BACKGROUND';

export interface PlaybackSignal {
  profile_id: string;
  session_id: string;
  sequence: number;
  elapsed_realtime_ms: number;
  state: PlaybackAudienceState;
  foreground: boolean;
}

export class PlaybackSignals {
  private sequence = 0;
  private queue: Promise<void> = Promise.resolve();
  private pending = 0;

  constructor(private readonly profileID: string, private readonly playbackID: string, private readonly send: (body: PlaybackSignal, signal: AbortSignal) => Promise<unknown>) {}

  private async deliver(body: PlaybackSignal): Promise<void> {
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    try {
      await Promise.race([
        this.send(body, controller.signal),
        new Promise<never>((_resolve, reject) => { timer = setTimeout(() => { controller.abort(); reject(new Error('Audiencia sin respuesta')); }, 5000); }),
      ]);
    } finally { if (timer !== undefined) clearTimeout(timer); }
  }

  signal(state: PlaybackAudienceState, foreground: boolean): Promise<void> {
    if (this.pending >= 4 && state !== 'STOPPED' && state !== 'BACKGROUND') return Promise.resolve();
    const body: PlaybackSignal = {
      profile_id: this.profileID,
      session_id: this.playbackID,
      sequence: ++this.sequence,
      elapsed_realtime_ms: Math.floor(performance.now()),
      state,
      foreground,
    };
    this.pending++;
    this.queue = this.queue.then(() => this.deliver(body)).then(() => {}, () => {}).finally(() => { this.pending--; });
    return this.queue;
  }
}
