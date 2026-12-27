package main

import (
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
	dry := false
	var dirs []string
	for _, a := range args {
		switch {
		case a == "--dry-run":
			dry = true
		case strings.HasPrefix(a, "-"):
			return errors.New(usage)
		default:
			dirs = append(dirs, a)
		}
	}
	if !seed.Enabled(cfg.Env) {
		return fmt.Errorf("research sources: not run when APP_ENV=%s", cfg.Env)
	}
	if cfg.DatabaseURL == "" {
		return errors.New("research sources: DATABASE_URL is not set")
	}
	if len(dirs) == 0 {
		for _, d := range packageDirs {
			if _, err := os.Stat(d); err != nil {
				return fmt.Errorf("research sources: no packages at %s; name their directories", d)
			}
		}
		dirs = packageDirs
	}
	dirs, mediaDirs := research.MediaDirs(dirs)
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
	_, _ = fmt.Fprintln(w, "kind\ttotal\tpublished\tready\tnot ready\twithout a source\tmissing")
	for _, k := range kinds {
		_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t%s\n", k.Kind, k.Total, k.Published, k.Ready, k.NotReady, k.NoSource, counts(k.Missing))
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
