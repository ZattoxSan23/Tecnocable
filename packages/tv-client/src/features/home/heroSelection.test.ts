import { expect, it } from 'vitest';
import type { Channel, Movie, Series } from '../../api/types';
import { selectHomeHero } from './heroSelection';

const movie = (id: string, featured = false): Movie => ({ id, title: id, age_rating: 'ATP', featured });
const series = (id: string, featured = false): Series => ({ ...movie(id, featured), seasons: [] });
const channel = (id: string): Channel => ({ id, name: id });

it('prefers a featured movie to an earlier non-featured movie', () => {
  expect(selectHomeHero([movie('first'), movie('featured', true)], [series('show', true)], [])).toEqual({ kind: 'MOVIE', item: movie('featured', true) });
});

it('uses a featured series when no movie is featured', () => {
  expect(selectHomeHero([movie('first')], [series('show', true)], [])).toEqual({ kind: 'SERIES', item: series('show', true) });
});

it('falls back to series and channels when there are no movies', () => {
  expect(selectHomeHero([], [series('show')], [channel('live')])).toEqual({ kind: 'SERIES', item: series('show') });
  expect(selectHomeHero([], [], [channel('live')])).toEqual({ kind: 'CHANNEL', item: channel('live') });
  expect(selectHomeHero([], [], [])).toBeNull();
});
