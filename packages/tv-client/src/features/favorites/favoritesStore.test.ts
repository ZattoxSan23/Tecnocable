// @vitest-environment jsdom
import { afterEach, expect, it } from 'vitest';
import { readFavorites, writeFavorites } from './favoritesStore';

afterEach(() => localStorage.clear());

it('separates favorites by account and profile even for identical content IDs', () => {
  writeFavorites('account-a', 'profile', ['MOVIE:film']);
  expect(readFavorites('account-a', 'profile')).toEqual(['MOVIE:film']);
  expect(readFavorites('account-b', 'profile')).toEqual([]);
  expect(readFavorites('account-a', 'other-profile')).toEqual([]);
});

it('does not change stored favorites when writing fails', () => {
  writeFavorites('account-a', 'profile', ['MOVIE:film']);
  expect(() => writeFavorites('account-a', 'profile', ['SERIES:series'], {
    setItem: () => { throw new Error('quota'); }, getItem: localStorage.getItem.bind(localStorage),
  })).toThrow('quota');
  expect(readFavorites('account-a', 'profile')).toEqual(['MOVIE:film']);
});
