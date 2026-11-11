// Package s3 implements chat.Objects over Garage with go-kit/s3x
// (ADR-0012, ADR-0023 §9): attachments in findme-chat, avatars and logos
// read from findme-media.
package s3

import (
	"context"
	"errors"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// Buckets.
const (
	ChatBucket  = "findme-chat"
	MediaBucket = "findme-media"
)

// MaxAttachmentBytes is the attachment size limit (5 MB).
const MaxAttachmentBytes = 5 << 20

// AttachmentKinds are the allowed attachment types.
var AttachmentKinds = []s3x.Kind{s3x.KindJPEG, s3x.KindPNG, s3x.KindWEBP, s3x.KindPDF, s3x.KindDOCX}

// Objects implements chat.Objects.
type Objects struct{ Client *s3x.Client }

var _ chat.Objects = Objects{}

func mapErr(err error) error {
	if errors.Is(err, s3x.ErrInvalidFile) {
		return domain.ErrInvalidFile
	}
	return err
}

// PresignAttachmentPut implements chat.Objects.
func (o Objects) PresignAttachmentPut(ctx context.Context, key, contentType string, length int64) (chat.Presigned, error) {
	p, err := o.Client.PresignPut(ctx, s3x.PutRequest{
		Bucket: ChatBucket, Key: key, ContentType: contentType, ContentLength: length,
		MaxBytes: MaxAttachmentBytes, Allowed: AttachmentKinds,
	})
	if err != nil {
		return chat.Presigned{}, mapErr(err)
	}
	return chat.Presigned{URL: p.URL, Method: p.Method, Headers: p.Headers, Expires: p.Expires}, nil
}

// ConfirmAttachment implements chat.Objects.
func (o Objects) ConfirmAttachment(ctx context.Context, key string) (chat.StoredObject, error) {
	obj, err := o.Client.Confirm(ctx, ChatBucket, key, MaxAttachmentBytes, AttachmentKinds)
	if err != nil {
		return chat.StoredObject{}, mapErr(err)
	}
	return chat.StoredObject{Size: obj.Size, ContentType: s3x.MIME(obj.Kind)}, nil
}

// MoveAttachment implements chat.Objects (copy, then delete the source).
func (o Objects) MoveAttachment(ctx context.Context, src, dst string) error {
	if err := o.Client.Copy(ctx, ChatBucket, src, dst); err != nil {
		return err
	}
	return o.Client.Delete(ctx, ChatBucket, src)
}

// DeleteAttachment implements chat.Objects.
func (o Objects) DeleteAttachment(ctx context.Context, key string) error {
	return o.Client.Delete(ctx, ChatBucket, key)
}

// AttachmentURL implements chat.Objects (5-minute presigned GET).
func (o Objects) AttachmentURL(ctx context.Context, key string) (string, error) {
	p, err := o.Client.PresignGet(ctx, ChatBucket, key, 0)
	return p.URL, err
}

// MediaURL implements chat.Objects (5-minute presigned GET).
func (o Objects) MediaURL(ctx context.Context, key string) (string, error) {
	p, err := o.Client.PresignGet(ctx, MediaBucket, key, 0)
	return p.URL, err
}
