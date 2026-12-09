export class AdVisibilityTracker {
  private visibleSince: number | null = null;

  sample(nowMs: number, visibleFraction: number, playbackValid: boolean): boolean {
    if (!Number.isFinite(nowMs) || !Number.isFinite(visibleFraction) || visibleFraction < 0.5 || !playbackValid) {
      this.visibleSince = null;
      return false;
    }
    if (this.visibleSince === null || nowMs < this.visibleSince) this.visibleSince = nowMs;
    return nowMs - this.visibleSince >= 2000;
  }

  reset(): void { this.visibleSince = null; }
}
