import { useEffect, useMemo, useRef, useState } from 'react';
import { api } from '../api/http';
import { Banner } from './Banner';
import { AuthorizedClock, resolveAdImageUrl } from './delivery';
import { AdOutbox, browserAdOutboxStore, type AdOutboxStore } from './outbox';
import { AdVisibilityTracker } from './visibility';

interface Opportunity { id: string; image_url: string; alt_text: string; height_fraction: number; display_seconds: number; }
interface Selection { item: Opportunity | null; server_time: string; }
interface Authorization { item: Opportunity; server_time: string; start_before: string; }
interface ShownAd { offer: Opportunity; imageUrl: string; clock: AuthorizedClock; startBefore: string; }

function loadAdImage(url: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const image = new Image();
    image.onload = () => resolve();
    image.onerror = () => reject(new Error('Imagen no disponible'));
    image.src = url;
  });
}

function visibleFraction(element: HTMLElement): number {
  const rect = element.getBoundingClientRect();
  const area = rect.width * rect.height;
  if (!Number.isFinite(area) || area <= 0) return 0;
  const width = Math.max(0, Math.min(rect.right, window.innerWidth) - Math.max(rect.left, 0));
  const height = Math.max(0, Math.min(rect.bottom, window.innerHeight) - Math.max(rect.top, 0));
  return Math.min(1, width * height / area);
}

export function PlaybackAdHost({ playbackId, profileId, eligible, storage = browserAdOutboxStore, loadImage = loadAdImage }: { playbackId: string; profileId: string; eligible: boolean; storage?: AdOutboxStore; loadImage?: (url: string) => Promise<void> }) {
  const account = api.getCustomerRef();
  const outbox = useMemo(() => account && profileId ? new AdOutbox(account, profileId, storage, (operation) => api.request(`/v1/ads/opportunities/${operation.opportunityId}/${operation.action}`, { method: 'POST', body: operation.body, profile: profileId })) : null, [account, profileId, storage]);
  const eligibleRef = useRef(eligible);
  eligibleRef.current = eligible;
  const imageLoader = useRef(loadImage);
  imageLoader.current = loadImage;
  const finishRef = useRef<(() => void) | null>(null);
  const bannerRef = useRef<HTMLDivElement>(null);
  const [shown, setShown] = useState<ShownAd | null>(null);

  useEffect(() => {
    if (!outbox || !profileId || !playbackId) return;
    let alive = true;
    let busy = false;
    let active: Opportunity | null = null;
    const consumed = new Set<string>();
    const finish = () => {
      const offer = active;
      if (!offer || consumed.has(offer.id)) return;
      consumed.add(offer.id);
      active = null;
      if (alive) setShown(null);
      void outbox.enqueueFinish(offer.id).then(() => outbox.flush()).catch(() => {});
    };
    finishRef.current = finish;
    void outbox.flush().catch(() => {});
    const select = async () => {
      if (!alive || !eligibleRef.current || busy || active) return;
      busy = true;
      try {
        if (!(await outbox.flush()) || !alive || !eligibleRef.current) return;
        const response = await api.request<Selection>('/v1/ads/opportunities', { method: 'POST', body: { playback_id: playbackId }, profile: profileId });
        if (!response.item) return;
        active = response.item;
        if (!alive) { finish(); return; }
        const imageUrl = resolveAdImageUrl(active.image_url, import.meta.env.VITE_API_BASE_URL || 'http://localhost:8088');
        if (!imageUrl || !eligibleRef.current) { finish(); return; }
        await imageLoader.current(imageUrl);
        if (!alive || !eligibleRef.current || !active) { finish(); return; }
        const requestedAt = performance.now();
        const authorized = await api.request<Authorization>(`/v1/ads/opportunities/${active.id}/authorize`, { method: 'POST', body: {}, profile: profileId });
        const receivedAt = performance.now();
        if (!alive || !eligibleRef.current || !active || authorized.item.id !== active.id) { finish(); return; }
        const clock = new AuthorizedClock(authorized.server_time, requestedAt, receivedAt);
        if (!clock.before(authorized.start_before, receivedAt)) { finish(); return; }
        setShown({ offer: active, imageUrl, clock, startBefore: authorized.start_before });
      } catch { finish(); }
      finally { busy = false; }
    };
    const poll = window.setInterval(() => { void select(); }, 30_000);
    return () => { window.clearInterval(poll); finish(); alive = false; if (finishRef.current === finish) finishRef.current = null; };
  }, [outbox, profileId, playbackId]);

  useEffect(() => { if (!eligible) finishRef.current?.(); }, [eligible]);

  useEffect(() => {
    if (!shown) return;
    const tracker = new AdVisibilityTracker();
    let confirmed = false;
    let lastTick = 0;
    let displayedMs = 0;
    let lastVisibleSignal = 0;
    const tick = () => {
      const now = performance.now();
      const fraction = bannerRef.current ? visibleFraction(bannerRef.current) : 0;
      const valid = eligibleRef.current && !document.hidden && fraction >= 0.5;
      const deadline = new Date(Date.parse(shown.startBefore) + Math.min(30, Math.max(3, shown.offer.display_seconds)) * 1000).toISOString();
      if (!valid || !shown.clock.before(deadline, now)) { finishRef.current?.(); return; }
      if (lastTick) displayedMs += Math.min(250, Math.max(0, now - lastTick));
      lastTick = now;
      if (!lastVisibleSignal || now - lastVisibleSignal >= 5000) {
        lastVisibleSignal = now;
        void api.request(`/v1/ads/opportunities/${shown.offer.id}/visible`, { method: 'POST', body: {}, profile: profileId }).catch(() => {});
      }
      if (!confirmed && tracker.sample(now, fraction, valid)) {
        confirmed = true;
        if (!outbox) { finishRef.current?.(); return; }
        void outbox.enqueueConfirm(shown.offer.id, shown.clock.observedAt(now)).then(() => outbox.flush()).catch(() => finishRef.current?.());
      }
      if (displayedMs >= Math.min(30, Math.max(3, shown.offer.display_seconds)) * 1000) finishRef.current?.();
    };
    const timer = window.setInterval(tick, 100);
    return () => window.clearInterval(timer);
  }, [shown, profileId, outbox]);

  if (!shown) return null;
  return <Banner ref={bannerRef} imageUrl={shown.imageUrl} altText={shown.offer.alt_text} heightFraction={shown.offer.height_fraction} onError={() => finishRef.current?.()} />;
}
