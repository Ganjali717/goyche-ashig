package cms

import (
	"context"
	"errors"
	"slices"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
)

// Publishing everything of a kind that is ready (the owner, 27.12): the
// imported records wait as drafts, and only what is published is on the
// site. The rule is the same as for one item (Check); nothing here publishes
// by itself: an editor confirms the list.

// ReadyKindsOrder are the kinds of the report. Pictures of the photo gallery
// have no editor of their own, but they are published like the rest.
var ReadyKindsOrder = append(slices.Clone(EditableKinds), domain.KindImage)

// ReadyKind counts the items of one kind.
type ReadyKind struct {
	Kind      domain.Kind `json:"kind"`
	Total     int         `json:"total"`
	Published int         `json:"published"`
	Ready     int         `json:"ready"`
	NotReady  int         `json:"notReady"`
	// NoSource: items that would be published with «Mənbə göstərilməyib».
	NoSource int `json:"noSource"`
	// Missing counts the not ready items by the required fields they lack.
	Missing map[string]int `json:"missing"`
	// NoAuthor: publications that would say «Müəllif göstərilməyib».
	NoAuthor int `json:"noAuthor"`
	// Held: complete, but published one by one only (see held).
	Held int `json:"held"`
}

// ReadyItem is an item that may be published now.
type ReadyItem struct {
	ID       string          `json:"id"`
	Title    string          `json:"title"`
	Workflow domain.Workflow `json:"workflow"`
	NoSource bool            `json:"noSource"`
	NoAuthor bool            `json:"noAuthor"`
	Tags     []string        `json:"tags"`
}

// noAuthor: a publication that names no author. It does not block either.
func noAuthor(it ItemSummary) bool {
	return it.Kind == domain.KindPublication && slices.Contains(it.MissingRecommended, "authors")
}

// ReadyList is what «Hamısını dərc et» is about to publish.
type ReadyList struct {
	Items []ReadyItem `json:"items"`
	// Sources: the source records of these items that are not published
	// yet. They go out together with them, or the page would hide them.
	Sources int `json:"sources"`
}

// waiting: on its way to the site. An archived item was taken off on purpose
// and a sample is never published.
func waiting(it ItemSummary) bool {
	return it.Workflow != domain.WfPublished && it.Workflow != domain.WfArchived && !it.IsSample
}

// held: an editor looks at a satirical poem and publishes it by hand. Taking
// the label off puts it among the others.
func held(tags []string) bool { return slices.Contains(tags, domain.TagSatire) }

func needsSource(k domain.Kind) bool {
	return k != domain.KindSource && k != domain.KindPage && k != domain.KindImage
}

func allOf(ctx context.Context, c Content, k domain.Kind) ([]ItemSummary, error) {
	p, err := c.List(ctx, ListParams{Kind: k, Kinds: []domain.Kind{k}, ByTitle: true, Limit: MaxAll})
	return p.Items, err
}

// ReadyKinds counts every kind; `api content ready` prints the same.
func ReadyKinds(ctx context.Context, c Content) ([]ReadyKind, error) {
	out := make([]ReadyKind, 0, len(ReadyKindsOrder))
	for _, k := range ReadyKindsOrder {
		items, err := allOf(ctx, c, k)
		if err != nil {
			return nil, err
		}
		r := ReadyKind{Kind: k, Total: len(items), Missing: map[string]int{}}
		for _, it := range items {
			if needsSource(k) && len(it.SourceIDs) == 0 {
				r.NoSource++
			}
			if noAuthor(it) {
				r.NoAuthor++
			}
			switch {
			case it.Workflow == domain.WfPublished:
				r.Published++
			case !waiting(it):
			case len(it.MissingRequired) == 0 && held(it.Tags):
				r.Held++
			case len(it.MissingRequired) == 0:
				r.Ready++
			default:
				r.NotReady++
				for _, f := range it.MissingRequired {
					r.Missing[f]++
				}
			}
		}
		out = append(out, r)
	}
	return out, nil
}

func (s *Service) mayPublish(p Principal, kind domain.Kind) error {
	if err := s.contentOK(); err != nil {
		return err
	}
	if err := Require(p, ActPublish); err != nil {
		return err
	}
	if kind != "" && !slices.Contains(ReadyKindsOrder, kind) {
		return ErrNotFound
	}
	return nil
}

// Ready counts every kind for the editors who publish.
func (s *Service) Ready(ctx context.Context, p Principal) ([]ReadyKind, error) {
	if err := s.mayPublish(p, ""); err != nil {
		return nil, err
	}
	return ReadyKinds(ctx, s.content)
}

// ReadyItems lists what of a kind may be published now.
func (s *Service) ReadyItems(ctx context.Context, p Principal, kind domain.Kind) (ReadyList, error) {
	out := ReadyList{Items: []ReadyItem{}}
	if err := s.mayPublish(p, kind); err != nil {
		return out, err
	}
	items, err := allOf(ctx, s.content, kind)
	if err != nil {
		return out, err
	}
	cited := map[string]bool{}
	for _, it := range items {
		if !waiting(it) || len(it.MissingRequired) > 0 || held(it.Tags) {
			continue
		}
		out.Items = append(out.Items, ReadyItem{ID: it.ID, Title: it.Title, Workflow: it.Workflow, NoSource: needsSource(kind) && len(it.SourceIDs) == 0, NoAuthor: noAuthor(it), Tags: it.Tags})
		for _, id := range it.SourceIDs {
			cited[id] = true
		}
	}
	if len(cited) == 0 {
		return out, nil
	}
	sources, err := allOf(ctx, s.content, domain.KindSource)
	if err != nil {
		return out, err
	}
	for _, src := range sources {
		if cited[src.ID] && waiting(src) && len(src.MissingRequired) == 0 {
			out.Sources++
		}
	}
	return out, nil
}

// PublishReady publishes the confirmed items of a kind, at most MaxBulk in
// one request, and the sources they cite. Each item is checked again and
// has its own line in the journal; the request has one with the count.
func (s *Service) PublishReady(ctx context.Context, p Principal, kind domain.Kind, ids []string) (BulkResult, error) {
	res := BulkResult{Done: []BulkDone{}, Failed: []BulkFailure{}}
	if err := s.mayPublish(p, kind); err != nil {
		return res, err
	}
	if len(ids) == 0 || len(ids) > MaxBulk {
		return res, ValidationError{"from 1 to 200 items at once"}
	}
	sources := 0
	for _, id := range ids {
		doc, err := s.content.Get(ctx, kind, id)
		if err == nil {
			var w Work
			if w, err = s.content.Work(ctx, kind, id); err == nil && held(w.Tags) {
				err = ValidationError{"satire is published one by one"}
			}
		}
		if err == nil {
			err = s.publishNow(ctx, p, doc)
		}
		if err != nil {
			f := BulkFailure{Kind: kind, ID: id, Title: id}
			if doc.ID != "" {
				f.Title = TitleOf(doc)
			}
			var ok bool
			if f.Code, f.Message, ok = itemError(err); !ok {
				return res, err
			}
			res.Failed = append(res.Failed, f)
			continue
		}
		res.Done = append(res.Done, BulkDone{Kind: kind, ID: id, Workflow: doc.Workflow, Tags: []string{}})
		for _, src := range doc.Editorial.SourceIDs {
			sd, err := s.content.Get(ctx, domain.KindSource, src)
			if errors.Is(err, ErrNotFound) {
				continue // deleted meanwhile
			}
			if err != nil {
				return res, err
			}
			if err := s.publishNow(ctx, p, sd); err == nil {
				sources++
			} else if _, _, ok := itemError(err); !ok {
				return res, err
			}
		}
	}
	if len(res.Done) == 0 {
		return res, nil
	}
	return res, s.acc.Audit(ctx, AuditEntry{ActorID: p.UserID, ActorEmail: p.Email, IPKey: p.IPKey, Action: "ready_published",
		EntityKind: string(kind), Diff: map[string]any{"count": []any{nil, len(res.Done)}, "sources": []any{nil, sources}}})
}

// publishNow takes a finished item to the site from any stage before it: who
// may publish may also make every step between. The journal and the versions
// say it like a single publication.
func (s *Service) publishNow(ctx context.Context, p Principal, doc ItemDoc) error {
	if !slices.Contains([]domain.Workflow{domain.WfDraft, domain.WfInEdit, domain.WfInReview, domain.WfApproved}, doc.Workflow) {
		return ErrConflict
	}
	if doc.Editorial.IsSample {
		return ValidationError{"a sample is never published"}
	}
	if err := ReadyToPublish(doc); err != nil {
		return err
	}
	return s.setWorkflow(ctx, p, doc, domain.WfPublished)
}

// setWorkflow writes the new state with everything that belongs to it.
func (s *Service) setWorkflow(ctx context.Context, p Principal, doc ItemDoc, to domain.Workflow) error {
	if err := s.content.SetWorkflow(ctx, doc.Kind, doc.ID, to, s.now()); err != nil {
		return err
	}
	if err := s.acc.Audit(ctx, AuditEntry{ActorID: p.UserID, ActorEmail: p.Email, IPKey: p.IPKey, Action: "workflow",
		EntityKind: string(doc.Kind), EntityID: doc.ID, Diff: map[string]any{"workflow": []any{doc.Workflow, to}}}); err != nil {
		return err
	}
	if !slices.Contains(EditableKinds, doc.Kind) {
		return nil // a picture has no editor: no plan and no versions
	}
	// A plan is for the stage it was made in: published or sent back, it ends.
	if s.team != nil {
		if err := s.team.DropPlan(ctx, domain.Ref{Kind: doc.Kind, ID: doc.ID}); err != nil {
			return err
		}
	}
	return s.snapshot(ctx, p, &doc, doc.Kind, doc.ID, "workflow:"+string(to))
}
