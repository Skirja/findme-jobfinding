package s3

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
)

// SearchLogos implements jobs.LogoSigner: the 5-minute download URL of an
// organization logo shown on search results and job details (TDD §5.5).
type SearchLogos struct {
	Objects Objects
}

// LogoURL implements jobs.LogoSigner.
func (l SearchLogos) LogoURL(ctx context.Context, key string) (string, error) {
	p, err := l.Objects.PresignGet(ctx, organization.UploadLogo, key)
	if err != nil {
		return "", err
	}
	return p.URL, nil
}
