import type { Picture as Pic } from '../../api/types';
import { useI18n } from '../../i18n/context';
import { initials } from '../../lib/initials';
import { Picture } from './Picture';
import './medallion.css';

/** The portrait of an ashiq, or the one placeholder of the site in the same
 * 4:5 frame: a quiet figure with a saz and the initials (Ganjali 27.12).
 * Never a stock face. */
export function Medallion({ image, name, sizes, eager, bare = false }: { image?: Pic; name: string; sizes: string; eager?: boolean; /** Whether there is a portrait is not known here. */ bare?: boolean }) {
  const { t } = useI18n();
  if (image && image.srcs.length > 0) return <Picture of={image} sizes={sizes} className="medallion" eager={eager} />;
  return (
    <span className="medallion none">
      <i className="medallion-art" aria-hidden="true" />
      <b aria-hidden="true">{initials(name)}</b>
      {!bare && <small>{t('card.noPortrait')}</small>}
    </span>
  );
}

/** The same in a circle, beside a name: the face, or the initials. */
export function Face({ image, name, className = '' }: { image?: Pic; name: string; className?: string }) {
  if (image && image.srcs.length > 0) return <Picture of={{ ...image, alt: '' }} sizes="48px" className={`face ${className}`} />;
  return <span className={`face ${className}`} aria-hidden="true">{initials(name)}</span>;
}
