type FavoriteStorage = Pick<Storage, 'getItem' | 'setItem'>;
const key = (account: string, profile: string) => `tecnocable-webos-favorites:${encodeURIComponent(account)}:${encodeURIComponent(profile)}`;
const valid = (value: unknown): value is string => typeof value === 'string' && /^(MOVIE|SERIES|CHANNEL):[^:]+$/.test(value);

export function readFavorites(account: string, profile: string, storage: FavoriteStorage = localStorage): string[] {
  const raw = storage.getItem(key(account, profile));
  if (!raw) return [];
  const parsed: unknown = JSON.parse(raw);
  return Array.isArray(parsed) ? parsed.filter(valid) : [];
}

export function writeFavorites(account: string, profile: string, favorites: string[], storage: FavoriteStorage = localStorage): void {
  storage.setItem(key(account, profile), JSON.stringify(favorites.filter(valid)));
}
