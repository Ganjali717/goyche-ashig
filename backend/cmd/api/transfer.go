package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"text/tabwriter"

	"github.com/Ganjali717/aze-saz/backend/internal/config"
	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/storage"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
	"github.com/Ganjali717/aze-saz/backend/internal/store/postgres"
)

// contentTransfer is «api content pack» and «api content add»: the way of new
// records from staging to prod once editors work there (EM 27.12).
func contentTransfer(ctx context.Context, cfg config.Config, logger *slog.Logger, in io.Reader, out io.Writer, args []string) error {
	fs := flag.NewFlagSet("content "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opt := postgres.AddOptions{}
	if args[0] == "add" {
		fs.BoolVar(&opt.Dry, "dry-run", false, "")
		fs.BoolVar(&opt.Drafts, "as-drafts", false, "")
		fs.BoolVar(&opt.PoemTexts, "poem-texts", false, "")
	}
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
		return errors.New(usage)
	}
	if cfg.DatabaseURL == "" {
		return fmt.Errorf("content %s: DATABASE_URL is not set", args[0])
	}
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	b := buckets(cfg)
	bare := func(u string) string { return strings.TrimRight(u, "/") }
	head := postgres.PackHead{Site: bare(cfg.BaseURL), Files: bare(cfg.MediaPublicBase), Signed: bare(cfg.MediaSignedBase), Masters: b.Masters, Public: b.Public}
	if args[0] == "pack" {
		// Nothing else may stand in the output: it is read by the other side.
		if _, err := postgres.Pack(ctx, pool, head, out); err != nil {
			return fmt.Errorf("content pack: %w", err)
		}
		return nil
	}
	opt.Head = head
	if cfg.S3Endpoint != "" {
		st, err := storage.NewS3(storage.Config{Endpoint: cfg.S3Endpoint, Region: cfg.S3Region, AccessKey: cfg.S3AccessKey, SecretKey: cfg.S3SecretKey})
		if err != nil {
			return err
		}
		opt.HasFile = func(ctx context.Context, bucket, key string) (bool, error) {
			_, err := st.Head(ctx, bucket, key)
			if errors.Is(err, storage.ErrNotFound) {
				return false, nil
			}
			return err == nil, err
		}
	}
	rep, err := postgres.AddNew(ctx, pool, in, opt)
	if err != nil {
		return fmt.Errorf("content add: nothing was changed: %w", err)
	}
	if err := printAdded(out, rep, opt); err != nil || opt.Dry {
		return err
	}
	// Covers of new videos: the media worker fetches them, as after an import.
	var ids []string
	for _, r := range rep.New {
		if r.Kind == domain.KindMedia {
			ids = append(ids, r.ID)
		}
	}
	media, err := postgres.New(pool).Media().ByIDs(ctx, ids, store.AllStates)
	if err != nil {
		return err
	}
	queued, _ := queuePosters(ctx, postgres.NewCMS(pool).Media(), media, logger)
	_, err = fmt.Fprintf(out, "covers of videos queued: %d\n", queued)
	return err
}

func printAdded(out io.Writer, rep postgres.AddReport, opt postgres.AddOptions) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "kind\tin the pack\talready here\tnew\tof them published\ttexts filled in")
	added, texts := 0, 0
	for _, r := range rep.Rows {
		_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\n", r.Kind, r.InPack, r.Here, r.Added, r.Finished, r.Texts)
		added += r.Added
		texts += r.Texts
	}
	if err := w.Flush(); err != nil {
		return err
	}
	for _, l := range rep.LeftOut {
		_, _ = fmt.Fprintln(out, "left out:", l)
	}
	done := "done"
	if opt.Dry {
		done = "dry run, nothing written"
	}
	_, err := fmt.Fprintf(out, "%s: %d new records, %d ties, %d poems got a text, %d left out\n", done, added, rep.Relations, texts, len(rep.LeftOut))
	return err
}
