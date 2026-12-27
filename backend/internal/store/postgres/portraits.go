package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/portrait"
	"github.com/Ganjali717/aze-saz/backend/internal/store/postgres/db"
)

// PortraitRepo keeps the 4:5 portraits of the ashiqs (00036).
type PortraitRepo struct{ q *db.Queries }

// Portraits returns the repository of portraits over the same pool.
func (c *CMS) Portraits() *PortraitRepo { return &PortraitRepo{q: c.q} }

// orNull is v as JSON, NULL for nil.
func orNull[T any](v *T) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}

func fromNull[T any](b []byte) (*T, error) {
	if len(b) == 0 || string(b) == "null" {
		return nil, nil
	}
	v := new(T)
	return v, json.Unmarshal(b, v)
}

// Sources lists the pictures of the ashiqs.
func (p *PortraitRepo) Sources(ctx context.Context) ([]portrait.Source, error) {
	rows, err := p.q.PortraitSources(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]portrait.Source, len(rows))
	for i, r := range rows {
		im, err := fromNull[domain.ItemImage](r.Image)
		if err != nil {
			return nil, err
		}
		out[i] = portrait.Source{AshiqID: r.AshiqID, Slug: r.Slug, Name: r.DisplayName, SourceID: r.SourceID, Image: im}
	}
	return out, nil
}

// Ashiqs lists every ashiq by name; only id, slug and name are filled.
func (p *PortraitRepo) Ashiqs(ctx context.Context) ([]portrait.Source, error) {
	rows, err := p.q.AshiqNames(ctx)
	out := make([]portrait.Source, len(rows))
	for i, r := range rows {
		out[i] = portrait.Source{AshiqID: r.ID, Slug: r.Slug, Name: r.DisplayName}
	}
	return out, err
}

// Origins finds the files the portraits of these pictures are cut from. keyOf
// turns the address of a gallery picture into its bucket and key ("" = the
// picture is not in our store).
func (p *PortraitRepo) Origins(ctx context.Context, ids []string, keyOf func(url string) (bucket, key string)) (map[string]portrait.Origin, error) {
	rows, err := p.q.PortraitOriginals(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[string]portrait.Origin{}
	for _, r := range rows {
		o := portrait.Origin{Rights: domain.Rights(r.Rights), Bucket: r.Bucket, Key: r.ObjectKey}
		if r.Url != "" {
			o.Bucket, o.Key = keyOf(r.Url)
		}
		out[r.ID] = o
	}
	return out, nil
}

// List returns the portraits of these pictures, or of all with nil.
func (p *PortraitRepo) List(ctx context.Context, sourceIDs []string) ([]portrait.Row, error) {
	rows, err := p.q.Portraits(ctx, db.PortraitsParams{Every: sourceIDs == nil, Ids: sourceIDs})
	if err != nil {
		return nil, err
	}
	out := make([]portrait.Row, len(rows))
	for i, r := range rows {
		x := portrait.Row{SourceID: r.SourceID, Tag: r.Tag, Status: r.Status, Error: deref(r.Error), Bucket: deref(r.Bucket), UpdatedAt: r.UpdatedAt}
		if r.Width != nil && r.Height != nil {
			x.W, x.H = int(*r.Width), int(*r.Height)
		}
		var e1, e2, e3 error
		x.Focus, e1 = fromNull[domain.Point](r.Focus)
		x.Crop, e2 = fromNull[domain.Crop](r.Crop)
		x.Face, e3 = fromNull[portrait.Face](r.Face)
		if err := errors.Join(e1, e2, e3, json.Unmarshal(r.Files, &x.Files)); err != nil {
			return nil, err
		}
		out[i] = x
	}
	return out, nil
}

// Queue puts a portrait into the queue of the media worker; false = it waits
// there already.
func (p *PortraitRepo) Queue(ctx context.Context, r portrait.Row) (bool, error) {
	focus, e1 := orNull(r.Focus)
	crop, e2 := orNull(r.Crop)
	if err := errors.Join(e1, e2); err != nil {
		return false, err
	}
	n, err := p.q.QueuePortrait(ctx, db.QueuePortraitParams{SourceID: r.SourceID, Tag: r.Tag, Focus: focus, Crop: crop})
	return n > 0, err
}

// Claim takes the next queued portrait; ok=false when there is none.
func (p *PortraitRepo) Claim(ctx context.Context) (r portrait.Row, ok bool, err error) {
	x, err := p.q.ClaimPortrait(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, false, nil
	}
	if err != nil {
		return r, false, err
	}
	r = portrait.Row{SourceID: x.SourceID, Tag: x.Tag, Status: "processing"}
	r.Focus, err = fromNull[domain.Point](x.Focus)
	if err == nil {
		r.Crop, err = fromNull[domain.Crop](x.Crop)
	}
	return r, true, err
}

// Save records the made files.
func (p *PortraitRepo) Save(ctx context.Context, r portrait.Row) error {
	face, err := orNull(r.Face)
	if err != nil {
		return err
	}
	files, err := json.Marshal(r.Files)
	if err != nil {
		return err
	}
	return p.q.SavePortrait(ctx, db.SavePortraitParams{SourceID: r.SourceID, Tag: r.Tag, Face: face, Width: i32(r.W), Height: i32(r.H), Bucket: strp(r.Bucket), Files: files})
}

// Fail ends a job without files; status is "failed" or, when the worker only
// stops, "queued".
func (p *PortraitRepo) Fail(ctx context.Context, r portrait.Row, status, why string) error {
	return p.q.FailPortrait(ctx, db.FailPortraitParams{SourceID: r.SourceID, Tag: r.Tag, Status: status, Error: strp(why)})
}

// Delete forgets a portrait whose files are deleted.
func (p *PortraitRepo) Delete(ctx context.Context, r portrait.Row) error {
	return p.q.DeletePortrait(ctx, db.DeletePortraitParams{SourceID: r.SourceID, Tag: r.Tag})
}
