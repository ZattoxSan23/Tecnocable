declare global {
  interface Window {
    webOS?: { platformBack: () => void };
  }
}

/** Returns control to webOS at the app root; no-op in a desktop preview. */
export function exitToPlatform(): void {
  window.webOS?.platformBack();
}
