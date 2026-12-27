package portrait_test

import (
	"testing"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/portrait"
)

func bucket(r domain.Rights) string {
	return map[domain.Rights]string{domain.RightsOpen: "public", domain.RightsPortalOnly: "protected"}[r]
}

func TestPlan(t *testing.T) {
	now := time.Now()
	src := portrait.Source{AshiqID: "a", SourceID: "m"}
	moved := portrait.Source{AshiqID: "a", SourceID: "m", Image: &domain.ItemImage{MediaID: "m", Focus: &domain.Point{X: 9, Y: 9}}}
	open := map[string]portrait.Origin{"m": {Rights: domain.RightsOpen, Bucket: "masters", Key: "k"}}
	made := func(s portrait.Source, origin, in string) portrait.Row {
		return portrait.Row{SourceID: "m", Tag: s.Tag(), Status: "ready", Bucket: in, UpdatedAt: now,
			Files: []portrait.File{{Key: portrait.Prefix("m", origin, s.Tag()) + "320.webp"}}}
	}
	failed := func(s portrait.Source, ago time.Duration) portrait.Row {
		return portrait.Row{SourceID: "m", Tag: s.Tag(), Status: "failed", UpdatedAt: now.Add(-ago)}
	}
	closed := func(r domain.Rights) map[string]portrait.Origin {
		return map[string]portrait.Origin{"m": {Rights: r, Bucket: "masters", Key: "k"}}
	}
	for _, c := range []struct {
		name      string
		src       []portrait.Source
		origins   map[string]portrait.Origin
		rows      []portrait.Row
		every     bool
		make, del int
	}{
		{"new", []portrait.Source{src}, open, nil, false, 1, 0},
		{"two ashiqs, one picture", []portrait.Source{src, src}, open, nil, false, 1, 0},
		{"done", []portrait.Source{src}, open, []portrait.Row{made(src, "k", "public")}, false, 0, 0},
		{"done, all asked", []portrait.Source{src}, open, []portrait.Row{made(src, "k", "public")}, true, 1, 0},
		{"another file behind the picture", []portrait.Source{src}, open, []portrait.Row{made(src, "old", "public")}, false, 1, 0},
		{"new focus: the old frame waits for the next", []portrait.Source{moved}, open, []portrait.Row{made(src, "k", "public")}, false, 1, 0},
		{"new focus is ready: the old frame goes", []portrait.Source{moved}, open, []portrait.Row{made(src, "k", "public"), made(moved, "k", "public")}, false, 0, 1},
		{"new focus failed: the old frame goes", []portrait.Source{moved}, open, []portrait.Row{made(src, "k", "public"), failed(moved, 0)}, false, 0, 1},
		{"failed just now", []portrait.Source{src}, open, []portrait.Row{failed(src, 0)}, false, 0, 0},
		{"failed long ago", []portrait.Source{src}, open, []portrait.Row{failed(src, 2*time.Hour)}, false, 1, 0},
		{"picture taken away", nil, open, []portrait.Row{made(src, "k", "public")}, false, 0, 1},
		{"picture deleted", []portrait.Source{src}, nil, []portrait.Row{made(src, "k", "public")}, false, 0, 1},
		{"restricted: no copy", []portrait.Source{src}, closed(domain.RightsRestricted), nil, true, 0, 0},
		{"unknown: no copy", []portrait.Source{src}, closed("unknown"), nil, true, 0, 0},
		{"became restricted: gone", []portrait.Source{src}, closed(domain.RightsRestricted), []portrait.Row{made(src, "k", "public")}, false, 0, 1},
		{"became restricted with a new focus: gone too", []portrait.Source{moved}, closed(domain.RightsRestricted), []portrait.Row{made(src, "k", "public")}, false, 0, 1},
		{"became portal only: out of the public bucket", []portrait.Source{src}, closed(domain.RightsPortalOnly), []portrait.Row{made(src, "k", "public")}, false, 1, 1},
		{"not in our store", []portrait.Source{src}, map[string]portrait.Origin{"m": {Rights: domain.RightsOpen}}, nil, false, 0, 0},
	} {
		got := portrait.Plan(c.src, c.origins, c.rows, bucket, c.every, now)
		if len(got.Make) != c.make || len(got.Delete) != c.del {
			t.Errorf("%s: make %d delete %d, want %d and %d", c.name, len(got.Make), len(got.Delete), c.make, c.del)
		}
	}
}

func TestOf(t *testing.T) {
	now := time.Now()
	f := []portrait.File{{Key: "x"}}
	rows := []portrait.Row{
		{Tag: "old", Bucket: "public", Files: f, UpdatedAt: now.Add(-time.Hour)}, {Tag: "new", Bucket: "public"},
		{Tag: "older", Bucket: "public", Files: f, UpdatedAt: now.Add(-2 * time.Hour)},
	}
	if r := portrait.Of(rows, "new", "public"); r == nil || r.Tag != "old" {
		t.Errorf("while the new one is made the last is shown, got %+v", r)
	}
	if r := portrait.Of(rows, "older", "public"); r == nil || r.Tag != "older" {
		t.Errorf("got %+v", r)
	}
	if r := portrait.Of(rows, "old", ""); r != nil {
		t.Errorf("rights without a copy: %+v", r)
	}
}
