package media

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/portrait"
	"github.com/Ganjali717/aze-saz/backend/internal/storage"
)

// Portrait cuts the 4:5 portrait of a picture into bucket and returns the row
// with the found face and the files. The picture itself is only read.
func (p *Pipeline) Portrait(ctx context.Context, r portrait.Row, from portrait.Origin, bucket string) (portrait.Row, error) {
	if bucket == "" || bucket != WebBucket(p.Buckets, from.Rights) {
		return r, errors.New("portrait: the rights allow no copy for visitors")
	}
	work, err := os.MkdirTemp(p.Quarantine, "work-")
	if err != nil {
		return r, err
	}
	defer func() { _ = os.RemoveAll(work) }()
	src := filepath.Join(work, "original"+path.Ext(from.Key))
	if err := p.download(ctx, from.Bucket, from.Key, src); err != nil {
		return r, err
	}
	if typ, _, err := Detect(src); err != nil {
		return r, err
	} else if typ != TypeImage {
		return r, ErrUnsupported
	}
	// Turned as its EXIF says and of a size that fits the memory: what
	// follows counts in the pixels of this copy.
	whole := filepath.Join(work, "whole.png")
	if _, err := tool(ctx, 5*time.Minute, "ffmpeg", append(base, "-i", src, "-frames:v", "1", "-map_metadata", "-1",
		"-vf", "scale='min(4000,iw)':'min(4000,ih)':force_original_aspect_ratio=decrease", "-y", whole)...); err != nil {
		return r, err
	}
	w, h, err := ImageSize(ctx, whole)
	if err != nil {
		return r, err
	}
	if w <= 0 || h <= 0 {
		return r, errors.New("portrait: a picture without a size")
	}
	r.W, r.H = w, h
	gray, err := grey(ctx, whole, filepath.Join(work, "g.pgm"), "")
	if err != nil {
		return r, err
	}
	if r.Face, err = portrait.FindFace(gray); err != nil {
		return r, err
	}
	if r.Face == nil {
		// The dots of a printed page hide a face: once more without them.
		soft, err := grey(ctx, whole, filepath.Join(work, "s.pgm"), ",gblur=sigma=4")
		if err != nil {
			return r, err
		}
		if r.Face, err = portrait.FindFace(soft); err != nil {
			return r, err
		}
	}
	cut := portrait.Frame(w, h, r.Focus, r.Crop, r.Face)
	small := float64(gray.W) / float64(w)
	in := func(v int) int { return int(float64(v) * small) }
	gamma, contrast := portrait.Light(gray, portrait.Rect{X: in(cut.X), Y: in(cut.Y), W: in(cut.W), H: in(cut.H)})
	filter := fmt.Sprintf("crop=%d:%d:%d:%d", cut.W, cut.H, cut.X, cut.Y)
	if gamma != 1 || contrast != 1 {
		filter += fmt.Sprintf(",eq=gamma=%.2f:contrast=%.2f", gamma, contrast)
	}
	prefix := portrait.Prefix(r.SourceID, from.Key, r.Tag)
	r.Bucket, r.Files = bucket, nil
	for i, width := range portrait.Widths {
		if i > 0 && width > cut.W { // never made larger, but for the smallest
			break
		}
		name := filepath.Join(work, fmt.Sprintf("%d", width))
		if err := imageFiles(ctx, whole, name+".webp", name+".avif", fmt.Sprintf("%s,scale=%d:%d:flags=lanczos", filter, width, width*5/4)); err != nil {
			return r, err
		}
		for _, f := range []struct{ ext, mime string }{{".avif", "image/avif"}, {".webp", "image/webp"}} {
			key := prefix + filepath.Base(name) + f.ext
			size, err := putFile(ctx, p.Store, bucket, key, name+f.ext, f.mime)
			if err != nil {
				return r, err
			}
			r.Files = append(r.Files, portrait.File{Key: key, Mime: f.mime, Width: width, Height: width * 5 / 4, Bytes: size})
		}
	}
	return r, nil
}

// grey is a picture of at most 800 px in shades of grey.
func grey(ctx context.Context, in, out, filter string) (portrait.Gray, error) {
	if _, err := tool(ctx, time.Minute, "ffmpeg", append(base, "-i", in, "-frames:v", "1",
		"-vf", "scale='min(800,iw)':'min(800,ih)':force_original_aspect_ratio=decrease"+filter+",format=gray", "-f", "image2", "-c:v", "pgm", "-y", out)...); err != nil {
		return portrait.Gray{}, err
	}
	b, err := os.ReadFile(out) // #nosec G304 -- in our own temporary directory
	if err != nil {
		return portrait.Gray{}, err
	}
	return portrait.ReadPGM(b)
}

// DeletePortrait removes the files of a portrait except those in keep.
func (p *Pipeline) DeletePortrait(ctx context.Context, bucket string, files, keep []portrait.File) error {
	kept := map[string]bool{}
	for _, f := range keep {
		kept[f.Key] = true
	}
	for _, f := range files {
		if kept[f.Key] {
			continue
		}
		if err := p.Store.Delete(ctx, bucket, f.Key); err != nil && !errors.Is(err, storage.ErrNotFound) {
			return fmt.Errorf("media: delete a portrait: %w", err)
		}
	}
	return nil
}
