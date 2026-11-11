import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '../api/http';
import type { DeviceAuthorization, Session } from '../api/types';
import { startPairingPoll } from './pairing';

const authorization: DeviceAuthorization = { device_code: 'secret', user_code: 'ABCD-EFGH', verification_uri_complete: 'https://example.test/activate?code=ABCD-EFGH', expires_in_seconds: 60, interval_seconds: 3 };
const session: Session = { access_token: 'access', refresh_token: 'refresh', expires_in_seconds: 3600 };

afterEach(() => { vi.useRealTimers(); });

describe('LG QR polling', () => {
  it('never overlaps exchanges and stops after success', async () => {
    vi.useFakeTimers();
    let finish!: (value: Session) => void;
    const exchange = vi.fn(() => new Promise<Session>((resolve) => { finish = resolve; }));
    const authorized = vi.fn();
    const cancel = startPairingPoll(authorization, exchange, { authorized });
    await vi.advanceTimersByTimeAsync(15_000);
    expect(exchange).toHaveBeenCalledTimes(1);
    finish(session);
    await Promise.resolve();
    expect(authorized).toHaveBeenCalledWith(session);
    await vi.advanceTimersByTimeAsync(15_000);
    expect(exchange).toHaveBeenCalledTimes(1);
    cancel();
  });

  it('waits Retry-After and stops when the code expires', async () => {
    vi.useFakeTimers();
    const exchange = vi.fn().mockRejectedValueOnce(new ApiError(429, 'RATE_LIMITED', 'Espera', 8)).mockRejectedValueOnce(new ApiError(410, 'AUTHORIZATION_EXPIRED', 'Venció'));
    const expired = vi.fn();
    startPairingPoll(authorization, exchange, { authorized: vi.fn(), expired });
    await vi.advanceTimersByTimeAsync(3_000);
    expect(exchange).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(7_999);
    expect(exchange).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(1);
    expect(exchange).toHaveBeenCalledTimes(2);
    expect(expired).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(10_000);
    expect(exchange).toHaveBeenCalledTimes(2);
  });

  it('cancellation prevents a late approval from entering the app', async () => {
    vi.useFakeTimers();
    let finish!: (value: Session) => void;
    const exchange = () => new Promise<Session>((resolve) => { finish = resolve; });
    const authorized = vi.fn();
    const cancel = startPairingPoll(authorization, exchange, { authorized });
    await vi.advanceTimersByTimeAsync(3_000);
    cancel();
    finish(session);
    await Promise.resolve();
    expect(authorized).not.toHaveBeenCalled();
  });
});
