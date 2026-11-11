import { describe, expect, it } from 'vitest';
import { resumeSeconds } from './resume';

describe('Android TV resume parity', () => {
  it('resumes only after 30 seconds and before 90 percent', () => {
    expect(resumeSeconds({ position_seconds: 30, duration_seconds: 100, completed: false })).toBe(0);
    expect(resumeSeconds({ position_seconds: 31, duration_seconds: 100, completed: false })).toBe(31);
    expect(resumeSeconds({ position_seconds: 90, duration_seconds: 100, completed: false })).toBe(0);
    expect(resumeSeconds({ position_seconds: 40, duration_seconds: 100, completed: true })).toBe(0);
  });
  it('rejects invalid or missing progress', () => expect(resumeSeconds(undefined)).toBe(0));
});
