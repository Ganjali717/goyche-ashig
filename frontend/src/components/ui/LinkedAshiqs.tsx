import { Link } from 'react-router-dom';
import type { LinkedAshiq } from '../../api/types';
import { paths } from '../../app/paths';
import { StatusBadge } from './Badges';
import { Face } from './Medallion';
import { TieSourceLine } from './TieSourceLine';

// Ashiqs linked to a record; each link shows how sure the relation is.
export function LinkedAshiqs({ items, empty }: { items: LinkedAshiq[]; empty: string }) {
  if (items.length === 0) return <span className="muted">{empty}</span>;
  return (
    <ul className="linked">
      {items.map((a) => (
        <li key={`${a.slug}-${a.relation}`}>
          <Link to={paths.ashiq(a.slug)}>
            <Face image={a.image} name={a.displayName} className="mini-glyph" />
            {a.displayName}
          </Link>
          <StatusBadge status={a.relationStatus} />
          <TieSourceLine of={a} />
        </li>
      ))}
    </ul>
  );
}
