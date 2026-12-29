import { describe, expect, it } from 'vitest';
import { AVATARS, GRID_COORDS, avatarAccent, avatarSrc } from './types';

describe('Dead Drop client types & constants', () => {
  it('defines 8 unique bespoke avatars matching server IDs', () => {
    expect(AVATARS).toHaveLength(8);
    const ids = new Set(AVATARS.map((a) => a.id));
    expect(ids.size).toBe(8);
    expect(avatarSrc('op-4')).toBe('/art/op-4.svg');
    expect(avatarSrc('unknown')).toBe('/art/op-1.svg');
    expect(avatarAccent('op-2')).toBe('#10b981');
  });

  it('defines all 16 standard A1-D4 cover grid coordinates', () => {
    expect(GRID_COORDS).toHaveLength(16);
    expect(GRID_COORDS[0]).toBe('A1');
    expect(GRID_COORDS[15]).toBe('D4');
  });
});
