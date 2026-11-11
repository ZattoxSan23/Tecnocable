import { expect, it } from 'vitest';
import { AdOutbox, type AdOperation } from './outbox';

function memoryStore() {
  const values = new Map<string, AdOperation[]>();
  return {
    values,
    read: async (key: string) => values.get(key) || [],
    write: async (key: string, items: AdOperation[]) => { values.set(key, items); },
  };
}

it('persists confirm before finish and replays them in order after a failed send', async () => {
  const storage = memoryStore();
  const sent: string[] = [];
  let offline = true;
  const outbox = new AdOutbox('account', 'profile', storage, async (operation) => {
    if (offline) throw new Error('offline');
    sent.push(operation.action);
  });
  await outbox.enqueueConfirm('opportunity', '2026-10-08T12:00:02.000Z');
  await outbox.enqueueFinish('opportunity');
  await outbox.enqueueConfirm('opportunity', '2026-10-08T12:00:02.000Z');
  expect(await outbox.flush()).toBe(false);
  expect(sent).toEqual([]);
  offline = false;
  expect(await outbox.flush()).toBe(true);
  expect(sent).toEqual(['confirm', 'finish']);
  expect(await storage.read('ad_outbox:account:profile')).toEqual([]);
});

it('does not replay an old account or profile operation for another viewer', async () => {
  const storage = memoryStore();
  const sent: string[] = [];
  await new AdOutbox('account-a', 'profile-a', storage, async () => {}).enqueueFinish('old');
  await new AdOutbox('account-b', 'profile-b', storage, async (operation) => { sent.push(operation.opportunityId); }).flush();
  expect(sent).toEqual([]);
  expect(await storage.read('ad_outbox:account-a:profile-a')).toHaveLength(1);
});

it('serializes overlapping playback instances for the same account and profile', async () => {
  const storage = memoryStore();
  let release!: () => void;
  let entered!: () => void;
  const stalled = new Promise<void>((resolve) => { release = resolve; });
  const writing = new Promise<void>((resolve) => { entered = resolve; });
  const first = new AdOutbox('account', 'profile', storage, async () => {});
  const second = new AdOutbox('account', 'profile', storage, async () => {});
  const originalWrite = storage.write;
  let writes = 0;
  storage.write = async (key, items) => { if (++writes === 1) { entered(); await stalled; } await originalWrite(key, items); };
  const confirm = first.enqueueConfirm('offer', '2026-10-08T12:00:02.000Z');
  await writing;
  const finish = second.enqueueFinish('offer');
  await Promise.resolve();
  release();
  await Promise.all([confirm, finish]);
  expect((await storage.read('ad_outbox:account:profile')).map((item) => item.action)).toEqual(['confirm', 'finish']);
});
