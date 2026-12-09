// @vitest-environment jsdom
import { expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import { Banner } from './Banner';

it('renders a non-interactive bottom image at the server height fraction', () => {
  render(<Banner imageUrl="https://cdn.example/banner.gif" altText="Anuncio" heightFraction={0.2} />);
  const image = screen.getByRole('img', { name: 'Anuncio' });
  expect(image.getAttribute('src')).toBe('https://cdn.example/banner.gif');
  expect(image.closest('.playback-banner')).toHaveProperty('style', expect.objectContaining({ height: '20%' }));
});
