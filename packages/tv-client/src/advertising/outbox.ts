import { readSetting, saveSetting } from '../platform/storage';

export interface AdOperation {
  opportunityId: string;
  action: 'confirm' | 'finish';
  body: Record<string, unknown>;
}

export interface AdOutboxStore {
  read(key: string): Promise<AdOperation[]>;
  write(key: string, items: AdOperation[]): Promise<void>;
}

export const browserAdOutboxStore: AdOutboxStore = {
  read: async (key) => (await readSetting<AdOperation[]>(key)) ?? [],
  write: (key, items) => saveSetting(key, items),
};

const scopeQueues = new Map<string, Promise<void>>();

export class AdOutbox {
  private readonly key: string;

  constructor(account: string, profile: string, private readonly storage: AdOutboxStore, private readonly send: (operation: AdOperation) => Promise<unknown>) {
    if (!account || !profile) throw new Error('Cuenta y perfil requeridos para anuncios');
    this.key = `ad_outbox:${encodeURIComponent(account)}:${encodeURIComponent(profile)}`;
  }

  private serialize<T>(task: () => Promise<T>): Promise<T> {
    const result = (scopeQueues.get(this.key) || Promise.resolve()).then(task, task);
    const tail = result.then(() => {}, () => {});
    scopeQueues.set(this.key, tail);
    void tail.then(() => { if (scopeQueues.get(this.key) === tail) scopeQueues.delete(this.key); });
    return result;
  }

  private enqueue(operation: AdOperation): Promise<void> {
    return this.serialize(async () => {
      const items = await this.storage.read(this.key);
      if (items.some((item) => item.opportunityId === operation.opportunityId && item.action === operation.action)) return;
      if (items.length >= 32) throw new Error('Cola de anuncios llena');
      await this.storage.write(this.key, [...items, operation]);
    });
  }

  enqueueConfirm(opportunityId: string, observedAt: string): Promise<void> {
    return this.enqueue({ opportunityId, action: 'confirm', body: { visible_ms: 2000, observed_at: observedAt } });
  }

  enqueueFinish(opportunityId: string): Promise<void> {
    return this.enqueue({ opportunityId, action: 'finish', body: {} });
  }

  flush(): Promise<boolean> {
    return this.serialize(async () => {
      const items = await this.storage.read(this.key);
      for (let index = 0; index < items.length; index++) {
        try { await this.send(items[index]); }
        catch { return false; }
        await this.storage.write(this.key, items.slice(index + 1));
      }
      return true;
    });
  }
}
