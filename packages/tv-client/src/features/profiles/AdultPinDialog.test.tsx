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
