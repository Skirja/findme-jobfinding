package cms_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/cms"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation/moderationtest"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

var now = time.Date(2026, 11, 14, 9, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

type fixture struct {
	svc   *cms.Service
	store *moderationtest.Content
	admin domain.Actor
	clock time.Time
}

func newFixture() *fixture {
	f := &fixture{store: moderationtest.NewContent(), admin: domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleAdmin}, clock: now}
	f.svc = cms.New(f.store, func() time.Time { return f.clock })
	return f
}

func page(slug string) domain.ContentInput {
	return domain.ContentInput{Slug: ptr(slug), Title: ptr("About FINDME"), Body: ptr("FINDME is a job portal."), Type: ptr("page")}
}

func wantField(t *testing.T, err error, field, code string) {
	t.Helper()
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != field || fe.Code != code {
		t.Fatalf("err = %v, want field error %s/%s", err, field, code)
	}
}

// TestTC_ADMIN_720_CreateDraftAndPublished: the default status is draft
// without published_at; created as published sets published_at; author is
// the admin; the title is trimmed.
func TestTC_ADMIN_720_CreateDraftAndPublished(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	in := page("about-us")
	in.Title = ptr("  About FINDME  ")
	d, err := f.svc.Create(ctx, f.admin, in)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != domain.ContentDraft || d.PublishedAt != nil || d.AuthorID != f.admin.UserID || d.Title != "About FINDME" {
		t.Fatalf("draft = %+v", d)
	}
	in = page("terms")
	in.Type, in.Status = ptr("terms"), ptr(domain.ContentPublished)
	p, err := f.svc.Create(ctx, f.admin, in)
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != domain.ContentPublished || p.PublishedAt == nil || !p.PublishedAt.Equal(now) {
		t.Fatalf("published = %+v", p)
	}
}

// TestTC_ADMIN_720_SlugUnique: a slug of live content is 409 SLUG_TAKEN on
// create and update; after a soft delete the slug is free again.
func TestTC_ADMIN_720_SlugUnique(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	a, err := f.svc.Create(ctx, f.admin, page("about-us"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Create(ctx, f.admin, page("about-us")); !errors.Is(err, domain.ErrSlugTaken) {
		t.Fatalf("duplicate create: %v, want ErrSlugTaken", err)
	}
	b, err := f.svc.Create(ctx, f.admin, page("contact"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Update(ctx, f.admin, b.ID, domain.ContentInput{Slug: ptr("about-us")}); !errors.Is(err, domain.ErrSlugTaken) {
		t.Fatalf("update to a taken slug: %v, want ErrSlugTaken", err)
	}
	// Keeping its own slug is not a conflict.
	if _, err := f.svc.Update(ctx, f.admin, a.ID, domain.ContentInput{Slug: ptr("about-us"), Title: ptr("About")}); err != nil {
		t.Fatalf("own slug: %v", err)
	}
	if err := f.svc.Delete(ctx, f.admin, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Create(ctx, f.admin, page("about-us")); err != nil {
		t.Fatalf("slug after soft delete: %v, want free", err)
	}
}

// TestTC_ADMIN_720_FieldRules covers the ADR-0030 §8 field rules.
func TestTC_ADMIN_720_FieldRules(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	cases := []struct {
		edit        func(*domain.ContentInput)
		field, code string
	}{
		{func(c *domain.ContentInput) { c.Slug = ptr("About Us") }, "slug", domain.CodeInvalid},
		{func(c *domain.ContentInput) { c.Slug = ptr("-about") }, "slug", domain.CodeInvalid},
		{func(c *domain.ContentInput) { c.Slug = ptr(strings.Repeat("a", 256)) }, "slug", domain.CodeTooLong},
		{func(c *domain.ContentInput) { c.Title = ptr("   ") }, "title", domain.CodeRequired},
		{func(c *domain.ContentInput) { c.Title = ptr(strings.Repeat("t", 256)) }, "title", domain.CodeTooLong},
		{func(c *domain.ContentInput) { c.Body = ptr(" \n ") }, "body", domain.CodeRequired},
		{func(c *domain.ContentInput) { c.Body = ptr(strings.Repeat("b", 100_001)) }, "body", domain.CodeTooLong},
		{func(c *domain.ContentInput) { c.Type = ptr("news") }, "type", domain.CodeInvalid},
		{func(c *domain.ContentInput) { c.Status = ptr("hidden") }, "status", domain.CodeInvalid},
		{func(c *domain.ContentInput) {
			c.Metadata = &domain.ContentMetadata{SEOTitle: ptr(strings.Repeat("s", 256))}
		},
			"metadata.seo_title", domain.CodeTooLong},
		{func(c *domain.ContentInput) {
			c.Metadata = &domain.ContentMetadata{SEODescription: ptr(strings.Repeat("s", 501))}
		}, "metadata.seo_description", domain.CodeTooLong},
		{func(c *domain.ContentInput) {
			c.Metadata = &domain.ContentMetadata{OGImage: ptr("http://cdn.example.com/a.png")}
		},
			"metadata.og_image", domain.CodeInvalid},
		{func(c *domain.ContentInput) {
			c.Metadata = &domain.ContentMetadata{OGImage: ptr("https://cdn.example.com/" + strings.Repeat("a", 480))}
		}, "metadata.og_image", domain.CodeTooLong},
	}
	for _, c := range cases {
		in := page("valid-slug")
		c.edit(&in)
		_, err := f.svc.Create(ctx, f.admin, in)
		wantField(t, err, c.field, c.code)
	}
	if len(f.store.Items) != 0 {
		t.Fatal("invalid content was stored")
	}
	_, err := f.svc.Create(ctx, f.admin, domain.ContentInput{Title: ptr("x"), Body: ptr("x"), Type: ptr("page")})
	wantField(t, err, "slug", domain.CodeRequired)
	// Boundaries are accepted.
	in := page(strings.Repeat("a", 255))
	in.Title, in.Body = ptr(strings.Repeat("t", 255)), ptr(strings.Repeat("b", 100_000))
	in.Metadata = &domain.ContentMetadata{OGImage: ptr("https://cdn.example.com/og.png")}
	if _, err := f.svc.Create(ctx, f.admin, in); err != nil {
		t.Fatalf("boundaries: %v", err)
	}
}

// TestTC_ADMIN_720_ParentRules: the parent must be live content and not
// the item itself; parent_id null removes it.
func TestTC_ADMIN_720_ParentRules(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	parent, err := f.svc.Create(ctx, f.admin, page("help"))
	if err != nil {
		t.Fatal(err)
	}
	in := page("help-apply")
	in.ParentID = &parent.ID
	child, err := f.svc.Create(ctx, f.admin, in)
	if err != nil || child.ParentID == nil || *child.ParentID != parent.ID {
		t.Fatalf("child = %+v %v", child, err)
	}
	in = page("orphan")
	in.ParentID = ptr(uuid.Must(uuid.NewV7()))
	_, err = f.svc.Create(ctx, f.admin, in)
	wantField(t, err, "parent_id", domain.CodeInvalid)
	_, err = f.svc.Update(ctx, f.admin, child.ID, domain.ContentInput{ParentSet: true, ParentID: &child.ID})
	wantField(t, err, "parent_id", domain.CodeInvalid)
	got, err := f.svc.Update(ctx, f.admin, child.ID, domain.ContentInput{ParentSet: true})
	if err != nil || got.ParentID != nil {
		t.Fatalf("remove parent = %+v %v", got.ParentID, err)
	}
	// An update without parent_id keeps the parent.
	if _, err := f.svc.Update(ctx, f.admin, child.ID, domain.ContentInput{ParentSet: true, ParentID: &parent.ID}); err != nil {
		t.Fatal(err)
	}
	got, err = f.svc.Update(ctx, f.admin, child.ID, domain.ContentInput{Title: ptr("Applying")})
	if err != nil || got.ParentID == nil || *got.ParentID != parent.ID || got.Title != "Applying" {
		t.Fatalf("partial update = %+v %v", got, err)
	}
	// A parent with a live child cannot be deleted (TC-ADMIN-720 delete rule).
	if err := f.svc.Delete(ctx, f.admin, parent.ID); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("delete parent with a child = %v, want ErrInvalidState", err)
	}
	if err := f.svc.Delete(ctx, f.admin, child.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Delete(ctx, f.admin, parent.ID); err != nil {
		t.Fatal(err)
	}
	in = page("help-later")
	in.ParentID = &parent.ID
	_, err = f.svc.Create(ctx, f.admin, in)
	wantField(t, err, "parent_id", domain.CodeInvalid)
}

// TestTC_ADMIN_720_ParentCycle: a parent whose live ancestor chain contains
// the item itself is 422 parent_id invalid; nothing is written.
func TestTC_ADMIN_720_ParentCycle(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	mk := func(slug string, parent *uuid.UUID) domain.Content {
		t.Helper()
		in := page(slug)
		in.ParentID = parent
		c, err := f.svc.Create(ctx, f.admin, in)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	// root <- mid <- leaf
	root := mk("root", nil)
	mid := mk("mid", &root.ID)
	leaf := mk("leaf", &mid.ID)
	for name, parent := range map[string]uuid.UUID{"child as parent": mid.ID, "grandchild as parent": leaf.ID} {
		_, err := f.svc.Update(ctx, f.admin, root.ID, domain.ContentInput{ParentSet: true, ParentID: &parent})
		wantField(t, err, "parent_id", domain.CodeInvalid)
		if got, _ := f.store.Get(ctx, root.ID); got.ParentID != nil {
			t.Fatalf("%s: root parent written = %v", name, got.ParentID)
		}
	}
	_, err := f.svc.Update(ctx, f.admin, mid.ID, domain.ContentInput{ParentSet: true, ParentID: &leaf.ID})
	wantField(t, err, "parent_id", domain.CodeInvalid)
	// Moving an item under a node outside its own subtree is allowed.
	other := mk("other", nil)
	got, err := f.svc.Update(ctx, f.admin, mid.ID, domain.ContentInput{ParentSet: true, ParentID: &other.ID})
	if err != nil || got.ParentID == nil || *got.ParentID != other.ID {
		t.Fatalf("move mid = %+v %v", got.ParentID, err)
	}
	if _, err := f.svc.Update(ctx, f.admin, leaf.ID, domain.ContentInput{ParentSet: true, ParentID: &root.ID}); err != nil {
		t.Fatalf("move leaf under root = %v", err)
	}
}

// TestTC_ADMIN_720_DeleteWithChildren: an item with live children is 409
// INVALID_STATE; deleted children do not block it.
func TestTC_ADMIN_720_DeleteWithChildren(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	parent, err := f.svc.Create(ctx, f.admin, page("faq"))
	if err != nil {
		t.Fatal(err)
	}
	var kids []domain.Content
	for _, slug := range []string{"faq-apply", "faq-pay"} {
		in := page(slug)
		in.ParentID = &parent.ID
		c, err := f.svc.Create(ctx, f.admin, in)
		if err != nil {
			t.Fatal(err)
		}
		kids = append(kids, c)
	}
	for _, k := range kids {
		if err := f.svc.Delete(ctx, f.admin, parent.ID); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("delete with live children = %v, want ErrInvalidState", err)
		}
		if _, err := f.store.Get(ctx, parent.ID); err != nil {
			t.Fatalf("refused delete removed the parent: %v", err)
		}
		if err := f.svc.Delete(ctx, f.admin, k.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.svc.Delete(ctx, f.admin, parent.ID); err != nil {
		t.Fatalf("delete after the children = %v", err)
	}
}

// TestTC_ADMIN_720_PublishedAt: published_at is set the first time the
// item becomes published (update or publish) and kept afterwards; publish
// of a published item is 409.
func TestTC_ADMIN_720_PublishedAt(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	c, err := f.svc.Create(ctx, f.admin, page("blog-1"))
	if err != nil {
		t.Fatal(err)
	}
	f.clock = now.Add(time.Hour)
	p, err := f.svc.Publish(ctx, f.admin, c.ID)
	if err != nil || p.Status != domain.ContentPublished || p.PublishedAt == nil || !p.PublishedAt.Equal(f.clock) {
		t.Fatalf("publish = %+v %v", p, err)
	}
	first := *p.PublishedAt
	if _, err := f.svc.Publish(ctx, f.admin, c.ID); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("publish twice: %v, want ErrInvalidState", err)
	}
	f.clock = now.Add(2 * time.Hour)
	a, err := f.svc.Update(ctx, f.admin, c.ID, domain.ContentInput{Status: ptr(domain.ContentArchived)})
	if err != nil || a.Status != domain.ContentArchived || a.PublishedAt == nil || !a.PublishedAt.Equal(first) {
		t.Fatalf("archive = %+v %v", a, err)
	}
	f.clock = now.Add(3 * time.Hour)
	again, err := f.svc.Publish(ctx, f.admin, c.ID)
	if err != nil || !again.PublishedAt.Equal(first) {
		t.Fatalf("republish = %+v %v, want the first published_at kept", again, err)
	}
	// Update to published sets it the first time too.
	d, err := f.svc.Create(ctx, f.admin, page("blog-2"))
	if err != nil {
		t.Fatal(err)
	}
	u, err := f.svc.Update(ctx, f.admin, d.ID, domain.ContentInput{Status: ptr(domain.ContentPublished)})
	if err != nil || u.PublishedAt == nil || !u.PublishedAt.Equal(f.clock) {
		t.Fatalf("update to published = %+v %v", u, err)
	}
}

// TestTC_ADMIN_720_NotFound: unknown or deleted content is 404 for get,
// update, delete and publish.
func TestTC_ADMIN_720_NotFound(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	c, err := f.svc.Create(ctx, f.admin, page("gone"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Delete(ctx, f.admin, c.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []uuid.UUID{c.ID, uuid.Must(uuid.NewV7())} {
		if _, err := f.svc.Get(ctx, f.admin, id); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("get: %v", err)
		}
		if _, err := f.svc.Update(ctx, f.admin, id, domain.ContentInput{Title: ptr("x")}); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("update: %v", err)
		}
		if err := f.svc.Delete(ctx, f.admin, id); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("delete: %v", err)
		}
		if _, err := f.svc.Publish(ctx, f.admin, id); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("publish: %v", err)
		}
	}
}

// TestTC_ADMIN_720_ListFilters: type, status and q go to the store; q is
// at most 100 characters.
func TestTC_ADMIN_720_ListFilters(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	if _, err := f.svc.Create(ctx, f.admin, page("about-us")); err != nil {
		t.Fatal(err)
	}
	res, err := f.svc.List(ctx, f.admin, domain.ContentFilter{Type: "page", Status: "draft", Query: "  about "}, domain.PageRequest{})
	if err != nil || len(res.Items) != 1 || res.Items[0].Body != "" || f.store.Listed.Query != "about" {
		t.Fatalf("list = %+v %v, filter %+v", res, err, f.store.Listed)
	}
	_, err = f.svc.List(ctx, f.admin, domain.ContentFilter{Query: strings.Repeat("q", 101)}, domain.PageRequest{})
	wantField(t, err, "q", domain.CodeTooLong)
}

// TestTC_ADMIN_720_RoleNotAllowed: CMS is admin only.
func TestTC_ADMIN_720_RoleNotAllowed(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	c, err := f.svc.Create(ctx, f.admin, page("x"))
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"seeker", "employer", "campus", ""} {
		a := domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: role}
		calls := []func() error{
			func() error { _, err := f.svc.List(ctx, a, domain.ContentFilter{}, domain.PageRequest{}); return err },
			func() error { _, err := f.svc.Get(ctx, a, c.ID); return err },
			func() error { _, err := f.svc.Create(ctx, a, page("y")); return err },
			func() error { _, err := f.svc.Update(ctx, a, c.ID, domain.ContentInput{}); return err },
			func() error { return f.svc.Delete(ctx, a, c.ID) },
			func() error { _, err := f.svc.Publish(ctx, a, c.ID); return err },
		}
		for i, call := range calls {
			if err := call(); !errors.Is(err, domain.ErrRoleNotAllowed) {
				t.Errorf("%q call %d: err = %v", role, i, err)
			}
		}
	}
	if len(f.store.Items) != 1 {
		t.Fatal("refused calls changed the store")
	}
}
