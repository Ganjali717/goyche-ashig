package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/cms"
	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/media"
	"github.com/Ganjali717/aze-saz/backend/internal/portrait"
	"github.com/Ganjali717/aze-saz/backend/internal/service"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
)

// ours turns the address of a gallery picture into its place in our store. A
// picture that is still at Wikimedia is not ours yet and gives no portrait.
func (m *mediaStack) ours(url string) (bucket, key string) {
	base := strings.TrimRight(m.urls.PublicBase, "/") + "/"
	if key, ok := strings.CutPrefix(url, base); ok && len(base) > 1 && key != "" {
		return m.pipeline.Buckets.Public, key
	}
	return "", ""
}

func (m *mediaStack) webBucket(r domain.Rights) string { return media.WebBucket(m.pipeline.Buckets, r) }

// portraitState is what there is and what there should be.
type portraitState struct {
	sources []portrait.Source
	origins map[string]portrait.Origin
	rows    []portrait.Row
}

func (m *mediaStack) portraitState(ctx context.Context) (s portraitState, err error) {
	repo := m.cms.Portraits()
	if s.sources, err = repo.Sources(ctx); err != nil {
		return s, err
	}
	ids := make([]string, len(s.sources))
	for i, x := range s.sources {
		ids[i] = x.SourceID
	}
	if s.origins, err = repo.Origins(ctx, ids, m.ours); err != nil {
		return s, err
	}
	s.rows, err = repo.List(ctx, nil)
	return s, err
}

// syncPortraits deletes the portraits nobody may see or needs any more and
// queues those that are missing.
func (m *mediaStack) syncPortraits(ctx context.Context, logger *slog.Logger) {
	repo := m.cms.Portraits()
	s, err := m.portraitState(ctx)
	if err != nil {
		logger.Warn("portraits", "err", err)
		return
	}
	todo := portrait.Plan(s.sources, s.origins, s.rows, m.webBucket, false, time.Now())
	for _, r := range todo.Delete {
		// First the files: the row is what knows them.
		if err := m.pipeline.DeletePortrait(ctx, r.Bucket, r.Files, nil); err != nil {
			logger.Warn("portrait not deleted", "picture", r.SourceID, "err", err)
			continue
		}
		if err := repo.Delete(ctx, r); err != nil {
			logger.Warn("portrait not deleted", "picture", r.SourceID, "err", err)
		}
	}
	queued := 0
	for _, r := range todo.Make {
		ok, err := repo.Queue(ctx, r)
		if err != nil {
			logger.Warn("portrait not queued", "picture", r.SourceID, "err", err)
		} else if ok {
			queued++
		}
	}
	if queued+len(todo.Delete) > 0 {
		logger.Info("portraits", "queued", queued, "deleted", len(todo.Delete))
	}
}

// workPortrait makes one queued portrait; false = the queue is empty.
func (m *mediaStack) workPortrait(ctx context.Context, logger *slog.Logger) bool {
	repo := m.cms.Portraits()
	r, ok, err := repo.Claim(ctx)
	if err != nil {
		logger.Warn("portrait queue", "err", err)
	}
	if !ok {
		return false
	}
	made, err := m.makePortrait(ctx, r)
	if err != nil {
		status, why := "failed", err.Error()
		if ctx.Err() != nil { // the server is stopping
			status, why = "queued", ""
		}
		if len(why) > 300 {
			why = why[:300]
		}
		logger.Warn("portrait failed", "picture", r.SourceID, "err", err)
		if err := repo.Fail(context.WithoutCancel(ctx), r, status, why); err != nil {
			logger.Warn("portrait queue", "err", err)
		}
		return true
	}
	logger.Info("portrait made", "picture", r.SourceID, "files", len(made.Files), "face", made.Face != nil)
	return true
}

func (m *mediaStack) makePortrait(ctx context.Context, r portrait.Row) (portrait.Row, error) {
	repo := m.cms.Portraits()
	origins, err := repo.Origins(ctx, []string{r.SourceID}, m.ours)
	if err != nil {
		return r, err
	}
	from := origins[r.SourceID]
	before, err := repo.List(ctx, []string{r.SourceID})
	if err != nil {
		return r, err
	}
	made, err := m.pipeline.Portrait(ctx, r, from, m.webBucket(from.Rights))
	if err != nil {
		return r, err
	}
	if err := repo.Save(ctx, made); err != nil {
		return r, err
	}
	// The files of the former original of the same picture.
	for _, b := range before {
		if b.Tag == r.Tag && len(b.Files) > 0 {
			keep := made.Files
			if b.Bucket != made.Bucket {
				keep = nil
			}
			return made, m.pipeline.DeletePortrait(ctx, b.Bucket, b.Files, keep)
		}
	}
	return made, nil
}

// portraits is the service's view of the made ones.
func (m *mediaStack) portraits(ctx context.Context, asks []service.PortraitAsk) (map[service.PortraitAsk][]domain.ImageSrc, error) {
	ids := make([]string, len(asks))
	for i, a := range asks {
		ids[i] = a.SourceID
	}
	rows, err := m.cms.Portraits().List(ctx, ids)
	if err != nil {
		return nil, err
	}
	of := map[string][]portrait.Row{}
	for _, r := range rows {
		of[r.SourceID] = append(of[r.SourceID], r)
	}
	out := map[service.PortraitAsk][]domain.ImageSrc{}
	for _, a := range asks {
		if r := portrait.Of(of[a.SourceID], a.Tag, m.webBucket(a.Rights)); r != nil {
			out[a] = m.urls.Portrait(a.Rights, r.Bucket, r.Files)
		}
	}
	return out, nil
}

// portraitView is what the CMS shows beside the picture of an ashiq.
type portraitView struct {
	// Gallery is the free picture that stands in when the editors chose none.
	Gallery *portraitGallery `json:"gallery"`
	// Face was found in the chosen picture (or in Gallery); Looked is false
	// while the worker has not seen it.
	Face   *portrait.Face `json:"face"`
	Looked bool           `json:"looked"`
	// Width and Height of the original, when it was looked at.
	Width  int `json:"width"`
	Height int `json:"height"`
}

type portraitGallery struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// portraitOf answers the CMS about one ashiq and the picture chosen in the
// form ("" = none).
func (m *mediaStack) portraitOf(ctx context.Context, ashiqID, sourceID string) (any, error) {
	var v portraitView
	page, err := m.content.Images().List(ctx, store.Query{})
	if err != nil {
		return nil, err
	}
	for _, im := range page.Items {
		about := im.Subject != nil && *im.Subject == ashiqID && im.Rights == domain.RightsOpen
		if _, key := m.ours(im.URL); key != "" && (im.ID == sourceID || (about && v.Gallery == nil)) {
			v.Gallery = &portraitGallery{ID: im.ID, Title: im.Title}
			if im.ID == sourceID {
				break
			}
		}
	}
	if sourceID == "" && v.Gallery != nil {
		sourceID = v.Gallery.ID
	}
	rows, err := m.cms.Portraits().List(ctx, []string{sourceID})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if len(r.Files) > 0 {
			v.Face, v.Looked, v.Width, v.Height = r.Face, true, r.W, r.H
			break
		}
	}
	return v, nil
}

// portraitsCmd is «api media portraits»: who has a photo and who the
// placeholder, whose face was not found, and the queue of the media worker.
func portraitsCmd(ctx context.Context, m *mediaStack, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("media portraits", flag.ContinueOnError)
	dry := fs.Bool("dry-run", false, "")
	every := fs.Bool("all", false, "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	repo := m.cms.Portraits()
	s, err := m.portraitState(ctx)
	if err != nil {
		return err
	}
	ashiqs, err := repo.Ashiqs(ctx)
	if err != nil {
		return err
	}
	todo := portrait.Plan(s.sources, s.origins, s.rows, m.webBucket, *every, time.Now())
	next := map[string]bool{}
	for _, r := range todo.Make {
		next[r.SourceID+" "+r.Tag] = true
	}
	sourceOf, rowOf := map[string]portrait.Source{}, map[string]portrait.Row{}
	for _, x := range s.sources {
		if _, there := sourceOf[x.AshiqID]; !there {
			sourceOf[x.AshiqID] = x
		}
	}
	for _, r := range s.rows {
		rowOf[r.SourceID+" "+r.Tag] = r
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	photo, waiting := 0, 0
	var faceless []string
	for _, a := range ashiqs {
		x, ok := sourceOf[a.AshiqID]
		state := "placeholder: no picture"
		if ok {
			o, key := s.origins[x.SourceID], x.SourceID+" "+x.Tag()
			r, there := rowOf[key]
			switch {
			case o.Bucket == "":
				state = "placeholder: the picture is not in our store"
			case m.webBucket(o.Rights) == "":
				state = "placeholder: rights " + string(o.Rights)
			case next[key] || !there || r.Status == "queued" || r.Status == "processing":
				state = "photo, to be made"
				photo++
				waiting++
			case r.Status == "failed":
				state = "failed: " + r.Error
			default:
				state = "photo"
				photo++
				if r.Face == nil && r.Focus == nil && r.Crop == nil {
					state += ", NO FACE FOUND: set the focus in the CMS"
					faceless = append(faceless, a.Name)
				}
			}
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\n", a.Name, x.SourceID, state)
	}
	_ = w.Flush()
	_, _ = fmt.Fprintf(out, "ashiqs %d: photo %d (to be made %d), placeholder %d, face not found %d %s\n",
		len(ashiqs), photo, waiting, len(ashiqs)-photo, len(faceless), strings.Join(faceless, ", "))
	if *dry {
		_, _ = fmt.Fprintf(out, "dry run: %d would be queued, nothing changed\n", len(todo.Make))
		return nil
	}
	queued := 0
	for _, r := range todo.Make {
		ok, err := repo.Queue(ctx, r)
		if err != nil {
			return err
		}
		if ok {
			queued++
		}
	}
	if queued > 0 {
		if err := m.cms.Audit(ctx, cms.AuditEntry{ActorEmail: "system", Action: "portraits_queued", Diff: map[string]any{"count": queued, "all": *every}}); err != nil {
			return err
		}
	}
	_, _ = fmt.Fprintf(out, "queued %d; the media worker makes them one by one\n", queued)
	return nil
}
