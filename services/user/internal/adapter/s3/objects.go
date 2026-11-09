// Package s3 implements profile.ObjectStore over Garage with go-kit/s3x
// (ADR-0012).
package s3

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Objects implements profile.ObjectStore.
type Objects struct{ Client *s3x.Client }

// extOf is the stored file type of each sniffed kind.
var extOf = map[s3x.Kind]string{
	s3x.KindPDF: domain.FilePDF, s3x.KindDOCX: domain.FileDOCX,
	s3x.KindPNG: "png", s3x.KindJPEG: "jpg", s3x.KindWEBP: "webp",
	s3x.KindMP4: "mp4", s3x.KindWEBM: "webm",
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, s3x.ErrInvalidFile):
		return domain.ErrInvalidFile
	case errors.Is(err, s3x.ErrNotFound):
		return domain.ErrNotFound
	}
	return err
}

func presigned(p s3x.Presigned) profile.Presigned {
	return profile.Presigned{URL: p.URL, Method: p.Method, Headers: p.Headers, Expires: p.Expires}
}

// PresignPut implements profile.ObjectStore.
func (o Objects) PresignPut(ctx context.Context, kind profile.UploadKind, key, contentType string, length int64) (profile.Presigned, error) {
	spec := profile.UploadSpecs[kind]
	p, err := o.Client.PresignPut(ctx, s3x.PutRequest{
		Bucket: spec.Bucket, Key: key, ContentType: contentType, ContentLength: length, MaxBytes: spec.MaxBytes, Allowed: spec.Kinds,
	})
	if err != nil {
		return profile.Presigned{}, mapErr(err)
	}
	return presigned(p), nil
}

// Confirm implements profile.ObjectStore. A resume is read whole to compute
// its SHA-256 for the apply snapshot (FR-341); other kinds carry no
// checksum. A missing or rejected object is ErrInvalidFile; any other
// error is a transient storage failure and is returned as is.
func (o Objects) Confirm(ctx context.Context, kind profile.UploadKind, key string) (profile.Object, error) {
	spec := profile.UploadSpecs[kind]
	obj, err := o.Client.Confirm(ctx, spec.Bucket, key, spec.MaxBytes, spec.Kinds)
	if err != nil {
		return profile.Object{}, mapErr(err)
	}
	out := profile.Object{Size: obj.Size, Ext: extOf[obj.Kind]}
	if kind == profile.UploadResume {
		b, err := o.Client.Get(ctx, spec.Bucket, key, spec.MaxBytes)
		if errors.Is(err, s3x.ErrNotFound) {
			return profile.Object{}, domain.ErrInvalidFile
		}
		if err != nil {
			return profile.Object{}, mapErr(err)
		}
		sum := sha256.Sum256(b)
		out.SHA256 = hex.EncodeToString(sum[:])
	}
	return out, nil
}

// Get implements profile.ObjectStore.
func (o Objects) Get(ctx context.Context, kind profile.UploadKind, key string) ([]byte, error) {
	spec := profile.UploadSpecs[kind]
	b, err := o.Client.Get(ctx, spec.Bucket, key, spec.MaxBytes)
	return b, mapErr(err)
}

// Promote implements profile.ObjectStore: server-side copy to the final
// key, then delete of the staging object (a leftover staging object is
// expired by the bucket lifecycle rule).
func (o Objects) Promote(ctx context.Context, kind profile.UploadKind, staging, final string) error {
	bucket := profile.UploadSpecs[kind].Bucket
	if err := o.Client.Copy(ctx, bucket, staging, final); err != nil {
		return mapErr(err)
	}
	// The object is already at its final key; a staging copy left behind by
	// a failed delete is expired by the lifecycle rule.
	_ = o.Client.Delete(ctx, bucket, staging)
	return nil
}

// PresignGetInternal implements profile.ObjectStore (5 minutes, for other
// services).
func (o Objects) PresignGetInternal(ctx context.Context, kind profile.UploadKind, key string) (profile.Presigned, error) {
	p, err := o.Client.PresignGetInternal(ctx, profile.UploadSpecs[kind].Bucket, key, 0)
	if err != nil {
		return profile.Presigned{}, err
	}
	return presigned(p), nil
}

// PresignGet implements profile.ObjectStore (5 minutes, TDD §5.5).
func (o Objects) PresignGet(ctx context.Context, kind profile.UploadKind, key string) (profile.Presigned, error) {
	p, err := o.Client.PresignGet(ctx, profile.UploadSpecs[kind].Bucket, key, 0)
	if err != nil {
		return profile.Presigned{}, err
	}
	return presigned(p), nil
}

// Delete implements profile.ObjectStore.
func (o Objects) Delete(ctx context.Context, kind profile.UploadKind, key string) error {
	return o.Client.Delete(ctx, profile.UploadSpecs[kind].Bucket, key)
}
