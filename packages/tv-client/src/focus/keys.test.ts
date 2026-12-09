import { describe, expect, it } from 'vitest';
import { tvKey } from './keys';

describe('LG remote key mapping', () => {
  it('handles Back and five-way navigation', () => {
    expect(tvKey(461)).toBe('back');
    expect(tvKey(37)).toBe('left');
    expect(tvKey(38)).toBe('up');
    expect(tvKey(39)).toBe('right');
    expect(tvKey(40)).toBe('down');
    expect(tvKey(13)).toBe('enter');
    expect(tvKey(412)).toBe('rewind');
    expect(tvKey(417)).toBe('forward');
  });
  it('ignores unrelated keys', () => expect(tvKey(1234)).toBeNull());
});
