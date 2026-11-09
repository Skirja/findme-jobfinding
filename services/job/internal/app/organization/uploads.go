package organization

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Uploads follow ADR-0012, as in the User service: the declared type and
// size are checked, a presigned PUT to a staging key is issued with a
// ticket for the caller, the browser uploads to Garage, and confirm checks
// the stored object (size, magic bytes), moves it to its final key and
// consumes the ticket. A rejected object is deleted. Staging keys live
// under StagingPrefix, which a bucket lifecycle rule expires.

// StagingPrefix is the key prefix of uploads not confirmed yet; garage-init
// expires objects under it after one day.
const StagingPrefix = "job/upload/"

// UploadRequest declares a file the browser is about to upload.
type UploadRequest struct {
	ContentType   string
	ContentLength int64
	FileName      string
}

// UploadTicket is what the browser needs to upload.
type UploadTicket struct {
	ObjectKey string
	Presigned
}

// PresignUpload issues a presigned PUT for a logo or a photo (FR-222,
// FR-223); managers only. A full gallery is ErrLimitReached up front.
func (s *Service) PresignUpload(ctx context.Context, a Actor, kind UploadKind, r UploadRequest) (UploadTicket, error) {
	err := s.within(ctx, a, managers, false, func(_ context.Context, sc *scope) error {
		if kind == UploadPhoto && len(sc.org.Photos) >= s.cfg.MaxPhotos {
			return domain.ErrLimitReached
		}
		return nil
	})
	if err != nil {
		return UploadTicket{}, err
	}
	key := s3x.Key("job", "upload/"+string(kind))
	p, err := s.d.Objects.PresignPut(ctx, kind, key, r.ContentType, r.ContentLength)
	if err != nil {
		return UploadTicket{}, err
	}
	if err := s.d.Tickets.Put(ctx, Ticket{Key: key, UserID: a.UserID, Kind: kind}, s.cfg.UploadTTL); err != nil {
		return UploadTicket{}, err
	}
	return UploadTicket{ObjectKey: key, Presigned: p}, nil
}

// takeUpload confirms the caller's upload at the staging key, moves it to a
// final key and consumes the ticket. A failed check consumes the ticket and
// deletes the object; a transient storage error keeps both, so the client
// can confirm again.
func (s *Service) takeUpload(ctx context.Context, a Actor, kind UploadKind, key string) (string, error) {
	t, err := s.d.Tickets.Peek(ctx, a.UserID, key)
	if err != nil {
		return "", err
	}
	if t.Kind != kind {
		return "", domain.ErrUploadNotFound
	}
	err = s.d.Objects.Confirm(ctx, kind, key)
	if errors.Is(err, domain.ErrInvalidFile) {
		if _, terr := s.d.Tickets.Take(ctx, a.UserID, key); terr != nil && !errors.Is(terr, domain.ErrUploadNotFound) {
			s.d.Logger.WarnContext(ctx, "consume upload ticket failed", "kind", kind, "error", terr)
		}
		s.deleteObject(ctx, kind, key)
		return "", err
	}
	if err != nil {
		return "", err
	}
	final := s3x.Key("job", string(kind))
	if err := s.d.Objects.Promote(ctx, kind, key, final); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// A concurrent confirm already moved the object.
			return "", domain.ErrUploadNotFound
		}
		return "", err
	}
	if _, err := s.d.Tickets.Take(ctx, a.UserID, key); err != nil {
		s.deleteObject(ctx, kind, final)
		return "", err
	}
	return final, nil
}

// confirm checks the caller's role, takes the upload and runs apply on the
// locked organization; when the update fails the new object is deleted.
func (s *Service) confirm(ctx context.Context, a Actor, kind UploadKind, key string, apply func(o *domain.Organization, final string) error) (View, error) {
	// Fail fast on role and membership before touching storage.
	if err := s.within(ctx, a, managers, false, func(context.Context, *scope) error { return nil }); err != nil {
		return View{}, err
	}
	final, err := s.takeUpload(ctx, a, kind, key)
	if err != nil {
		return View{}, err
	}
	v, err := s.mutate(ctx, a, managers, func(_ context.Context, sc *scope) error { return apply(sc.org, final) })
	if err != nil {
		s.deleteObject(ctx, kind, final)
		return View{}, err
	}
	return v, nil
}

// ConfirmLogo sets an uploaded image as the logo (FR-222); the previous
// logo object is deleted.
func (s *Service) ConfirmLogo(ctx context.Context, a Actor, key string) (View, error) {
	var old *string
	v, err := s.confirm(ctx, a, UploadLogo, key, func(o *domain.Organization, final string) error {
		old = o.LogoKey
		o.LogoKey = &final
		return nil
	})
	if err == nil && old != nil {
		s.deleteObject(ctx, UploadLogo, *old)
	}
	return v, err
}

// ConfirmPhoto appends an uploaded image to the gallery (FR-223); the cap
// is checked again under the organization lock.
func (s *Service) ConfirmPhoto(ctx context.Context, a Actor, key string) (View, error) {
	return s.confirm(ctx, a, UploadPhoto, key, func(o *domain.Organization, final string) error {
		if len(o.Photos) >= s.cfg.MaxPhotos {
			return domain.ErrLimitReached
		}
		o.Photos = append(o.Photos, domain.Photo{ID: newID(), Key: final})
		return nil
	})
}

// DeletePhoto removes a photo from the gallery and deletes its object
// (managers only). A photo of another organization is ErrNotFound.
func (s *Service) DeletePhoto(ctx context.Context, a Actor, id uuid.UUID) error {
	var key string
	_, err := s.mutate(ctx, a, managers, func(_ context.Context, sc *scope) error {
		i := slices.IndexFunc(sc.org.Photos, func(p domain.Photo) bool { return p.ID == id })
		if i < 0 {
			return domain.ErrNotFound
		}
		key = sc.org.Photos[i].Key
		sc.org.Photos = slices.Delete(slices.Clone(sc.org.Photos), i, i+1)
		return nil
	})
	if err != nil {
		return err
	}
	s.deleteObject(ctx, UploadPhoto, key)
	return nil
}
