export function initializeTizen(): () => void {
  const wheel = (event: WheelEvent) => {
    let target = event.target instanceof Element ? event.target : null;
    let scroller: Element | null = null;
    while (target) {
      if (/auto|scroll/.test(getComputedStyle(target).overflowY) && target.scrollHeight > target.clientHeight) {
        scroller = target;
        break;
      }
      target = target.parentElement;
    }
    scroller ||= document.scrollingElement || document.documentElement;
    if (!event.deltaY || scroller.scrollHeight <= scroller.clientHeight) return;
    const before = scroller.scrollTop;
    const pixels = event.deltaY * (event.deltaMode === 1 ? 40 : event.deltaMode === 2 ? scroller.clientHeight : 1);
    requestAnimationFrame(() => {
      if (scroller.scrollTop === before) scroller.scrollTop += pixels;
    });
  };
  if (typeof document !== 'undefined') {
    const probe = document.createElement('div');
    probe.style.display = 'flex'; probe.style.flexDirection = 'column'; probe.style.rowGap = '1px';
    probe.append(document.createElement('div'), document.createElement('div'));
    probe.children[0].setAttribute('style', 'height: 1px');
    probe.children[1].setAttribute('style', 'height: 1px');
    document.body.append(probe);
    if (probe.scrollHeight !== 3) document.documentElement.classList.add('no-flex-gap');
    probe.remove();
    if (typeof CSS === 'undefined' || !CSS.supports('width', 'min(100%, 1320px)')) document.documentElement.classList.add('no-css-min');
    document.addEventListener('wheel', wheel, { passive: true });
  }
  const keys = ['MediaPlay', 'MediaPause', 'MediaPlayPause', 'MediaRewind', 'MediaFastForward', 'MediaStop'];
  try {
    const input = window.tizen?.tvinputdevice;
    if (input?.registerKeyBatch) input.registerKeyBatch(keys);
    else keys.forEach((key) => { try { input?.registerKey(key); } catch { /* key unavailable on this remote */ } });
  } catch { /* browser preview or unsupported remote */ }
  return () => { if (typeof document !== 'undefined') document.removeEventListener('wheel', wheel); };
}

export function exitTizen(): void { window.tizen?.application?.getCurrentApplication().exit(); }
