package s3

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// downloadTimeout bounds reading a resume from User's storage (ADR-0020).
const downloadTimeout = 15 * time.Second

// downloads is the client of every resume download, so connections to the
// storage endpoint are reused.
var downloads = &http.Client{Timeout: downloadTimeout}

// Snapshots implements applications.SnapshotFiles over findme-resumes and
// applications.MediaSigner over findme-media (ADR-0012, ADR-0020).
type Snapshots struct {
	Client *s3x.Client
	// HTTP downloads the presigned resume URLs; nil means a shared client
	// with downloadTimeout.
	HTTP *http.Client
}

var (
	_ applications.SnapshotFiles = Snapshots{}
	_ applications.MediaSigner   = Snapshots{}
)

// Download implements applications.SnapshotFiles: a GET of the presigned
// URL User handed over, at most limit bytes.
func (s Snapshots) Download(ctx context.Context, url string, limit int64) ([]byte, error) {
	c := s.HTTP
	if c == nil {
		c = downloads
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	res, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: resume download status %d", domain.ErrUnavailable, res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if int64(len(b)) > limit {
		return nil, domain.ErrInvalidFile
	}
	return b, nil
}

// Put implements applications.SnapshotFiles.
func (s Snapshots) Put(ctx context.Context, key, contentType string, body []byte) error {
	if err := s.Client.Put(ctx, s3x.BucketResumes, key, contentType, body); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	return nil
}

// Delete implements applications.SnapshotFiles.
func (s Snapshots) Delete(ctx context.Context, key string) error {
	return s.Client.Delete(ctx, s3x.BucketResumes, key)
}

// DownloadURL implements applications.SnapshotFiles (5 minutes, TDD §5.5).
func (s Snapshots) DownloadURL(ctx context.Context, key string) (string, time.Time, error) {
	p, err := s.Client.PresignGet(ctx, s3x.BucketResumes, key, 0)
	if err != nil {
		return "", time.Time{}, err
	}
	return p.URL, p.Expires, nil
}

// Stale implements applications.SnapshotFiles.
func (s Snapshots) Stale(ctx context.Context, before time.Time) ([]string, error) {
	return s.Client.List(ctx, s3x.BucketResumes, applications.SnapshotPrefix, before)
}

// AvatarURL implements applications.MediaSigner.
func (s Snapshots) AvatarURL(ctx context.Context, key string) (string, error) {
	p, err := s.Client.PresignGet(ctx, s3x.BucketMedia, key, 0)
	if err != nil {
		return "", err
	}
	return p.URL, nil
}

// LogoURL implements applications.MediaSigner.
func (s Snapshots) LogoURL(ctx context.Context, key string) (string, error) {
	p, err := s.Client.PresignGet(ctx, organization.UploadSpecs[organization.UploadLogo].Bucket, key, 0)
	if err != nil {
		return "", err
	}
	return p.URL, nil
}
