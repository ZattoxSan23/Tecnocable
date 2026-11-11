import { expect, it } from 'vitest';
import { TrailerLifecycle } from './trailerState';

it('emits ordered trailer milestones once per attempt and closes unfinished attempts', async () => {
  const kinds: string[] = [];
  const trailer = new TrailerLifecycle(async (kind) => { kinds.push(kind); });
  await trailer.open();
  await trailer.start();
  await trailer.start();
  await trailer.end();
  await trailer.close();
  expect(kinds).toEqual(['OPEN', 'START', 'END']);
  const abandoned: string[] = [];
  const other = new TrailerLifecycle(async (kind) => { abandoned.push(kind); });
  await other.open();
  await other.close();
  expect(abandoned).toEqual(['OPEN', 'ERROR']);
});
