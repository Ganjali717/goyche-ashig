package research

import (
	"context"
	"slices"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
)

// StoredItem is what the database says about the sources of an item.
type StoredItem struct {
	Ref     domain.Ref
	Sources []string
	// Removed: the item had a source once and an editor took it off.
	Removed bool
	// OwnPage: a picture that names the page it was taken from.
	OwnPage bool
}

// SourceLookup lists the stored items and sources for LinkSources.
type SourceLookup interface {
	StateLookup
	ItemSources(ctx context.Context, kinds []domain.Kind) ([]StoredItem, error)
	AllSources(ctx context.Context) ([]domain.Source, error)
}

// Link gives an item without sources the ones it was taken from.
type Link struct {
	Ref     domain.Ref
	Sources []string
}

// Why an item stays without a source.
const (
	WhyNotImported = "not from the research packages"
	WhyNoSource    = "the packages name no source"
	WhyRemoved     = "an editor took the source off"
)

// SourceRow is a line of the report: the items of one kind.
type SourceRow struct {
	Kind   domain.Kind
	Total  int
	Had    int // a source before
	Linked int // get one now
	Left   map[string]int
}

// SourcedKinds are the kinds the packages and the media manifests hold.
var SourcedKinds = []domain.Kind{domain.KindAshiq, domain.KindHava, domain.KindPlace, domain.KindPublication, domain.KindPoem,
	domain.KindMedia, domain.KindImage, domain.KindPage}

// PlanSources says which stored items without a source get which, and which
// source records are to be added. d is what Read made of the packages;
// media are the stored recordings with the pages they were taken from. An
// item that has any source already is not touched, whoever gave it; so a
// second run plans nothing.
func PlanSources(ctx context.Context, d store.Dataset, media []domain.MediaAsset, db SourceLookup) (add []domain.Source, links []Link, rows []SourceRow, err error) {
	for _, m := range media {
		if src, ok := MediaSource(m); ok {
			m.SourceIDs = []string{src.ID}
			d.Media = append(d.Media, m)
			d.Sources = append(d.Sources, src)
		}
	}
	all, err := db.AllSources(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	AdoptSources(&d, all)
	from := map[domain.Ref][]string{}
	inTrash := map[string]bool{}
	var refs []domain.Ref
	for _, s := range d.Sources {
		refs = append(refs, domain.Ref{Kind: domain.KindSource, ID: s.ID})
	}
	states, err := db.ItemStates(ctx, refs)
	if err != nil {
		return nil, nil, nil, err
	}
	for r, st := range states {
		inTrash[r.ID] = st.Trashed
	}
	each(&d, func(r domain.Ref, e *domain.Editorial, _ any) {
		from[r] = slices.DeleteFunc(slices.Clone(e.SourceIDs), func(id string) bool { return inTrash[id] })
	})
	stored, err := db.ItemSources(ctx, SourcedKinds)
	if err != nil {
		return nil, nil, nil, err
	}
	have := map[string]bool{}
	for _, s := range all {
		have[s.ID] = true
	}
	wanted := map[string]bool{}
	for _, k := range SourcedKinds {
		row := SourceRow{Kind: k, Left: map[string]int{}}
		for _, it := range stored {
			if it.Ref.Kind != k {
				continue
			}
			row.Total++
			src, imported := from[it.Ref]
			switch {
			case len(it.Sources) > 0 || it.OwnPage:
				row.Had++
			case it.Removed:
				row.Left[WhyRemoved]++
			case !imported:
				row.Left[WhyNotImported]++
			case len(src) == 0:
				row.Left[WhyNoSource]++
			default:
				row.Linked++
				links = append(links, Link{it.Ref, src})
				for _, id := range src {
					wanted[id] = !have[id]
				}
			}
		}
		rows = append(rows, row)
	}
	for _, s := range d.Sources {
		if wanted[s.ID] {
			add = append(add, s)
			wanted[s.ID] = false
		}
	}
	return add, links, rows, nil
}

// ImportedMedia keeps the recordings the import made: those of a manifest,
// and those taken from one of pages.
func ImportedMedia(stored []domain.MediaAsset, ms []MediaManifest, pages []string) []domain.MediaAsset {
	keys := map[string]bool{}
	for _, m := range ms {
		for _, e := range m.Items {
			keys[sourceKey(e.SourceURL)] = true
		}
	}
	for _, p := range pages {
		keys[sourceKey(p)] = true
	}
	delete(keys, "")
	var out []domain.MediaAsset
	for _, m := range stored {
		if m.SourceURL != nil && keys[sourceKey(*m.SourceURL)] {
			out = append(out, m)
		}
	}
	return out
}
