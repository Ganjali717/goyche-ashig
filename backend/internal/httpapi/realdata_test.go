package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/research"
)

// The page of Aşıq Alı answered 500 (27.12): the sample data has no gap that
// the real data has. Every record of the research packages is asked for, with
// all that hangs on it.
func TestRealDataAnswers(t *testing.T) {
	t.Run("all published", func(t *testing.T) { realDataAnswers(t, false) })
	// What «Dərcə hazır olanlar» publishes (27.12): places without
	// coordinates (all the districts) and works without an author wait.
	t.Run("only the ready ones", func(t *testing.T) { realDataAnswers(t, true) })
}

func realDataAnswers(t *testing.T, onlyReady bool) {
	t.Helper()
	d, _, err := research.Read(time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), "../../../research/wiki-goyce-ashiqs/data", "../../../research/goyce-elmi-irs/data")
	if err != nil {
		t.Fatal(err)
	}
	// As the editors would publish it.
	for i := range d.Ashiqs {
		d.Ashiqs[i].Workflow = domain.WfPublished
	}
	for i := range d.Havas {
		d.Havas[i].Workflow = domain.WfPublished
	}
	for i := range d.Places {
		if !onlyReady || d.Places[i].Lat != nil {
			d.Places[i].Workflow = domain.WfPublished
		}
	}
	for i := range d.Publications {
		if !onlyReady || len(d.Publications[i].Authors) > 0 {
			d.Publications[i].Workflow = domain.WfPublished
		}
	}
	for i := range d.Sources {
		d.Sources[i].Workflow = domain.WfPublished
	}
	h := newTestAPIWith(t, d, nil)
	get := func(path string) []byte {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s: %d", path, rec.Code)
		}
		return rec.Body.Bytes()
	}
	asked := 0
	for kind, parts := range map[string][]string{
		"ashiqs": {"poems", "havas", "media", "publications", "sources"},
		"havas":  {"recordings", "notations", "poems", "publications", "sources"},
		"places": nil, "publications": nil,
	} {
		for cursor := ""; ; {
			var l struct {
				Items      []struct{ Slug string }
				NextCursor string
			}
			if err := json.Unmarshal(get("/api/v1/"+kind+"?limit=100&cursor="+url.QueryEscape(cursor)), &l); err != nil {
				t.Fatal(err)
			}
			for _, x := range l.Items {
				asked++
				get("/api/v1/" + kind + "/" + x.Slug)
				for _, p := range parts {
					get("/api/v1/" + kind + "/" + x.Slug + "/" + p)
				}
			}
			if cursor = l.NextCursor; cursor == "" {
				break
			}
		}
	}
	if asked < 300 {
		t.Errorf("only %d records were asked for", asked)
	}
}
