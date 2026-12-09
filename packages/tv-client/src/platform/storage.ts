import { currentTVPlatform } from './runtime';

const SETTINGS_STORE = 'settings';
const REFRESH_TOKEN_KEY = 'refresh_token';
const REFRESH_KEY_KEY = 'refresh_token_key';
const REFRESH_TOKEN_VERSION = 1;
let volatileRefreshToken: string | null = null;

type EncryptedRefreshToken = {
  version: number;
  iv: string;
  ciphertext: string;
};

function database(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(currentTVPlatform().storageNamespace, 1);
    request.onupgradeneeded = (event) => {
      const db = request.result;
      const oldVersion = (event as IDBVersionChangeEvent).oldVersion;
      if (oldVersion < 1) db.createObjectStore(SETTINGS_STORE);
    };
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
    request.onblocked = () => reject(new Error('No se pudo actualizar el almacenamiento seguro'));
  });
}

function getValue<T>(db: IDBDatabase, key: string): Promise<T | undefined> {
  return new Promise((resolve, reject) => {
    const request = db.transaction(SETTINGS_STORE).objectStore(SETTINGS_STORE).get(key);
    request.onsuccess = () => resolve(request.result as T | undefined);
    request.onerror = () => reject(request.error);
  });
}

function setValue(db: IDBDatabase, key: string, value: unknown): Promise<void> {
  return new Promise((resolve, reject) => {
    const transaction = db.transaction(SETTINGS_STORE, 'readwrite');
    transaction.objectStore(SETTINGS_STORE).put(value, key);
    transaction.oncomplete = () => resolve();
    transaction.onerror = () => reject(transaction.error);
    transaction.onabort = () => reject(transaction.error ?? new Error('No se pudo guardar el almacenamiento'));
  });
}

function deleteValue(db: IDBDatabase, key: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const transaction = db.transaction(SETTINGS_STORE, 'readwrite');
    transaction.objectStore(SETTINGS_STORE).delete(key);
    transaction.oncomplete = () => resolve();
    transaction.onerror = () => reject(transaction.error);
    transaction.onabort = () => reject(transaction.error ?? new Error('No se pudo limpiar el almacenamiento'));
  });
}

function encodeBase64(bytes: Uint8Array): string {
  let binary = '';
  for (let offset = 0; offset < bytes.length; offset += 0x8000) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
  }
  return btoa(binary);
}

function decodeBase64(value: string): Uint8Array<ArrayBuffer> {
  const binary = atob(value);
  const bytes = new Uint8Array(new ArrayBuffer(binary.length));
  for (let index = 0; index < binary.length; index++) bytes[index] = binary.charCodeAt(index);
  return bytes;
}

async function getEncryptionKey(db: IDBDatabase, create: boolean): Promise<CryptoKey | null> {
  const subtle = globalThis.crypto?.subtle;
  if (!subtle) return null;
  const stored = await getValue<CryptoKey>(db, REFRESH_KEY_KEY);
  if (stored?.type === 'secret' && !stored.extractable && stored.algorithm.name === 'AES-GCM') return stored;
  if (!create) return null;
  const key = await subtle.generateKey({ name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt']);
  await setValue(db, REFRESH_KEY_KEY, key);
  return key;
}

export async function storedRefreshToken(): Promise<string | null> {
  if (volatileRefreshToken) return volatileRefreshToken;
  let db: IDBDatabase | null = null;
  try {
    db = await database();
    const value = await getValue<EncryptedRefreshToken | string>(db, REFRESH_TOKEN_KEY);
    if (!value) return null;
    if (typeof value === 'string' || value.version !== REFRESH_TOKEN_VERSION) {
      // Purge the previous plaintext format without changing the IndexedDB schema version.
      await deleteValue(db, REFRESH_TOKEN_KEY);
      return null;
    }
    const key = await getEncryptionKey(db, false);
    const subtle = globalThis.crypto?.subtle;
    if (!key || !subtle) return null;
    const decrypted = await subtle.decrypt(
      { name: 'AES-GCM', iv: decodeBase64(value.iv) },
      key,
      decodeBase64(value.ciphertext),
    );
    return new TextDecoder().decode(decrypted) || null;
  } catch {
    // A corrupt or unavailable encrypted token must never block a fresh login.
    if (db) {
      try { await deleteValue(db, REFRESH_TOKEN_KEY); } catch { /* continue with a fresh login */ }
      try { await deleteValue(db, REFRESH_KEY_KEY); } catch { /* continue with a fresh login */ }
    }
    return null;
  } finally {
    db?.close();
  }
}

export async function saveRefreshToken(token: string | null): Promise<void> {
  volatileRefreshToken = token;
  let db: IDBDatabase | null = null;
  try {
    db = await database();
    if (!token) {
      await deleteValue(db, REFRESH_TOKEN_KEY);
      await deleteValue(db, REFRESH_KEY_KEY);
      return;
    }

    const subtle = globalThis.crypto?.subtle;
    const key = subtle ? await getEncryptionKey(db, true) : null;
    if (!subtle || !key) {
      await deleteValue(db, REFRESH_TOKEN_KEY);
      await deleteValue(db, REFRESH_KEY_KEY);
      return;
    }

    const iv = globalThis.crypto.getRandomValues(new Uint8Array(new ArrayBuffer(12)));
    const ciphertext = await subtle.encrypt({ name: 'AES-GCM', iv }, key, new TextEncoder().encode(token));
    const value: EncryptedRefreshToken = {
      version: REFRESH_TOKEN_VERSION,
      iv: encodeBase64(iv),
      ciphertext: encodeBase64(new Uint8Array(ciphertext)),
    };
    await setValue(db, REFRESH_TOKEN_KEY, value);
  } catch {
    // Keep this session usable in memory on TV engines without secure storage.
    // The user will have to sign in again after the app is closed.
    if (db) {
      try { await deleteValue(db, REFRESH_TOKEN_KEY); } catch { /* keep the current session in memory */ }
      try { await deleteValue(db, REFRESH_KEY_KEY); } catch { /* keep the current session in memory */ }
    }
  } finally {
    db?.close();
  }
}

export async function readSetting<T>(key: string): Promise<T | null> {
  const db = await database();
  try {
    return (await getValue<T>(db, key)) ?? null;
  } finally {
    db.close();
  }
}

export async function saveSetting<T>(key: string, value: T): Promise<void> {
  const db = await database();
  try {
    await setValue(db, key, value);
  } finally {
    db.close();
  }
}
