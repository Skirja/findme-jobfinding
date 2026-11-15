package domain

import (
	"time"

	"github.com/google/uuid"
)

// Content statuses (ERD §10.3).
const (
	ContentDraft     = "draft"
	ContentPublished = "published"
	ContentArchived  = "archived"
)

// ContentAncestorDepth bounds the walk up a content item's parents when a
// new parent is checked for a cycle (ADR-0030 §8).
const ContentAncestorDepth = 100

// ContentTypes are the valid content types.
var ContentTypes = []string{"page", "blog", "faq", "terms", "privacy"}

// ContentStatuses are the valid content statuses.
var ContentStatuses = []string{ContentDraft, ContentPublished, ContentArchived}

// ContentMetadata is the SEO metadata of a content item, plus the blog
// category of ADR-0031 §2 (one of BlogCategories).
type ContentMetadata struct {
	SEOTitle       *string
	SEODescription *string
	OGImage        *string
	Category       *string
}

// Content is a CMS item (FR-720). Body is empty in list rows.
type Content struct {
	ID          uuid.UUID
	Slug        string
	Title       string
	Body        string
	Type        string
	Status      string
	ParentID    *uuid.UUID
	Metadata    ContentMetadata
	AuthorID    uuid.UUID
	PublishedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ContentFilter filters the content table; empty means any.
type ContentFilter struct {
	Type   string
	Status string
	Query  string
}

// ContentInput is the content to create (every field but Status, ParentID
// and Metadata required) or the fields to change (nil means unchanged).
type ContentInput struct {
	Slug     *string
	Title    *string
	Body     *string
	Type     *string
	Status   *string
	Metadata *ContentMetadata
	// ParentSet tells an update to change the parent to ParentID (nil
	// removes it); a create uses ParentID only.
	ParentSet bool
	ParentID  *uuid.UUID
}
