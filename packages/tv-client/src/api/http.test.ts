import { describe, expect, it, vi } from 'vitest';
import { ApiClient } from './http';

describe('API client', () => {
  it('calls a browser fetch implementation with the global window receiver', async () => {
    const fetcher = function (this: unknown) {
      if (this !== globalThis) throw new TypeError('Illegal invocation');
      return Promise.resolve(new Response(JSON.stringify({ ok: true }), { status: 200 }));
    } as typeof fetch;
    const api = new ApiClient('https://api.example/', fetcher);
    await expect(api.request('/v1/auth/login', { method: 'POST', anonymous: true, body: {} })).resolves.toEqual({ ok: true });
  });

  it('coordinates eight simultaneous 401 responses into one refresh', async () => {
    let refreshes = 0;
    const storage = { read: async () => 'old-refresh', write: async (_token: string | null) => {} };
    const fetcher = vi.fn(async (_url: string | URL | Request, init?: RequestInit) => {
      const headers = new Headers(init?.headers);
      if (String(_url).endsWith('/v1/auth/refresh')) {
        refreshes++;
        return new Response(JSON.stringify({ access_token: 'new-access', refresh_token: 'new-refresh', expires_in_seconds: 3600 }), { status: 200 });
      }
      return headers.get('Authorization') === 'Bearer new-access'
        ? new Response(JSON.stringify({ items: [] }), { status: 200 })
        : new Response(JSON.stringify({ error: { code: 'UNAUTHORIZED' } }), { status: 401 });
    }) as typeof fetch;
    const api = new ApiClient('https://api.example/', fetcher, storage);
    api.setSession({ access_token: 'expired', refresh_token: 'old-refresh', expires_in_seconds: 1 });
    await Promise.all(Array.from({ length: 8 }, () => api.request('/v1/movies')));
    expect(refreshes).toBe(1);
  });

  it('keeps a stored refresh token after a temporary network failure on restore', async () => {
    let token: string | null = 'recoverable';
    const storage = { read: async () => token, write: async (value: string | null) => { token = value; } };
    const fetcher = vi.fn(async () => { throw new TypeError('Network unavailable'); }) as typeof fetch;
    const api = new ApiClient('https://api.example/', fetcher, storage);
    expect(await api.restore()).toBe(false);
    expect(token).toBe('recoverable');
  });

  it('rejects a catalog response that arrives after logout', async () => {
    let resolveResponse!: (response: Response) => void;
    const fetcher = vi.fn(() => new Promise<Response>((resolve) => { resolveResponse = resolve; })) as typeof fetch;
    const storage = { read: async () => null, write: async (_token: string | null) => {} };
    const api = new ApiClient('https://api.example/', fetcher, storage);
    api.setSession({ access_token: 'old', refresh_token: 'old-refresh', expires_in_seconds: 300 });
    const pending = api.request('/v1/movies');
    await api.logout();
    resolveResponse(new Response(JSON.stringify({ items: [{ id: 'private' }] }), { status: 200 }));
    await expect(pending).rejects.toMatchObject({ code: 'SESSION_CHANGED' });
  });

  it('rejects private JSON that finishes decoding after logout', async () => {
    let finishBody!: (value: unknown) => void;
    const response = new Response('{}', { status: 200 });
    vi.spyOn(response, 'json').mockImplementation(() => new Promise((resolve) => { finishBody = resolve; }));
    const fetcher = vi.fn(async () => response) as typeof fetch;
    const storage = { read: async () => null, write: async (_token: string | null) => {} };
    const api = new ApiClient('https://api.example/', fetcher, storage);
    api.setSession({ access_token: 'old', refresh_token: 'refresh', expires_in_seconds: 300 });
    const pending = api.request('/v1/movies');
    await vi.waitFor(() => expect(finishBody).toBeTypeOf('function'));
    await api.logout();
    finishBody({ items: [{ id: 'private' }] });
    await expect(pending).rejects.toMatchObject({ code: 'SESSION_CHANGED' });
  });

  it('does not resurrect a session when refresh finishes after logout', async () => {
    let finishRefresh!: (response: Response) => void;
    let stored: string | null = 'old-refresh';
    const storage = { read: async () => stored, write: async (value: string | null) => { stored = value; } };
    const fetcher = vi.fn((url: string | URL | Request) => String(url).endsWith('/v1/auth/refresh')
      ? new Promise<Response>((resolve) => { finishRefresh = resolve; })
      : Promise.resolve(new Response('{}', { status: 401 }))) as typeof fetch;
    const api = new ApiClient('https://api.example/', fetcher, storage);
    api.setSession({ access_token: 'expired', refresh_token: 'old-refresh', expires_in_seconds: 1 });
    const pending = api.request('/v1/movies');
    await vi.waitFor(() => expect(finishRefresh).toBeTypeOf('function'));
    await api.logout();
    finishRefresh(new Response(JSON.stringify({ access_token: 'new', refresh_token: 'new-refresh', expires_in_seconds: 3600 }), { status: 200 }));
    await expect(pending).rejects.toMatchObject({ code: 'SESSION_CHANGED' });
    expect(api.hasSession()).toBe(false);
    expect(stored).toBeNull();
  });

  it('keeps logout final when token storage finishes a rotation late', async () => {
    let finishWrite!: () => void;
    let stored: string | null = 'old-refresh';
    const storage = { read: async () => stored, write: async (value: string | null) => {
      if (value === 'new-refresh') await new Promise<void>((resolve) => { finishWrite = resolve; });
      stored = value;
    } };
    const fetcher = vi.fn(async (url: string | URL | Request) => String(url).endsWith('/v1/auth/refresh')
      ? new Response(JSON.stringify({ access_token: 'new', refresh_token: 'new-refresh', expires_in_seconds: 3600 }), { status: 200 })
      : new Response('{}', { status: 401 })) as typeof fetch;
    const api = new ApiClient('https://api.example/', fetcher, storage);
    api.setSession({ access_token: 'expired', refresh_token: 'old-refresh', expires_in_seconds: 1 });
    const pending = api.request('/v1/movies');
    await vi.waitFor(() => expect(finishWrite).toBeTypeOf('function'));
    const logout = api.logout();
    finishWrite();
    await logout;
    await expect(pending).rejects.toMatchObject({ code: 'SESSION_CHANGED' });
    expect(api.hasSession()).toBe(false);
    expect(stored).toBeNull();
  });
  it('adds bearer and active profile to catalog calls', async () => {
    const fetcher = vi.fn(async () => new Response(JSON.stringify({ items: [] }), { status: 200 }));
    const api = new ApiClient('https://api.example/', fetcher);
    api.setSession({ access_token: 'access', refresh_token: 'refresh', expires_in_seconds: 3600 });
    api.setProfile('p1');
    await api.request('/v1/movies');
    const [, init] = fetcher.mock.calls[0] as unknown as [string, RequestInit];
    const headers = new Headers(init.headers);
    expect(headers.get('Authorization')).toBe('Bearer access');
    expect(headers.get('X-Profile-ID')).toBe('p1');
  });
  it('does not send bearer for login', async () => {
    const fetcher = vi.fn(async () => new Response('{}', { status: 200 }));
    const api = new ApiClient('https://api.example/', fetcher);
    await api.request('/v1/auth/login', { method: 'POST', body: { dni: '12345678', password: 'test' }, anonymous: true });
    const [, init] = fetcher.mock.calls[0] as unknown as [string, RequestInit];
    expect(new Headers(init.headers).has('Authorization')).toBe(false);
  });

  it('reports Retry-After from a rate-limited response', async () => {
    const fetcher = vi.fn(async () => new Response(JSON.stringify({ error: { code: 'RATE_LIMITED' } }), { status: 429, headers: { 'Retry-After': '7' } })) as typeof fetch;
    const api = new ApiClient('https://api.example/', fetcher);
    await expect(api.request('/v1/auth/device/token', { anonymous: true, method: 'POST' })).rejects.toMatchObject({ status: 429, retryAfterSeconds: 7 });
  });

  it('opens catalog events with bearer without exposing it to a media URL', async () => {
    const fetcher = vi.fn(async () => new Response('event: catalog\ndata: changed\n\n', { status: 200 }));
    const api = new ApiClient('https://api.example/', fetcher as typeof fetch);
    api.setSession({ access_token: 'secret', refresh_token: 'refresh', expires_in_seconds: 300 });
    const response = await api.openCatalogEvents(new AbortController().signal);
    expect(await response.text()).toContain('event: catalog');
    const [url, init] = fetcher.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('https://api.example/v1/catalog/events');
    expect(new Headers(init.headers).get('Authorization')).toBe('Bearer secret');
    expect(new Headers(init.headers).get('Accept')).toBe('text/event-stream');
  });

  it('keeps sending the profile unlock proof while the profile stays selected', async () => {
    const fetcher = vi.fn(async () => new Response('{}', { status: 200 }));
    const api = new ApiClient('https://api.example/', fetcher as typeof fetch);
    api.setSession({ access_token: 'access', refresh_token: 'refresh', expires_in_seconds: 300 });
    api.setProfile('p1');
    api.setProfileUnlock('grant');
    await api.request('/v1/movies');
    const [, init] = fetcher.mock.calls[0] as unknown as [string, RequestInit];
    expect(new Headers(init.headers).get('X-Profile-Unlock')).toBe('grant');
  });

  it('drops the profile unlock proof after token rotation', async () => {
    const fetcher = vi.fn(async () => new Response('{}', { status: 200 }));
    const storage = { read: async () => null, write: async (_token: string | null) => {} };
    const api = new ApiClient('https://api.example/', fetcher as typeof fetch, storage);
    api.setSession({ access_token: 'old', refresh_token: 'old-refresh', expires_in_seconds: 300 });
    api.setProfile('p1');
    api.setProfileUnlock('old-grant');
    await api.acceptSession({ access_token: 'new', refresh_token: 'new-refresh', expires_in_seconds: 300 });
    await api.request('/v1/movies');
    const [, init] = fetcher.mock.calls[0] as unknown as [string, RequestInit];
    expect(new Headers(init.headers).has('X-Profile-Unlock')).toBe(false);
  });

  it('keeps the profile unlocked when an expired access token refreshes within the same device session', async () => {
    const fetcher = vi.fn(async (url: string | URL | Request, init?: RequestInit) => {
      if (String(url).endsWith('/v1/auth/refresh')) {
        return new Response(JSON.stringify({ access_token: 'new', refresh_token: 'new-refresh', session_id: 'device-session', expires_in_seconds: 300 }), { status: 200 });
      }
      const headers = new Headers(init?.headers);
      return headers.get('Authorization') === 'Bearer old'
        ? new Response(JSON.stringify({ error: { code: 'UNAUTHORIZED' } }), { status: 401 })
        : new Response('{}', { status: 200 });
    });
    const api = new ApiClient('https://api.example/', fetcher as typeof fetch, { read: async () => null, write: async () => {} });
    api.setSession({ access_token: 'old', refresh_token: 'old-refresh', session_id: 'device-session', expires_in_seconds: 300 });
    api.setProfile('profile-1');
    api.setProfileUnlock('entry-proof');

    await api.request('/v1/playbacks', { method: 'POST', body: { profile_id: 'profile-1', content: { type: 'CHANNEL', id: 'channel-1' } } });

    const final = fetcher.mock.calls.at(-1)![1] as RequestInit;
    expect(new Headers(final.headers).get('X-Profile-Unlock')).toBe('entry-proof');
  });

  it('sends a parental grant only for its current profile and before expiry', async () => {
    const fetcher = vi.fn(async () => new Response('{}', { status: 200 }));
    const api = new ApiClient('https://api.example/', fetcher as typeof fetch);
    api.setSession({ access_token: 'access', refresh_token: 'refresh', expires_in_seconds: 300 });
    api.setProfile('adult-a');
    api.setParentalGrant('adult-a', 'adult-proof', new Date(Date.now() + 60_000).toISOString());
    await api.request('/v1/channels');
    expect(new Headers((fetcher.mock.calls[0] as unknown as [string, RequestInit])[1].headers).get('X-Parental-Grant')).toBe('adult-proof');
    api.setProfile('adult-b');
    await api.request('/v1/channels');
    expect(new Headers((fetcher.mock.calls[1] as unknown as [string, RequestInit])[1].headers).has('X-Parental-Grant')).toBe(false);
    api.setParentalGrant('adult-b', 'expired', new Date(Date.now() - 1000).toISOString());
    await api.request('/v1/channels');
    expect(new Headers((fetcher.mock.calls[2] as unknown as [string, RequestInit])[1].headers).has('X-Parental-Grant')).toBe(false);
  });

  it('clears parental grant on session rotation without persisting it', async () => {
    const writes: (string | null)[] = [];
    const storage = { read: async () => null, write: async (token: string | null) => { writes.push(token); } };
    const fetcher = vi.fn(async () => new Response('{}', { status: 200 }));
    const api = new ApiClient('https://api.example/', fetcher as typeof fetch, storage);
    api.setSession({ access_token: 'old', refresh_token: 'old-refresh', expires_in_seconds: 300 });
    api.setProfile('adult');
    api.setParentalGrant('adult', 'secret-proof', new Date(Date.now() + 60_000).toISOString());
    await api.acceptSession({ access_token: 'new', refresh_token: 'new-refresh', expires_in_seconds: 300 });
    await api.request('/v1/channels');
    expect(new Headers((fetcher.mock.calls[0] as unknown as [string, RequestInit])[1].headers).has('X-Parental-Grant')).toBe(false);
    expect(writes).toEqual(['new-refresh']);
  });

  it('revokes an exact old parental token without sending the newer active token', async () => {
    const fetcher = vi.fn(async () => new Response(null, { status: 204 }));
    const api = new ApiClient('https://api.example/', fetcher as typeof fetch);
    api.setSession({ access_token: 'access', refresh_token: 'refresh', expires_in_seconds: 300 });
    api.setProfile('adult');
    api.setParentalGrant('adult', 'new-proof', new Date(Date.now() + 60_000).toISOString());
    await api.revokeParentalGrant('adult', 'old-proof');
    const [url, init] = fetcher.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('https://api.example/v1/parental/grants/adult');
    expect(init.method).toBe('DELETE');
    expect(new Headers(init.headers).get('X-Parental-Grant')).toBe('old-proof');
    expect(api.getParentalGrant('adult')).toBe('new-proof');
  });

  it('sends a management proof only on the mutation that explicitly supplies it', async () => {
    const fetcher = vi.fn(async () => new Response('{}', { status: 200 }));
    const api = new ApiClient('https://api.example/', fetcher as typeof fetch);
    api.setSession({ access_token: 'access', refresh_token: 'refresh', expires_in_seconds: 300 });
    await api.request('/v1/profiles', { method: 'POST', body: { name: 'Ana', type: 'ADULT' }, managementGrant: 'proof' });
    await api.request('/v1/profiles');
    const first = new Headers((fetcher.mock.calls[0] as unknown as [string, RequestInit])[1].headers);
    const second = new Headers((fetcher.mock.calls[1] as unknown as [string, RequestInit])[1].headers);
    expect(first.get('X-Profile-Management')).toBe('proof');
    expect(second.has('X-Profile-Management')).toBe(false);
  });
});
