package cms_test

import (
	"context"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// TestTC_BLOG_1003_CategoryInMetadata: metadata.category of the fixed list
// round-trips through create, update and get; an unknown value is
// metadata.category/invalid; leaving it out of new metadata clears it.
func TestTC_BLOG_1003_CategoryInMetadata(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	in := page("cv-tips")
	in.Type = ptr("blog")
	in.Metadata = &domain.ContentMetadata{Category: ptr("cv_resume"), SEODescription: ptr("Tips CV")}
	c, err := f.svc.Create(ctx, f.admin, in)
	if err != nil {
		t.Fatal(err)
	}
	if c.Metadata.Category == nil || *c.Metadata.Category != "cv_resume" {
		t.Fatalf("created metadata = %+v", c.Metadata)
	}
	got, err := f.svc.Get(ctx, f.admin, c.ID)
	if err != nil || got.Metadata.Category == nil || *got.Metadata.Category != "cv_resume" {
		t.Fatalf("get = %+v %v", got.Metadata, err)
	}
	u, err := f.svc.Update(ctx, f.admin, c.ID, domain.ContentInput{Metadata: &domain.ContentMetadata{Category: ptr("interview")}})
	if err != nil || u.Metadata.Category == nil || *u.Metadata.Category != "interview" {
		t.Fatalf("update = %+v %v", u.Metadata, err)
	}
	_, err = f.svc.Update(ctx, f.admin, c.ID, domain.ContentInput{Metadata: &domain.ContentMetadata{Category: ptr("recipes")}})
	wantField(t, err, "metadata.category", domain.CodeInvalid)
	in = page("bad")
	in.Metadata = &domain.ContentMetadata{Category: ptr("")}
	_, err = f.svc.Create(ctx, f.admin, in)
	wantField(t, err, "metadata.category", domain.CodeInvalid)
	u, err = f.svc.Update(ctx, f.admin, c.ID, domain.ContentInput{Metadata: &domain.ContentMetadata{SEOTitle: ptr("T")}})
	if err != nil || u.Metadata.Category != nil {
		t.Fatalf("metadata without category = %+v %v", u.Metadata, err)
	}
	for _, cat := range domain.BlogCategories {
		if _, err := f.svc.Update(ctx, f.admin, c.ID, domain.ContentInput{Metadata: &domain.ContentMetadata{Category: ptr(cat)}}); err != nil {
			t.Fatalf("%s: %v", cat, err)
		}
	}
}
