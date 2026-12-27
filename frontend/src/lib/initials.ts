// The title everybody here has says nothing about the person.
const TITLES = new Set(['aşıq', 'aşığ', 'ashig', 'ashiq', 'ашуг', 'ашыг']);

/** The first letters of the first two names, «Aşıq» and what is in brackets
 * left out. The server does the same for link pictures
 * (backend/internal/portrait); initials.cases.json is the test of both. */
export function initials(name: string): string {
  const words = (name.split('(')[0] ?? '').split(/\s+/).map((w) => w.replace(/^[^\p{L}]+|[^\p{L}]+$/gu, '')).filter(Boolean);
  const own = words.filter((w) => !TITLES.has(w.toLocaleLowerCase('az')));
  return (own.length > 0 ? own : words).slice(0, 2).map((w) => (Array.from(w)[0] ?? '').toLocaleUpperCase('az')).join('');
}
