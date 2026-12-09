import { useEffect, useRef, useState } from 'react';
import { api } from '../../api/http';
import type { Content, Movie, Series } from '../../api/types';
import { videoCardFocus } from '../../focus/videoCardFocus';
import './search.css';

type SearchType = 'Todo' | 'Películas' | 'Series';
type Page<T> = { items: T[]; next_cursor?: string | null };

export function SearchScreen({ genres = [], onBack, onSelect }: { genres?: string[]; onBack: () => void; onSelect: (content: Content) => void }) {
  const [query, setQuery] = useState('');
  const [genre, setGenre] = useState<string | null>(null);
  const [type, setType] = useState<SearchType>('Todo');
  const [movies, setMovies] = useState<Movie[]>([]);
  const [series, setSeries] = useState<Series[]>([]);
  const [movieCursor, setMovieCursor] = useState<string | null>(null);
  const [seriesCursor, setSeriesCursor] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [revision, setRevision] = useState(0);
  const generation = useRef(0);

  useEffect(() => () => { generation.current++; }, []);

  useEffect(() => {
    const value = query.trim();
    setMovies([]); setSeries([]); setMovieCursor(null); setSeriesCursor(null); setError('');
    if (value.length < 2 && !genre) { setLoading(false); return; }
    let active = true;
    const controller = new AbortController();
    const timer = setTimeout(() => {
      setLoading(true);
      const filters = `${value.length >= 2 ? `q=${encodeURIComponent(value)}&` : ''}${genre ? `genre=${encodeURIComponent(genre)}&` : ''}limit=24`;
      Promise.all([
        api.request<Page<Movie>>(`/v1/movies?${filters}`, { signal: controller.signal }),
        api.request<Page<Series>>(`/v1/series?${filters}`, { signal: controller.signal }),
      ]).then(([m, s]) => {
        if (!active) return;
        setMovies(m.items); setSeries(s.items);
        setMovieCursor(m.next_cursor || null); setSeriesCursor(s.next_cursor || null);
      }).catch((cause) => { if (active) setError(cause instanceof Error ? cause.message : 'No se pudo buscar'); })
        .finally(() => { if (active) setLoading(false); });
    }, 300);
    return () => { active = false; clearTimeout(timer); controller.abort(); };
  }, [query, genre, revision]);

  const loadMore = async () => {
    const requestedGeneration = generation.current;
    const value = query.trim();
    const filters = `${value.length >= 2 ? `q=${encodeURIComponent(value)}&` : ''}${genre ? `genre=${encodeURIComponent(genre)}&` : ''}limit=24`;
    setLoading(true); setError('');
    try {
      const requests: Promise<void>[] = [];
      if (type !== 'Series' && movieCursor) requests.push(api.request<Page<Movie>>(`/v1/movies?${filters}&cursor=${encodeURIComponent(movieCursor)}`).then((page) => { if (requestedGeneration !== generation.current) return; setMovies((old) => [...old, ...page.items]); setMovieCursor(page.next_cursor || null); }));
      if (type !== 'Películas' && seriesCursor) requests.push(api.request<Page<Series>>(`/v1/series?${filters}&cursor=${encodeURIComponent(seriesCursor)}`).then((page) => { if (requestedGeneration !== generation.current) return; setSeries((old) => [...old, ...page.items]); setSeriesCursor(page.next_cursor || null); }));
      await Promise.all(requests);
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'No se pudo cargar más'); }
    finally { setLoading(false); }
  };

  const visibleMovies = type !== 'Series' ? movies : [];
  const visibleSeries = type !== 'Películas' ? series : [];
  const hasMore = (type !== 'Series' && movieCursor) || (type !== 'Películas' && seriesCursor);

  return <main className="search-screen">
    <div className="search-heading"><h1>Buscar en Tecnocable GO</h1><button data-tv-focus className="search-back" onClick={onBack}>Volver</button></div>
    <input data-tv-focus autoFocus aria-label="Buscar títulos" maxLength={80} value={query} onChange={(event) => { generation.current++; setQuery(event.target.value); }} placeholder="Buscar películas y series" />
    <div className="search-types">{(['Todo', 'Películas', 'Series'] as SearchType[]).map((item) => <button data-tv-focus key={item} className={type === item ? 'selected' : ''} onClick={() => setType(item)}>{item}</button>)}{query && <button data-tv-focus onClick={() => { generation.current++; setQuery(''); }}>Borrar</button>}</div>
    {genres.length > 0 && <div className="channel-categories search-genres" role="group" aria-label="Géneros"><button data-tv-focus aria-pressed={!genre} className={!genre ? 'selected' : ''} onClick={() => { generation.current++; setGenre(null); }}>Todos los géneros</button>{genres.map((item) => <button data-tv-focus key={item} aria-pressed={genre === item} className={genre === item ? 'selected' : ''} onClick={() => { generation.current++; setGenre(item); }}>{item}</button>)}</div>}
    {query.trim().length < 2 && !genre && <p>Escribe al menos 2 caracteres o elige un género.</p>}
    {error && <div role="alert" className="error">{error}<button data-tv-focus onClick={() => setRevision((value) => value + 1)}>Reintentar</button></div>}
    {!loading && (query.trim().length >= 2 || genre) && !error && visibleMovies.length + visibleSeries.length === 0 && <p>No encontramos resultados.</p>}
    {visibleMovies.length > 0 && <section><h2>Películas</h2><div className="search-results">{visibleMovies.map((movie) => <button data-tv-focus {...videoCardFocus} className="search-result" key={movie.id} onClick={() => onSelect({ ...movie, kind: 'MOVIE' })}>{(movie.backdrop_url || movie.artwork_url || movie.poster_url) && <picture><source media="(max-height: 760px)" srcSet={movie.poster_url || movie.backdrop_url || movie.artwork_url} /><img src={movie.backdrop_url || movie.artwork_url || movie.poster_url} alt="" loading="lazy" /></picture>}<span>{movie.title}</span></button>)}</div></section>}
    {visibleSeries.length > 0 && <section><h2>Series</h2><div className="search-results">{visibleSeries.map((show) => <button data-tv-focus {...videoCardFocus} className="search-result" key={show.id} onClick={() => onSelect({ ...show, kind: 'SERIES' })}>{(show.backdrop_url || show.artwork_url || show.poster_url) && <picture><source media="(max-height: 760px)" srcSet={show.poster_url || show.backdrop_url || show.artwork_url} /><img src={show.backdrop_url || show.artwork_url || show.poster_url} alt="" loading="lazy" /></picture>}<span>{show.title}</span></button>)}</div></section>}
    {loading && <p>Cargando…</p>}
    {hasMore && <button data-tv-focus disabled={loading} className="secondary" onClick={() => void loadMore()}>Más resultados</button>}
  </main>;
}
