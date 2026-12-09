// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { api } from '../../api/http';
import { TrailerScreen } from './TrailerScreen';

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

it('plays a direct MP4 trailer and reports OPEN, START, END without claiming load is playback', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  const request = vi.spyOn(api, 'request').mockResolvedValue(undefined as never);
  const { container } = render(<TrailerScreen title="Película" contentType="MOVIE" contentId="movie" trailer={{ provider: 'DIRECT', url: 'https://cdn.example/trailer.mp4', status: 'UNCHECKED' }} onClose={() => {}} />);
  const video = container.querySelector('video')!;
  expect(video.getAttribute('src')).toBe('https://cdn.example/trailer.mp4');
  fireEvent.loadedData(video);
  await vi.waitFor(() => expect(request.mock.calls.filter(([path]) => path === '/v1/trailers/events')).toHaveLength(1));
  fireEvent.playing(video);
  fireEvent.ended(video);
  await vi.waitFor(() => expect(request.mock.calls.filter(([path]) => path === '/v1/trailers/events')).toHaveLength(3));
  expect(request.mock.calls.filter(([path]) => path === '/v1/trailers/events').map(([, options]) => (options?.body as { kind: string }).kind)).toEqual(['OPEN', 'START', 'END']);
  expect(screen.getByRole('button', { name: 'Volver a detalles' })).toBeTruthy();
});

it('releases a failed trailer source and sends ERROR without leaving hidden playback', async () => {
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  const pause = vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  vi.spyOn(api, 'getProfile').mockReturnValue('profile');
  const request = vi.spyOn(api, 'request').mockResolvedValue(undefined as never);
  const { container } = render(<TrailerScreen title="Película" contentType="MOVIE" contentId="movie" trailer={{ provider: 'DIRECT', url: 'https://cdn.example/trailer.mp4', status: 'UNCHECKED' }} onClose={() => {}} />);
  const video = container.querySelector('video')!;
  fireEvent.error(video);
  expect(video.getAttribute('src')).toBeNull();
  expect(pause).toHaveBeenCalled();
  await vi.waitFor(() => expect(request.mock.calls.filter(([path]) => path === '/v1/trailers/events')).toHaveLength(2));
  expect(request.mock.calls.filter(([path]) => path === '/v1/trailers/events').map(([, options]) => (options?.body as { kind: string }).kind)).toEqual(['OPEN', 'ERROR']);
});
