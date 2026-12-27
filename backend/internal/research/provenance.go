package research

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/search"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
)

// Where a record was taken from (the owner's decision of 27.12): the import
// names the source that stands in the package itself — an article, a page of
// a site, a file of a library — and nothing else. A record of which the
// package names none stays without a source, for the editors.

// Sites the packages were read from, as their READMEs name them.
const (
	youthLibraryHost = "ryl.az"           // Respublika Gənclər Kitabxanası, e-baza «Aşıq Ələsgər-200»
	elesgerHost      = "dede-alesker.com" // «Ələsgər ocağı»
	wikipediaAZ      = "az.wikipedia.org"
	articleMark      = " (az.wikipedia)" // a place's basis: «<article> (az.wikipedia): …»
	chopinMark       = "Şopen siyahısı"  // a place's basis: only the list of 1829–1832
	chopinArticle    = "Göyçə mahalı"    // the article the list was read through
)

// sourceKey makes the addresses of one page equal, however they are written:
// the scheme, «www.», the closing slash, %-escapes, the revision of a
// Wikipedia article, the short form of a YouTube address.
func sourceKey(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	if title := articleTitle(u); title != "" {
		return host + "/wiki/" + title
	}
	switch host {
	case "youtube.com", "m.youtube.com":
		if v := u.Query().Get("v"); v != "" {
			return "youtube/" + v
		}
	case "youtu.be":
		return "youtube/" + strings.Trim(u.Path, "/")
	}
	key := host + strings.TrimRight(search.NFC(u.Path), "/")
	if u.RawQuery != "" {
		key += "?" + u.RawQuery
	}
	return key
}

// articleTitle is the title in the address of a Wikipedia article.
func articleTitle(u *url.URL) string {
	if !strings.HasSuffix(strings.ToLower(u.Host), "wikipedia.org") {
		return ""
	}
	t := u.Query().Get("title")
	if t == "" {
		t, _ = strings.CutPrefix(u.Path, "/wiki/")
		if t == u.Path {
			return ""
		}
	}
	return strings.ReplaceAll(search.NFC(t), " ", "_")
}

// textKey is the identity of a source without an address: title and edition.
func textKey(s domain.Source) string {
	c := ""
	if s.Citation != nil {
		c = *s.Citation
	}
	return "text/" + search.Fold(s.Title) + "\x00" + search.Fold(c)
}

// keyOf is what makes two source records one source.
func keyOf(s domain.Source) string {
	if s.URL != nil {
		if k := sourceKey(*s.URL); k != "" {
			return k
		}
	}
	return textKey(s)
}

// source returns the id of the record of s, adding it when the packages
// have none for the same address (or title and edition) yet.
func (r *reader) source(s domain.Source) string {
	k := keyOf(s)
	if id, ok := r.srcKeys[k]; ok {
		return id
	}
	s.Editorial = r.editorial(envelope{}, domain.RightsOpen, nil)
	s.SortKey = search.SortKey(s.Title)
	put(r, domain.KindSource, &r.d.Sources, s.ID, s)
	r.keySource(s)
	return s.ID
}

// keySource remembers a source by its key; the first one with a key keeps it.
func (r *reader) keySource(s domain.Source) {
	if r.srcKeys == nil {
		r.srcKeys = map[string]string{}
	}
	if k := keyOf(s); r.srcKeys[k] == "" {
		r.srcKeys[k] = s.ID
	}
}

// web returns the source record of a web page the package names. owner is
// who the package says keeps it ("" when it does not).
func (r *reader) web(raw, owner string) (string, bool) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", false
	}
	if id, ok := r.srcKeys[sourceKey(raw)]; ok {
		return id, true
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	web := "veb"
	s := domain.Source{URL: &raw, Type: &web}
	if owner != "" {
		s.Citation = &owner
	}
	last := strings.TrimSuffix(path.Base(u.Path), path.Ext(u.Path))
	words := strings.Join(strings.FieldsFunc(last, func(c rune) bool { return c == '_' || c == '-' }), " ")
	switch {
	case host == dictionaryHost:
		return r.dictionarySource(), true
	case articleTitle(u) != "":
		return r.article(raw), true
	case host == youthLibraryHost:
		s.ID, s.Title = "src-ryl-"+search.Slug(last), "«Aşıq Ələsgər-200» e-bazası: "+words
	case host == elesgerHost:
		s.ID, s.Title = "src-dede-alesker-"+search.Slug(last), "Ələsgər ocağı (dede-alesker.com): "+words
	default:
		s.ID, s.Title = "src-"+search.Slug(host+" "+u.Path), host+strings.TrimRight(u.Path, "/")
	}
	return r.source(s), true
}

// article is the record of a Wikipedia article, written as the ones the wiki
// package already has.
func (r *reader) article(raw string) string {
	u, _ := url.Parse(raw)
	title := strings.ReplaceAll(articleTitle(u), "_", " ")
	kind, cite := "vikipediya", "Vikipediya töhfəçiləri, Vikipediya (az)"
	if u.Host != wikipediaAZ {
		cite = "Vikipediya töhfəçiləri, " + u.Host
	}
	return r.source(domain.Source{ID: "src-wiki-" + search.Slug(title), Title: "Vikipediya: " + title, Type: &kind, Citation: &cite, URL: &raw})
}

// articleURL is the address of an article of the Azerbaijani Wikipedia, of
// the revision that was read when it is known.
func articleURL(title string, revision int) string {
	name := strings.ReplaceAll(title, " ", "_")
	if revision > 0 {
		return "https://" + wikipediaAZ + "/w/index.php?title=" + name + "&oldid=" + strconv.Itoa(revision)
	}
	return "https://" + wikipediaAZ + "/wiki/" + name
}

// siteOf is the record of the site the index of poems was read off: the
// address of each poem stands in its editor note.
func (r *reader) siteOf(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || strings.TrimPrefix(u.Host, "www.") != elesgerHost {
		return "", false
	}
	home, web := "https://"+elesgerHost+"/", "veb"
	return r.source(domain.Source{ID: "src-dede-alesker-com", Title: "Ələsgər ocağı (dede-alesker.com)", Type: &web, URL: &home}), true
}

// placeSources: the article of the village, or what the package says the
// place rests on instead; and last the page its coordinates are from, when
// that is another one (coordSource).
func (r *reader) placeSources(raw json.RawMessage) []string {
	out := r.placeBasis(raw)
	var x struct{ CoordSource string }
	if json.Unmarshal(raw, &x) == nil && x.CoordSource != "" {
		if id, ok := r.web(x.CoordSource, ""); ok && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func (r *reader) placeBasis(raw json.RawMessage) []string {
	var x struct {
		Wikipedia string
		Revid     int
		Basis     string
	}
	if json.Unmarshal(raw, &x) != nil {
		return nil
	}
	if x.Wikipedia != "" {
		u, err := url.Parse(x.Wikipedia)
		if err != nil || articleTitle(u) == "" {
			return nil
		}
		if x.Revid > 0 && u.Query().Get("oldid") == "" {
			x.Wikipedia = articleURL(articleTitle(u), x.Revid)
		}
		if id, ok := r.web(x.Wikipedia, ""); ok {
			return []string{id}
		}
		return nil
	}
	if title, _, ok := strings.Cut(x.Basis, articleMark); ok && title != "" {
		return []string{r.article(articleURL(title, 0))}
	}
	return nil
}

// chopinSources is the list of 1829–1832 and the article it was read
// through, as goyce-overview.json names them.
func (r *reader) chopinSources() []string {
	if r.chopin == "" {
		return nil
	}
	title, via, _ := strings.Cut(r.chopin, " (")
	s := domain.Source{ID: "src-" + search.Slug(title), Title: title}
	if via = strings.TrimSuffix(via, ")"); via != "" {
		s.Citation = &via
	}
	out := []string{r.source(s)}
	if strings.Contains(via, chopinArticle) {
		out = append(out, r.article(articleURL(chopinArticle, 0)))
	}
	return out
}

// srcOf reads the "src" list of a _research block.
func (r *reader) srcOf(raw json.RawMessage) []string {
	var x struct{ Src []string }
	if json.Unmarshal(raw, &x) != nil {
		return nil
	}
	return r.webs(x.Src)
}

func (r *reader) webs(urls []string) []string {
	var out []string
	for _, u := range urls {
		if id, ok := r.web(u, ""); ok && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// pubSources are the lists a bibliographic record was read from: the files
// and pages of its origins, or the articles that cite the work. A record of
// the second package that says only «references of the articles» is matched
// by the words of the reference itself.
func (r *reader) pubSources(raw json.RawMessage, about []string) []string {
	var x struct {
		Origins   []struct{ Src, Kind string }
		Raw       string
		Citations []struct{ Text string }
	}
	if json.Unmarshal(raw, &x) != nil {
		return nil
	}
	var out []string
	add := func(ids ...string) {
		for _, id := range ids {
			if id != "" && !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	if len(x.Citations) > 0 {
		for _, a := range about { // the ashiqs whose articles cite the work
			add(r.articleOf[a])
		}
		for _, c := range x.Citations {
			if r.cited == nil {
				r.cited = map[string][]string{}
			}
			r.cited[c.Text] = out
		}
	}
	for _, o := range x.Origins {
		if id, ok := r.web(o.Src, o.Kind); ok {
			add(id)
		} else if o.Kind == "wikipedia-ref" && x.Raw != "" {
			add(r.cited[x.Raw]...)
		}
	}
	return out
}

// addSources gives a stored record the sources of its exact duplicate.
func (r *reader) addSources(id string, more []string) {
	i, ok := r.ix[domain.KindPublication][id]
	if !ok {
		return
	}
	e := &r.d.Publications[i].Editorial
	for _, s := range more {
		if !slices.Contains(e.SourceIDs, s) {
			e.SourceIDs = append(e.SourceIDs, s)
		}
	}
}

// MediaSource is the source record of a recording: the page it was taken
// from (YouTube, Wikimedia Commons). False when the item names no page.
func MediaSource(m domain.MediaAsset) (domain.Source, bool) {
	if m.SourceURL == nil {
		return domain.Source{}, false
	}
	k := sourceKey(*m.SourceURL)
	if k == "" {
		return domain.Source{}, false
	}
	title := m.Title
	switch {
	case strings.HasPrefix(k, "youtube/"):
		title = "YouTube: " + title
		if m.YouTube != nil && m.YouTube.Title != "" {
			title = "YouTube: " + m.YouTube.Title
		}
	case strings.HasPrefix(k, "commons.wikimedia.org/"):
		title = "Wikimedia Commons: " + title
	}
	sum := sha256.Sum256([]byte(k))
	addr, web := *m.SourceURL, "veb"
	return domain.Source{
		Editorial: domain.Editorial{Workflow: domain.WfDraft, SourceStatus: domain.SrcChecking, Rights: domain.RightsOpen, UpdatedAt: m.UpdatedAt},
		ID:        "src-media-" + hex.EncodeToString(sum[:])[:10], Title: title, SortKey: search.SortKey(title), Type: &web, Citation: m.Author, URL: &addr,
	}, true
}

// SameSources returns, for the sources of xs that stored has under another
// id, that id.
func SameSources(xs, stored []domain.Source) map[string]string {
	byID, byKey := map[string]bool{}, map[string]string{}
	for _, s := range stored {
		byID[s.ID] = true
		if k := keyOf(s); byKey[k] == "" {
			byKey[k] = s.ID
		}
	}
	to := map[string]string{}
	for _, s := range xs {
		if have := byKey[keyOf(s)]; have != "" && !byID[s.ID] {
			to[s.ID] = have
		}
	}
	return to
}

// AdoptSources makes d use the source records the database already has: a
// source an editor entered by hand is not entered again. stored are all the
// sources of the database.
func AdoptSources(d *store.Dataset, stored []domain.Source) {
	to := SameSources(d.Sources, stored)
	d.Sources = slices.DeleteFunc(d.Sources, func(s domain.Source) bool { return to[s.ID] != "" })
	if len(to) > 0 {
		renameSources(d, func(id string) string { return cmp.Or(to[id], id) })
	}
}

// renameSources changes the source ids of every item and relation of d; ""
// takes the source off.
func renameSources(d *store.Dataset, name func(string) string) {
	each(d, func(_ domain.Ref, e *domain.Editorial, _ any) {
		var out []string
		for _, id := range e.SourceIDs {
			if id = name(id); id != "" && !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
		e.SourceIDs = orEmpty(out)
	})
	for i, r := range d.Relations {
		if r.SourceID == nil {
			continue
		}
		if id := name(*r.SourceID); id == "" {
			d.Relations[i].SourceID = nil
		} else if id != *r.SourceID {
			d.Relations[i].SourceID = &id
		}
	}
}
