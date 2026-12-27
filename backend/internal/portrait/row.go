package portrait

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
)

// File is one stored size of a portrait.
type File struct {
	Key    string `json:"key"`
	Mime   string `json:"mime"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int64  `json:"bytes"`
}

// Row is a portrait made, or to be made, from a picture: SourceID is a media
// item or a picture of the gallery, Tag the frame (see Tag).
type Row struct {
	SourceID, Tag string
	Focus         *domain.Point
	Crop          *domain.Crop
	Status, Error string
	Face          *Face
	W, H          int // of the picture it was cut from
	Bucket        string
	Files         []File
	UpdatedAt     time.Time
}

// Source is the picture of an ashiq. Image is nil when the editors chose none
// and the picture is one of the gallery.
type Source struct {
	AshiqID, Slug, Name, SourceID string
	Image                         *domain.ItemImage
}

// Tag of the frame the editors want.
func (s Source) Tag() string {
	if s.Image == nil {
		return Tag(nil, nil)
	}
	return Tag(s.Image.Focus, s.Image.Crop)
}

// Origin is the file a portrait is cut from; Bucket "" = it is not stored
// here (then there is no portrait).
type Origin struct {
	Rights      domain.Rights
	Bucket, Key string
}

// Prefix is where the files of a portrait lie. Another file, another frame:
// another address, so browsers and Cloudflare may keep each for good.
func Prefix(sourceID, originKey, tag string) string {
	sum := sha256.Sum256([]byte("portrait:" + sourceID + "\n" + originKey + "\n" + tag))
	return "m/" + hex.EncodeToString(sum[:])[:16] + "/"
}

// Of returns the row to show: the frame the editors want, or the one before
// while it is being made. nil = none.
func Of(rows []Row, tag, bucket string) *Row {
	var best *Row
	for i, r := range rows {
		if len(r.Files) == 0 || r.Bucket != bucket {
			continue
		}
		if r.Tag == tag {
			return &rows[i]
		}
		if best == nil || r.UpdatedAt.After(best.UpdatedAt) {
			best = &rows[i]
		}
	}
	return best
}

// Todo is what brings the stored portraits in line with the pictures.
type Todo struct {
	Make   []Row // to be queued
	Delete []Row // files and row
}

// Plan compares: every picture of an ashiq that visitors may see has its
// frame; nothing else is stored. bucket is where files with these rights
// belong, "" = nowhere. With every, all are made again.
func Plan(sources []Source, origins map[string]Origin, rows []Row, bucket func(domain.Rights) string, every bool, now time.Time) Todo {
	want := map[string]Source{}
	for _, s := range sources {
		if o := origins[s.SourceID]; o.Bucket != "" && bucket(o.Rights) != "" {
			want[s.SourceID+" "+s.Tag()] = s
		}
	}
	have := map[string]Row{}
	var out Todo
	for _, r := range rows {
		have[r.SourceID+" "+r.Tag] = r
	}
	fits := func(r Row) bool {
		o := origins[r.SourceID]
		return len(r.Files) > 0 && r.Bucket == bucket(o.Rights) && strings.HasPrefix(r.Files[0].Key, Prefix(r.SourceID, o.Key, r.Tag))
	}
	for _, r := range rows {
		o := origins[r.SourceID]
		if _, ok := want[r.SourceID+" "+r.Tag]; ok && (len(r.Files) == 0 || r.Bucket == bucket(o.Rights)) {
			continue
		}
		// A frame that is not wanted any more is shown until the next is ready.
		if o.Bucket != "" && r.Bucket != "" && r.Bucket == bucket(o.Rights) && slices.ContainsFunc(sources, func(s Source) bool {
			next, there := have[s.SourceID+" "+s.Tag()]
			return s.SourceID == r.SourceID && s.Tag() != r.Tag && (!there || (!fits(next) && next.Status != "failed"))
		}) {
			continue
		}
		out.Delete = append(out.Delete, r)
		delete(have, r.SourceID+" "+r.Tag)
	}
	done := map[string]bool{}
	for _, s := range sources {
		key := s.SourceID + " " + s.Tag()
		if _, ok := want[key]; !ok || done[key] {
			continue
		}
		done[key] = true
		r, there := have[key]
		again := there && (r.Status == "ready" && (every || !fits(r)) || r.Status == "failed" && (every || now.Sub(r.UpdatedAt) > time.Hour))
		if there && !again {
			continue
		}
		next := Row{SourceID: s.SourceID, Tag: s.Tag()}
		if s.Image != nil {
			next.Focus, next.Crop = s.Image.Focus, s.Image.Crop
		}
		out.Make = append(out.Make, next)
	}
	return out
}
