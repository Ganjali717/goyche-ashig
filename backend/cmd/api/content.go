package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/cms"
	"github.com/Ganjali717/aze-saz/backend/internal/config"
	"github.com/Ganjali717/aze-saz/backend/internal/research"
	"github.com/Ganjali717/aze-saz/backend/internal/seed"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
	"github.com/Ganjali717/aze-saz/backend/internal/store/postgres"
)

// packageDirs are where the import container of staging has the packages.
var packageDirs = []string{"/research/wiki-goyce-ashiqs/data", "/research/goyce-elmi-irs/data"}

// researchSources gives the items an earlier import stored without a source
// the one the packages name (the owner's decision of 27.12).
func researchSources(ctx context.Context, cfg config.Config, out io.Writer, args []string) error {
	dry, dirs, mediaDirs, err := packagesFor("research sources", cfg, args)
	if err != nil {
		return err
	}
	var manifests []research.MediaManifest
	for _, md := range mediaDirs {
		ms, err := research.ReadMediaManifests(md)
		if err != nil {
			return fmt.Errorf("research sources: %w", err)
		}
		manifests = append(manifests, ms...)
	}
	now := time.Now()
	d, _, err := research.Read(now, dirs...)
	if err != nil {
		return fmt.Errorf("research sources: %w", err)
	}
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	media, err := postgres.New(pool).Media().List(ctx, store.Query{Visibility: store.AllStates})
	if err != nil {
		return err
	}
	pages := make([]string, len(commonsFiles))
	for i, c := range commonsFiles {
		pages[i] = c.Page
	}
	look := postgres.Lookup{Pool: pool}
	add, links, rows, err := research.PlanSources(ctx, d, research.ImportedMedia(media.Items, manifests, pages), look)
	if err != nil {
		return fmt.Errorf("research sources: %w", err)
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "kind\ttotal\thad a source\tget one\tstay without\twhy")
	for _, r := range rows {
		_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%s\n", r.Kind, r.Total, r.Had, r.Linked, r.Total-r.Had-r.Linked, counts(r.Left))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if dry {
		_, err = fmt.Fprintf(out, "dry run: nothing written; %d items would get a source, %d new source records\n", len(links), len(add))
		return err
	}
	n, err := postgres.LinkSources(ctx, pool, add, links, now)
	if err != nil {
		return fmt.Errorf("research sources: %w", err)
	}
	_, err = fmt.Fprintf(out, "done: %d items got a source, %d new source records\n", n, len(add))
	return err
}

// packagesFor reads the arguments of the `api research …` commands: --dry-run
// and the package directories (default: those of the import container).
func packagesFor(name string, cfg config.Config, args []string) (dry bool, dirs, mediaDirs []string, err error) {
	for _, a := range args {
		switch {
		case a == "--dry-run":
			dry = true
		case strings.HasPrefix(a, "-"):
			return false, nil, nil, errors.New(usage)
		default:
			dirs = append(dirs, a)
		}
	}
	if !seed.Enabled(cfg.Env) {
		return false, nil, nil, fmt.Errorf("%s: not run when APP_ENV=%s", name, cfg.Env)
	}
	if cfg.DatabaseURL == "" {
		return false, nil, nil, fmt.Errorf("%s: DATABASE_URL is not set", name)
	}
	if len(dirs) == 0 {
		for _, d := range packageDirs {
			if _, err := os.Stat(d); err != nil {
				return false, nil, nil, fmt.Errorf("%s: no packages at %s; name their directories", name, d)
			}
		}
		dirs = packageDirs
	}
	dirs, mediaDirs = research.MediaDirs(dirs)
	dirs = research.SiblingPackages(dirs)
	return dry, dirs, mediaDirs, nil
}

// researchCoordinates puts the places an earlier import stored without
// coordinates on the map, with the source of the point (the owner, 27.12:
// the five districts).
func researchCoordinates(ctx context.Context, cfg config.Config, out io.Writer, args []string) error {
	const name = "research coordinates"
	dry, dirs, _, err := packagesFor(name, cfg, args)
	if err != nil {
		return err
	}
	now := time.Now()
	d, _, err := research.Read(now, dirs...)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	places, err := postgres.New(pool).Places().List(ctx, store.Query{Visibility: store.AllStates})
	if err != nil {
		return err
	}
	add, points, rep, err := research.PlanCoordinates(ctx, d, places.Items, postgres.Lookup{Pool: pool})
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	urls := map[string]string{}
	for _, s := range d.Sources {
		if s.URL != nil {
			urls[s.ID] = *s.URL
		}
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintf(w, "places: %d, with coordinates: %d, get them: %d\n", rep.Total, rep.Had, len(points))
	for _, p := range points {
		_, _ = fmt.Fprintf(w, "%s\t%.5f\t%.5f\t%s\n", p.Name, p.Lat, p.Lon, cmp.Or(urls[p.Source], p.Source))
	}
	for _, why := range slices.Sorted(maps.Keys(rep.Left)) {
		_, _ = fmt.Fprintf(w, "stay without, %s: %d (%s)\n", why, len(rep.Left[why]), strings.Join(rep.Left[why], ", "))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if dry {
		_, err = fmt.Fprintf(out, "dry run: nothing written; %d places would get coordinates, %d new source records\n", len(points), len(add))
		return err
	}
	n, err := postgres.FillCoordinates(ctx, pool, add, points, now)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	_, err = fmt.Fprintf(out, "done: %d places got coordinates, %d new source records\n", n, len(add))
	return err
}

// contentReady prints what may be published. It only reads.
func contentReady(ctx context.Context, cfg config.Config, out io.Writer) error {
	if cfg.DatabaseURL == "" {
		return errors.New("content ready: DATABASE_URL is not set")
	}
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	kinds, err := cms.ReadyKinds(ctx, postgres.NewCMS(pool))
	if err != nil {
		return fmt.Errorf("content ready: %w", err)
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "kind\ttotal\tpublished\tready\tnot ready\twithout a source\twithout an author\tone by one\tmissing")
	for _, k := range kinds {
		_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\n", k.Kind, k.Total, k.Published, k.Ready, k.NotReady, k.NoSource, k.NoAuthor, k.Held, counts(k.Missing))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "nothing published: this command only reports")
	return err
}

func counts(m map[string]int) string {
	out := make([]string, 0, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out = append(out, fmt.Sprintf("%s: %d", k, m[k]))
	}
	return strings.Join(out, ", ")
}
