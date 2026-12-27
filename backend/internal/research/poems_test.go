package research

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
)

const seirler = "../../../research/goyce-seirler/data"

func readPoems(t *testing.T) (store.Dataset, Report) {
	t.Helper()
	dirs := SiblingPackages([]string{"../../../research/wiki-goyce-ashiqs/data", "../../../research/goyce-elmi-irs/data"})
	if len(dirs) != 3 {
		t.Fatalf("the package of the texts is not found beside the others: %v", dirs)
	}
	if again := SiblingPackages(dirs); len(again) != 3 {
		t.Fatalf("named and found: %v", again)
	}
	d, rep, err := Read(time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), dirs...)
	if err != nil {
		t.Fatal(err)
	}
	return d, rep
}

// The texts of 675 poems: 112 that were titles only and 563 new ones.
func TestPoemTexts(t *testing.T) {
	d, rep := readPoems(t)
	if rep.PoemTexts != 675 || rep.SkippedPoems != 0 || len(d.Poems) != 126+563 {
		t.Fatalf("texts %d, skipped %d, poems %d", rep.PoemTexts, rep.SkippedPoems, len(d.Poems))
	}
	sources, authors := map[string]domain.Source{}, map[string]domain.Relation{}
	for _, s := range d.Sources {
		sources[s.ID] = s
	}
	for _, r := range d.Relations {
		if r.Type == domain.RelAuthorOf && r.To.Kind == domain.KindPoem {
			if _, twice := authors[r.To.ID]; twice {
				t.Errorf("%s has two authors", r.To.ID)
			}
			authors[r.To.ID] = r
		}
	}
	labels, texts := map[string]int{}, 0
	for _, p := range d.Poems {
		tags := d.Tags[domain.Ref{Kind: domain.KindPoem, ID: p.ID}]
		if p.Text.Empty() {
			if len(tags) > 0 {
				t.Errorf("%s has labels and no text", p.ID)
			}
			continue
		}
		texts++
		by := authors[p.ID]
		if p.Workflow != domain.WfDraft || p.SourceStatus != domain.SrcChecking || p.Rights != domain.RightsOpen || len(p.SourceIDs) != 1 || by.SourceID == nil || *by.SourceID != p.SourceIDs[0] {
			t.Fatalf("poem %s: %+v by %+v", p.ID, p.Editorial, by)
		}
		src, ok := sources[p.SourceIDs[0]]
		if !ok || src.URL == nil {
			t.Fatalf("%s: source %q", p.ID, p.SourceIDs[0])
		}
		for _, tag := range tags {
			labels[tag]++
		}
		// A page only where the book was opened.
		if verified := slices.Contains(tags, TagVerified); verified != (by.Page != nil) || verified != strings.HasPrefix(*src.URL, "https://archive.org/") {
			t.Errorf("%s: %v, page %v, %s", p.ID, tags, by.Page, *src.URL)
		}
	}
	want := map[string]int{TagVerified: 329, TagBook: 193, TagWikisource: 153, domain.TagSatire: 17, TagAuthorship: 4}
	if texts != 675 || !maps.Equal(labels, want) {
		t.Errorf("%d texts, labels %v, want %v", texts, labels, want)
	}
}

// The order of the packages does not matter: a title without a text never
// takes the place of the text.
func TestPoemTextsBeforeTitles(t *testing.T) {
	d, _, err := Read(time.Now(), seirler, "../../../research/goyce-elmi-irs/data", "../../../research/wiki-goyce-ashiqs/data")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, p := range d.Poems {
		if !p.Text.Empty() {
			n++
		}
	}
	if n != 675 || len(d.Poems) != 689 {
		t.Errorf("%d texts of %d poems", n, len(d.Poems))
	}
}

// What is held back has no text anywhere: not in the file, not in the import.
func TestHeldBackHasNoText(t *testing.T) {
	b, err := os.ReadFile(seirler + "/held-back.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct{ Items []map[string]any }
	if err := json.Unmarshal(b, &f); err != nil || len(f.Items) != 197 {
		t.Fatalf("%d held back: %v", len(f.Items), err)
	}
	d, _ := readPoems(t)
	byID := map[string]domain.Poem{}
	for _, p := range d.Poems {
		byID[p.ID] = p
	}
	allowed := []string{"ashiqId", "poemId", "reason", "title", "wikisource"}
	for _, x := range f.Items {
		if keys := slices.Sorted(maps.Keys(x)); slices.ContainsFunc(keys, func(k string) bool { return !slices.Contains(allowed, k) }) {
			t.Errorf("%v: %v", x["title"], keys)
		}
		if id, _ := x["poemId"].(string); id != "" {
			if p, ok := byID[id]; !ok || !p.Text.Empty() {
				t.Errorf("%s is held back: there %v, text %v", id, ok, !p.Text.Empty())
			}
		}
	}
	// A text only by those who died before 1956: 70 years are over (art. 25.1).
	// An unknown year of the death counts as no.
	died := map[string]int{}
	for _, a := range d.Ashiqs {
		if a.DeathYear != nil {
			died[a.ID] = *a.DeathYear
		}
	}
	for _, r := range d.Relations {
		if r.Type == domain.RelAuthorOf && r.To.Kind == domain.KindPoem && !byID[r.To.ID].Text.Empty() && (died[r.From.ID] == 0 || died[r.From.ID] > 1955) {
			t.Errorf("%s by %s, who died in %d", r.To.ID, r.From.ID, died[r.From.ID])
		}
	}
}

func TestPoemTextsRefusesWhatHasNoGround(t *testing.T) {
	ok := `"id":"poem-x","slug":"x","title":"X","ashiqId":"ashiq-elesger","genre":"qosma","rights":"open","text":{"published":"a"},"wikisource":{"title":"X","url":"https://az.wikisource.org/w/index.php?oldid=1","revid":1}`
	read := func(schema, item string) (store.Dataset, Report, error) {
		r := &reader{ix: map[domain.Kind]map[string]int{}, rep: Report{Imported: map[domain.Kind]int{}}}
		err := r.poemTexts([]byte(`{"schema":"` + schema + `","sources":[],"items":[{` + item + `}]}`))
		return r.d, r.rep, err
	}
	if d, _, err := read(poemsSchema, ok); err != nil || len(d.Poems) != 1 {
		t.Fatalf("%d poems, %v", len(d.Poems), err)
	}
	if _, _, err := read("goyce-poems/v2", ok); err == nil {
		t.Error("an unknown schema was read")
	}
	for name, change := range map[string][2]string{
		"no text": {`"published":"a"`, `"published":" "`}, "not free": {`"rights":"open"`, `"rights":"unknown"`},
		"no source": {`"url":"https://az.wikisource.org/w/index.php?oldid=1"`, `"url":""`}, "unknown genre": {`"qosma"`, `"roman"`},
	} {
		if d, rep, err := read(poemsSchema, strings.Replace(ok, change[0], change[1], 1)); err != nil || len(d.Poems) != 0 || rep.SkippedPoems != 1 {
			t.Errorf("%s: %d poems, %d skipped, %v", name, len(d.Poems), rep.SkippedPoems, err)
		}
	}
}

type states map[domain.Ref]ItemState

func (s states) ItemStates(context.Context, []domain.Ref) (map[domain.Ref]ItemState, error) {
	return s, nil
}
func (states) StoredJSON(context.Context, domain.Kind, []string) (map[string]json.RawMessage, error) {
	return nil, nil
}

// A new poem keeps its author when the editors have changed the page of the
// ashiq; a poem they have changed keeps the author they gave it.
func TestAuthorOfNewPoem(t *testing.T) {
	ashiq := domain.Ref{Kind: domain.KindAshiq, ID: "a"}
	poem := func(id string) domain.Ref { return domain.Ref{Kind: domain.KindPoem, ID: id} }
	run := func(st states) []string {
		d := store.Dataset{Ashiqs: []domain.Ashiq{{ID: "a"}}, Poems: []domain.Poem{{ID: "new"}, {ID: "old"}},
			Tags:      map[domain.Ref][]string{poem("new"): {"x"}, poem("old"): {"x"}},
			Relations: []domain.Relation{{ID: "1", Type: domain.RelAuthorOf, From: ashiq, To: poem("new")}, {ID: "2", Type: domain.RelAuthorOf, From: ashiq, To: poem("old")}}}
		if _, err := KeepEditorChanges(context.Background(), &d, st); err != nil {
			t.Fatal(err)
		}
		if _, there := d.Tags[poem("old")]; there != !st[poem("old")].Edited {
			t.Errorf("labels of an edited poem: %v", d.Tags)
		}
		ids := []string{}
		for _, r := range d.Relations {
			ids = append(ids, r.ID)
		}
		return ids
	}
	if got := run(states{ashiq: {Edited: true}, poem("old"): {Edited: true}}); !reflect.DeepEqual(got, []string{"1"}) {
		t.Errorf("edited: %v", got)
	}
	if got := run(states{ashiq: {Trashed: true}}); len(got) != 0 {
		t.Errorf("deleted ashiq: %v", got)
	}
}
