import { describe, expect, it, vi } from 'vitest';
import { CatalogEventParser, consumeCatalogEvents, watchCatalogEvents } from './events';

describe('authenticated catalog SSE parser', () => {
  it('parses fragmented CRLF events and ignores comments', () => {
    const parser = new CatalogEventParser();
    expect(parser.push(': ping\r\nevent: cat')).toBe(0);
    expect(parser.push('alog\r\ndata: changed\r')).toBe(0);
    expect(parser.push('\n\r\n')).toBe(1);
  });
  it('ignores other event types and counts consecutive catalog changes', () => {
    const parser = new CatalogEventParser();
    expect(parser.push('event: other\ndata: x\n\nevent: catalog\ndata: changed\n\nevent: catalog\ndata: changed\n\n')).toBe(2);
  });
  it('does not emit until an event is terminated', () => {
    const parser = new CatalogEventParser();
    expect(parser.push('event: catalog\ndata: changed\n')).toBe(0);
  });

  it('consumes a fragmented fetch stream and invalidates once', async () => {
    const parts = ['event: cat', 'alog\ndata: changed\n', '\n'];
    const body = new ReadableStream<Uint8Array>({
      start(controller) { for (const part of parts) controller.enqueue(new TextEncoder().encode(part)); controller.close(); },
    });
    let changes = 0;
    await consumeCatalogEvents(new Response(body), () => { changes++; }, new AbortController().signal);
    expect(changes).toBe(1);
  });
  it('stops reconnecting when catalog observation is cancelled', async () => {
    const open = vi.fn(async () => new Response('event: catalog\ndata: changed\n\n'));
    let changes = 0;
    const stop = watchCatalogEvents(open, () => { changes++; });
    await vi.waitFor(() => expect(changes).toBe(1));
    stop();
    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(open).toHaveBeenCalledTimes(1);
  });
});
