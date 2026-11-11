import { expect, it, vi } from 'vitest';
import { LeaseOwner } from './leaseOwner';

it('releases an authorization that arrives after the player closes', () => {
  const release = vi.fn();
  const owner = new LeaseOwner(release);
  owner.close();
  expect(owner.accept('late')).toBe(false);
  expect(release).toHaveBeenCalledExactlyOnceWith('late');
});

it('releases its current lease exactly once across repeated cleanup', () => {
  const release = vi.fn();
  const owner = new LeaseOwner(release);
  expect(owner.accept('active')).toBe(true);
  owner.close(); owner.close();
  expect(release).toHaveBeenCalledExactlyOnceWith('active');
});
