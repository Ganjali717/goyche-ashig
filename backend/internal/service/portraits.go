package service

import (
	"context"
	"slices"
	"strings"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/portrait"
)

// PortraitAsk is one portrait: the frame Tag of the picture SourceID, whose
// rights are Rights now.
type PortraitAsk struct {
	SourceID, Tag string
	Rights        domain.Rights
}

// PortraitsFunc returns the files of the portraits that are made and that
// visitors may see.
type PortraitsFunc func(ctx context.Context, asks []PortraitAsk) (map[PortraitAsk][]domain.ImageSrc, error)

// WithPortraits gives the ashiqs their 4:5 portraits.
func (c *Catalog) WithPortraits(f PortraitsFunc) *Catalog {
	c.portraits = f
	return c
}

// withPortraits fills the portrait of every ashiq that has one (Ganjali
// 27.12): cut from the picture the editors chose, otherwise from a free
// picture of the gallery that shows this ashiq. One that is not made yet, or
// not for visitors, is left out: the page shows the placeholder.
func withPortraits(ctx context.Context, c *Catalog, items []domain.Ashiq) error {
	if c.portraits == nil || len(items) == 0 {
		return nil
	}
	pictures, err := all(ctx, c.s.Images(), nil)
	if err != nil {
		return err
	}
	gallery, about := map[string]domain.Image{}, map[string]domain.Image{}
	for _, im := range pictures {
		gallery[im.ID] = im
		if im.Subject != nil && im.Rights == domain.RightsOpen {
			if _, there := about[*im.Subject]; !there {
				about[*im.Subject] = im
			}
		}
	}
	var chosen []string
	for _, a := range items {
		if a.Image != nil {
			if _, ok := gallery[a.Image.MediaID]; !ok {
				chosen = append(chosen, a.Image.MediaID)
			}
		}
	}
	library := map[string]domain.MediaAsset{}
	if len(chosen) > 0 {
		found, err := c.s.Media().ByIDs(ctx, chosen, pub)
		if err != nil {
			return err
		}
		for _, m := range found {
			library[m.ID] = m
		}
	}
	type portraitOf struct {
		ask PortraitAsk
		pic domain.Picture
	}
	found := make([]*portraitOf, len(items))
	var asks []PortraitAsk
	for i, a := range items {
		x := &portraitOf{}
		im := domain.Image{}
		if a.Image == nil {
			im = about[a.ID]
			x.ask.Tag = portrait.Tag(nil, nil)
		} else {
			im = gallery[a.Image.MediaID]
			x.ask.Tag = portrait.Tag(a.Image.Focus, a.Image.Crop)
			x.pic.Alt, x.pic.Caption = a.Image.Alt, a.Image.Caption
		}
		if im.ID != "" {
			x.ask.SourceID, x.ask.Rights = im.ID, im.Rights
			x.pic.Author, x.pic.SourceURL = im.Author, im.PageURL
			if l := strings.Join(im.Licenses, " / "); l != "" {
				x.pic.License = &l
			}
		} else if a.Image != nil {
			m, ok := library[a.Image.MediaID]
			if !ok {
				continue
			}
			x.ask.SourceID, x.ask.Rights = m.ID, m.Rights
			x.pic.Author, x.pic.License, x.pic.LicenseURL, x.pic.SourceURL = m.Author, m.License, m.LicenseURL, m.SourceURL
		} else {
			continue
		}
		if x.pic.Alt == "" {
			x.pic.Alt = a.DisplayName
		}
		found[i] = x
		asks = append(asks, x.ask)
	}
	if len(asks) == 0 {
		return nil
	}
	made, err := c.portraits(ctx, asks)
	if err != nil {
		return err
	}
	for i, x := range found {
		if x == nil || len(made[x.ask]) == 0 {
			continue
		}
		x.pic.Srcs = made[x.ask]
		items[i].Picture = &x.pic
	}
	return nil
}

// faces adds the portraits to the ashiqs a page names.
func (c *Catalog) faces(ctx context.Context, linked []LinkedAshiq) error {
	if c.portraits == nil || len(linked) == 0 {
		return nil
	}
	people, err := all(ctx, c.s.Ashiqs(), nil)
	if err != nil {
		return err
	}
	named := map[string]bool{}
	for _, l := range linked {
		named[l.Slug] = true
	}
	people = slices.DeleteFunc(slices.Clone(people), func(a domain.Ashiq) bool { return !named[a.Slug] })
	if err := withPortraits(ctx, c, people); err != nil {
		return err
	}
	of := map[string]*domain.Picture{}
	for _, a := range people {
		of[a.Slug] = a.Picture
	}
	for i := range linked {
		linked[i].Image = of[linked[i].Slug]
	}
	return nil
}
