package httptransport

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/internal/transport/http/gen"
)

// SearchSkills implements GET /users/skills.
func (s *Server) SearchSkills(ctx context.Context, req gen.SearchSkillsRequestObject) (gen.SearchSkillsResponseObject, error) {
	if _, err := actor(ctx); err != nil {
		return nil, err
	}
	q := profile.SkillQuery{Page: 1, PerPage: 20}
	p := req.Params
	if p.Q != nil {
		q.Q = *p.Q
	}
	if p.Category != nil {
		q.Category = string(*p.Category)
	}
	if p.Page != nil {
		q.Page = int(*p.Page)
	}
	if p.PerPage != nil {
		q.PerPage = int(*p.PerPage)
	}
	list, total, err := s.svc.SearchSkills(ctx, q)
	if err != nil {
		return nil, mapErr(err)
	}
	pages := (total + int64(q.PerPage) - 1) / int64(q.PerPage)
	out := gen.SearchSkills200JSONResponse{Success: true, Data: mapSlice(list, func(v profile.SkillView) gen.Skill {
		return gen.Skill{Id: v.ID, Name: v.Name, Category: gen.SkillCategory(v.Category), IconUrl: nstr(v.IconURL)}
	})}
	out.Meta = gen.PageMeta{Page: domain.Int32(q.Page), PerPage: domain.Int32(q.PerPage), Total: total, TotalPages: domain.Int32(int(pages))}
	return out, nil
}

// ListUserSkills implements GET /users/profile/skills.
func (s *Server) ListUserSkills(ctx context.Context, _ gen.ListUserSkillsRequestObject) (gen.ListUserSkillsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.svc.ListUserSkills(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ListUserSkills200JSONResponse{Success: true, Data: mapSlice(list, toUserSkill)}, nil
}

// AddUserSkill implements POST /users/profile/skills.
func (s *Server) AddUserSkill(ctx context.Context, req gen.AddUserSkillRequestObject) (gen.AddUserSkillResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	us, err := s.svc.AddUserSkill(ctx, a, req.Body.SkillId, string(req.Body.Level))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AddUserSkill201JSONResponse{Success: true, Data: toUserSkill(us)}, nil
}

// UpdateUserSkill implements PATCH /users/profile/skills/{id}.
func (s *Server) UpdateUserSkill(ctx context.Context, req gen.UpdateUserSkillRequestObject) (gen.UpdateUserSkillResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	us, err := s.svc.UpdateUserSkill(ctx, a, req.Id, string(req.Body.Level))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateUserSkill200JSONResponse{Success: true, Data: toUserSkill(us)}, nil
}

// DeleteUserSkill implements DELETE /users/profile/skills/{id}.
func (s *Server) DeleteUserSkill(ctx context.Context, req gen.DeleteUserSkillRequestObject) (gen.DeleteUserSkillResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.DeleteUserSkill(ctx, a, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteUserSkill200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// CreateResumeUpload implements POST /users/profile/resumes/uploads.
func (s *Server) CreateResumeUpload(ctx context.Context, req gen.CreateResumeUploadRequestObject) (gen.CreateResumeUploadResponseObject, error) {
	t, err := s.presign(ctx, profile.UploadResume, *req.Body)
	if err != nil {
		return nil, err
	}
	return gen.CreateResumeUpload201JSONResponse(t), nil
}

// ListResumes implements GET /users/profile/resumes.
func (s *Server) ListResumes(ctx context.Context, _ gen.ListResumesRequestObject) (gen.ListResumesResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.svc.ListResumes(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ListResumes200JSONResponse{Success: true, Data: mapSlice(list, toResume)}, nil
}

// ConfirmResume implements POST /users/profile/resumes.
func (s *Server) ConfirmResume(ctx context.Context, req gen.ConfirmResumeRequestObject) (gen.ConfirmResumeResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	primary := req.Body.IsPrimary != nil && *req.Body.IsPrimary
	r, err := s.svc.ConfirmResume(ctx, a, req.Body.ObjectKey, "", primary)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ConfirmResume201JSONResponse{Success: true, Data: toResume(r)}, nil
}

// DeleteResume implements DELETE /users/profile/resumes/{id}.
func (s *Server) DeleteResume(ctx context.Context, req gen.DeleteResumeRequestObject) (gen.DeleteResumeResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.DeleteResume(ctx, a, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteResume200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// SetPrimaryResume implements PATCH /users/profile/resumes/{id}/primary.
func (s *Server) SetPrimaryResume(ctx context.Context, req gen.SetPrimaryResumeRequestObject) (gen.SetPrimaryResumeResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	r, err := s.svc.SetPrimaryResume(ctx, a, req.Id)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.SetPrimaryResume200JSONResponse{Success: true, Data: toResume(r)}, nil
}

// RetryResumeParse implements POST /users/profile/resumes/{id}/parse.
func (s *Server) RetryResumeParse(ctx context.Context, req gen.RetryResumeParseRequestObject) (gen.RetryResumeParseResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	r, err := s.svc.RetryParse(ctx, a, req.Id)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.RetryResumeParse202JSONResponse{Success: true, Data: toResume(r)}, nil
}

// CreateVideoCvUpload implements POST /users/profile/video-cvs/uploads.
func (s *Server) CreateVideoCvUpload(ctx context.Context, req gen.CreateVideoCvUploadRequestObject) (gen.CreateVideoCvUploadResponseObject, error) {
	t, err := s.presign(ctx, profile.UploadVideo, *req.Body)
	if err != nil {
		return nil, err
	}
	return gen.CreateVideoCvUpload201JSONResponse(t), nil
}

// ListVideoCvs implements GET /users/profile/video-cvs.
func (s *Server) ListVideoCvs(ctx context.Context, _ gen.ListVideoCvsRequestObject) (gen.ListVideoCvsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.svc.ListVideoCvs(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ListVideoCvs200JSONResponse{Success: true, Data: mapSlice(list, toVideo)}, nil
}

// ConfirmVideoCv implements POST /users/profile/video-cvs.
func (s *Server) ConfirmVideoCv(ctx context.Context, req gen.ConfirmVideoCvRequestObject) (gen.ConfirmVideoCvResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.ConfirmVideoCv(ctx, a, req.Body.ObjectKey, int(req.Body.DurationSeconds))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ConfirmVideoCv201JSONResponse{Success: true, Data: toVideo(v)}, nil
}

// DeleteVideoCv implements DELETE /users/profile/video-cvs/{id}.
func (s *Server) DeleteVideoCv(ctx context.Context, req gen.DeleteVideoCvRequestObject) (gen.DeleteVideoCvResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.DeleteVideoCv(ctx, a, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteVideoCv200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}
