import { describe, expect, it } from 'vitest';
import { playbackReadiness } from './playbackReadiness';

describe('TV preparation shown in the admin', () => {
  it('never labels an unprepared source as ready just because sprites completed', () => {
    const states = playbackReadiness([{ job_type: 'SCRUB_PREVIEW', status: 'COMPLETED', source_revision: '2' }], 'PENDING');
    expect(states.find(state => state.key === 'video')?.status).toBe('pending');
    expect(states.find(state => state.key === 'preview')?.status).toBe('ready');
  });
  it('uses the newest source revision so old completed sprites do not mask a retry', () => {
    const states = playbackReadiness([
      { job_type: 'SCRUB_PREVIEW', status: 'COMPLETED', source_revision: '2' },
      { job_type: 'SCRUB_PREVIEW', status: 'RUNNING', source_revision: '10' },
      { job_type: 'VOD_PREPARE', status: 'COMPLETED', preparation_status: 'READY', source_revision: '10' },
    ], 'VALID');
    expect(states.find(state => state.key === 'video')?.status).toBe('ready');
    expect(states.find(state => state.key === 'preview')?.status).toBe('pending');
  });
  it('marks previews from a previous source as pending when the source changes', () => {
    expect(playbackReadiness([
      { job_type: 'SCRUB_PREVIEW', status: 'COMPLETED', source_revision: '1' },
      { job_type: 'VOD_PREPARE', status: 'RUNNING', source_revision: '2' },
    ], 'PENDING').find(state => state.key === 'preview')?.status).toBe('pending');
  });
  it('explains a failed preview independently of a playable video', () => {
    const states = playbackReadiness([{ job_type: 'SCRUB_PREVIEW', status: 'FAILED' }], 'VALID');
    expect(states.find(state => state.key === 'video')?.status).toBe('ready');
    expect(states.find(state => state.key === 'preview')?.status).toBe('failed');
  });
});
