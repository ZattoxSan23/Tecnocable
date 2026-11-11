export class CatalogEventParser {
  private pending = '';
  private event = '';
  private data = '';

  push(chunk: string): number {
    this.pending += chunk;
    if (this.pending.length > 64 * 1024) { this.pending = ''; this.event = ''; this.data = ''; return 0; }
    let changes = 0;
    let breakAt = this.pending.indexOf('\n');
    while (breakAt >= 0) {
      const line = this.pending.slice(0, breakAt).replace(/\r$/, '');
      this.pending = this.pending.slice(breakAt + 1);
      if (line === '') {
        if (this.event === 'catalog' && this.data !== '') changes++;
        this.event = ''; this.data = '';
      } else if (line.startsWith('event:')) this.event = line.slice(6).trim();
      else if (line.startsWith('data:')) this.data += line.slice(5).trim();
      breakAt = this.pending.indexOf('\n');
    }
    return changes;
  }
}

export async function consumeCatalogEvents(response: Response, onChange: () => void, signal: AbortSignal): Promise<void> {
  if (!response.body) throw new Error('El servidor no entregó el stream de catálogo');
  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  const parser = new CatalogEventParser();
  const abort = () => { void reader.cancel(); };
  signal.addEventListener('abort', abort, { once: true });
  try {
    while (!signal.aborted) {
      const { done, value } = await reader.read();
      if (done) break;
      const changes = parser.push(decoder.decode(value, { stream: true }));
      if (changes && !signal.aborted) onChange();
    }
  } finally {
    signal.removeEventListener('abort', abort);
    reader.releaseLock();
  }
}

export function watchCatalogEvents(open: (signal: AbortSignal) => Promise<Response>, onChange: () => void): () => void {
  const controller = new AbortController();
  let stopped = false;
  let timer: ReturnType<typeof setTimeout> | null = null;
  let failures = 0;
  const connect = async () => {
    try {
      const response = await open(controller.signal);
      if (stopped) { await response.body?.cancel(); return; }
      failures = 0;
      await consumeCatalogEvents(response, onChange, controller.signal);
    } catch { failures++; }
    if (!stopped) timer = setTimeout(() => { void connect(); }, Math.min(30_000, 1_000 * (2 ** Math.min(failures, 4))));
  };
  void connect();
  return () => { stopped = true; controller.abort(); if (timer) clearTimeout(timer); };
}
