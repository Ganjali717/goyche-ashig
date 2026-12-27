import type { Source } from '../../api/types';
import { useI18n } from '../../i18n/context';
import { StatusBadge } from './Badges';

// Sources that come embedded in a detail response.
export function SourcesInline({ items, pages = {} }: { items: Source[]; pages?: Record<string, string> }) {
  const { t } = useI18n();
  if (items.length === 0) return <p className="muted">{t('profile.noData')}</p>;
  return (
    <ol className="sources">
      {items.map((s) => (
        <li key={s.id}>
          <b>{s.title}</b>
          {(s.citation ?? pages[s.id]) && <span className="muted"> — {[s.citation, pages[s.id]].filter(Boolean).join(', ')}</span>}
          {s.url && (
            <>
              {' '}
              <a href={s.url} target="_blank" rel="noopener noreferrer">
                {t('profile.sourceLink')}
              </a>
            </>
          )}{' '}
          <StatusBadge status={s.sourceStatus} />
        </li>
      ))}
    </ol>
  );
}
