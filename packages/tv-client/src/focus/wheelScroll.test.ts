// @vitest-environment jsdom
import { readFileSync } from 'node:fs';
import { afterEach, expect, it } from 'vitest';

const styles = ['../styles.css'].map((path) => readFileSync(new URL(path, import.meta.url), 'utf8')).join('\n');

afterEach(() => { document.head.innerHTML = ''; });

it('keeps the page scrollable with the Magic Remote or mouse wheel', () => {
  const style = document.createElement('style');
  style.textContent = styles;
  document.head.append(style);
  expect(getComputedStyle(document.documentElement).overflowY).toBe('auto');
});
