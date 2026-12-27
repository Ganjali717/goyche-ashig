package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image/jpeg"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ganjali717/aze-saz/backend/internal/auth"
	"github.com/Ganjali717/aze-saz/backend/internal/cms"
	"github.com/Ganjali717/aze-saz/backend/internal/config"
	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/media"
	"github.com/Ganjali717/aze-saz/backend/internal/service"
	"github.com/Ganjali717/aze-saz/backend/internal/storage"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
	"github.com/Ganjali717/aze-saz/backend/internal/store/postgres"
)

// The whole way of a portrait: a gallery picture stands in, the editor
// chooses a frame, the worker cuts it, the rights close and it is gone.
func TestPortraitsThroughWorker(t *testing.T) {
	pool := testDB(t)
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	ctx := context.Background()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := postgres.NewCMS(pool)
	st, q := storage.NewFake(), t.TempDir()
	names := storage.Names{Public: "goyce-public", Protected: "goyce-protected", Masters: "goyce-masters"}
	m := &mediaStack{store: st, repo: repo.Media(), cms: repo, content: postgres.New(pool),
		pipeline: &media.Pipeline{Store: st, Buckets: names, Repo: repo.Media(), Quarantine: q, Logger: quiet}}
	m.urls = media.URLs{PublicBase: "https://cdn.example", Buckets: names, Now: time.Now, Files: m.repo.Files}
	catalog := m.catalog(service.NewCatalog(m.content))

	picture := func(name, bucket, key, size string) {
		t.Helper()
		p := filepath.Join(q, name)
		if out, err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size="+size, "-frames:v", "1", "-y", p).CombinedOutput(); err != nil { // #nosec G204 -- fixed arguments
			t.Fatalf("%v %s", err, out)
		}
		b, err := os.ReadFile(p) // #nosec G304 -- test file
		if err != nil {
			t.Fatal(err)
		}
		if err := st.Put(ctx, bucket, key, bytes.NewReader(b), int64(len(b)), "image/webp"); err != nil {
			t.Fatal(err)
		}
	}
	picture("g.webp", names.Public, "research/images/g.webp", "1200x900")
	picture("m.png", names.Masters, "m/0123456789abcdef/original.png", "700x1600")

	ed := func(r domain.Rights) domain.Editorial {
		return domain.Editorial{Workflow: domain.WfPublished, SourceStatus: domain.SrcConfirmed, Rights: r, UpdatedAt: time.Now().UTC()}
	}
	who, wiki := "ashiq-a", "https://upload.wikimedia.org/g.jpg"
	data := store.Dataset{
		Ashiqs: []domain.Ashiq{
			{Editorial: ed(domain.RightsOpen), ID: who, Slug: "a", DisplayName: "Aşıq Nümunə", Name: "Nümunə", Role: "ustad", Period: "XX əsr"},
			{Editorial: ed(domain.RightsOpen), ID: "ashiq-b", Slug: "b", DisplayName: "Aşıq Şəkilsiz", Name: "Şəkilsiz", Role: "ustad", Period: "XX əsr"},
		},
		Media:  []domain.MediaAsset{{Editorial: ed(domain.RightsOpen), ID: "media-m", Slug: "m", Title: "M", Type: "foto", Kind: domain.MediaImage}},
		Images: []domain.Image{{Editorial: ed(domain.RightsOpen), ID: "image-g", Slug: "g", Title: "G", File: "G.jpg", URL: wiki, Licenses: []string{"CC BY 4.0"}, Subject: &who}},
	}
	if _, err := postgres.Import(ctx, pool, data); err != nil {
		t.Fatal(err)
	}
	sql := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	shown := func() *domain.Picture {
		t.Helper()
		a, err := catalog.Ashiq(ctx, "a")
		if err != nil {
			t.Fatal(err)
		}
		return a.Picture
	}
	work := func() { t.Helper(); m.work(ctx, quiet, true) }

	// Still at Wikimedia: no portrait, and nothing fails.
	work()
	if p := shown(); p != nil {
		t.Fatalf("a picture that is not ours: %+v", p)
	}
	sql("UPDATE images SET url = 'https://cdn.example/research/images/g.webp' WHERE id = 'image-g'")
	var list bytes.Buffer
	if err := portraitsCmd(ctx, m, []string{"--dry-run"}, &list); err != nil || !strings.Contains(list.String(), "ashiqs 2: photo 1 (to be made 1), placeholder 1") || !strings.Contains(list.String(), "1 would be queued") {
		t.Fatalf("dry run: %v\n%s", err, list.String())
	}
	if rows, _ := repo.Portraits().List(ctx, nil); len(rows) != 0 {
		t.Fatal("the dry run queued something")
	}
	work()
	p := shown()
	if p == nil || len(p.Srcs) != 4 || p.License == nil || p.Alt != "Aşıq Nümunə" {
		t.Fatalf("gallery portrait: %+v", p)
	}
	for _, x := range p.Srcs { // 720 px of the frame: 320 and 640, two formats
		if x.Height*4 != x.Width*5 || !strings.HasPrefix(x.URL, "https://cdn.example/m/") {
			t.Errorf("file %+v", x)
		}
	}
	first := p.Srcs[0].URL
	list.Reset()
	if err := portraitsCmd(ctx, m, []string{"--dry-run"}, &list); err != nil || !strings.Contains(list.String(), "NO FACE FOUND") {
		t.Errorf("a face in a test pattern? %v\n%s", err, list.String())
	}
	// Every place that names the ashiq has the same file.
	hits, err := catalog.Search(ctx, "numune", "ashiq", 5)
	if err != nil || len(hits.Groups) != 1 || len(hits.Groups[0].Items) != 1 || hits.Groups[0].Items[0].Image == nil || hits.Groups[0].Items[0].Image.Srcs[0].URL != first {
		t.Errorf("search: %+v %v", hits, err)
	}

	// The editor moves the focus of that picture, then chooses another one.
	keys, err := auth.ParseKeys(strings.Repeat("7c", 32))
	if err != nil {
		t.Fatal(err)
	}
	svc := cms.NewService(repo, repo, repo, keys, quiet)
	uid, err := repo.CreateUser(ctx, "boss@test.az", "$argon2id$x", []byte("x"), cms.RoleSuperAdmin)
	if err != nil {
		t.Fatal(err)
	}
	boss := cms.Principal{UserID: uid, Email: "boss@test.az", Role: cms.RoleSuperAdmin}
	choose := func(image map[string]any) error {
		doc, err := svc.Get(ctx, boss, domain.KindAshiq, who)
		if err != nil {
			return err
		}
		var fields map[string]any
		if err := json.Unmarshal(doc.Fields, &fields); err != nil {
			return err
		}
		fields["image"] = image
		if doc.Fields, err = json.Marshal(fields); err != nil {
			return err
		}
		_, err = svc.Save(ctx, boss, doc, false)
		return err
	}
	if err := choose(map[string]any{"mediaId": "image-x", "alt": "", "caption": ""}); err == nil {
		t.Error("an unknown picture was taken")
	}
	if err := choose(map[string]any{"mediaId": "image-g", "alt": "", "caption": "", "focus": map[string]any{"x": 0, "y": 50}}); err != nil {
		t.Fatal(err)
	}
	if p := shown(); p == nil || p.Srcs[0].URL != first {
		t.Error("while the new frame is made the old one stays")
	}
	work()
	moved := shown()
	if moved == nil || moved.Srcs[0].URL == first {
		t.Fatalf("the focus did not change the frame: %+v", moved)
	}
	work() // the frame before is not wanted any more
	if _, err := st.Head(ctx, names.Public, strings.TrimPrefix(first, "https://cdn.example/")); err == nil {
		t.Error("the old frame was left in the public bucket")
	}
	if _, err := st.Head(ctx, names.Public, "research/images/g.webp"); err != nil {
		t.Error("the picture itself was touched:", err)
	}
	sql("INSERT INTO media_files (media_id, role, bucket, object_key, mime) VALUES ('media-m', 'original', 'goyce-masters', 'm/0123456789abcdef/original.png', 'image/png')")
	if err := choose(map[string]any{"mediaId": "media-m", "alt": "Portret", "caption": ""}); err != nil {
		t.Fatal(err)
	}
	work()
	p = shown()
	if p == nil || p.Alt != "Portret" || len(p.Srcs) != 4 || p.Srcs[0].Height == 0 {
		t.Fatalf("own picture: %+v", p)
	}

	// The link picture: with the photo, and the placeholder without.
	cards := &ogCards{catalog: catalog, photo: m.portraitImage, brand: "Göyçə", logger: quiet}
	card := func(path string, code int) []byte {
		t.Helper()
		rec := httptest.NewRecorder()
		cards.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != code {
			t.Fatalf("%s: %d", path, rec.Code)
		}
		return rec.Body.Bytes()
	}
	photo, none := card("/og/ashiq/a.jpg?v=1", 200), card("/og/ashiq/b.jpg", 200)
	if _, err := jpeg.Decode(bytes.NewReader(photo)); err != nil || bytes.Equal(photo, none) {
		t.Error("link pictures:", err)
	}
	card("/og/ashiq/yox.jpg", 404)
	card("/og/ashiq/a.png", 404)

	// What the CMS is told.
	v, err := m.portraitOf(ctx, who, "media-m")
	b, _ := json.Marshal(v)
	if err != nil || !strings.Contains(string(b), `"looked":true,"width":700,"height":1600`) || !strings.Contains(string(b), `"id":"image-g"`) {
		t.Errorf("portrait for the CMS: %s %v", b, err)
	}
	if bucket, _, err := m.options(testMediaConfig(names)).Thumb(ctx, "image-g", 960); err != nil || bucket != names.Public {
		t.Errorf("thumb of a gallery picture: %s %v", bucket, err)
	}

	// The rights close: no copy for visitors is left (#199), whatever was chosen.
	for _, r := range []string{"restricted", "unknown"} {
		sql("UPDATE items SET rights = 'open' WHERE id = 'media-m'")
		work()
		open := shown()
		if open == nil {
			t.Fatal("open again: no portrait")
		}
		key := strings.TrimPrefix(open.Srcs[0].URL, "https://cdn.example/")
		sql("UPDATE items SET rights = $1 WHERE id = 'media-m'", r)
		if p := shown(); p != nil {
			t.Errorf("%s: shown before the worker came: %+v", r, p)
		}
		work()
		if _, err := st.Head(ctx, names.Public, key); err == nil {
			t.Errorf("%s: a public copy is left", r)
		}
		if err := portraitsCmd(ctx, m, []string{"--all"}, io.Discard); err != nil {
			t.Fatal(err)
		}
		work()
		if rows, _ := repo.Portraits().List(ctx, []string{"media-m"}); len(rows) != 0 {
			t.Errorf("%s: made by --all: %+v", r, rows)
		}
	}
	// All again, by command: queued, made, audited.
	sql("UPDATE items SET rights = 'open' WHERE id = 'media-m'")
	work()
	list.Reset()
	if err := portraitsCmd(ctx, m, []string{"--all"}, &list); err != nil || !strings.Contains(list.String(), "queued 1") {
		t.Errorf("--all: %v\n%s", err, list.String())
	}
	work()
	if p := shown(); p == nil {
		t.Error("nothing after --all")
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM audit_log WHERE action = 'portraits_queued'").Scan(&n); err != nil || n == 0 {
		t.Errorf("audit: %d %v", n, err)
	}
}

func testMediaConfig(n storage.Names) config.Config {
	return config.Config{S3BucketPublic: n.Public, S3BucketProtected: n.Protected, S3BucketMasters: n.Masters}
}
