/** Owns at most one playback lease, including a response delivered after cleanup. */
export class LeaseOwner {
  private id: string | null = null;
  private closed = false;

  constructor(private readonly release: (id: string) => void) {}

  accept(id: string): boolean {
    if (this.closed) { this.release(id); return false; }
    if (this.id) throw new Error('Ya existe una autorización de reproducción');
    this.id = id;
    return true;
  }

  close(): void {
    if (this.closed) return;
    this.closed = true;
    if (this.id) this.release(this.id);
    this.id = null;
  }
}
