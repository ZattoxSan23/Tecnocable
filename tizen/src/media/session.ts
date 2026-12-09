import { AvPlayEngine } from './AvPlayEngine';

let engine: AvPlayEngine | null = null;
let owner = 0;

export function acquireAVPlay(): { engine: AvPlayEngine; active: () => boolean; release: () => void } {
  const avplay = window.webapis?.avplay;
  if (!avplay) throw new Error('AVPlay no está disponible en este dispositivo');
  if (!engine) engine = new AvPlayEngine(avplay);
  const token = ++owner;
  void engine.close();
  return {
    engine,
    active: () => owner === token,
    release: () => { if (owner === token) { owner++; void engine?.close(); } },
  };
}
