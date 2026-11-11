import { describe, expect, it } from 'vitest';
import { detectSourceType, isPreparationPending, preparationMessage, safePreparationError, episodeFromURL, saveVodDraft } from './vodSource';
describe('VOD source contract', () => {
  it.each([['m3u8','HLS'],['mp4','MP4'],['mkv','MKV'],['webm','WEBM'],['avi','AVI'],['mpd','DASH']])('detects %s pathname with signed queries', (ext, type) => {
    expect(detectSourceType(`https://media.test/file.${ext.toUpperCase()}?token=x.mp4`)).toBe(type);
  });
  it('uses explicit hint for extensionless URLs', () => expect(detectSourceType('https://media.test/video?file=x.m3u8','DASH')).toBe('DASH'));
  it('accepts queued validation', () => {
    expect(isPreparationPending({status:'PENDING',preparation_status:'QUEUED'})).toBe(true);
    expect(preparationMessage({status:'PENDING',preparation_status:'QUEUED'})).toContain('programada');
  });
  it('explains feature gate and preserved source', () => {
    expect(preparationMessage({status:'INVALID',code:'VOD_PREPARATION_DISABLED'})).toContain('deshabilitada');
    expect(preparationMessage({status:'VALID',code:'EXISTING_SOURCE_UNCHANGED'})).toContain('conservada');
  });
  it('hides arbitrary server errors', () => expect(safePreparationError('https://host/video?secret=abc')).not.toContain('secret'));
});

it('batch titles omit signed queries and use safe defaults for opaque URLs', () => {
  expect(episodeFromURL('https://media.test/S01E03.Pilot.mkv?token=secret', 1)).toEqual({number:3,title:'Pilot'});
  expect(episodeFromURL('https://media.test/opaque-token?token=secret', 2)).toEqual({number:2,title:'Episodio 2'});
});

it.each([
  [{status:'VALID', preparation_status:'RUNNING'}, true],
  [{status:'VALID', preparation_status:'READY'}, false],
  [{status:'INVALID', preparation_status:'FAILED'}, false],
])('keeps published-source validity independent of candidate preparation', (result, pending) => {
  expect(isPreparationPending(result)).toBe(pending);
});

it('retains the movie as soon as create succeeds, then retries validation on the same ID', async () => {
  const calls: string[] = [];
  let saved: {id: string} | undefined;
  const create = async () => { calls.push('create'); return {id:'movie-1'}; };
  const validate = async (entity: {id:string}) => {
    expect(saved?.id).toBe(entity.id);
    calls.push(`validate:${entity.id}`);
    if (calls.length === 2) throw new Error('network failed https://source.test?token=secret');
    return {status:'PENDING',preparation_status:'QUEUED'};
  };
  const first = await saveVodDraft({create, validate, onSaved: entity => { saved = entity; }});
  expect(first.created.id).toBe('movie-1');
  expect(first.validation).toBeUndefined();
  expect(JSON.stringify(first)).not.toContain('secret');
  const retry = await saveVodDraft({saved, create, validate});
  expect(retry.validation?.status).toBe('PENDING');
  expect(calls).toEqual(['create','validate:movie-1','validate:movie-1']);
});

it('counts saved batch episodes even when validation fails and preserves their numbers for retry', async () => {
  const outcomes = await Promise.allSettled([1,2,3].map(number => saveVodDraft({
    create: async () => { if (number === 3) throw new Error('create rejected'); return {id:`episode-${number}`,episode_number:number}; },
    validate: async () => { if (number === 1) throw new Error('validation unavailable'); return {status:'PENDING'}; },
  })));
  const saved = outcomes.flatMap(result => result.status === 'fulfilled' ? [result.value] : []);
  expect(saved).toHaveLength(2);
  expect(saved.filter(result => !result.validation).map(result => result.created)).toEqual([{id:'episode-1',episode_number:1}]);
  expect(saved.filter(result => result.validation && isPreparationPending(result.validation))).toHaveLength(1);
  expect(outcomes.filter(result => result.status === 'rejected')).toHaveLength(1);
});
