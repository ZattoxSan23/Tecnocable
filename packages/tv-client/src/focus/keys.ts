export type TvKey = 'up' | 'down' | 'left' | 'right' | 'enter' | 'back' | 'play' | 'pause' | 'togglePlay' | 'rewind' | 'forward' | 'stop';

export function tvKey(code: number): TvKey | null {
  switch (code) {
    case 37: return 'left';
    case 38: return 'up';
    case 39: return 'right';
    case 40: return 'down';
    case 13: return 'enter';
    case 8:
    case 461: return 'back';
    case 10009: return 'back';
    case 415: return 'play';
    case 19: return 'pause';
    case 10252: return 'togglePlay';
    case 412: return 'rewind';
    case 417: return 'forward';
    case 413: return 'stop';
    default: return null;
  }
}

export function moveFocus(key: TvKey, region: ParentNode = document): void {
  if (!['up', 'down', 'left', 'right'].includes(key)) return;
  const items = Array.from(region.querySelectorAll<HTMLElement>('[data-tv-focus]:not([disabled])'))
    .filter((item) => { const rect = item.getBoundingClientRect(); return rect.width > 0 && rect.height > 0; });
  const active = document.activeElement as HTMLElement;
  if (!items.includes(active)) { if (items[0]) focusTvTarget(items[0]); return; }
  const rect = active.getBoundingClientRect();
  const cx = rect.left + rect.width / 2;
  const cy = rect.top + rect.height / 2;
  const candidates = items.filter((item) => item !== active).map((item) => {
    const r = item.getBoundingClientRect();
    const dx = r.left + r.width / 2 - cx;
    const dy = r.top + r.height / 2 - cy;
    const forward = key === 'right' ? dx : key === 'left' ? -dx : key === 'down' ? dy : -dy;
    const cross = key === 'right' || key === 'left' ? Math.abs(dy) : Math.abs(dx);
    return { item, forward, score: forward + cross * 2 };
  }).filter(({ forward }) => forward > 4).sort((a, b) => a.score - b.score);
  if (candidates[0]) focusTvTarget(candidates[0].item);
}

export function focusTvTarget(target: HTMLElement): void {
  document.querySelectorAll<HTMLElement>('[data-tv-focused="true"]').forEach((item) => {
    if (item !== target) delete item.dataset.tvFocused;
  });
  target.focus();
  if (target.matches('.poster-card,.search-result')) target.dataset.tvFocused = 'true';
}
