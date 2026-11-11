import type { Session } from './types';
import { saveRefreshToken, storedRefreshToken } from '../platform/storage';

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string, public retryAfterSeconds = 0) { super(message); }
}

type Options = { method?: string; body?: unknown; anonymous?: boolean; signal?: AbortSignal; profile?: string; parentalGrant?: string; managementGrant?: string };
interface TokenStorage { read(): Promise<string | null>; write(token: string | null): Promise<void>; }
const browserStorage: TokenStorage = { read: storedRefreshToken, write: saveRefreshToken };

export class ApiClient {
  private session: Session | null = null;
  private profile: string | null = null;
  private profileUnlock: string | null = null;
  private parentalGrant: { profile: string; token: string; expiry: number } | null = null;
  private refreshing: Promise<void> | null = null;
  private contextGeneration = 0;
  private tokenWrites: Promise<void> = Promise.resolve();

  constructor(private baseUrl: string, private fetcher: typeof fetch = fetch, private storage: TokenStorage = browserStorage) {}

  setSession(session: Session | null): void { this.contextGeneration++; this.session = session; this.profileUnlock = null; this.parentalGrant = null; }
  setProfile(id: string | null): void { if (this.profile !== id) { this.contextGeneration++; this.parentalGrant = null; } this.profile = id; this.profileUnlock = null; }
  setProfileUnlock(token: string | null): void { this.profileUnlock = token; }
  getProfile(): string | null { return this.profile; }
  setParentalGrant(profile: string, token: string, expiresAt: string): void {
    this.parentalGrant = profile === this.profile && token ? { profile, token, expiry: Date.parse(expiresAt) } : null;
  }
  getParentalGrant(profile: string): string | null {
    const grant = this.parentalGrant;
    if (!grant || grant.profile !== profile || profile !== this.profile) return null;
    if (!Number.isFinite(grant.expiry) || Date.now() >= grant.expiry) { this.parentalGrant = null; return null; }
    return grant.token;
  }
  clearParentalGrant(): void { this.parentalGrant = null; }
  async revokeParentalGrant(profile: string, token: string): Promise<void> {
    if (this.profile !== profile || !token) return;
    await this.request(`/v1/parental/grants/${encodeURIComponent(profile)}`, { method: 'DELETE', profile, parentalGrant: token });
  }
  getCustomerRef(): string | null { return this.session?.customer?.customer_ref ?? null; }
  hasSession(): boolean { return !!this.session; }

  async restore(): Promise<boolean> {
    const token = await this.storage.read();
    if (!token) return false;
    this.session = { access_token: '', refresh_token: token, expires_in_seconds: 0 };
    try { await this.refresh(); return true; }
    catch (error) {
      if (error instanceof ApiError && (error.status === 401 || error.status === 403)) await this.logout();
      return false;
    }
  }

  async acceptSession(session: Session): Promise<void> {
    const generation = this.contextGeneration;
    await this.writeToken(session.refresh_token);
    if (generation !== this.contextGeneration) throw new ApiError(409, 'SESSION_CHANGED', 'La sesión cambió');
    this.session = session;
    this.profileUnlock = null; this.parentalGrant = null;
  }

  private writeToken(token: string | null): Promise<void> {
    this.tokenWrites = this.tokenWrites.catch(() => {}).then(() => this.storage.write(token));
    return this.tokenWrites;
  }

  async logout(): Promise<void> {
    this.contextGeneration++;
    this.session = null; this.profile = null; this.profileUnlock = null; this.parentalGrant = null;
    await this.writeToken(null);
  }

  private async refresh(): Promise<void> {
    if (!this.session?.refresh_token) throw new ApiError(401, 'UNAUTHORIZED', 'Sesión expirada');
    if (!this.refreshing) {
      const generation = this.contextGeneration;
      this.refreshing = (async () => {
        const sessionID = this.session?.session_id;
        const profileUnlock = this.profileUnlock;
        const next = await this.request<Session>('/v1/auth/refresh', { method: 'POST', body: { refresh_token: this.session?.refresh_token }, anonymous: true });
        if (generation !== this.contextGeneration) throw new ApiError(409, 'SESSION_CHANGED', 'La sesión cambió durante la renovación');
        await this.acceptSession(next);
        if (sessionID && sessionID === next.session_id) {
          this.profileUnlock = profileUnlock;
        }
      })().finally(() => { this.refreshing = null; });
    }
    return this.refreshing;
  }

  async openCatalogEvents(signal: AbortSignal): Promise<Response> {
    const generation = this.contextGeneration;
    if (!this.session?.access_token && this.session?.refresh_token) await this.refresh();
    if (!this.session?.access_token) throw new ApiError(401, 'UNAUTHORIZED', 'Inicia sesión');
    const connect = () => this.fetcher.call(globalThis, new URL('v1/catalog/events', this.baseUrl.endsWith('/') ? this.baseUrl : `${this.baseUrl}/`).toString(), {
      method: 'GET', signal, headers: { Authorization: `Bearer ${this.session?.access_token}`, Accept: 'text/event-stream' },
    });
    let response = await connect();
    if (response.status === 401 && this.session?.refresh_token) { await this.refresh(); response = await connect(); }
    if (generation !== this.contextGeneration) { await response.body?.cancel(); throw new ApiError(409, 'SESSION_CHANGED', 'La sesión cambió'); }
    if (!response.ok) throw new ApiError(response.status, 'CATALOG_EVENTS_UNAVAILABLE', `Eventos HTTP ${response.status}`);
    return response;
  }

  async request<T>(path: string, options: Options = {}): Promise<T> {
    const generation = this.contextGeneration;
    const checkGeneration = () => {
      if (!options.anonymous && generation !== this.contextGeneration) throw new ApiError(409, 'SESSION_CHANGED', 'La sesión o el perfil cambió');
    };
    const perform = () => {
      const headers = new Headers();
      if (options.body !== undefined) headers.set('Content-Type', 'application/json');
      if (!options.anonymous && this.session?.access_token) headers.set('Authorization', `Bearer ${this.session.access_token}`);
      const profile = options.profile ?? this.profile;
      if (!options.anonymous && profile) headers.set('X-Profile-ID', profile);
      if (!options.anonymous && this.profileUnlock) headers.set('X-Profile-Unlock', this.profileUnlock);
      const parental = !options.anonymous && profile ? options.parentalGrant ?? this.getParentalGrant(profile) : null;
      if (parental) headers.set('X-Parental-Grant', parental);
      if (!options.anonymous && options.managementGrant) headers.set('X-Profile-Management', options.managementGrant);
      return this.fetcher.call(globalThis, new URL(path.replace(/^\//, ''), this.baseUrl.endsWith('/') ? this.baseUrl : `${this.baseUrl}/`).toString(), {
        method: options.method ?? 'GET', headers, body: options.body === undefined ? undefined : JSON.stringify(options.body), signal: options.signal,
      });
    };
    let response = await perform();
    checkGeneration();
    if (response.status === 401 && !options.anonymous && this.session?.refresh_token) {
      await this.refresh();
      checkGeneration();
      response = await perform();
      checkGeneration();
    }
    if (!response.ok) {
      const error = await response.json().catch(() => ({})) as { error?: { code?: string; message?: string } };
      checkGeneration();
      const retryAfter = Number(response.headers.get('Retry-After'));
      throw new ApiError(response.status, error.error?.code ?? 'HTTP_ERROR', error.error?.message ?? `Error HTTP ${response.status}`, Number.isFinite(retryAfter) && retryAfter > 0 ? retryAfter : 0);
    }
    if (response.status === 204) return undefined as T;
    const body = await response.json() as T;
    checkGeneration();
    return body;
  }
}

export const api = new ApiClient(import.meta.env.VITE_API_BASE_URL || 'http://localhost:8088');
