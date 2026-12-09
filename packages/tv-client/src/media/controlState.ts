export interface ScrubState {
  origin: number;
  target: number;
  duration: number;
  wasPlaying: boolean;
  startedAt: number;
  lastInputAt: number;
  direction: number;
}

export function scrubStepForHold(elapsedMs: number): number {
  return elapsedMs >= 3000 ? 60 : elapsedMs >= 1000 ? 30 : 10;
}

const clamp = (value: number, duration: number) => Math.min(duration, Math.max(0, value));

export function beginScrub(position: number, duration: number, wasPlaying: boolean, direction: number, nowMs: number): ScrubState {
  const safeDuration = Math.max(0, duration);
  const origin = clamp(position, safeDuration);
  return { origin, target: clamp(origin + (direction < 0 ? -10 : 10), safeDuration), duration: safeDuration, wasPlaying, startedAt: nowMs, lastInputAt: nowMs, direction };
}

export function moveScrub(state: ScrubState, direction: number, nowMs: number): ScrubState {
  const continuous = direction === state.direction && nowMs - state.lastInputAt <= 350;
  const startedAt = continuous ? state.startedAt : nowMs;
  const step = scrubStepForHold(continuous ? nowMs - startedAt : 0);
  return { ...state, target: clamp(state.target + (direction < 0 ? -step : step), state.duration), startedAt, lastInputAt: nowMs, direction };
}
