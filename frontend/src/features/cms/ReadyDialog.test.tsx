import { fireEvent, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { mockApi } from '../../test/mockApi';
import { renderWithApp } from '../../test/render';
import { ReadyDialog } from './ReadyDialog';

const poem = (id: string, ...tags: string[]) => ({ id, title: id, workflow: 'draft', noSource: false, noAuthor: false, tags });

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) { this.open = true; };
});
afterEach(() => { vi.unstubAllGlobals(); });

// EM 27.12: the editors publish what is checked with the book first, and
// satire is not among what goes out at once.
it('narrows the list to a label and publishes only what is seen', async () => {
  mockApi({
    '/cms/ready/poem': { items: [poem('Birinci', 'mənbə: kitabla yoxlanılıb'), poem('İkinci', 'mənbə: yalnız Vikimənbə')], sources: 2 },
  });
  renderWithApp(<ReadyDialog kind="poem" onClose={() => undefined} />);
  await screen.findByRole('checkbox', { name: 'İkinci', hidden: true });
  expect(screen.getByRole('button', { name: 'Hamısını dərc et (2)', hidden: true })).toBeTruthy();
  fireEvent.change(screen.getByLabelText('Etiket'), { target: { value: 'mənbə: kitabla yoxlanılıb' } });
  await waitFor(() => { expect(screen.queryByRole('checkbox', { name: 'İkinci', hidden: true })).toBeNull(); });
  expect(screen.getByRole('checkbox', { name: 'Birinci', hidden: true })).toBeTruthy();
  expect(screen.getByRole('button', { name: 'Hamısını dərc et (1)', hidden: true })).toBeTruthy();
});

it('says how many satirical poems wait to be published one by one', async () => {
  mockApi({ '/cms/ready': { kinds: [{ kind: 'poem', total: 30, published: 0, ready: 14, notReady: 0, noSource: 0, noAuthor: 0, held: 16, missing: {} }] } });
  renderWithApp(<ReadyDialog kind="" onClose={() => undefined} />);
  expect(await screen.findByText(/16 həcv: tək-tək dərc olunur/)).toBeTruthy();
});
