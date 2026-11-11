import { currentTVPlatform } from './runtime';

function database(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(currentTVPlatform().storageNamespace, 1);
    request.onupgradeneeded = () => request.result.createObjectStore('settings');
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

export async function storedRefreshToken(): Promise<string | null> {
  const db = await database();
  return new Promise((resolve, reject) => {
    const request = db.transaction('settings').objectStore('settings').get('refresh_token');
    request.onsuccess = () => { db.close(); resolve(typeof request.result === 'string' ? request.result : null); };
    request.onerror = () => { db.close(); reject(request.error); };
  });
}

export async function saveRefreshToken(token: string | null): Promise<void> {
  const db = await database();
  return new Promise((resolve, reject) => {
    const tx = db.transaction('settings', 'readwrite');
    if (token) tx.objectStore('settings').put(token, 'refresh_token');
    else tx.objectStore('settings').delete('refresh_token');
    tx.oncomplete = () => { db.close(); resolve(); };
    tx.onerror = () => { db.close(); reject(tx.error); };
  });
}

export async function readSetting<T>(key: string): Promise<T | null> {
  const db = await database();
  return new Promise((resolve, reject) => {
    const request = db.transaction('settings').objectStore('settings').get(key);
    request.onsuccess = () => { db.close(); resolve((request.result as T | undefined) ?? null); };
    request.onerror = () => { db.close(); reject(request.error); };
  });
}

export async function saveSetting<T>(key: string, value: T): Promise<void> {
  const db = await database();
  return new Promise((resolve, reject) => {
    const tx = db.transaction('settings', 'readwrite');
    tx.objectStore('settings').put(value, key);
    tx.oncomplete = () => { db.close(); resolve(); };
    tx.onerror = () => { db.close(); reject(tx.error); };
  });
}
