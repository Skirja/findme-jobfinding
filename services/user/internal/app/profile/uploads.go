package profile

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Uploads follow ADR-0012: the service checks the declared type and size,
// issues a presigned PUT and records a ticket for the caller; the browser
// uploads to Garage; confirm takes the ticket (single use, owner only),
// checks the stored object (size, magic bytes) and saves the metadata. A
// rejected object is deleted.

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

// uploadRoles: avatars for every profile owner, files for seekers.
var uploadRoles = map[UploadKind][]domain.Role{
	UploadAvatar: profileOwners,
	UploadResume: seekerOnly,
	UploadVideo:  seekerOnly,
}

// PresignUpload issues a presigned PUT for kind (FR-202, FR-208, FR-211).
func (s *Service) PresignUpload(ctx context.Context, a Actor, kind UploadKind, r UploadRequest) (UploadTicket, error) {
	if err := allow(a, uploadRoles[kind]); err != nil {
		return UploadTicket{}, err
	}
	// The profile must exist before files can be attached to it.
	if err := s.read(ctx, a, uploadRoles[kind], func(context.Context, Tx, domain.Profile) error { return nil }); err != nil {
		return UploadTicket{}, err
	}
	key := s3x.Key("user", string(kind))
	p, err := s.d.Objects.PresignPut(ctx, kind, key, r.ContentType, r.ContentLength)
	if err != nil {
		return UploadTicket{}, err
	}
	t := Ticket{Key: key, UserID: a.UserID, Kind: kind, FileName: cleanFileName(r.FileName)}
	if err := s.d.Tickets.Put(ctx, t, s.cfg.UploadTTL); err != nil {
		return UploadTicket{}, err
	}
	return UploadTicket{ObjectKey: key, Presigned: p}, nil
}

// cleanFileName keeps the base name only, for display.
func cleanFileName(name string) string {
	name = strings.TrimSpace(name)
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	if len(name) > 255 {
		name = name[:255]
	}
	if name == "" {
		name = "file"
	}
	return name
}

// takeUpload consumes the caller's ticket for key and confirms the stored
// object. On a failed check the object is deleted. Tickets are looked up
// per user, so another user's attempt cannot consume the caller's ticket.
func (s *Service) takeUpload(ctx context.Context, a Actor, kind UploadKind, key string) (Ticket, Object, error) {
	t, err := s.d.Tickets.Take(ctx, a.UserID, key)
	if err != nil {
		return Ticket{}, Object{}, err
	}
	if t.Kind != kind {
		// A ticket for another kind of file is consumed and refused.
		return Ticket{}, Object{}, domain.ErrUploadNotFound
	}
	obj, err := s.d.Objects.Confirm(ctx, kind, key)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidFile) {
			s.deleteObject(ctx, kind, key)
		}
		return Ticket{}, Object{}, err
	}
	return t, obj, nil
}

// deleteObject removes an object; a failure is logged, not returned, since
// the row that matters is already gone or never existed.
func (s *Service) deleteObject(ctx context.Context, kind UploadKind, key string) {
	if err := s.d.Objects.Delete(ctx, kind, key); err != nil {
		s.d.Logger.WarnContext(ctx, "delete object failed", "kind", kind, "error", err)
	}
}

// AvatarResult is the new avatar and the updated completeness.
type AvatarResult struct {
	URL          string
	Completeness int
}

// ConfirmAvatar sets an uploaded image as the caller's avatar (FR-202);
// the previous avatar object is deleted.
func (s *Service) ConfirmAvatar(ctx context.Context, a Actor, key string) (AvatarResult, error) {
	if err := allow(a, profileOwners); err != nil {
		return AvatarResult{}, err
	}
	if _, _, err := s.takeUpload(ctx, a, UploadAvatar, key); err != nil {
		return AvatarResult{}, err
	}
	var (
		old  *string
		prof *domain.Profile
	)
	err := s.mutate(ctx, a, profileOwners, func(ctx context.Context, tx Tx, p *domain.Profile) error {
		old = p.AvatarKey
		p.AvatarKey = &key
		prof = p
		return tx.SetAvatar(ctx, p.ID, &key, s.now())
	})
	if err != nil {
		s.deleteObject(ctx, UploadAvatar, key)
		return AvatarResult{}, err
	}
	if old != nil && *old != key {
		s.deleteObject(ctx, UploadAvatar, *old)
	}
	u, err := s.d.Objects.PresignGet(ctx, UploadAvatar, key)
	if err != nil {
		return AvatarResult{}, err
	}
	return AvatarResult{URL: u.URL, Completeness: prof.Completeness}, nil
}

// VideoView is a video CV with its presigned URL.
type VideoView struct {
	domain.VideoCv
	URL string
}

// ListVideoCvs lists the caller's video CVs (FR-211).
func (s *Service) ListVideoCvs(ctx context.Context, a Actor) ([]VideoView, error) {
	var list []domain.VideoCv
	err := s.read(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p domain.Profile) error {
		var err error
		list, err = tx.ListVideoCvs(ctx, p.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make([]VideoView, len(list))
	for i, v := range list {
		if out[i], err = s.videoView(ctx, v); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Service) videoView(ctx context.Context, v domain.VideoCv) (VideoView, error) {
	u, err := s.d.Objects.PresignGet(ctx, UploadVideo, v.ObjectKey)
	if err != nil {
		return VideoView{}, err
	}
	return VideoView{VideoCv: v, URL: u.URL}, nil
}

// ConfirmVideoCv stores an uploaded video CV of at most 60 seconds (FR-211).
// The duration is the one the browser read from the media element.
func (s *Service) ConfirmVideoCv(ctx context.Context, a Actor, key string, durationSeconds int) (VideoView, error) {
	if err := allow(a, seekerOnly); err != nil {
		return VideoView{}, err
	}
	if !domain.ValidVideoDuration(durationSeconds) {
		return VideoView{}, domain.Invalid("duration_seconds", domain.CodeOutOfRange)
	}
	_, obj, err := s.takeUpload(ctx, a, UploadVideo, key)
	if err != nil {
		return VideoView{}, err
	}
	var v domain.VideoCv
	err = s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile) error {
		c, err := tx.Counts(ctx, p.ID)
		if err != nil {
			return err
		}
		if err := checkCap(c.VideoCvs, s.cfg.MaxVideoCvs); err != nil {
			return err
		}
		v = domain.VideoCv{ID: newID(), ProfileID: p.ID, ObjectKey: key, DurationSeconds: durationSeconds, FileType: obj.Ext, UploadedAt: s.now()}
		return tx.InsertVideoCv(ctx, v)
	})
	if err != nil {
		s.deleteObject(ctx, UploadVideo, key)
		return VideoView{}, err
	}
	return s.videoView(ctx, v)
}

// DeleteVideoCv soft-deletes one of the caller's video CVs; the row and
// object are kept for the retention period of ERD §15.3.
func (s *Service) DeleteVideoCv(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile) error {
		return deleted(tx.SoftDeleteVideoCv(ctx, p.ID, id, s.now()))
	})
}

// sizeKB rounds a byte size up to whole kilobytes.
func sizeKB(n int64) int { return int((n + 1023) / 1024) }
