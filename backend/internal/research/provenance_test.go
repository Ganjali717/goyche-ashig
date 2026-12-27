package research

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
)

func readAll(t *testing.T) store.Dataset {
	t.Helper()
	d, _, err := Read(time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), "../../../research/wiki-goyce-ashiqs/data", "../../../research/goyce-elmi-irs/data")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Each record names the source it was taken from, and the source is there.
func TestEveryRecordNamesItsSource(t *testing.T) {
	d := readAll(t)
	have := map[string]domain.Source{}
	for _, s := range d.Sources {
		have[s.ID] = s
	}
	each(&d, func(r domain.Ref, e *domain.Editorial, _ any) {
		if r.Kind == domain.KindSource || r.Kind == domain.KindImage {
			return // a picture names its page itself
		}
		if len(e.SourceIDs) == 0 {
			t.Errorf("%s/%s has no source", r.Kind, r.ID)
		}
		for i, id := range e.SourceIDs {
			if _, ok := have[id]; !ok || slices.Contains(e.SourceIDs[:i], id) {
				t.Errorf("%s/%s: source %s missing or twice", r.Kind, r.ID, id)
			}
		}
	})
	for _, im := range d.Images {
		if im.PageURL == nil || *im.PageURL == "" {
			t.Errorf("image %s names no page", im.ID)
		}
	}

	from := func(k domain.Kind, id string) (out []string) {
		each(&d, func(r domain.Ref, e *domain.Editorial, _ any) {
			if r.Kind == k && r.ID == id {
				out = e.SourceIDs
			}
		})
		return out
	}
	for _, tc := range []struct {
		kind domain.Kind
		id   string
		want []string
	}{
		// The article of the village, in the revision that was read.
		{domain.KindPlace, "place-abdalagali", []string{"src-wiki-abdalagali"}},
		// A district rests on the article of the mahal and its point on that
		// of its centre town, a village known
		// only from the list of 1829–1832 on the list and that article.
		{domain.KindPlace, "place-kever", []string{"src-wiki-goyce-mahali", "src-wiki-kever-seher"}},
		{domain.KindPlace, "place-adatepe", []string{"src-i-sopen-1829-1832-ci-iller-kameral-siyahiyaalinmasi", "src-wiki-goyce-mahali"}},
		{domain.KindHava, "hava-goyce-qaytagi", []string{dictionaryID}},
		// A work known from the references of an article: that article.
		{domain.KindPublication, "pub-wiki-miskin-abdal-sefevilerin-boyuk-ideoloqu-sufi-seyxi-seirleri-", []string{"src-wiki-miskin-abdal"}},
	} {
		if got := from(tc.kind, tc.id); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.id, got, tc.want)
		}
	}
	if u := have["src-wiki-abdalagali"].URL; u == nil || sourceKey(*u) != "az.wikipedia.org/wiki/Abdalağalı" || *u != "https://az.wikipedia.org/w/index.php?title=Abdalağalı&oldid=8194575" {
		t.Errorf("the address of the revision: %v", u)
	}
}

// One source is one record. Two addresses the package itself lists more than
// once: three articles of one issue, and one page by its name and its address.
func TestOneSourceOneRecord(t *testing.T) {
	d := readAll(t)
	byKey := map[string][]string{}
	for _, s := range d.Sources {
		byKey[keyOf(s)] = append(byKey[keyOf(s)], s.ID)
	}
	listed := []string{"azab.az/Ozan/OZAN-22.pdf", "musigi-dunya.az/new/added.asp?action=print&txt=144"}
	for k, ids := range byKey {
		if len(ids) > 1 && !slices.Contains(listed, k) {
			t.Errorf("%s: %v", k, ids)
		}
	}
	if again := readAll(t); !reflect.DeepEqual(d, again) {
		t.Error("the second reading differs")
	}
}

// The rule of the ties is untouched: an attribution, which is a conclusion
// of the research, still names no source and so stays off the site.
func TestTiesKeepTheirRule(t *testing.T) {
	n, bare := 0, 0
	for _, r := range readAll(t).Relations {
		if slices.Contains(domain.AshiqHavaTypes, r.Type) {
			n++
			if r.Unsourced() {
				bare++
			}
		}
	}
	if n == 0 || bare != 7 {
		t.Errorf("%d of %d ties without a source, want 7", bare, n)
	}
}

func TestSourceKey(t *testing.T) {
	for _, same := range [][]string{
		{"https://az.wikipedia.org/wiki/Aşıq_Ələsgər", "https://az.wikipedia.org/w/index.php?title=Aşıq_Ələsgər&oldid=1", "https://az.wikipedia.org/wiki/A%C5%9F%C4%B1q_%C6%8Fl%C9%99sg%C9%99r"},
		{"http://www.azab.az/a.pdf", "https://azab.az/a.pdf"},
		{"https://x.az/a/", "https://x.az/a"},
		{"https://www.youtube.com/watch?v=abc", "https://youtu.be/abc"},
	} {
		for _, u := range same[1:] {
			if sourceKey(u) != sourceKey(same[0]) {
				t.Errorf("%s ≠ %s", sourceKey(u), sourceKey(same[0]))
			}
		}
	}
	if sourceKey("https://x.az/a?p=1") == sourceKey("https://x.az/a?p=2") || sourceKey("kitab") != "" {
		t.Error("different pages are one, or a word is an address")
	}
}

// Nothing is made up: a record whose package names no source has none.
func TestNoSourceNamed(t *testing.T) {
	r := &reader{ix: map[domain.Kind]map[string]int{}}
	for _, raw := range []string{``, `{}`, `{"basis":"kənd sakinlərinin dediyi"}`, `{"wikipedia":"yoxdur"}`} {
		if got := r.placeSources(json.RawMessage(raw)); got != nil {
			t.Errorf("place %s: %v", raw, got)
		}
	}
	if got := r.pubSources(json.RawMessage(`{"origins":[{"src":"kitab rəfi","kind":"x"}],"raw":"Ad, 1999"}`), []string{"ashiq-ali"}); got != nil {
		t.Errorf("publication: %v", got)
	}
	if len(r.d.Sources) != 0 {
		t.Errorf("sources %v", r.d.Sources)
	}
}

// A source an editor has entered already is used, not entered again.
func TestAdoptSources(t *testing.T) {
	str := func(s string) *string { return &s }
	src := "src-new"
	d := store.Dataset{
		Sources:   []domain.Source{{ID: "src-new", Title: "A", URL: str("https://www.x.az/a")}, {ID: "src-own", Title: "B"}},
		Havas:     []domain.Hava{{ID: "h", Editorial: domain.Editorial{SourceIDs: []string{"src-new", "src-own"}}}},
		Relations: []domain.Relation{{ID: "r", SourceID: &src}},
	}
	AdoptSources(&d, []domain.Source{{ID: "src-editor", Title: "Başqa ad", URL: str("http://x.az/a/")}, {ID: "src-own", Title: "B"}})
	if len(d.Sources) != 1 || d.Sources[0].ID != "src-own" || !slices.Equal(d.Havas[0].SourceIDs, []string{"src-editor", "src-own"}) || *d.Relations[0].SourceID != "src-editor" {
		t.Errorf("%+v", d)
	}
}
