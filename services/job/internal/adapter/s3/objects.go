// Package s3 implements organization.ObjectStore over Garage with
// go-kit/s3x (ADR-0012).
package s3

import (
	"context"
	"errors"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Objects implements organization.ObjectStore.
type Objects struct{ Client *s3x.Client }

func mapErr(err error) error {
	switch {
	case errors.Is(err, s3x.ErrInvalidFile):
		return domain.ErrInvalidFile
	case errors.Is(err, s3x.ErrNotFound):
		return domain.ErrNotFound
	}
	return err
}

func presigned(p s3x.Presigned) organization.Presigned {
	return organization.Presigned{URL: p.URL, Method: p.Method, Headers: p.Headers, Expires: p.Expires}
}

// PresignPut implements organization.ObjectStore.
func (o Objects) PresignPut(ctx context.Context, kind organization.UploadKind, key, contentType string, length int64) (organization.Presigned, error) {
	spec := organization.UploadSpecs[kind]
	p, err := o.Client.PresignPut(ctx, s3x.PutRequest{
		Bucket: spec.Bucket, Key: key, ContentType: contentType, ContentLength: length, MaxBytes: spec.MaxBytes, Allowed: spec.Kinds,
	})
	if err != nil {
		return organization.Presigned{}, mapErr(err)
	}
	return presigned(p), nil
}

// Confirm implements organization.ObjectStore: size, type and magic bytes.
func (o Objects) Confirm(ctx context.Context, kind organization.UploadKind, key string) error {
	spec := organization.UploadSpecs[kind]
	_, err := o.Client.Confirm(ctx, spec.Bucket, key, spec.MaxBytes, spec.Kinds)
	return mapErr(err)
}

// Promote implements organization.ObjectStore: server-side copy to the
// final key, then delete of the staging object (a leftover is expired by
// the bucket lifecycle rule).
func (o Objects) Promote(ctx context.Context, kind organization.UploadKind, staging, final string) error {
	bucket := organization.UploadSpecs[kind].Bucket
	if err := o.Client.Copy(ctx, bucket, staging, final); err != nil {
		return mapErr(err)
	}
	_ = o.Client.Delete(ctx, bucket, staging)
	return nil
}

// PresignGet implements organization.ObjectStore (5 minutes, TDD §5.5).
func (o Objects) PresignGet(ctx context.Context, kind organization.UploadKind, key string) (organization.Presigned, error) {
	p, err := o.Client.PresignGet(ctx, organization.UploadSpecs[kind].Bucket, key, 0)
	if err != nil {
		return organization.Presigned{}, err
	}
	return presigned(p), nil
}

// Delete implements organization.ObjectStore.
func (o Objects) Delete(ctx context.Context, kind organization.UploadKind, key string) error {
	return o.Client.Delete(ctx, organization.UploadSpecs[kind].Bucket, key)
}
