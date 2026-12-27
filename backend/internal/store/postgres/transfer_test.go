package postgres_test

import (
	"bytes"
	"context"
	"fmt"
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

var withPoems = []string{"../../../../research/wiki-goyce-ashiqs/data", "../../../../research/goyce-elmi-irs/data", "../../../../research/goyce-seirler/data"}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func number(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) (n int) {
	t.Helper()
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// rowsOf is every row of the content, by table and key, as text.
func rowsOf(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, table := range []string{"items", "ashiqs", "havas", "poems", "places", "publications", "sources", "pages", "images", "media_assets", "media_files",
		"relations", "item_fields", "item_work", "item_versions", "trash", "taxonomies"} {
		rows, err := pool.Query(context.Background(), "SELECT md5(to_jsonb(t)::text), to_jsonb(t)::text FROM "+table+" t")
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var k, v string
			if err := rows.Scan(&k, &v); err != nil {
				t.Fatal(err)
			}
			out[table+"/"+k] = v
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// The delivery of new records to prod (EM 27.12): what is there stays as it
// is to the last byte, what an editor deleted stays deleted.
func TestPackAndAdd(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	all, _, err := research.Read(now, withPoems...)
	if err != nil {
		t.Fatal(err)
	}
	video := func(id, rights string) domain.MediaAsset {
		return domain.MediaAsset{Editorial: domain.Editorial{Workflow: domain.WfPublished, SourceStatus: domain.SrcChecking, Rights: domain.Rights(rights), UpdatedAt: now},
			ID: id, Slug: id, Title: id, Type: "ifa", Kind: domain.MediaVideo}
	}
	all.Media = append(all.Media, video("media-link", "open"), video("media-file", "open"), video("media-lost", "open"))

	staging := fresh(t, all)
	exec(t, staging, "INSERT INTO media_files (media_id, role, bucket, object_key, mime) VALUES ('media-file','original','goyce-masters-staging','m/1/original.mp4','video/mp4'), ('media-file','hls','goyce-public-staging','m/1/hls/master.m3u8','x'), ('media-lost','original','goyce-masters-staging','m/2/original.mp4','video/mp4')")
	exec(t, staging, "UPDATE items SET workflow = 'published' WHERE id IN ('poem-ali-ay-necedi', (SELECT id FROM items WHERE kind = 'poem' AND NOT no_text ORDER BY id LIMIT 1))")
	published := number(t, staging, "SELECT count(*) FROM items WHERE kind = 'poem' AND workflow = 'published'")
	exec(t, staging, "UPDATE items SET editor_note = 'see https://staging.example/ashiqlar' WHERE id = 'media-link'")
	from := postgres.PackHead{Site: "https://staging.example", Files: "https://cdn-staging.example", Masters: "goyce-masters-staging", Public: "goyce-public-staging"}
	var pack bytes.Buffer
	if _, err := postgres.Pack(ctx, staging, from, &pack); err != nil {
		t.Fatal(err)
	}

	exec(t, staging, "DELETE FROM media_files") // the way down of the migrations knows no other bucket names

	// Prod: the first two packages, and editors at work.
	prod := fresh(t, packages(t))
	exec(t, prod, "UPDATE ashiqs SET bio = 'Redaktorun mətni' WHERE id = 'ashiq-elesger'")
	var texts []string
	for _, p := range all.Poems {
		if !p.Text.Empty() {
			texts = append(texts, p.ID)
		}
	}
	isNew := func(id string) bool { return number(t, prod, "SELECT count(*) FROM items WHERE id = $1", id) == 0 }
	i := slices.IndexFunc(texts, isNew)
	deleted := texts[i]
	taken := texts[i+1+slices.IndexFunc(texts[i+1:], isNew)]
	exec(t, prod, "INSERT INTO trash (kind, id, title, actor_email, deleted_at, doc) VALUES ('poem', $1, 'x', 'editor@test.az', now(), '{}')", deleted)
	exec(t, prod, "INSERT INTO items (kind, id, slug, workflow, source_status, rights, source_ids, is_sample, updated_at, sort_key, search_norm) VALUES ('poem', 'poem-of-prod', $1, 'published', 'checking', 'open', '{}', false, now(), 'x', 'x')", strings.TrimPrefix(taken, "poem-"))
	exec(t, prod, "INSERT INTO poems (id, title, genre, is_epic, chapters, body) VALUES ('poem-of-prod', 'Redaktorun şeiri', 'qosma', false, '{}', '{}')")
	// The book of 2004, entered by hand under an id of the CMS.
	exec(t, prod, "INSERT INTO items (kind, id, slug, workflow, source_status, rights, source_ids, is_sample, updated_at, sort_key, search_norm) VALUES ('source', 'source-by-hand', 'source-by-hand', 'published', 'checking', 'open', '{}', false, now(), 'x', 'x')")
	exec(t, prod, "INSERT INTO sources (id, title, url) VALUES ('source-by-hand', 'Ələsgər, 2004', 'http://www.archive.org/details/AsiqElesgerEserleri/')")
	edited := "poem-elesger-a-yaga-meni"
	exec(t, prod, "INSERT INTO item_versions (kind, id, n, action, actor_email, saved_at, doc) VALUES ('poem', $1, 1, 'item_updated', 'editor@test.az', now(), '{}')", edited)

	opt := postgres.AddOptions{Head: postgres.PackHead{Site: "https://prod.example", Files: "https://cdn.example", Masters: "goyce-masters", Public: "goyce-public"},
		HasFile: func(_ context.Context, bucket, key string) (bool, error) {
			if bucket != "goyce-masters" {
				return false, fmt.Errorf("asked %s/%s", bucket, key)
			}
			return key == "m/1/original.mp4", nil
		}}
	add := func(raw []byte, change func(*postgres.AddOptions)) (postgres.AddReport, error) {
		o := opt
		if change != nil {
			change(&o)
		}
		return postgres.AddNew(ctx, prod, bytes.NewReader(raw), o)
	}
	before := rowsOf(t, prod)
	unchanged := func(when string, extra bool) {
		t.Helper()
		after := rowsOf(t, prod)
		for k, v := range before {
			if after[k] != v {
				t.Fatalf("%s: a row that was here changed or is gone: %s %.300s", when, k, v)
			}
		}
		if !extra && len(after) != len(before) {
			t.Fatalf("%s: %d rows, there were %d", when, len(after), len(before))
		}
	}

	// A pack that is cut off, of another schema or nothing at all adds nothing.
	cut := pack.Bytes()[:pack.Len()/2]
	whole := bytes.SplitAfter(pack.Bytes(), []byte("\n"))
	for name, raw := range map[string][]byte{"cut in a line": cut, "cut between lines": bytes.Join(whole[:len(whole)/2], nil), "empty": nil, "not a pack": []byte("{}\n"),
		"a line is missing": bytes.Join(append(slices.Clone(whole[:5]), whole[6:]...), nil), "another schema": bytes.Replace(pack.Bytes(), []byte(`"schema":`), []byte(`"schema":9`), 1)} {
		if _, err := add(raw, nil); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	unchanged("refused packs", false)
	dry, err := add(pack.Bytes(), func(o *postgres.AddOptions) { o.Dry, o.PoemTexts = true, true })
	if err != nil {
		t.Fatal(err)
	}
	unchanged("dry run", false)

	rep, err := add(pack.Bytes(), nil)
	if err != nil {
		t.Fatal(err)
	}
	unchanged("added", true)
	row := func(r postgres.AddReport, k domain.Kind) postgres.AddRow {
		return r.Rows[slices.IndexFunc(r.Rows, func(x postgres.AddRow) bool { return x.Kind == k })]
	}
	if p := row(rep, domain.KindPoem); p.InPack != 607 || p.Here != 126 || p.Added != 481-2 || p.Texts != 0 || p.Finished > published {
		t.Errorf("poems: %+v", p)
	}
	if p := row(dry, domain.KindPoem); p.Added != 481-2 || p.Texts != 111 {
		t.Errorf("dry run: %+v", p)
	}
	if m := row(rep, domain.KindMedia); m.Added != 2 {
		t.Errorf("media: %+v", m)
	}
	left := strings.Join(rep.LeftOut, "\n")
	for _, want := range []string{deleted + " ", "an editor deleted it here", taken + " ", "its address is taken", "media-lost", "its file is not in this store"} {
		if !strings.Contains(left, want) {
			t.Errorf("not said: %q in\n%s", want, left)
		}
	}
	if len(rep.LeftOut) != 3 {
		t.Errorf("left out:\n%s", left)
	}
	for what, sql := range map[string]string{
		"the deleted poem":              "SELECT count(*) FROM items WHERE id = '" + deleted + "'",
		"a public copy of staging":      "SELECT count(*) FROM media_files WHERE bucket <> 'goyce-masters'",
		"an address of staging":         "SELECT count(*) FROM items WHERE editor_note LIKE '%staging.example%'",
		"the book under its second id":  "SELECT count(*) FROM items WHERE id = 'src-elesger-eserleri-2004'",
		"a source that is not here":     "SELECT count(*) FROM items i, unnest(i.source_ids) s WHERE NOT EXISTS (SELECT FROM items x WHERE x.kind = 'source' AND x.id = s)",
		"a new poem without its author": "SELECT count(*) FROM items i WHERE kind = 'poem' AND NOT no_text AND id <> 'poem-of-prod' AND NOT EXISTS (SELECT FROM relations r WHERE r.type = 'author_of' AND r.to_id = i.id)",
	} {
		if n := number(t, prod, sql); n != 0 {
			t.Errorf("%s: %d", what, n)
		}
	}
	if n := number(t, prod, "SELECT count(*) FROM items WHERE kind = 'poem' AND 'source-by-hand' = ANY (source_ids)"); n == 0 {
		t.Error("no poem names the book the editor entered")
	}
	if n := number(t, prod, "SELECT count(*) FROM audit_log WHERE action = 'content_added'"); n != len(rep.New) {
		t.Errorf("%d lines in the journal for %d records", n, len(rep.New))
	}
	if p, err := postgres.New(prod).Poems().ByIDs(ctx, []string{texts[len(texts)-1]}, store.AllStates); err != nil || len(p) != 1 || p[0].Text.Empty() || p[0].EditorNote == nil {
		t.Errorf("the poem as the site reads it: %+v %v", p, err)
	}

	// Again: nothing to do. Then the texts of the poems that are here.
	before = rowsOf(t, prod)
	if rep, err = add(pack.Bytes(), nil); err != nil || len(rep.New) != 0 || rep.Relations != 0 {
		t.Errorf("second run: %d new, %d ties, %v", len(rep.New), rep.Relations, err)
	}
	unchanged("second run", false)
	if rep, err = add(pack.Bytes(), func(o *postgres.AddOptions) { o.PoemTexts = true }); err != nil || row(rep, domain.KindPoem).Texts != 111 {
		t.Errorf("texts: %+v %v", rep.Rows, err)
	}
	if n := number(t, prod, "SELECT count(*) FROM items WHERE id = $1 AND no_text", edited); n != 1 {
		t.Error("the poem an editor works on got a text")
	}
	if n := number(t, prod, "SELECT count(*) FROM relations WHERE to_id = 'poem-elesger-aparir' AND page IS NOT NULL OR id = 'x'"); n > 1 {
		t.Error("two authors")
	}
	if rep, err = add(pack.Bytes(), func(o *postgres.AddOptions) { o.PoemTexts = true }); err != nil || row(rep, domain.KindPoem).Texts != 0 {
		t.Errorf("texts again: %+v %v", rep.Rows, err)
	}
	if n := number(t, prod, "SELECT count(*) FROM ashiqs WHERE bio = 'Redaktorun mətni'"); n != 1 {
		t.Error("the editor's words are gone")
	}
}

func TestAddAsDrafts(t *testing.T) {
	ctx := context.Background()
	d := packages(t)
	for i := range d.Places {
		d.Places[i].Workflow = domain.WfPublished
	}
	head := postgres.PackHead{Masters: "m", Public: "p"}
	var pack bytes.Buffer
	if _, err := postgres.Pack(ctx, fresh(t, d), head, &pack); err != nil {
		t.Fatal(err)
	}
	for _, drafts := range []bool{true, false} {
		prod := fresh(t, store.Dataset{})
		if _, err := postgres.AddNew(ctx, prod, bytes.NewReader(pack.Bytes()), postgres.AddOptions{Head: head, Drafts: drafts,
			HasFile: func(context.Context, string, string) (bool, error) { return true, nil }}); err != nil {
			t.Fatal(err)
		}
		if n := number(t, prod, "SELECT count(*) FROM items WHERE workflow = 'published'"); (n == 0) != drafts {
			t.Errorf("drafts %v: %d published", drafts, n)
		}
	}
}

// Labels of the import: the filter of the editors, and satire apart from what
// is published at once.
func TestPoemLabels(t *testing.T) {
	ctx := context.Background()
	d, _, err := research.Read(time.Now(), withPoems...)
	if err != nil {
		t.Fatal(err)
	}
	pool := fresh(t, d)
	repo := postgres.NewCMS(pool)
	count := func(tag string) int {
		p, err := repo.List(ctx, cms.ListParams{Kind: domain.KindPoem, Kinds: []domain.Kind{domain.KindPoem}, Tag: tag, Limit: cms.MaxAll})
		if err != nil {
			t.Fatal(err)
		}
		return len(p.Items)
	}
	if count(research.TagVerified) != 314 || count(research.TagBook) != 133 || count(research.TagWikisource) != 146 || count(domain.TagSatire) != 16 {
		t.Errorf("verified %d, book %d, wikisource %d, satire %d", count(research.TagVerified), count(research.TagBook), count(research.TagWikisource), count(domain.TagSatire))
	}
	kinds, err := cms.ReadyKinds(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	p := kinds[slices.IndexFunc(kinds, func(k cms.ReadyKind) bool { return k.Kind == domain.KindPoem })]
	if p.Total != 607 || p.Ready != 593-16 || p.Held != 16 || p.NotReady != 14 {
		t.Errorf("poems: %+v", p)
	}

	svc, boss := publisher(t, pool)
	list, err := svc.ReadyItems(ctx, boss, domain.KindPoem)
	if err != nil || len(list.Items) != 577 {
		t.Fatalf("%d in the window: %v", len(list.Items), err)
	}
	satire := "poem-elesger-gelsin"
	for _, it := range list.Items {
		if slices.Contains(it.Tags, domain.TagSatire) || it.ID == satire {
			t.Errorf("satire in the window: %s", it.ID)
		}
	}
	res, err := svc.PublishReady(ctx, boss, domain.KindPoem, []string{satire, list.Items[0].ID})
	if err != nil || len(res.Done) != 1 || len(res.Failed) != 1 || res.Failed[0].ID != satire {
		t.Errorf("published at once: %+v %v", res, err)
	}
	// A label an editor took off does not come back with the next import, and
	// the others are not given twice.
	exec(t, pool, "UPDATE item_work SET tags = '{}' WHERE id = $1", satire)
	exec(t, pool, "INSERT INTO audit_log (action, entity_kind, entity_id) VALUES ('tags_updated', 'poem', $1)", satire)
	if _, err := postgres.Import(ctx, pool, d); err != nil {
		t.Fatal(err)
	}
	if count(domain.TagSatire) != 15 || number(t, pool, "SELECT max(cardinality(tags)) FROM item_work") > 3 {
		t.Errorf("after the second import: %d", count(domain.TagSatire))
	}
}

func publisher(t *testing.T, pool *pgxpool.Pool) (*cms.Service, cms.Principal) {
	t.Helper()
	c := postgres.NewCMS(pool)
	svc := cms.NewService(c, c, c, auth.Keys{}, nil)
	svc.SetHistory(c)
	return svc, cms.Principal{Email: "e@test.az", Role: cms.RoleScienceEditor}
}
