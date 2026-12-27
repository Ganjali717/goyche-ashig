package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/image/webp"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/portrait"
	"github.com/Ganjali717/aze-saz/backend/internal/service"
	"github.com/Ganjali717/aze-saz/backend/internal/sharecard"
)

const (
	ogPrefix = "/og/ashiq/"
	ogKept   = 64 // cards in memory, some 60 KB each
)

// ogCards draws the link pictures of the ashiqs on demand: one at a time (two
// cores), and only for ashiqs the site shows.
type ogCards struct {
	catalog *service.Catalog
	// photo reads a portrait of the public bucket by its address; nil = no store.
	photo  func(ctx context.Context, url string) (image.Image, error)
	brand  string
	logger *slog.Logger

	mu   sync.Mutex
	made map[string][]byte
}

// ogPhoto is the file of the portrait a card is drawn from; "" = placeholder.
func ogPhoto(p *domain.Picture) string {
	best := domain.ImageSrc{}
	if p != nil {
		for _, x := range p.Srcs {
			// Only the 4:5 files; 640 px are enough for 504.
			if x.Height > 0 && x.Mime == "image/webp" && x.Width <= 640 && x.Width > best.Width {
				best = x
			}
		}
	}
	return best.URL
}

func ogLine(a service.AshiqDetail) string {
	line := a.Period
	if len(a.Places) > 0 {
		line = strings.TrimPrefix(line+" · "+a.Places[0].Name, " · ")
	}
	return line
}

// ogVersion changes with what the card shows, so messengers fetch it anew.
func ogVersion(a service.AshiqDetail) string {
	photo, _, _ := strings.Cut(ogPhoto(a.Picture), "?")
	sum := sha256.Sum256([]byte("1\n" + a.DisplayName + "\n" + ogLine(a) + "\n" + photo))
	return hex.EncodeToString(sum[:4])
}

func (o *ogCards) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slug, ok := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, ogPrefix), ".jpg")
	if !ok || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		http.NotFound(w, r)
		return
	}
	a, err := o.catalog.Ashiq(r.Context(), slug)
	if err != nil {
		if !errors.Is(err, service.ErrNotFound) {
			o.logger.WarnContext(r.Context(), "link picture", "err", err)
		}
		http.NotFound(w, r)
		return
	}
	b, err := o.card(r.Context(), a)
	if err != nil {
		o.logger.WarnContext(r.Context(), "link picture", "ashiq", a.ID, "err", err)
		http.Error(w, "no picture", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "image/jpeg")
	h.Set("Content-Length", strconv.Itoa(len(b)))
	h.Set("Cache-Control", "public, max-age=86400")
	h.Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodGet {
		_, _ = w.Write(b)
	}
}

func (o *ogCards) card(ctx context.Context, a service.AshiqDetail) ([]byte, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	key := a.ID + " " + ogVersion(a)
	if b, ok := o.made[key]; ok {
		return b, nil
	}
	c := sharecard.Card{Name: a.DisplayName, Line: ogLine(a), Brand: o.brand, Initials: portrait.Initials(a.DisplayName)}
	whole := true
	if url := ogPhoto(a.Picture); url != "" && o.photo != nil {
		var err error
		if c.Photo, err = o.photo(ctx, url); err != nil {
			// The placeholder now, the photo at the next request.
			o.logger.WarnContext(ctx, "link picture without its photo", "ashiq", a.ID, "err", err)
			c.Photo, whole = nil, false
		}
	}
	b, err := c.JPEG()
	if err != nil || !whole {
		return b, err
	}
	if o.made == nil || len(o.made) >= ogKept {
		o.made = map[string][]byte{}
	}
	o.made[key] = b
	return b, nil
}

// portraitImage reads a portrait of the public bucket. One for the portal
// only is not ours by its (signed) address: its card has the placeholder.
func (m *mediaStack) portraitImage(ctx context.Context, url string) (image.Image, error) {
	bucket, key := m.ours(url)
	if key == "" {
		return nil, fmt.Errorf("not a public portrait")
	}
	body, _, err := m.store.Get(ctx, bucket, key, "")
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	b, err := io.ReadAll(io.LimitReader(body, 2<<20))
	if err != nil {
		return nil, err
	}
	return webp.Decode(bytes.NewReader(b))
}

// withOG serves the link pictures beside the site.
func withOG(site http.Handler, cards http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, ogPrefix) {
			cards.ServeHTTP(w, r)
			return
		}
		site.ServeHTTP(w, r)
	})
}
