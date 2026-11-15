// Package cms holds the content management use cases of S18 (FR-720,
// ADR-0030 §8): pages, blog articles, FAQs, terms and privacy policy in
// markdown, stored in admin.cms_content.
package cms

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Store is the admin.cms_content table. Deleted rows are invisible: Get,
// Update and Delete answer domain.ErrNotFound for them.
type Store interface {
	// Create stores c (ID, CreatedAt and UpdatedAt are set by the store). A
	// slug of other live content is domain.ErrSlugTaken.
	Create(ctx context.Context, c domain.Content) (domain.Content, error)
	Get(ctx context.Context, id uuid.UUID) (domain.Content, error)
	// List lists live content newest updated_at first, without bodies,
	// with the matching total.
	List(ctx context.Context, f domain.ContentFilter, offset int64, limit int32) ([]domain.Content, int64, error)
	// Update locks the live item, applies fn and stores its result in one
	// transaction; an error of fn is returned and nothing is written.
	Update(ctx context.Context, id uuid.UUID, fn func(cur domain.Content) (domain.Content, error)) (domain.Content, error)
	// Delete soft-deletes a live item. An item that still has live children
	// is domain.ErrInvalidState, checked in the delete's transaction.
	Delete(ctx context.Context, id uuid.UUID) error
	// Exists reports whether id is live content.
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	// InAncestorChain reports whether item is start or one of start's live
	// ancestors, at most domain.ContentAncestorDepth levels up: making start
	// the parent of item would close a cycle.
	InAncestorChain(ctx context.Context, start, item uuid.UUID) (bool, error)
}
