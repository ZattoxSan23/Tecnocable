// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { initializeTizen } from './tizen';

const scroller = document.documentElement;

afterEach(() => {
  vi.unstubAllGlobals();
  Reflect.deleteProperty(scroller, 'scrollHeight');
  Reflect.deleteProperty(scroller, 'clientHeight');
  scroller.scrollTop = 0;
  document.body.innerHTML = '';
});

it('scrolls the Samsung page with the mouse wheel when native scrolling does not move it', () => {
  Object.defineProperty(scroller, 'scrollHeight', { configurable: true, value: 2000 });
  Object.defineProperty(scroller, 'clientHeight', { configurable: true, value: 1000 });
  const frames: FrameRequestCallback[] = [];
  vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => { frames.push(callback); return frames.length; });
  const dispose = initializeTizen();

  document.dispatchEvent(new WheelEvent('wheel', { deltaY: 120, bubbles: true }));
  frames.forEach((frame) => frame(0));

  expect(scroller.scrollTop).toBe(120);
  dispose();
});

it('scrolls a dialog under the pointer without moving the page behind it', () => {
  Object.defineProperty(scroller, 'scrollHeight', { configurable: true, value: 2000 });
  Object.defineProperty(scroller, 'clientHeight', { configurable: true, value: 1000 });
  const dialog = document.createElement('div');
  dialog.style.overflowY = 'auto';
  Object.defineProperty(dialog, 'scrollHeight', { value: 600 });
  Object.defineProperty(dialog, 'clientHeight', { value: 200 });
  document.body.append(dialog);
  const frames: FrameRequestCallback[] = [];
  vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => { frames.push(callback); return frames.length; });
  const dispose = initializeTizen();

  dialog.dispatchEvent(new WheelEvent('wheel', { deltaY: 120, bubbles: true }));
  frames.forEach((frame) => frame(0));

  expect(dialog.scrollTop).toBe(120);
  expect(scroller.scrollTop).toBe(0);
  dispose();
});

it('converts line-based wheel movement into a visible page scroll', () => {
  Object.defineProperty(scroller, 'scrollHeight', { configurable: true, value: 2000 });
  Object.defineProperty(scroller, 'clientHeight', { configurable: true, value: 1000 });
  const frames: FrameRequestCallback[] = [];
  vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => { frames.push(callback); return frames.length; });
  const dispose = initializeTizen();

  document.dispatchEvent(new WheelEvent('wheel', { deltaY: 3, deltaMode: WheelEvent.DOM_DELTA_LINE, bubbles: true }));
  frames.forEach((frame) => frame(0));

  expect(scroller.scrollTop).toBe(120);
  dispose();
});

it('does not scroll twice when the browser handles the wheel natively', () => {
  Object.defineProperty(scroller, 'scrollHeight', { configurable: true, value: 2000 });
  Object.defineProperty(scroller, 'clientHeight', { configurable: true, value: 1000 });
  const frames: FrameRequestCallback[] = [];
  vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => { frames.push(callback); return frames.length; });
  const dispose = initializeTizen();

  document.dispatchEvent(new WheelEvent('wheel', { deltaY: 120, bubbles: true }));
  scroller.scrollTop = 120;
  frames.forEach((frame) => frame(0));

  expect(scroller.scrollTop).toBe(120);
  dispose();
});
