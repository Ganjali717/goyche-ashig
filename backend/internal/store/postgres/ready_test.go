package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Ganjali717/aze-saz/backend/internal/auth"
	"github.com/Ganjali717/aze-saz/backend/internal/cms"
	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/research"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
	"github.com/Ganjali717/aze-saz/backend/internal/store/postgres"
)

func packages(t *testing.T) store.Dataset {
	t.Helper()
	d, _, err := research.Read(time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), "../../../../research/wiki-goyce-ashiqs/data", "../../../../research/goyce-elmi-irs/data")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func link(t *testing.T, pool *pgxpool.Pool, d store.Dataset, media []domain.MediaAsset) (int, []research.SourceRow) {
	t.Helper()
	add, links, rows, err := research.PlanSources(t.Context(), d, media, postgres.Lookup{Pool: pool})
	if err != nil {
		t.Fatal(err)
	}
	n, err := postgres.LinkSources(t.Context(), pool, add, links, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if n != len(links) {
		t.Errorf("%d linked, %d planned", n, len(links))
	}
	return n, rows
}

// What an older import stored without sources gets them once: a second run
// changes nothing, what the editors chose or took off stays.
func TestLinkSources(t *testing.T) {
	ctx := context.Background()
	str := func(s string) *string { return &s }
	pool := fresh(t, store.Dataset{})
	old := packages(t)
	bare := map[string]bool{} // the sources only this version adds
	for i := range old.Places {
		old.Places[i].SourceIDs = nil
	}
	for i := range old.Havas {
		old.Havas[i].SourceIDs = nil
	}
	for i := range old.Poems {
		old.Poems[i].SourceIDs = nil
	}
	for i := range old.Publications {
		old.Publications[i].SourceIDs = nil
	}
	for i := range old.Pages {
		old.Pages[i].SourceIDs = nil
	}
	for _, s := range old.Sources {
		if strings.HasPrefix(s.ID, "src-dede") || s.ID == "src-wiki-zod" {
			bare[s.ID] = true
		}
	}
	old.Sources = slices.DeleteFunc(old.Sources, func(s domain.Source) bool { return bare[s.ID] })
	old.Media = []domain.MediaAsset{{ID: "media-yt", Slug: "yt", Title: "Lent", Type: "diger", Kind: "video", SourceURL: str("https://www.youtube.com/watch?v=559pKmJs27c"),
		Editorial: domain.Editorial{Workflow: domain.WfDraft, SourceStatus: domain.SrcChecking, Rights: domain.RightsOpen}}}
	if _, err := postgres.Import(ctx, pool, old); err != nil {
		t.Fatal(err)
	}
	// An editor's own place, one with a chosen source, one whose source an
	// editor took off.
	for _, q := range []string{
		`UPDATE items SET source_ids = '{src-wiki-asiq-ali}' WHERE kind='place' AND id='place-kever'`,
		`INSERT INTO item_versions (kind,id,n,action,actor_email,saved_at,doc) VALUES ('place','place-zod',1,'item_updated','e@test.az',now(),'{"editorial":{"sourceIds":["src-x"]}}')`,
		`INSERT INTO item_versions (kind,id,n,action,actor_email,saved_at,doc) VALUES ('place','place-adamxan',1,'item_updated','e@test.az',now(),'{"editorial":{"sourceIds":[]}}')`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	n, rows := link(t, pool, packages(t), old.Media)
	if n != 130+23+126+526+2+1 {
		t.Errorf("%d items linked, want 130 places, 23 havas, 126 poems, 526 publications, 2 pages and a recording", n)
	}
	for _, r := range rows {
		if r.Kind == domain.KindPlace && (r.Total != 132 || r.Had != 1 || r.Linked != 130 || r.Left[research.WhyRemoved] != 1) {
			t.Errorf("places %+v", r)
		}
	}
	if got := count(t, pool, `SELECT count(*) FROM items WHERE kind='place' AND id='place-kever' AND source_ids='{src-wiki-asiq-ali}'`); got != 1 {
		t.Error("the editor's source is gone")
	}
	if got := count(t, pool, `SELECT count(*) FROM audit_log WHERE action='sources_linked' AND diff ? 'sourceIds'`); got != n {
		t.Errorf("%d lines in the journal", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM items i, unnest(i.source_ids) s WHERE NOT EXISTS (SELECT 1 FROM sources x WHERE x.id = s)`); got != 0 {
		t.Errorf("%d sources named but absent", got)
	}
	sources := count(t, pool, `SELECT count(*) FROM sources`)
	revs := count(t, pool, `SELECT sum(rev)::int FROM items`)
	if again, _ := link(t, pool, packages(t), old.Media); again != 0 || count(t, pool, `SELECT count(*) FROM sources`) != sources || count(t, pool, `SELECT sum(rev)::int FROM items`) != revs {
		t.Errorf("the second run changed %d items", again)
	}
}

// The whole way of the owner's decision: everything of a kind that is ready
// goes out at once, with the sources; a record without a source is ready.
func TestPublishReady(t *testing.T) {
	ctx := context.Background()
	pool := fresh(t, store.Dataset{})
	d := packages(t)
	d.Places = d.Places[:12]
	for i := range d.Places {
		if d.Places[i].ParentID != nil && !slices.ContainsFunc(d.Places, func(p domain.Place) bool { return p.ID == *d.Places[i].ParentID }) {
			d.Places[i].ParentID = nil
		}
	}
	d.Ashiqs, d.Poems, d.Publications, d.Relations = nil, nil, nil, nil
	d.Havas[0].SourceIDs = nil
	d.Havas[1].IsSample = true
	d.Havas[2].Workflow = domain.WfArchived
	d.Havas[3].Rights = domain.RightsPending
	d.Havas[4].Workflow = domain.WfInReview
	if _, err := postgres.Import(ctx, pool, d); err != nil {
		t.Fatal(err)
	}
	c := postgres.NewCMS(pool)
	svc := cms.NewService(c, c, c, auth.Keys{}, nil)
	svc.SetHistory(c)
	p := cms.Principal{Email: "e@test.az", Role: cms.RoleScienceEditor}

	kinds, err := svc.Ready(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range kinds {
		switch k.Kind {
		case domain.KindHava:
			if k.Total != 23 || k.Ready != 20 || k.NotReady != 1 || k.NoSource != 1 || k.Missing["rights"] != 1 {
				t.Errorf("havas %+v", k)
			}
		case domain.KindPlace:
			if k.Ready+k.NotReady != 12 || k.Missing["lat"] != k.NotReady {
				t.Errorf("places %+v", k)
			}
		case domain.KindImage:
			if k.Total != 27 || k.Ready != 27 {
				t.Errorf("pictures %+v", k)
			}
		}
	}
	list, err := svc.ReadyItems(ctx, p, domain.KindHava)
	if err != nil || len(list.Items) != 20 || list.Sources == 0 {
		t.Fatalf("%v, %d items, %d sources", err, len(list.Items), list.Sources)
	}
	ids := make([]string, len(list.Items))
	for i, it := range list.Items {
		ids[i] = it.ID
		if it.NoSource != (it.ID == d.Havas[0].ID) {
			t.Errorf("%+v", it)
		}
	}
	for _, role := range []cms.Role{cms.RoleContentEditor, cms.RoleMediaArchivist} {
		q := cms.Principal{Role: role}
		if _, err := svc.PublishReady(ctx, q, domain.KindHava, ids); !errors.Is(err, cms.ErrForbidden) {
			t.Errorf("%s publishes: %v", role, err)
		}
	}
	// The sample, the archived one and the one with open rights are refused
	// even when asked for by name.
	res, err := svc.PublishReady(ctx, p, domain.KindHava, append(ids, d.Havas[1].ID, d.Havas[2].ID, d.Havas[3].ID, "none"))
	if err != nil || len(res.Done) != 20 || len(res.Failed) != 4 || res.Undo {
		t.Fatalf("%v, done %d, failed %+v", err, len(res.Done), res.Failed)
	}
	for sql, want := range map[string]int{
		`SELECT count(*) FROM items WHERE kind='hava' AND workflow='published'`:                                           20,
		`SELECT count(*) FROM items WHERE kind='source' AND workflow='published'`:                                         list.Sources,
		`SELECT count(*) FROM audit_log WHERE action='workflow' AND entity_kind='hava' AND actor_email='e@test.az'`:       20,
		`SELECT count(*) FROM audit_log WHERE action='ready_published' AND entity_kind='hava' AND diff->'count'->>1='20'`: 1,
		`SELECT count(DISTINCT id) FROM item_versions WHERE kind='hava' AND action='workflow:published'`:                  20,
	} {
		if got := count(t, pool, sql); got != want {
			t.Errorf("%s = %d, want %d", sql, got, want)
		}
	}
	if list, err = svc.ReadyItems(ctx, p, domain.KindHava); err != nil || len(list.Items) != 0 {
		t.Errorf("still waiting: %v %+v", err, list.Items)
	}
	// Pictures of the gallery go the same way; the office has no other.
	if res, err = svc.PublishReady(ctx, p, domain.KindImage, []string{d.Images[0].ID}); err != nil || len(res.Done) != 1 {
		t.Errorf("picture: %v %+v", err, res)
	}
	if _, err := svc.Transition(ctx, p, domain.KindImage, d.Images[1].ID, domain.WfArchived); !errors.Is(err, cms.ErrNotFound) {
		t.Errorf("a picture in the editor's workflow: %v", err)
	}
	if _, err := svc.PublishReady(ctx, p, domain.KindHava, make([]string, cms.MaxBulk+1)); err == nil {
		t.Error("more than MaxBulk at once")
	}
	// A deploy imports the packages again: what is published stays so.
	again := packages(t)
	if _, err := research.KeepEditorChanges(ctx, &again, postgres.Lookup{Pool: pool}); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.Import(ctx, pool, again); err != nil {
		t.Fatal(err)
	}
	if got := count(t, pool, `SELECT count(*) FROM items WHERE kind='image' AND workflow='published'`) + count(t, pool, `SELECT count(*) FROM items WHERE kind='hava' AND workflow='published'`); got != 21 {
		t.Errorf("%d published after the next import, want 21", got)
	}
}

// «Mənbəsiz» lists what the editors have to complete, not the sources
// themselves or the pages.
func TestNoSourceFilter(t *testing.T) {
	ctx := context.Background()
	pool := fresh(t, store.Dataset{})
	d := packages(t)
	d.Havas[0].SourceIDs, d.Pages[0].SourceIDs = nil, nil
	nameless := 0
	for _, p := range d.Publications {
		if len(p.Authors) == 0 {
			nameless++
		}
	}
	if _, err := postgres.Import(ctx, pool, d); err != nil {
		t.Fatal(err)
	}
	page, err := postgres.NewCMS(pool).List(ctx, cms.ListParams{Source: cms.FilterNone, Kinds: cms.EditableKinds, Limit: 100})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != d.Havas[0].ID {
		t.Errorf("%v: %d items, counts %v", err, len(page.Items), page.Counts)
	}
	// «Müəllifsiz» lists the publications without an author, and only them;
	// they are ready to be published all the same.
	page, err = postgres.NewCMS(pool).List(ctx, cms.ListParams{NoAuthor: true, Kinds: cms.EditableKinds, Limit: 200})
	if err != nil || nameless == 0 || len(page.Counts) != 1 || page.Counts[domain.KindPublication] != nameless {
		t.Errorf("%v: counts %v, want %d publications", err, page.Counts, nameless)
	}
	for _, it := range page.Items {
		if it.Kind != domain.KindPublication || len(it.MissingRequired) != 0 || !slices.Contains(it.MissingRecommended, "authors") {
			t.Errorf("%s: %v, %v", it.ID, it.MissingRequired, it.MissingRecommended)
		}
	}
	kinds, err := cms.ReadyKinds(ctx, postgres.NewCMS(pool))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range kinds {
		if k.Kind == domain.KindPublication && (k.Ready != len(d.Publications) || k.NoAuthor != nameless) {
			t.Errorf("publications %+v", k)
		}
	}
}

// The districts of an older import get their points once, with the source;
// what an editor entered or took off stays, and the next import agrees.
func TestFillCoordinates(t *testing.T) {
	ctx := context.Background()
	pool := fresh(t, store.Dataset{})
	old := packages(t)
	for i := range old.Places {
		if p := &old.Places[i]; p.Level == domain.LevelRayon {
			p.Lat, p.Lon, p.SourceIDs = nil, nil, p.SourceIDs[:1]
		}
	}
	old.Sources = slices.DeleteFunc(old.Sources, func(s domain.Source) bool { return s.ID == "src-wiki-kever-seher" })
	if _, err := postgres.Import(ctx, pool, old); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`UPDATE places SET lat = 40.1, lon = 45.1 WHERE id = 'place-yelenovka'`,
		`INSERT INTO item_versions (kind,id,n,action,actor_email,saved_at,doc) VALUES ('place','place-cemberek',1,'item_updated','e@test.az',now(),'{"fields":{"lat":40.5,"lon":45.3}}')`,
		`INSERT INTO item_versions (kind,id,n,action,actor_email,saved_at,doc) VALUES ('place','place-kever',1,'item_updated','e@test.az',now(),'{"fields":{"lat":null}}')`,
		`UPDATE items SET workflow = 'published' WHERE kind = 'place' AND id = 'place-kever'`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	fill := func() (int, research.CoordinateReport) {
		t.Helper()
		l, err := postgres.New(pool).Places().List(ctx, store.Query{Visibility: store.AllStates})
		if err != nil {
			t.Fatal(err)
		}
		add, points, rep, err := research.PlanCoordinates(ctx, packages(t), l.Items, postgres.Lookup{Pool: pool})
		if err != nil {
			t.Fatal(err)
		}
		n, err := postgres.FillCoordinates(ctx, pool, add, points, time.Now())
		if err != nil || n != len(points) {
			t.Fatalf("%v: %d of %d", err, n, len(points))
		}
		return n, rep
	}
	n, rep := fill()
	if n != 3 || rep.Total != 132 || len(rep.Left[research.WhyCoordinatesRemoved]) != 1 || !slices.Contains(rep.Left[research.WhyNoCoordinates], "Göyçə") {
		t.Errorf("%d filled, %+v", n, rep)
	}
	for sql, want := range map[string]int{
		`SELECT count(*) FROM places WHERE id = 'place-kever' AND lat = 40.36667 AND lon = 45.13333`:                                                     1,
		`SELECT count(*) FROM items WHERE id = 'place-kever' AND workflow = 'published' AND source_ids = '{src-wiki-goyce-mahali,src-wiki-kever-seher}'`: 1,
		`SELECT count(*) FROM sources WHERE id = 'src-wiki-kever-seher' AND url LIKE '%oldid=8683763'`:                                                   1,
		`SELECT count(*) FROM places WHERE id = 'place-yelenovka' AND lat = 40.1`:                                                                        1,
		`SELECT count(*) FROM places WHERE id IN ('place-cemberek', 'place-goyce') AND lat IS NULL`:                                                      2,
		`SELECT count(*) FROM audit_log WHERE action = 'coordinates_filled'`:                                                                             3,
	} {
		if got := count(t, pool, sql); got != want {
			t.Errorf("%s = %d, want %d", sql, got, want)
		}
	}
	if n, _ = fill(); n != 0 {
		t.Errorf("the second run filled %d", n)
	}
}
