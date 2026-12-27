package postgres

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/research"
	"github.com/Ganjali717/aze-saz/backend/internal/store"
	"github.com/Ganjali717/aze-saz/backend/internal/store/postgres/db"
)

// New records from one database to another (EM 27.12): staging writes a pack,
// prod adds what it does not have. Rows travel as they are; the two databases
// must therefore have the same schema version.

const packFormat = "goyce-content/v1"

// typedTable of a kind; its rows have the key (kind, id).
var typedTable = map[domain.Kind]string{
	domain.KindSource: "sources", domain.KindPlace: "places", domain.KindAshiq: "ashiqs", domain.KindHava: "havas",
	domain.KindMedia: "media_assets", domain.KindImage: "images", domain.KindInstrument: "instruments", domain.KindPublication: "publications",
	domain.KindPoem: "poems", domain.KindNotation: "notations", domain.KindArchive: "archive_items", domain.KindLesson: "lessons",
	domain.KindNews: "news", domain.KindPage: "pages", domain.KindGlossary: "glossary_terms",
}

// packOrder: what others stand on comes first.
var packOrder = []domain.Kind{domain.KindSource, domain.KindPlace, domain.KindAshiq, domain.KindHava, domain.KindMedia, domain.KindImage, domain.KindInstrument,
	domain.KindPublication, domain.KindPoem, domain.KindNotation, domain.KindArchive, domain.KindLesson, domain.KindNews, domain.KindPage, domain.KindGlossary}

// PackHead is the first line of a pack.
type PackHead struct {
	Format string `json:"format"`
	Schema int64  `json:"schema"`
	// Addresses of the environment the pack is from, without a final slash,
	// and in Masters and Public its buckets of originals and public files.
	Site    string `json:"site"`
	Files   string `json:"files"`
	Signed  string `json:"signed"`
	Masters string `json:"masters"`
	Public  string `json:"public"`
}

// packItem is a record with all rows that belong to it.
type packItem struct {
	Kind     domain.Kind                  `json:"kind"`
	ID       string                       `json:"id"`
	Title    string                       `json:"title"`
	Workflow domain.Workflow              `json:"workflow"`
	Rows     map[string][]json.RawMessage `json:"rows"`
}

type packLine struct {
	Head     *PackHead         `json:"head,omitempty"`
	Taxonomy []json.RawMessage `json:"taxonomy,omitempty"`
	Item     *packItem         `json:"item,omitempty"`
	Relation json.RawMessage   `json:"relation,omitempty"`
	End      *int              `json:"end,omitempty"` // lines before it; without it the pack was cut off
}

func schemaVersion(ctx context.Context, q db.DBTX) (v int64, err error) {
	err = q.QueryRow(ctx, "SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&v)
	return v, err
}

// Pack writes every record that is neither a sample nor archived. It reads
// one state of the database and changes nothing. People are left out: no
// e-mail address of an editor, no history, no comments.
func Pack(ctx context.Context, pool *pgxpool.Pool, head PackHead, out io.Writer) (int, error) {
	n := 0
	w := bufio.NewWriter(out)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	put := func(l packLine) error { n++; return enc.Encode(l) }
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var err error
		head.Format = packFormat
		if head.Schema, err = schemaVersion(ctx, tx); err != nil {
			return err
		}
		if err := put(packLine{Head: &head}); err != nil {
			return err
		}
		terms, err := rawRows(ctx, tx, "SELECT to_jsonb(t) FROM taxonomies t ORDER BY kind, term_order, slug")
		if err != nil {
			return err
		}
		if err := put(packLine{Taxonomy: terms}); err != nil {
			return err
		}
		for _, k := range packOrder {
			rows, err := tx.Query(ctx, `SELECT i.id, i.workflow, jsonb_build_object(
				'items', jsonb_build_array(to_jsonb(i)),
				'`+typedTable[k]+`', coalesce((SELECT jsonb_agg(to_jsonb(t)) FROM `+typedTable[k]+` t WHERE t.id = i.id), '[]'),
				'item_fields', coalesce((SELECT jsonb_agg(to_jsonb(t)) FROM item_fields t WHERE t.kind = i.kind AND t.item_id = i.id), '[]'),
				'item_translations', coalesce((SELECT jsonb_agg(to_jsonb(t) || '{"actor_email": ""}') FROM item_translations t WHERE t.kind = i.kind AND t.id = i.id), '[]'),
				'item_seo', coalesce((SELECT jsonb_agg(to_jsonb(t)) FROM item_seo t WHERE t.kind = i.kind AND t.id = i.id), '[]'),
				'item_work', coalesce((SELECT jsonb_agg(to_jsonb(t) || '{"assignee_id": null}') FROM item_work t WHERE t.kind = i.kind AND t.id = i.id AND t.tags <> '{}'), '[]'),
				'media_files', coalesce((SELECT jsonb_agg(to_jsonb(t)) FROM media_files t WHERE i.kind = 'media' AND t.media_id = i.id AND t.role = 'original'), '[]'))
				FROM items i WHERE i.kind = $1 AND NOT i.is_sample AND i.workflow <> 'archived' ORDER BY i.id`, string(k)) // table names are constants
			if err != nil {
				return err
			}
			items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (packItem, error) {
				it := packItem{Kind: k}
				var raw []byte
				if err := r.Scan(&it.ID, &it.Workflow, &raw); err != nil {
					return it, err
				}
				return it, json.Unmarshal(raw, &it.Rows)
			})
			if err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
			for _, it := range items {
				it.Title = rowTitle(it.Rows[typedTable[k]])
				if err := put(packLine{Item: &it}); err != nil {
					return err
				}
			}
		}
		rels, err := rawRows(ctx, tx, "SELECT to_jsonb(r) FROM relations r ORDER BY position, id")
		if err != nil {
			return err
		}
		for _, r := range rels {
			if err := put(packLine{Relation: r}); err != nil {
				return err
			}
		}
		before := n
		return put(packLine{End: &before})
	})
	return n, errors.Join(err, w.Flush())
}

func rawRows(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]json.RawMessage, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (json.RawMessage, error) {
		var b []byte
		err := r.Scan(&b)
		return b, err
	})
}

func rowTitle(rows []json.RawMessage) string {
	var x struct {
		Title, Name, Term string
		DisplayName       string `json:"display_name"`
	}
	if len(rows) == 0 || json.Unmarshal(rows[0], &x) != nil {
		return ""
	}
	for _, s := range []string{x.DisplayName, x.Title, x.Name, x.Term} {
		if s != "" {
			return s
		}
	}
	return ""
}

// AddOptions of AddNew.
type AddOptions struct {
	Head PackHead // of this environment
	Dry  bool
	// Drafts: everything comes as a draft, whatever it is where it is from.
	Drafts bool
	// PoemTexts also gives a text to poems that are here without one, as long
	// as no editor has touched them and they are not on the site.
	PoemTexts bool
	// HasFile reports whether an object is in the store of this environment.
	HasFile func(ctx context.Context, bucket, key string) (bool, error)
}

// AddRow counts one kind of a pack.
type AddRow struct {
	Kind                          domain.Kind
	InPack, Here, Added, Finished int // Finished: of the added, published
	Texts                         int // poems that got their text
}

// AddReport says what AddNew did, or would do.
type AddReport struct {
	Rows      []AddRow
	Relations int
	LeftOut   []string // «kind/id title: why»
	New       []domain.Ref
}

// AddNew adds the records of a pack this database does not have, in one
// transaction. A record that is here, or that an editor deleted here, stays
// as it is. One that cannot be added (its address is taken, its file is not
// here) is left out with the reason, and the rest go on.
func AddNew(ctx context.Context, pool *pgxpool.Pool, in io.Reader, opt AddOptions) (AddReport, error) {
	var rep AddReport
	pack, err := readPack(in, opt.Head)
	if err != nil {
		return rep, err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext('goyce-content-add'))"); err != nil {
			return err
		}
		here, err := schemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		if here != pack.head.Schema {
			return fmt.Errorf("the pack is of schema %d, this database of %d: deploy the same release to both", pack.head.Schema, here)
		}
		a := adder{tx: tx, opt: opt, rep: &rep}
		if err := a.run(ctx, pool, pack); err != nil {
			return err
		}
		if opt.Dry {
			return errDry
		}
		return nil
	})
	if opt.Dry && errors.Is(err, errDry) {
		err = nil
	}
	return rep, err
}

type packData struct {
	head      PackHead
	terms     []json.RawMessage
	items     []packItem
	relations []json.RawMessage
}

// readPack checks the pack is whole and turns the addresses and buckets of
// its environment into those of this one.
func readPack(in io.Reader, to PackHead) (packData, error) {
	var p packData
	r := bufio.NewReader(in)
	lines, ended := 0, false
	for {
		b, err := r.ReadBytes('\n')
		if len(bytes.TrimSpace(b)) > 0 {
			if ended {
				return p, errors.New("the pack has something after its end")
			}
			for _, x := range [][2]string{{p.head.Files, to.Files}, {p.head.Signed, to.Signed}, {p.head.Site, to.Site}} {
				if strings.HasPrefix(x[0], "http") && x[0] != x[1] {
					b = bytes.ReplaceAll(b, []byte(x[0]+"/"), []byte(x[1]+"/"))
				}
			}
			var l packLine
			if err := json.Unmarshal(b, &l); err != nil {
				return p, fmt.Errorf("line %d is not of a pack: %w", lines+1, err)
			}
			switch {
			case lines == 0:
				if l.Head == nil || l.Head.Format != packFormat {
					return p, errors.New("not a pack of api content pack")
				}
				p.head = *l.Head
			case l.End != nil:
				if *l.End != lines {
					return p, fmt.Errorf("the pack is not whole: %d of %d lines", lines, *l.End)
				}
				ended = true
			case l.Item != nil:
				if typedTable[l.Item.Kind] == "" || l.Item.ID == "" || len(l.Item.Rows["items"]) != 1 || len(l.Item.Rows[typedTable[l.Item.Kind]]) != 1 {
					return p, fmt.Errorf("line %d: a record without its rows", lines+1)
				}
				p.items = append(p.items, *l.Item)
			case l.Relation != nil:
				p.relations = append(p.relations, l.Relation)
			default:
				p.terms = append(p.terms, l.Taxonomy...)
			}
			lines++
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return p, err
		}
	}
	if !ended {
		return p, errors.New("the pack is cut off: nothing was added")
	}
	return p, nil
}

type adder struct {
	tx  pgx.Tx
	opt AddOptions
	rep *AddReport
}

func (a *adder) refs(ctx context.Context, sql string) (map[domain.Ref]bool, error) {
	rows, err := a.tx.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	out := map[domain.Ref]bool{}
	var r domain.Ref
	_, err = pgx.ForEachRow(rows, []any{&r.Kind, &r.ID}, func() error { out[r] = true; return nil })
	return out, err
}

func (a *adder) run(ctx context.Context, pool *pgxpool.Pool, p packData) error {
	here, err := a.refs(ctx, "SELECT kind, id FROM items")
	if err != nil {
		return err
	}
	trashed, err := a.refs(ctx, "SELECT kind, id FROM trash")
	if err != nil {
		return err
	}
	same, err := a.sameSources(ctx, pool, p, here)
	if err != nil {
		return err
	}
	for _, t := range p.terms { // a term that is here keeps its names
		if _, err := a.tx.Exec(ctx, "INSERT INTO taxonomies SELECT * FROM jsonb_populate_record(NULL::taxonomies, $1) ON CONFLICT DO NOTHING", t); err != nil {
			return fmt.Errorf("reference term: %w", err)
		}
	}
	count := map[domain.Kind]*AddRow{}
	row := func(k domain.Kind) *AddRow {
		if count[k] == nil {
			count[k] = &AddRow{Kind: k}
		}
		return count[k]
	}
	added := map[domain.Ref]bool{}
	texts := map[domain.Ref]bool{}
	for _, it := range p.items {
		ref, c := domain.Ref{Kind: it.Kind, ID: it.ID}, row(it.Kind)
		c.InPack++
		leave := func(why string) {
			a.rep.LeftOut = append(a.rep.LeftOut, fmt.Sprintf("%s/%s «%s»: %s", it.Kind, it.ID, it.Title, why))
		}
		switch {
		case trashed[ref]:
			leave("an editor deleted it here")
			continue
		case here[ref] || (it.Kind == domain.KindSource && same[it.ID] != ""):
			c.Here++
			if it.Kind == domain.KindPoem && a.opt.PoemTexts {
				ok, err := a.poemText(ctx, it, same, here)
				if err != nil {
					return fmt.Errorf("text of %s: %w", it.ID, err)
				}
				if ok {
					c.Texts++
					texts[ref] = true
				}
			}
			continue
		}
		why, err := a.missingFile(ctx, it)
		if err != nil {
			return err
		}
		if why == "" {
			if why, err = a.try(ctx, func() error { return a.insert(ctx, it, same, here) }); err != nil {
				return fmt.Errorf("%s/%s: %w", it.Kind, it.ID, err)
			}
		}
		if why != "" {
			leave(why)
			continue
		}
		here[ref], added[ref] = true, true
		a.rep.New = append(a.rep.New, ref)
		c.Added++
		if it.Workflow == domain.WfPublished && !a.opt.Drafts {
			c.Finished++
		}
	}
	if err := a.relate(ctx, p.relations, same, here, added, texts); err != nil {
		return err
	}
	for _, k := range packOrder {
		if count[k] != nil {
			a.rep.Rows = append(a.rep.Rows, *count[k])
		}
	}
	return nil
}

// sameSources finds the sources of the pack that this database has under
// another id: a book an editor entered by hand is not entered again.
func (a *adder) sameSources(ctx context.Context, pool *pgxpool.Pool, p packData, here map[domain.Ref]bool) (map[string]string, error) {
	stored, err := (Lookup{Pool: pool}).AllSources(ctx)
	if err != nil {
		return nil, err
	}
	var d store.Dataset
	for _, it := range p.items {
		if it.Kind != domain.KindSource || here[domain.Ref{Kind: it.Kind, ID: it.ID}] {
			continue
		}
		var s struct {
			Title         string
			Citation, URL *string
		}
		if err := json.Unmarshal(it.Rows["sources"][0], &s); err != nil {
			return nil, err
		}
		d.Sources = append(d.Sources, domain.Source{ID: it.ID, Title: s.Title, Citation: s.Citation, URL: s.URL})
	}
	return research.SameSources(d.Sources, stored), nil
}

// missingFile: a recording or a picture whose file is not in our store yet
// would be a page that plays nothing.
func (a *adder) missingFile(ctx context.Context, it packItem) (string, error) {
	check := func(bucket, key string) (string, error) {
		if a.opt.HasFile == nil {
			return "its file cannot be checked: no object store", nil
		}
		ok, err := a.opt.HasFile(ctx, bucket, key)
		if err != nil || ok {
			return "", err
		}
		return "its file is not in this store: " + bucket + "/" + key, nil
	}
	for _, raw := range it.Rows["media_files"] {
		var f struct {
			Bucket string
			Key    string `json:"object_key"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			return "", err
		}
		if why, err := check(a.opt.Head.Masters, f.Key); why != "" || err != nil {
			return why, err
		}
	}
	if it.Kind == domain.KindImage {
		var im struct{ URL string }
		if err := json.Unmarshal(it.Rows["images"][0], &im); err != nil {
			return "", err
		}
		if key, ok := strings.CutPrefix(im.URL, a.opt.Head.Files+"/"); ok && a.opt.Head.Files != "" {
			return check(a.opt.Head.Public, key)
		}
	}
	return "", nil
}

// try runs f in a savepoint: a rule of the database f breaks is the reason,
// any other error ends the whole work.
func (a *adder) try(ctx context.Context, f func() error) (string, error) {
	sp, err := a.tx.Begin(ctx)
	if err != nil {
		return "", err
	}
	outer := a.tx
	a.tx = sp
	err = f()
	a.tx = outer
	if err == nil {
		return "", sp.Commit(ctx)
	}
	if rerr := sp.Rollback(ctx); rerr != nil {
		return "", errors.Join(err, rerr)
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && strings.HasPrefix(pg.Code, "23") {
		if pg.ConstraintName == "items_kind_slug_key" {
			return "its address is taken by another record", nil
		}
		return "refused by the database: " + pg.ConstraintName, nil
	}
	return "", err
}

// itemRow is the row of items as it is written here.
func (a *adder) itemRow(raw json.RawMessage, same map[string]string, here map[domain.Ref]bool) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	var sources []string
	if xs, ok := m["source_ids"].([]any); ok {
		for _, x := range xs {
			id, _ := x.(string)
			if same[id] != "" {
				id = same[id]
			}
			if here[domain.Ref{Kind: domain.KindSource, ID: id}] && !slices.Contains(sources, id) {
				sources = append(sources, id)
			}
		}
	}
	m["source_ids"] = nonNil(sources)
	m["rev"] = 1
	if a.opt.Drafts {
		m["workflow"] = string(domain.WfDraft)
	}
	return m, nil
}

func (a *adder) insert(ctx context.Context, it packItem, same map[string]string, here map[domain.Ref]bool) error {
	item, err := a.itemRow(it.Rows["items"][0], same, here)
	if err != nil {
		return err
	}
	put := func(table string, row any) error {
		b, err := json.Marshal(row)
		if err != nil {
			return err
		}
		_, err = a.tx.Exec(ctx, "INSERT INTO "+table+" SELECT * FROM jsonb_populate_record(NULL::"+table+", $1)", b) // table names are constants
		return err
	}
	if err := put("items", item); err != nil {
		return err
	}
	for _, table := range []string{typedTable[it.Kind], "item_fields", "item_translations", "item_seo", "item_work", "media_files"} {
		for _, row := range it.Rows[table] {
			if table == "media_files" {
				var f map[string]any
				if err := json.Unmarshal(row, &f); err != nil {
					return err
				}
				f["bucket"] = a.opt.Head.Masters
				if row, err = json.Marshal(f); err != nil {
					return err
				}
			}
			if table == typedTable[it.Kind] {
				row = renamed(row, same)
			}
			if err := put(table, row); err != nil {
				return err
			}
		}
	}
	return a.audit(ctx, "content_added", domain.Ref{Kind: it.Kind, ID: it.ID}, map[string]any{"title": []any{nil, it.Title}})
}

// renamed changes the ids of sources inside a row (the variants of a poem).
func renamed(row json.RawMessage, same map[string]string) json.RawMessage {
	for _, from := range slices.Sorted(maps.Keys(same)) {
		row = bytes.ReplaceAll(row, []byte(`"`+from+`"`), []byte(`"`+same[from]+`"`))
	}
	return row
}

func (a *adder) audit(ctx context.Context, action string, r domain.Ref, diff map[string]any) error {
	b, err := json.Marshal(diff)
	if err != nil {
		return err
	}
	return db.New(a.tx).InsertAudit(ctx, db.InsertAuditParams{Action: action, EntityKind: strPtr(string(r.Kind)), EntityID: strPtr(r.ID), Diff: b})
}

// poemText gives a stored poem its text. Only one nobody has worked on: no
// text, not on the site, no version of an editor.
func (a *adder) poemText(ctx context.Context, it packItem, same map[string]string, here map[domain.Ref]bool) (bool, error) {
	item, err := a.itemRow(it.Rows["items"][0], same, here)
	if err != nil {
		return false, err
	}
	if none, _ := item["no_text"].(bool); none {
		return false, nil
	}
	b, err := json.Marshal(item)
	if err != nil {
		return false, err
	}
	tag, err := a.tx.Exec(ctx, `UPDATE items i SET no_text = false, search_norm = n.search_norm, source_ids = n.source_ids, source_status = n.source_status,
			rights = n.rights, editor_note = n.editor_note, updated_at = n.updated_at, rev = i.rev + 1
		FROM jsonb_populate_record(NULL::items, $1) n
		WHERE i.kind = 'poem' AND i.id = $2 AND i.no_text AND i.workflow NOT IN ('published', 'archived')
		  AND NOT EXISTS (SELECT FROM item_versions v WHERE v.kind = i.kind AND v.id = i.id)`, b, it.ID)
	if err != nil || tag.RowsAffected() == 0 {
		return false, err
	}
	if _, err := a.tx.Exec(ctx, `UPDATE poems p SET body = n.body, genre = n.genre, is_epic = n.is_epic
		FROM jsonb_populate_record(NULL::poems, $1) n WHERE p.id = $2`, renamed(it.Rows["poems"][0], same), it.ID); err != nil {
		return false, err
	}
	if _, err := a.tx.Exec(ctx, "DELETE FROM item_fields WHERE kind = 'poem' AND item_id = $1", it.ID); err != nil {
		return false, err
	}
	for _, f := range it.Rows["item_fields"] {
		if _, err := a.tx.Exec(ctx, "INSERT INTO item_fields SELECT * FROM jsonb_populate_record(NULL::item_fields, $1)", f); err != nil {
			return false, err
		}
	}
	for _, w := range it.Rows["item_work"] {
		if _, err := a.tx.Exec(ctx, "INSERT INTO item_work SELECT * FROM jsonb_populate_record(NULL::item_work, $1) ON CONFLICT DO NOTHING", w); err != nil {
			return false, err
		}
	}
	return true, a.audit(ctx, "poem_text_added", domain.Ref{Kind: domain.KindPoem, ID: it.ID}, map[string]any{"title": []any{nil, it.Title}})
}

// relate adds the ties of the new records, to each other and to those that
// were here. A tie between two records that were here is theirs. The author's
// tie of a poem that got its text learns the book and the page.
func (a *adder) relate(ctx context.Context, rels []json.RawMessage, same map[string]string, here, added, texts map[domain.Ref]bool) error {
	for _, raw := range rels {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		str := func(k string) string { s, _ := m[k].(string); return s }
		from, to := domain.Ref{Kind: domain.Kind(str("from_kind")), ID: str("from_id")}, domain.Ref{Kind: domain.Kind(str("to_kind")), ID: str("to_id")}
		if src := str("source_id"); src != "" {
			if same[src] != "" {
				src = same[src]
			}
			m["source_id"] = src
			if !here[domain.Ref{Kind: domain.KindSource, ID: src}] {
				m["source_id"], m["page"] = nil, nil
			}
		}
		if str("type") == string(domain.RelAuthorOf) && texts[to] {
			if _, err := a.tx.Exec(ctx, "UPDATE relations SET source_id = $1, page = $2 WHERE id = $3 AND from_id = $4 AND to_id = $5 AND source_id IS NULL",
				m["source_id"], m["page"], str("id"), from.ID, to.ID); err != nil {
				return err
			}
			continue
		}
		if !here[from] || !here[to] || (!added[from] && !added[to]) {
			continue
		}
		delete(m, "position") // the order of this database
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		why, err := a.try(ctx, func() error {
			_, err := a.tx.Exec(ctx, `INSERT INTO relations (id, type, from_kind, from_id, to_kind, to_id, source_id, status, note, page, years)
				SELECT id, type, from_kind, from_id, to_kind, to_id, source_id, status, note, page, years FROM jsonb_populate_record(NULL::relations, $1)`, b)
			return err
		})
		if err != nil {
			return fmt.Errorf("tie %s: %w", str("id"), err)
		}
		if why != "" {
			a.rep.LeftOut = append(a.rep.LeftOut, "tie "+str("id")+": "+why)
			continue
		}
		a.rep.Relations++
	}
	return nil
}
