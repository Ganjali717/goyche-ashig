import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { ApiError } from '../../api/client';
import { paths } from '../../app/paths';
import { useI18n } from '../../i18n/context';
import { cms, type Workflow } from './api';
import { errorText } from './errors';
import { num } from './hello';
import { useFieldLabel, useLabel } from './msg';
import { QueryError } from './QueryError';

interface ReadyKind {
  kind: string;
  total: number;
  published: number;
  ready: number;
  notReady: number;
  noSource: number;
  missing: Record<string, number>;
}
interface ReadyList {
  items: { id: string; title: string; workflow: Workflow; noSource: boolean; noAuthor: boolean }[];
  sources: number;
}
interface Result {
  done: { id: string }[];
  failed: { id: string; title: string; code: string; message: string }[];
}

const PART = 50; // items in one request, so the progress moves

/** «Dərcə hazır olanlar»: everything of a kind that is ready, published at
 * once. The editor sees the whole list and its number first; the server
 * checks every item again. */
export function ReadyDialog({ kind: first, onClose }: { kind: string; onClose: () => void }) {
  const { t } = useI18n();
  const lbl = useLabel();
  const field = useFieldLabel();
  const qc = useQueryClient();
  const box = useRef<HTMLDialogElement>(null);
  const [kind, setKind] = useState(first);
  const [off, setOff] = useState<ReadonlySet<string>>(new Set());
  const [step, setStep] = useState<'choose' | 'sending' | 'done'>('choose');
  const [sent, setSent] = useState(0);
  const [result, setResult] = useState<Result>({ done: [], failed: [] });
  const [error, setError] = useState('');
  useEffect(() => {
    const d = box.current;
    if (d && !d.open) d.showModal();
  }, []);
  const kinds = useQuery({ queryKey: ['cms', 'ready'], queryFn: () => cms<{ kinds: ReadyKind[] }>('GET', '/cms/ready'), enabled: kind === '' });
  const list = useQuery({ queryKey: ['cms', 'ready', kind], queryFn: () => cms<ReadyList>('GET', `/cms/ready/${kind}`), enabled: kind !== '' && step === 'choose' });
  const items = list.data?.items ?? [];
  const chosen = items.filter((x) => !off.has(x.id));
  const open = (k: string) => {
    setKind(k);
    setOff(new Set());
    setError('');
    setStep('choose');
  };
  const publish = async () => {
    const ids = chosen.map((x) => x.id);
    setStep('sending');
    setSent(0);
    setError('');
    const all: Result = { done: [], failed: [] };
    try {
      for (let at = 0; at < ids.length; at += PART) {
        const r = await cms<Result>('POST', `/cms/ready/${kind}`, { ids: ids.slice(at, at + PART) });
        all.done.push(...r.done);
        all.failed.push(...r.failed);
        setSent(Math.min(at + PART, ids.length));
      }
    } catch (e) {
      // What went out before the fault is published.
      setError(errorText(e, t));
    }
    setResult(all);
    setStep('done');
    await qc.invalidateQueries({ queryKey: ['cms'] });
  };
  const name = lbl(`cms.kinds.${kind}`, kind);
  return (
    <dialog ref={box} className="cms-import cms-go-out" aria-labelledby="cms-ready-title" onClose={onClose} onCancel={(e) => { if (step === 'sending') e.preventDefault(); }}>
      <h2 id="cms-ready-title">{kind ? t('cms.ready.kind').replace('{kind}', name) : t('cms.ready.title')}</h2>
      {error && <p className="note pom" role="alert">{error}</p>}
      <QueryError error={kind ? list.error : kinds.error} />
      {kind === '' && (
        <>
          <p>{t('cms.ready.note')}</p>
          {kinds.isPending && <p role="status">{t('page.loading')}</p>}
          {kinds.isSuccess && (
            <div className="table-wrap" tabIndex={0} role="region" aria-label={t('cms.ready.title')}>
              <table className="t">
                <thead>
                  <tr>
                    <th scope="col">{t('cms.filter.kind')}</th>
                    <th scope="col">{t('cms.ready.published')}</th>
                    <th scope="col">{t('cms.ready.ready')}</th>
                    <th scope="col">{t('cms.ready.notReady')}</th>
                    <th scope="col"><span className="sr-only">{t('cms.ready.open')}</span></th>
                  </tr>
                </thead>
                <tbody>
                  {kinds.data.kinds.filter((k) => k.total > 0).map((k) => (
                    <tr key={k.kind}>
                      <td><b>{lbl(`cms.kinds.${k.kind}`, k.kind)}</b></td>
                      <td>{num(k.published)}</td>
                      <td>{num(k.ready)}</td>
                      <td>
                        {num(k.notReady)}
                        {k.notReady > 0 && <small> {Object.entries(k.missing).map(([f, n]) => `${field(f)}: ${num(n)}`).join(' · ')}</small>}
                      </td>
                      <td>
                        {k.ready > 0 && (
                          <button type="button" className="cms-btn" aria-label={`${t('cms.ready.open')}: ${lbl(`cms.kinds.${k.kind}`, k.kind)}`} onClick={() => { open(k.kind); }}>
                            {t('cms.ready.open')}
                          </button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </>
      )}
      {kind !== '' && step === 'choose' && (
        <>
          {list.isPending && <p role="status">{t('page.loading')}</p>}
          {list.isSuccess && items.length === 0 && <p role="status">{t('cms.ready.none')}</p>}
          {items.length > 0 && (
            <>
              <p role="status">
                <b>{t('cms.ready.count').replace('{n}', num(chosen.length))}</b>
                {(list.data?.sources ?? 0) > 0 && ` ${t('cms.ready.sources').replace('{n}', num(list.data?.sources ?? 0))}`}
              </p>
              <ul className="cms-go-list" tabIndex={0} aria-label={name}>
                {items.map((x) => (
                  <li key={x.id}>
                    <label>
                      <input
                        type="checkbox"
                        checked={!off.has(x.id)}
                        onChange={(e) => {
                          const next = new Set(off);
                          if (e.target.checked) next.delete(x.id);
                          else next.add(x.id);
                          setOff(next);
                        }}
                      />
                      <span>{x.title}</span>
                    </label>
                    {x.workflow !== 'draft' && <span className={`cms-status ${x.workflow}`}>{t(`cms.wf.${x.workflow}`)}</span>}
                    {(x.noAuthor || x.noSource) && <small>{[x.noAuthor && t('cms.side.noAuthor'), x.noSource && t('cms.side.noSource')].filter(Boolean).join(' · ')}</small>}
                  </li>
                ))}
              </ul>
            </>
          )}
        </>
      )}
      {step === 'sending' && (
        <>
          <p role="status">{t('cms.ready.progress').replace('{n}', num(sent)).replace('{total}', num(chosen.length))}</p>
          <progress max={chosen.length} value={sent} aria-label={t('cms.ready.title')} />
        </>
      )}
      {step === 'done' && (
        <>
          <p role="status">{t('cms.ready.done').replace('{n}', num(result.done.length))}</p>
          {result.failed.length > 0 && (
            <div className="cms-failed" role="alert">
              <b>{t('cms.ready.failed').replace('{n}', num(result.failed.length))}</b>
              <ul>
                {result.failed.map((f) => (
                  <li key={f.id}>
                    <Link to={`${paths.cms()}/material/${kind}/${encodeURIComponent(f.id)}`}>{f.title}</Link> — {errorText(new ApiError(422, f.code, f.message), t)}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </>
      )}
      <div className="cms-import-row end">
        <button type="button" className="cms-btn" disabled={step === 'sending'} onClick={() => { box.current?.close(); }}>
          {t('cms.csv.close')}
        </button>
        {kind !== '' && step !== 'sending' && (
          <button type="button" className="cms-btn" onClick={() => { open(''); }}>
            {t('cms.ready.kinds')}
          </button>
        )}
        {step === 'choose' && chosen.length > 0 && (
          <button type="button" className="cms-btn primary" onClick={() => void publish()}>
            {t('cms.ready.publish').replace('{n}', num(chosen.length))}
          </button>
        )}
      </div>
    </dialog>
  );
}
