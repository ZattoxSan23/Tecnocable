// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { AdultPinDialog } from './AdultPinDialog';

afterEach(cleanup);

it('submits exactly four digits without rendering the secret', () => {
  const onSubmit = vi.fn();
  render(<AdultPinDialog channelName="Canal adulto" busy={false} error="" onSubmit={onSubmit} onCancel={() => {}} />);
  fireEvent.click(screen.getByRole('button', { name: '1' }));
  fireEvent.click(screen.getByRole('button', { name: '2' }));
  fireEvent.click(screen.getByRole('button', { name: '3' }));
  expect(screen.getByRole('button', { name: 'Continuar' }).hasAttribute('disabled')).toBe(true);
  fireEvent.click(screen.getByRole('button', { name: '4' }));
  expect(screen.queryByText('1234')).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  expect(onSubmit).toHaveBeenCalledExactlyOnceWith('1234');
});

it('accepts six-digit adult PINs without truncating them', () => {
  const onSubmit = vi.fn();
  render(<AdultPinDialog channelName="Canal adulto" busy={false} error="" onSubmit={onSubmit} onCancel={() => {}} />);
  for (const digit of '123456') fireEvent.click(screen.getByRole('button', { name: digit }));
  expect(screen.getByLabelText('6 de 6 dígitos')).toBeTruthy();
  fireEvent.click(screen.getByRole('button', { name: '7' }));
  fireEvent.click(screen.getByRole('button', { name: 'Continuar' }));
  expect(onSubmit).toHaveBeenCalledExactlyOnceWith('123456');
});
