import type { Source, Sourced } from '../../api/types';
import { useI18n } from '../../i18n/context';
import { Part } from './Part';
import { Pending } from './Pending';
import { SourcesInline } from './SourcesInline';

/** «Mənbələr» of a detail page: the list, or the note that the record names
 * no source. A source that is not published yet is neither: no block. */
export function SourcesPart({ of: { sources, noSource } }: { of: Sourced }) {
  if (noSource) return <NoSource />;
  return sources.length > 0 ? <SourcesBlock items={sources} /> : null;
}

function SourcesBlock({ items }: { items: Source[] }) {
  const { t } = useI18n();
  return (
    <Part id="menbeler" title={t('profile.tab.sources')}>
      <SourcesInline items={items} />
    </Part>
  );
}

/** The block of a record without a source (the owner, 27.12). */
export function NoSource() {
  const { t } = useI18n();
  return (
    <Part id="menbeler" title={t('profile.tab.sources')}>
      <Pending>{t('sources.none')}</Pending>
    </Part>
  );
}
