package cms

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Field limits (ADR-0030 §8, API.md §10.8).
const (
	maxSlugLen           = 255
	maxTitleLen          = 255
	maxBodyLen           = 100_000
	maxSEOTitleLen       = 255
	maxSEODescriptionLen = 500
	maxOGImageLen        = 500
	maxQueryLen          = 100
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Service runs the CMS use cases.
type Service struct {
	store Store
	now   func() time.Time
}

// New builds a Service.
func New(s Store, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{store: s, now: now}
}

func authorize(a domain.Actor) error {
	if a.Role != domain.RoleAdmin {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// List lists live content of every status (FR-720).
func (s *Service) List(ctx context.Context, a domain.Actor, f domain.ContentFilter, p domain.PageRequest) (domain.Page[domain.Content], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.Content]{}, err
	}
	if utf8.RuneCountInString(f.Query) > maxQueryLen {
		return domain.Page[domain.Content]{}, &domain.FieldError{Field: "q", Code: domain.CodeTooLong}
	}
	f.Query = strings.TrimSpace(f.Query)
	p = p.Normalize()
	items, total, err := s.store.List(ctx, f, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.Content]{}, err
	}
	return domain.Page[domain.Content]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// Get returns one live item with its body.
func (s *Service) Get(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.Content, error) {
	if err := authorize(a); err != nil {
		return domain.Content{}, err
	}
	return s.store.Get(ctx, id)
}

// Create stores new content; the author is the caller, the status defaults
// to draft and published_at is set when it is created published.
func (s *Service) Create(ctx context.Context, a domain.Actor, in domain.ContentInput) (domain.Content, error) {
	if err := authorize(a); err != nil {
		return domain.Content{}, err
	}
	for _, f := range []struct {
		name  string
		unset bool
	}{{"slug", in.Slug == nil}, {"title", in.Title == nil}, {"body", in.Body == nil}, {"type", in.Type == nil}} {
		if f.unset {
			return domain.Content{}, &domain.FieldError{Field: f.name, Code: domain.CodeRequired}
		}
	}
	c := domain.Content{Status: domain.ContentDraft, AuthorID: a.UserID}
	if err := apply(&c, in); err != nil {
		return domain.Content{}, err
	}
	if in.ParentID != nil {
		if err := s.checkParent(ctx, uuid.Nil, *in.ParentID); err != nil {
			return domain.Content{}, err
		}
		c.ParentID = in.ParentID
	}
	s.stampPublished(&c)
	return s.store.Create(ctx, c)
}

// Update changes the fields set, with the create rules.
func (s *Service) Update(ctx context.Context, a domain.Actor, id uuid.UUID, in domain.ContentInput) (domain.Content, error) {
	if err := authorize(a); err != nil {
		return domain.Content{}, err
	}
	probe := domain.Content{}
	if err := apply(&probe, in); err != nil {
		return domain.Content{}, err
	}
	if in.ParentSet && in.ParentID != nil {
		if err := s.checkParent(ctx, id, *in.ParentID); err != nil {
			return domain.Content{}, err
		}
	}
	return s.store.Update(ctx, id, func(cur domain.Content) (domain.Content, error) {
		next := cur
		if err := apply(&next, in); err != nil {
			return domain.Content{}, err
		}
		if in.ParentSet {
			next.ParentID = in.ParentID
		}
		s.stampPublished(&next)
		return next, nil
	})
}

// Delete soft-deletes live content; its slug becomes free. Content that
// still has live children is domain.ErrInvalidState (409).
func (s *Service) Delete(ctx context.Context, a domain.Actor, id uuid.UUID) error {
	if err := authorize(a); err != nil {
		return err
	}
	return s.store.Delete(ctx, id)
}

// Publish sets a draft or archived item published; a published item is
// 409.
func (s *Service) Publish(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.Content, error) {
	if err := authorize(a); err != nil {
		return domain.Content{}, err
	}
	return s.store.Update(ctx, id, func(cur domain.Content) (domain.Content, error) {
		if cur.Status == domain.ContentPublished {
			return domain.Content{}, domain.ErrInvalidState
		}
		cur.Status = domain.ContentPublished
		s.stampPublished(&cur)
		return cur, nil
	})
}

// stampPublished sets published_at the first time the item is published
// and keeps it afterwards.
func (s *Service) stampPublished(c *domain.Content) {
	if c.Status == domain.ContentPublished && c.PublishedAt == nil {
		t := s.now().UTC()
		c.PublishedAt = &t
	}
}

// checkParent requires live content other than the item itself whose live
// ancestor chain does not contain the item (no cycle). self is uuid.Nil on
// create, where no cycle is possible.
func (s *Service) checkParent(ctx context.Context, self, parent uuid.UUID) error {
	invalid := &domain.FieldError{Field: "parent_id", Code: domain.CodeInvalid}
	if parent == self {
		return invalid
	}
	ok, err := s.store.Exists(ctx, parent)
	if err != nil {
		return err
	}
	if !ok {
		return invalid
	}
	if self == uuid.Nil {
		return nil
	}
	cycle, err := s.store.InAncestorChain(ctx, parent, self)
	if err != nil {
		return err
	}
	if cycle {
		return invalid
	}
	return nil
}

// apply checks the fields set in in and writes them to c.
func apply(c *domain.Content, in domain.ContentInput) error {
	if in.Slug != nil {
		if utf8.RuneCountInString(*in.Slug) > maxSlugLen {
			return &domain.FieldError{Field: "slug", Code: domain.CodeTooLong}
		}
		if !slugPattern.MatchString(*in.Slug) {
			return &domain.FieldError{Field: "slug", Code: domain.CodeInvalid}
		}
		c.Slug = *in.Slug
	}
	if in.Title != nil {
		t, err := text("title", *in.Title, maxTitleLen, true)
		if err != nil {
			return err
		}
		c.Title = t
	}
	if in.Body != nil {
		if utf8.RuneCountInString(*in.Body) > maxBodyLen {
			return &domain.FieldError{Field: "body", Code: domain.CodeTooLong}
		}
		if strings.TrimSpace(*in.Body) == "" {
			return &domain.FieldError{Field: "body", Code: domain.CodeRequired}
		}
		c.Body = *in.Body
	}
	if in.Type != nil {
		if !slices.Contains(domain.ContentTypes, *in.Type) {
			return &domain.FieldError{Field: "type", Code: domain.CodeInvalid}
		}
		c.Type = *in.Type
	}
	if in.Status != nil {
		if !slices.Contains(domain.ContentStatuses, *in.Status) {
			return &domain.FieldError{Field: "status", Code: domain.CodeInvalid}
		}
		c.Status = *in.Status
	}
	if in.Metadata != nil {
		m, err := metadata(*in.Metadata)
		if err != nil {
			return err
		}
		c.Metadata = m
	}
	return nil
}

func metadata(m domain.ContentMetadata) (domain.ContentMetadata, error) {
	var out domain.ContentMetadata
	var err error
	if out.SEOTitle, err = optText("metadata.seo_title", m.SEOTitle, maxSEOTitleLen); err != nil {
		return out, err
	}
	if out.SEODescription, err = optText("metadata.seo_description", m.SEODescription, maxSEODescriptionLen); err != nil {
		return out, err
	}
	if m.OGImage != nil {
		u := strings.TrimSpace(*m.OGImage)
		if utf8.RuneCountInString(u) > maxOGImageLen {
			return out, &domain.FieldError{Field: "metadata.og_image", Code: domain.CodeTooLong}
		}
		if u != "" {
			if !strings.HasPrefix(u, "https://") || len(u) == len("https://") {
				return out, &domain.FieldError{Field: "metadata.og_image", Code: domain.CodeInvalid}
			}
			out.OGImage = &u
		}
	}
	if m.Category != nil {
		if !slices.Contains(domain.BlogCategories, *m.Category) {
			return out, &domain.FieldError{Field: "metadata.category", Code: domain.CodeInvalid}
		}
		c := *m.Category
		out.Category = &c
	}
	return out, nil
}

// optText checks an optional text: at most limit characters as sent, then
// trimmed; blank is stored as unset.
func optText(field string, s *string, limit int) (*string, error) {
	if s == nil {
		return nil, nil
	}
	v, err := text(field, *s, limit, false)
	if err != nil || v == "" {
		return nil, err
	}
	return &v, nil
}

func text(field, s string, limit int, required bool) (string, error) {
	if utf8.RuneCountInString(s) > limit {
		return "", &domain.FieldError{Field: field, Code: domain.CodeTooLong}
	}
	s = strings.TrimSpace(s)
	if required && s == "" {
		return "", &domain.FieldError{Field: field, Code: domain.CodeRequired}
	}
	return s, nil
}
