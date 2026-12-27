package httpapi

import (
	"net/http"
	"testing"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
)

// A record without a source is on the site and says so; one with a source
// shows it; one whose source is not published yet claims neither.
func TestPageSaysWhenThereIsNoSource(t *testing.T) {
	ed := func(wf domain.Workflow, src ...string) domain.Editorial {
		return domain.Editorial{Workflow: wf, SourceStatus: domain.SrcChecking, Rights: domain.RightsOpen, SourceIDs: src}
	}
	pub, draft := domain.WfPublished, domain.WfDraft
	addr, text, tie := "https://example.org/a", "Mətn", "src-open"
	d := store.Dataset{
		Sources: []domain.Source{{ID: "src-open", Title: "Açıq", Editorial: ed(pub)}, {ID: "src-draft", Title: "Qaralama", Editorial: ed(draft)}},
		Ashiqs:  []domain.Ashiq{{ID: "a", Slug: "a", DisplayName: "A", Name: "A", Editorial: ed(pub)}},
		Havas:   []domain.Hava{{ID: "h", Slug: "h", Name: "H", Editorial: ed(pub)}, {ID: "h2", Slug: "h2", Name: "H2", Editorial: ed(pub)}},
		Places: []domain.Place{{ID: "p", Slug: "bare", Name: "P", Level: "kend", Editorial: ed(pub)}, {ID: "p2", Slug: "open", Name: "P2", Level: "kend", Editorial: ed(pub, "src-open")},
			{ID: "p3", Slug: "waiting", Name: "P3", Level: "kend", Editorial: ed(pub, "src-draft")}},
		Poems:        []domain.Poem{{ID: "m", Slug: "m", Title: "M", Text: domain.PoemText{Original: &text}, Editorial: ed(pub)}},
		Publications: []domain.Publication{{ID: "k", Slug: "k", Title: "K", Editorial: ed(pub)}},
		Media:        []domain.MediaAsset{{ID: "v", Slug: "v", Title: "V", Editorial: ed(pub)}, {ID: "v2", Slug: "v2", Title: "V2", SourceURL: &addr, Editorial: ed(pub)}},
		Archive:      []domain.ArchiveItem{{ID: "x", Slug: "x", Title: "X", Editorial: ed(pub)}},
		Instruments:  []domain.Instrument{{ID: "s", Slug: "s", Name: "S", Editorial: ed(pub)}},
		// A tie with a source is a source of the tune as well.
		Relations: []domain.Relation{{ID: "r", Type: domain.RelCreated, From: domain.Ref{Kind: domain.KindAshiq, ID: "a"}, To: domain.Ref{Kind: domain.KindHava, ID: "h2"}, SourceID: &tie}},
	}
	h := newTestAPIWith(t, d, nil)
	for path, want := range map[string]struct {
		none    bool
		sources int
	}{
		"ashiqs/a": {true, -1}, "havas/h": {true, -1}, "havas/h2": {false, -1}, "poems/m": {true, 0}, "publications/k": {true, 0},
		"places/bare": {true, 0}, "places/open": {false, 1}, "places/waiting": {false, 0},
		"media/v": {true, 0}, "media/v2": {false, 0}, "archive/x": {true, 0}, "instruments/s": {true, 0},
	} {
		rec := get(h, "/api/v1/"+path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
			continue
		}
		got := decode(t, rec)
		if got["noSource"] != want.none {
			t.Errorf("%s: noSource %v", path, got["noSource"])
		}
		if s, ok := got["sources"].([]any); want.sources >= 0 && (!ok || len(s) != want.sources) {
			t.Errorf("%s: sources %v", path, got["sources"])
		}
	}
}
