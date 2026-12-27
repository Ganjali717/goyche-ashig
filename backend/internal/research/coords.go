package research

import (
	"context"
	"slices"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
)

// Point is a place the packages put on the map, with the source of the point.
type Point struct {
	ID, Name string
	Lat, Lon float64
	Source   string
	Had      []string // the sources it had before
}

// CoordinateLookup is what PlanCoordinates asks the database.
type CoordinateLookup interface {
	SourceLookup
	// OnceOnMap are the places an editor took the coordinates off.
	OnceOnMap(ctx context.Context) ([]string, error)
}

// CoordinateReport counts the stored places.
type CoordinateReport struct {
	Total, Had int
	Left       map[string][]string // why → names
}

// Why a place stays without coordinates.
const (
	WhyNoCoordinates      = "the packages give no coordinates"
	WhyCoordinatesRemoved = "an editor took the coordinates off"
	WhyPointWithoutSource = "the source of the point is in the trash"
)

// PlanCoordinates says which stored places without coordinates get the ones
// of the packages, and which source records are to be added. What an editor
// entered or took off is not touched, so a second run plans nothing. d is
// what Read made of the packages: the source of the point is the last one of
// a place (reader.placeSources).
func PlanCoordinates(ctx context.Context, d store.Dataset, stored []domain.Place, db CoordinateLookup) (add []domain.Source, points []Point, rep CoordinateReport, err error) {
	rep = CoordinateReport{Total: len(stored), Left: map[string][]string{}}
	all, err := db.AllSources(ctx)
	if err != nil {
		return nil, nil, rep, err
	}
	AdoptSources(&d, all)
	refs := make([]domain.Ref, len(d.Sources))
	for i, s := range d.Sources {
		refs[i] = domain.Ref{Kind: domain.KindSource, ID: s.ID}
	}
	states, err := db.ItemStates(ctx, refs)
	if err != nil {
		return nil, nil, rep, err
	}
	removed, err := db.OnceOnMap(ctx)
	if err != nil {
		return nil, nil, rep, err
	}
	known := map[string]domain.Place{}
	for _, p := range d.Places {
		if p.Lat != nil && p.Lon != nil && len(p.SourceIDs) > 0 {
			known[p.ID] = p
		}
	}
	wanted := map[string]bool{}
	for _, p := range stored {
		k, ok := known[p.ID]
		switch {
		case p.Lat != nil || p.Lon != nil:
			rep.Had++
		case slices.Contains(removed, p.ID):
			rep.Left[WhyCoordinatesRemoved] = append(rep.Left[WhyCoordinatesRemoved], p.Name)
		case !ok:
			rep.Left[WhyNoCoordinates] = append(rep.Left[WhyNoCoordinates], p.Name)
		default:
			src := k.SourceIDs[len(k.SourceIDs)-1]
			if states[domain.Ref{Kind: domain.KindSource, ID: src}].Trashed {
				rep.Left[WhyPointWithoutSource] = append(rep.Left[WhyPointWithoutSource], p.Name)
				continue
			}
			points = append(points, Point{ID: p.ID, Name: p.Name, Lat: *k.Lat, Lon: *k.Lon, Source: src, Had: orEmpty(p.SourceIDs)})
			wanted[src] = true
		}
	}
	for _, s := range all {
		delete(wanted, s.ID)
	}
	for _, s := range d.Sources {
		if wanted[s.ID] {
			add = append(add, s)
		}
	}
	return add, points, rep, nil
}
