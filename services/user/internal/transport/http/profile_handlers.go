package httptransport

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/internal/transport/http/gen"
)

// GetMyProfile implements GET /users/profile.
func (s *Server) GetMyProfile(ctx context.Context, _ gen.GetMyProfileRequestObject) (gen.GetMyProfileResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.GetMine(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetMyProfile200JSONResponse{Success: true, Data: toProfile(v)}, nil
}

// UpdateMyProfile implements PATCH /users/profile.
func (s *Server) UpdateMyProfile(ctx context.Context, req gen.UpdateMyProfileRequestObject) (gen.UpdateMyProfileResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	v, err := s.svc.UpdateMine(ctx, a, func(f *domain.ProfileFields) {
		if b.FullName != nil {
			f.FullName = *b.FullName
		}
		patchStr(&f.Phone, b.Phone)
		patchStr(&f.Bio, b.Bio)
		patchStr(&f.LocationCity, b.LocationCity)
		patchStr(&f.LocationProvince, b.LocationProvince)
		patchStr(&f.Headline, b.Headline)
		if b.Language != nil {
			f.Language = string(*b.Language)
		}
		if b.SocialLinks != nil {
			f.SocialLinks = fromSocialLinks(*b.SocialLinks)
		}
		if b.Preferences != nil {
			f.Preferences = fromPreferences(*b.Preferences)
		}
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateMyProfile200JSONResponse{Success: true, Data: toProfile(v)}, nil
}

func (s *Server) presign(ctx context.Context, kind profile.UploadKind, b gen.UploadRequest) (gen.UploadTicketEnvelope, error) {
	a, err := actor(ctx)
	if err != nil {
		return gen.UploadTicketEnvelope{}, err
	}
	t, err := s.svc.PresignUpload(ctx, a, kind, profile.UploadRequest{ContentType: b.ContentType, ContentLength: b.ContentLength, FileName: b.FileName})
	if err != nil {
		return gen.UploadTicketEnvelope{}, mapErr(err)
	}
	return toTicket(t), nil
}

// CreateAvatarUpload implements POST /users/profile/avatar/uploads.
func (s *Server) CreateAvatarUpload(ctx context.Context, req gen.CreateAvatarUploadRequestObject) (gen.CreateAvatarUploadResponseObject, error) {
	t, err := s.presign(ctx, profile.UploadAvatar, *req.Body)
	if err != nil {
		return nil, err
	}
	return gen.CreateAvatarUpload201JSONResponse(t), nil
}

// ConfirmAvatar implements POST /users/profile/avatar.
func (s *Server) ConfirmAvatar(ctx context.Context, req gen.ConfirmAvatarRequestObject) (gen.ConfirmAvatarResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	res, err := s.svc.ConfirmAvatar(ctx, a, req.Body.ObjectKey)
	if err != nil {
		return nil, mapErr(err)
	}
	out := gen.ConfirmAvatar200JSONResponse{Success: true}
	out.Data.AvatarUrl, out.Data.ProfileCompleteness = res.URL, domain.Int32(res.Completeness)
	return out, nil
}

// GetSeekerProfile implements GET /users/{user_id}.
func (s *Server) GetSeekerProfile(ctx context.Context, req gen.GetSeekerProfileRequestObject) (gen.GetSeekerProfileResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.PublicProfile(ctx, a, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	out := gen.GetSeekerProfile200JSONResponse{Success: true}
	out.Data = gen.PublicProfile{
		UserId: v.UserID, FullName: v.FullName, Headline: nstr(v.Headline), Bio: nstr(v.Bio), LocationCity: nstr(v.LocationCity),
		AvatarUrl: nstr(v.AvatarURL), Educations: mapSlice(v.Educations, toEducation), Experiences: mapSlice(v.Experiences, toExperience),
		Portfolios: mapSlice(v.Portfolios, toPortfolio), SkillBadges: mapSlice(v.SkillBadges, toSkillBadge),
		VerifiedCampuses: toVerifiedCampuses(v.VerifiedCampuses),
	}
	out.Data.Skills = make([]struct {
		Level    gen.SkillLevel `json:"level"`
		Name     string         `json:"name"`
		Verified bool           `json:"verified"`
	}, len(v.Skills))
	for i, sk := range v.Skills {
		out.Data.Skills[i].Level, out.Data.Skills[i].Name, out.Data.Skills[i].Verified = gen.SkillLevel(sk.Level), sk.Name, sk.Verified
	}
	return out, nil
}

func toSkillBadge(b profile.SkillBadge) gen.PublicSkillBadge {
	out := gen.PublicSkillBadge{AssessmentId: b.AssessmentID, IssuedAt: b.IssuedAt, Score: domain.Int32(b.Score)}
	out.Skill.Id, out.Skill.Name, out.Skill.Category = b.SkillID, b.Name, b.Category
	return out
}
