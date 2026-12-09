// The Windows webOS Simulator reports an audio renderer error for unmuted media.
// A real webOS TV uses a Unix-style application path and retains normal audio.
export function isWindowsWebOSSimulator(): boolean {
  return typeof window !== 'undefined' && !!window.webOS && /^\/[A-Za-z]:\//.test(window.location.pathname);
}
