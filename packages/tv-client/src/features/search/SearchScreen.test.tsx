// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { api } from '../../api/http';
import { SearchScreen } from './SearchScreen';

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

it('matches Android search types and clears the query', async () => {
  vi.spyOn(api, 'request').mockImplementation(async (path) => path.startsWith('/v1/movies')
    ? { items: [{ id: 'm1', title: 'Una película', age_rating: 'ATP' }], next_cursor: null } as never
    : { items: [{ id: 's1', title: 'Una serie', age_rating: 'ATP' }], next_cursor: null } as never);
  render(<SearchScreen onBack={() => {}} onSelect={() => {}} />);
  fireEvent.change(screen.getByRole('textbox', { name: 'Buscar títulos' }), { target: { value: 'una' } });
  await screen.findByText('Una película');
  await screen.findByText('Una serie');
  fireEvent.click(screen.getByRole('button', { name: 'Películas' }));
  expect(screen.queryByText('Una serie')).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Borrar' }));
  expect(screen.getByRole('textbox', { name: 'Buscar títulos' })).toHaveProperty('value', '');
});

it('discards a late page from the previous query', async () => {
  let finishOldPage!: (page: unknown) => void;
  vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path.includes('q=uno') && path.includes('cursor=')) return new Promise((resolve) => { finishOldPage = resolve; });
    if (path.startsWith('/v1/movies') && path.includes('q=uno')) return { items: [{ id: 'm1', title: 'Uno', age_rating: 'ATP' }], next_cursor: 'next' } as never;
    if (path.startsWith('/v1/movies') && path.includes('q=dos')) return { items: [{ id: 'm2', title: 'Dos', age_rating: 'ATP' }], next_cursor: null } as never;
    return { items: [], next_cursor: null } as never;
  });
  render(<SearchScreen onBack={() => {}} onSelect={() => {}} />);
  const input = screen.getByRole('textbox', { name: 'Buscar títulos' });
  fireEvent.change(input, { target: { value: 'uno' } });
  await screen.findByText('Uno');
  fireEvent.click(screen.getByRole('button', { name: 'Más resultados' }));
  fireEvent.change(input, { target: { value: 'dos' } });
  await screen.findByText('Dos');
  finishOldPage({ items: [{ id: 'late', title: 'Privado anterior', age_rating: 'ATP' }], next_cursor: null });
  await new Promise((resolve) => setTimeout(resolve, 0));
  expect(screen.queryByText('Privado anterior')).toBeNull();
});

it('searches by an authorized genre without requiring title text', async () => {
  const request = vi.spyOn(api, 'request').mockImplementation(async (path) => {
    if (path.startsWith('/v1/movies') && path.includes('genre=Acci%C3%B3n')) return { items: [{ id: 'm1', title: 'Película de acción', age_rating: 'ATP' }], next_cursor: null } as never;
    return { items: [], next_cursor: null } as never;
  });
  render(<SearchScreen genres={['Acción', 'Drama']} onBack={() => {}} onSelect={() => {}} />);
  fireEvent.click(screen.getByRole('button', { name: 'Acción' }));
  expect(await screen.findByText('Película de acción')).toBeTruthy();
  expect(request.mock.calls.some(([path]) => path.includes('genre=Acci%C3%B3n') && path.includes('limit=24') && !path.includes('q='))).toBe(true);
  expect(screen.queryByText('Escribe al menos 2 caracteres.')).toBeNull();
});

it('limits typed search to the backend maximum of 80 characters', () => {
  render(<SearchScreen onBack={() => {}} onSelect={() => {}} />);
  expect(screen.getByRole<HTMLInputElement>('textbox', { name: 'Buscar títulos' }).maxLength).toBe(80);
});

it('uses wide artwork for search cards when the catalog provides it', async () => {
  vi.spyOn(api, 'request').mockImplementation(async (path) => path.startsWith('/v1/movies')
    ? { items: [{ id: 'm1', title: 'Arte panorámico', age_rating: 'ATP', poster_url: '/poster.jpg', backdrop_url: '/backdrop.jpg' }], next_cursor: null } as never
    : { items: [], next_cursor: null } as never);
  render(<SearchScreen onBack={() => {}} onSelect={() => {}} />);
  fireEvent.change(screen.getByRole('textbox', { name: 'Buscar títulos' }), { target: { value: 'arte' } });
  await screen.findByText('Arte panorámico');
  expect(document.querySelector<HTMLImageElement>('.search-result img')?.getAttribute('src')).toBe('/backdrop.jpg');
});
