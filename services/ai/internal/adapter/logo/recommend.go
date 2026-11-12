// Package logo presigns organization logos of recommended jobs from the
// findme-media bucket (ADR-0012, ADR-0025 §7).
package logo

import (
	"context"
	"time"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
)

// MediaBucket holds organization logos.
const MediaBucket = "findme-media"

// ttl is how long a logo URL stays valid.
const ttl = time.Hour

// Presigner implements recommend.Logos.
type Presigner struct{ Client *s3x.Client }

var _ recommend.Logos = Presigner{}

// URL implements recommend.Logos.
func (p Presigner) URL(ctx context.Context, key string) (string, error) {
	s, err := p.Client.PresignGet(ctx, MediaBucket, key, ttl)
	if err != nil {
		return "", err
	}
	return s.URL, nil
}
