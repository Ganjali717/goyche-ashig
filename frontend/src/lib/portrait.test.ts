import { describe, expect, it } from 'vitest';
import { initials } from './initials';
import names from './initials.cases.json';
import { portraitFrame, type Box, type FoundFace, type Point } from './portraitFrame';
import frames from './portraitFrame.cases.json';

interface Case { name: string; w: number; h: number; focus?: Point; crop?: Box; face?: FoundFace; rect: number[] }

// The same cases are read by the Go tests (backend/internal/portrait).
describe('portraits', () => {
  it.each(names as [string, string][])('initials of «%s» are «%s»', (name, want) => {
    expect(initials(name)).toBe(want);
  });
  it.each(frames as Case[])('frame: $name', ({ w, h, focus, crop, face, rect }) => {
    const r = portraitFrame(w, h, focus, crop, face);
    expect([r.x, r.y, r.w, r.h]).toEqual(rect);
  });
});
