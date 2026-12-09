import type { Channel, Movie, Series } from '../../api/types';

export type HomeHero =
  | { kind: 'MOVIE'; item: Movie }
  | { kind: 'SERIES'; item: Series }
  | { kind: 'CHANNEL'; item: Channel };

export function selectHomeHero(movies: Movie[], series: Series[], channels: Channel[]): HomeHero | null {
  const featuredMovie = movies.find((item) => item.featured);
  if (featuredMovie) return { kind: 'MOVIE', item: featuredMovie };
  const featuredSeries = series.find((item) => item.featured);
  if (featuredSeries) return { kind: 'SERIES', item: featuredSeries };
  if (movies[0]) return { kind: 'MOVIE', item: movies[0] };
  if (series[0]) return { kind: 'SERIES', item: series[0] };
  if (channels[0]) return { kind: 'CHANNEL', item: channels[0] };
  return null;
}
