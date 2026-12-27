// Package service implements the use cases of the public API on top of the
// store ports: lists with facets, detail views with expanded relations, the
// home page, reference data and search. Every read here is public, so it uses
// store.PublicOnly: unpublished items and relations to them never leak.
package service

import (
	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
)

// ListParams are the common list parameters after HTTP parsing.
type ListParams struct {
	Filters map[string]string
	Q       string
	Limit   int
	After   *store.Cursor
}

// List is a page of items with facets.
type List[T any] struct {
	Items  []T                           `json:"items"`
	Total  int                           `json:"total"`
	Facets map[string][]store.FacetValue `json:"facets"`
	Next   *store.Cursor                 `json:"-"`
}

// PlaceRef is one step of a place chain, village first.
type PlaceRef struct {
	Slug  string            `json:"slug"`
	Name  string            `json:"name"`
	Level domain.PlaceLevel `json:"level"`
}

// AshiqRef is a short reference to an ashiq.
type AshiqRef struct {
	Slug         string              `json:"slug"`
	DisplayName  string              `json:"displayName"`
	Glyph        string              `json:"glyph"`
	SourceStatus domain.SourceStatus `json:"sourceStatus"`
	IsSample     bool                `json:"isSample"`
	Image        *domain.Picture     `json:"image,omitempty"` // the portrait, where the page shows faces
}

// LinkedAshiq is an ashiq reached through a typed relation.
type LinkedAshiq struct {
	AshiqRef
	Relation       domain.RelationType `json:"relation"`
	RelationStatus domain.SourceStatus `json:"relationStatus"`
	// Source is what a tie of a tune to an ashiq rests on, Page where in it.
	Source *LineageSource `json:"source,omitempty"`
	Page   *string        `json:"page,omitempty"`
}

// HavaRef is a short reference to a hava.
type HavaRef struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// LinkedHava is a hava reached through a typed relation.
type LinkedHava struct {
	domain.Hava
	Relation       domain.RelationType `json:"relation"`
	RelationStatus domain.SourceStatus `json:"relationStatus"`
	Source         *LineageSource      `json:"source,omitempty"`
	Page           *string             `json:"page,omitempty"`
}

// AshiqCard is an ashiq in lists.
type AshiqCard struct {
	domain.Ashiq
	Places []PlaceRef `json:"places"`
}

// AshiqCounts are the tab counters of the profile.
type AshiqCounts struct {
	Poems        int `json:"poems"`
	Havas        int `json:"havas"`
	Media        int `json:"media"`
	Publications int `json:"publications"`
	Sources      int `json:"sources"`
	Links        int `json:"links"`
}

// AshiqDetail is the ashiq profile.
type AshiqDetail struct {
	AshiqCard
	Teachers    []LinkedAshiq `json:"teachers"`
	Students    []LinkedAshiq `json:"students"`
	Family      []LinkedAshiq `json:"family"`
	Instruments []NamedRef    `json:"instruments"`
	Counts      AshiqCounts   `json:"counts"`
	// NoSource: the record names none, and the page says so.
	NoSource bool `json:"noSource"`
	RichView
}

// NamedRef is a short reference by slug and title.
type NamedRef struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// HavaCard is a hava in lists.
type HavaCard struct {
	domain.Hava
	Ashiqs []LinkedAshiq `json:"ashiqs"`
}

// HavaCounts are the tab counters of the hava passport.
type HavaCounts struct {
	Recordings   int `json:"recordings"`
	Notations    int `json:"notations"`
	Poems        int `json:"poems"`
	Publications int `json:"publications"`
	Sources      int `json:"sources"`
}

// HavaDetail is the hava passport.
type HavaDetail struct {
	HavaCard
	Instruments []NamedRef `json:"instruments"`
	Counts      HavaCounts `json:"counts"`
	// NoSource: the record names none, and the page says so.
	NoSource bool     `json:"noSource"`
	Prev     *HavaRef `json:"prev"`
	Next     *HavaRef `json:"next"`
	RichView
}

// PoemCard is a poem in lists.
type PoemCard struct {
	domain.Poem
	Author *AshiqRef `json:"author"`
	Hava   *HavaRef  `json:"hava"`
}

// Sourced is what a record rests on. A record without any source is on the
// site all the same (the owner, 27.12) and its page says so: NoSource. When
// the record names one that is not published yet, both are empty.
type Sourced struct {
	Sources  []domain.Source `json:"sources"`
	NoSource bool            `json:"noSource"`
	// Pages says where in a source the record stands, by the source's id.
	Pages map[string]string `json:"sourcePages,omitempty"`
}

// PoemDetail is a poem with its sources.
type PoemDetail struct {
	PoemCard
	Sourced
}

// MediaDetail is a recording with its sources.
type MediaDetail struct {
	MediaCard
	Sourced
}

// PublicationDetail is a library record with the items it is about.
type PublicationDetail struct {
	domain.Publication
	About  []domain.Ref `json:"about"`
	Ashiqs []AshiqRef   `json:"ashiqs"` // the published ones of About
	// AuthorAshiqs wrote it themselves.
	AuthorAshiqs []AshiqRef `json:"authorAshiqs"`
	Sourced
	RichView
}

// LinkedPublication is a publication of an ashiq: written by the ashiq
// (author_of) or about the ashiq.
type LinkedPublication struct {
	domain.Publication
	Relation domain.RelationType `json:"relation"`
}

// MediaCard is a media asset with its participants.
type MediaCard struct {
	domain.MediaAsset
	Ashiqs []AshiqRef `json:"ashiqs"`
	Havas  []HavaRef  `json:"havas"`
}

// NotationCard is a score with its hava.
type NotationCard struct {
	domain.Notation
	Hava *HavaRef `json:"hava"`
}

// PlaceCard is a place with its chain of ancestors.
type PlaceCard struct {
	domain.Place
	Chain []PlaceRef `json:"chain"`
}

// PlaceDetail adds children, ashiqs and sources.
type PlaceDetail struct {
	PlaceCard
	Children []PlaceRef  `json:"children"`
	Ashiqs   []AshiqCard `json:"ashiqs"`
	Sourced
}

// InstrumentDetail is the page of an instrument with what is tied to it.
type InstrumentDetail struct {
	domain.Instrument
	Ashiqs []AshiqCard `json:"ashiqs"`
	Havas  []HavaCard  `json:"havas"`
	Media  []MediaCard `json:"media"`
	Sourced
	RichView
}

// Neighbours wraps an item with prev/next links.
type Neighbours[T any] struct {
	Item T         `json:"item"`
	Prev *NamedRef `json:"prev"`
	Next *NamedRef `json:"next"`
}

// NewsDetail is a news item with links and other news.
type NewsDetail struct {
	domain.News
	Prev  *NamedRef     `json:"prev"`
	Next  *NamedRef     `json:"next"`
	Other []domain.News `json:"other"`
	RichView
}

// ArchiveDetail is an archive record with prev/next.
type ArchiveDetail struct {
	domain.ArchiveItem
	Sourced
	Prev *NamedRef `json:"prev"`
	Next *NamedRef `json:"next"`
	RichView
}

// Lineage is the teacher/family graph.
type Lineage struct {
	Nodes []AshiqCard   `json:"nodes"`
	Edges []LineageEdge `json:"edges"`
	// Pins are the rows the editors have fixed in the whole tree, by slug.
	Pins map[string]float64 `json:"pins"`
}

// LineageEdge links two ashiqs by slug; oral edges are drawn dashed.
type LineageEdge struct {
	From   string              `json:"from"`
	To     string              `json:"to"`
	Type   domain.RelationType `json:"type"`
	Status domain.SourceStatus `json:"status"`
	// Source is what the link rests on, when it is public.
	Source *LineageSource `json:"source"`
	Page   *string        `json:"page"`
	Years  *string        `json:"years"`
}

// LineageSource names a source the way a reader can find it.
type LineageSource struct {
	Title    string  `json:"title"`
	Citation *string `json:"citation"`
	URL      *string `json:"url"`
}

// Proven reports whether a source confirms the link.
func (e LineageEdge) Proven() bool {
	return e.Status == domain.SrcConfirmed && e.Source != nil
}

// Home is the home page payload.
type Home struct {
	Ashiqs       []AshiqCard          `json:"ashiqs"`
	Havas        []HavaCard           `json:"havas"`
	HavaOfWeek   *HavaCard            `json:"havaOfWeek"`
	AshiqOfWeek  *AshiqOfWeek         `json:"ashiqOfWeek"`
	Publications []domain.Publication `json:"publications"`
	Media        []MediaCard          `json:"media"`
	News         []domain.News        `json:"news"`
	Counts       map[string]int       `json:"counts"`
	// Verses for «Günün misrası»: the first lines of open poems, another
	// choice every day.
	Verses []Verse `json:"verses"`
}

// Verse is the beginning of a poem.
type Verse struct {
	Lines  []string  `json:"lines"`
	Slug   string    `json:"slug"`
	Title  string    `json:"title"`
	Author *AshiqRef `json:"author"`
}

// PageDetail is a text page with its formatted text.
type PageDetail struct {
	domain.Page
	RichView
}
