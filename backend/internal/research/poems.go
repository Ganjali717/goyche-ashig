package research

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/search"
)

// Labels the import gives to poems with a text, so that the editors can
// filter by them (Ganjali 27.12): how far the text was checked.
const (
	TagVerified   = "mənbə: kitabla yoxlanılıb"     // found in the book, the page is known
	TagBook       = "mənbə: kitab, yoxlanılmayıb"   // Wikisource names the book, nobody looked
	TagWikisource = "mənbə: yalnız Vikimənbə"       // no printed source is named
	TagAuthorship = "müəllifliyi yoxlanmalıdır"     // a similar text stands under another ashiq
	flagAuthor    = "müəllifliyi-yoxla"             // the package's word for it
	poemsSchema   = "goyce-poems/v1"                // of poems.json
	poemsPackage  = "goyce-seirler"                 // its directory
	wikisourceSrc = "src-wikisource-"               // + the revision
	namedEdition  = "Vikimənbədə göstərilən nəşr: " // the edition Wikisource names, unchecked
)

// SiblingPackages adds the package of the texts of poems when it lies next to
// the given ones (research/<package>/data), as MediaDirs does with the
// manifests: the import command of the servers names only the first two.
func SiblingPackages(dirs []string) []string {
	out := slices.Clone(dirs)
	for _, d := range dirs {
		next := filepath.Join(d, "..", "..", poemsPackage, "data")
		if st, err := os.Stat(next); err != nil || !st.IsDir() {
			continue
		}
		if !slices.ContainsFunc(out, func(x string) bool { return filepath.Clean(x) == next }) {
			out = append(out, next)
		}
	}
	return out
}

type poemBook struct {
	ID, SourceID, Title string
	Author, Publisher   *string
	Place, URL, Pages   *string
	Year                int
	LinesFound          float64
}

func (b poemBook) source(id string) domain.Source {
	var parts []string
	for _, p := range []*string{b.Author, b.Place, b.Publisher} {
		if s := strings.TrimSpace(deref(p)); s != "" {
			parts = append(parts, s)
		}
	}
	if b.Year > 0 {
		parts = append(parts, strconv.Itoa(b.Year))
	}
	kind, cite := "kitab", strings.Join(parts, ", ")
	return domain.Source{ID: id, Title: b.Title, Type: &kind, Citation: &cite, URL: b.URL}
}

// poemTexts reads poems.json: the texts of poems whose authors died in 1926 or
// earlier. Its companion held-back.json (texts we may not show, or are not
// sure of) is never read.
func (r *reader) poemTexts(b []byte) error {
	var f struct {
		Schema  string
		Sources []poemBook
		Items   []struct {
			envelope
			ID, Slug, Title, AshiqID, Genre string
			Form                            *string
			Text                            domain.PoemText
			Book                            *poemBook
			CitedByWikisource               *string
			Wikisource                      *struct {
				Title, URL string
				Revid      int
			}
			RightsBasis string
			Flags       []string
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	if f.Schema != poemsSchema {
		return fmt.Errorf("schema %q, want %q", f.Schema, poemsSchema)
	}
	books := map[string]string{}
	for _, s := range f.Sources {
		books[s.ID] = r.source(s.source(s.ID))
	}
	for _, x := range f.Items {
		if x.ID == "" || x.Slug == "" || strings.TrimSpace(x.Title) == "" || x.Text.Empty() || x.Rights != domain.RightsOpen || !slices.Contains(poemForms, x.Genre) {
			r.rep.SkippedPoems++
			continue
		}
		var src string
		var page *string
		tags := []string{}
		switch {
		case x.Book != nil && deref(x.Book.Pages) != "" && books[x.Book.SourceID] != "":
			at := "s. " + *x.Book.Pages
			src, page = books[x.Book.SourceID], &at
			tags = append(tags, TagVerified)
		case x.Wikisource != nil && x.Wikisource.URL != "":
			web, cite := "veb", "Vikimənbə (az)"
			tag := TagWikisource
			if c := strings.TrimSpace(deref(x.CitedByWikisource)); c != "" {
				cite, tag = cite+". "+namedEdition+c, TagBook
			}
			src = r.source(domain.Source{ID: wikisourceSrc + strconv.Itoa(x.Wikisource.Revid), Title: "Vikimənbə: " + x.Wikisource.Title, Type: &web, Citation: &cite, URL: &x.Wikisource.URL})
			tags = append(tags, tag)
		default: // a text from nowhere is not taken
			r.rep.SkippedPoems++
			continue
		}
		for _, flag := range x.Flags {
			switch {
			case flag == domain.TagSatire:
				tags = append(tags, flag)
			case strings.HasPrefix(flag, flagAuthor):
				tags = append(tags, TagAuthorship)
			}
		}
		for i := range x.Text.Variants {
			x.Text.Variants[i].SourceID = src
		}
		x.Text.Variants = orEmpty(x.Text.Variants)
		put(r, domain.KindPoem, &r.d.Poems, x.ID, domain.Poem{
			Editorial: r.editorial(x.envelope, domain.RightsOpen, []string{src}), ID: x.ID, Slug: x.Slug, Title: x.Title, SortKey: search.SortKey(x.Title),
			Genre: x.Genre, IsEpic: x.Genre == "dastan", Chapters: []string{}, Text: x.Text,
		})
		r.relate(domain.Relation{ID: "rel-author-" + strings.TrimPrefix(x.ID, "poem-"), Type: domain.RelAuthorOf, From: domain.Ref{Kind: domain.KindAshiq, ID: x.AshiqID},
			To: domain.Ref{Kind: domain.KindPoem, ID: x.ID}, SourceID: &src, Page: page})
		if r.d.Tags == nil {
			r.d.Tags = map[domain.Ref][]string{}
		}
		r.d.Tags[domain.Ref{Kind: domain.KindPoem, ID: x.ID}] = tags
		r.note(domain.KindPoem, x.ID, "text", map[string]any{"form": x.Form, "rightsBasis": x.RightsBasis, "wikisource": x.Wikisource, "citedByWikisource": x.CitedByWikisource, "book": x.Book, "flags": x.Flags})
		r.rep.PoemTexts++
	}
	return nil
}

// poemForms are the genres poems.json may use: those of the site.
var poemForms = append(slices.Clone(genres), "diger")
