// Package grpctransport is the gRPC transport of User: ProfileService, the
// profile and resume reads Job and AI make (API.md §13.2, TDD §4.2).
package grpctransport

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Allowlist maps each implemented RPC to its allowed callers (TDD §4.2).
// AI names the skills of recommended jobs with GetSkills (S13, ADR-0025
// §9) and records passed assessments with MarkUserSkillVerified (S14,
// ADR-0026 §7). Admin labels a report's user target with
// GetUserSummaries (U6, H-11).
var Allowlist = grpcx.Allowlist{
	userv1.ProfileService_GetUserProfile_FullMethodName:            {"job", "ai"},
	userv1.ProfileService_GetApplicationResume_FullMethodName:      {"job"},
	userv1.ProfileService_GetResumeForAnalysis_FullMethodName:      {"ai"},
	userv1.ProfileService_GetSkills_FullMethodName:                 {"job", "ai"},
	userv1.ProfileService_GetUserSummaries_FullMethodName:          {"chat", "admin"},
	userv1.ProfileService_CheckCampusAudienceAccess_FullMethodName: {"job", "ai"},
	userv1.ProfileService_ListCampusStudentIDs_FullMethodName:      {"job"},
	userv1.ProfileService_MarkUserSkillVerified_FullMethodName:     {"ai"},
}

// Server implements userv1.ProfileServiceServer.
type Server struct {
	userv1.UnimplementedProfileServiceServer
	svc *profile.Service
}

// NewServer builds the ProfileService server.
func NewServer(svc *profile.Service) *Server { return &Server{svc: svc} }

func parseID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	}
	return id, nil
}

func dateString(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.DateOnly)
}

// GetUserProfile returns a seeker profile; another role or an unknown user
// is NotFound.
func (s *Server) GetUserProfile(ctx context.Context, req *userv1.GetUserProfileRequest) (*userv1.GetUserProfileResponse, error) {
	id, err := parseID(req.GetUserId())
	if err != nil {
		return nil, err
	}
	p, err := s.svc.ProfileForService(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, grpcx.ToStatus(grpcx.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	out := &userv1.GetUserProfileResponse{}
	out.SetUserId(p.UserID.String())
	out.SetFullName(p.FullName)
	out.SetHeadline(deref(p.Headline))
	out.SetLocationCity(deref(p.LocationCity))
	out.SetLocationProvince(deref(p.LocationProvince))
	out.SetAvatarObjectKey(deref(p.AvatarKey))
	out.SetProfileCompleteness(domain.Int32(p.Completeness))
	out.SetLanguage(p.Language)
	out.SetProfileVersion(p.ProfileVersion)
	skills := make([]*userv1.UserSkill, len(p.Skills))
	for i, sk := range p.Skills {
		m := &userv1.UserSkill{}
		m.SetSkillId(sk.SkillID.String())
		m.SetName(sk.Name)
		m.SetCategory(sk.Category)
		m.SetLevel(sk.Level)
		m.SetVerified(sk.Verified)
		skills[i] = m
	}
	out.SetSkills(skills)
	edus := make([]*userv1.Education, len(p.Educations))
	for i, e := range p.Educations {
		m := &userv1.Education{}
		m.SetId(e.ID.String())
		m.SetInstitution(e.Institution)
		m.SetDegree(e.Degree)
		m.SetFieldOfStudy(deref(e.FieldOfStudy))
		m.SetGpa(deref(e.GPA))
		m.SetStartDate(dateString(&e.StartDate))
		m.SetEndDate(dateString(e.EndDate))
		m.SetIsCurrent(e.IsCurrent)
		edus[i] = m
	}
	out.SetEducations(edus)
	exps := make([]*userv1.Experience, len(p.Experiences))
	for i, e := range p.Experiences {
		m := &userv1.Experience{}
		m.SetId(e.ID.String())
		m.SetCompanyName(e.CompanyName)
		m.SetPosition(e.Position)
		m.SetEmploymentType(e.EmploymentType)
		m.SetStartDate(dateString(&e.StartDate))
		m.SetEndDate(dateString(e.EndDate))
		m.SetIsCurrent(e.IsCurrent)
		exps[i] = m
	}
	out.SetExperiences(exps)
	prefs := &userv1.Preferences{}
	prefs.SetEmploymentType(p.Preferences.EmploymentType)
	prefs.SetExperienceLevel(p.Preferences.ExperienceLevel)
	prefs.SetIndustries(p.Preferences.Industries)
	if p.Preferences.SalaryMin != nil {
		prefs.SetSalaryMin(*p.Preferences.SalaryMin)
	}
	if p.Preferences.SalaryMax != nil {
		prefs.SetSalaryMax(*p.Preferences.SalaryMax)
	}
	if p.Preferences.Remote != nil {
		prefs.SetRemote(*p.Preferences.Remote)
	}
	out.SetPreferences(prefs)
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// resumeFile is the owner-checked resume read shared by Job and AI. A
// resume that is not the user's, or does not exist, is PermissionDenied so
// its existence is not revealed (API.md §13.2). Asking for the primary
// resume of a user who has none is FailedPrecondition.
func (s *Server) resumeFile(ctx context.Context, userID, resumeID string, usePrimary bool) (*userv1.ResumeFile, error) {
	uid, err := parseID(userID)
	if err != nil {
		return nil, err
	}
	rid := uuid.Nil
	if !usePrimary {
		if rid, err = parseID(resumeID); err != nil {
			return nil, err
		}
	}
	f, err := s.svc.ResumeForService(ctx, uid, rid, usePrimary)
	if errors.Is(err, domain.ErrNoPrimaryResume) {
		// The caller may tell the user to upload a resume first (FR-332).
		return nil, status.Error(codes.FailedPrecondition, "user has no resume")
	}
	if errors.Is(err, domain.ErrNotFound) {
		return nil, grpcx.ToStatus(grpcx.ErrPermissionDenied)
	}
	if err != nil {
		return nil, err
	}
	m := &userv1.ResumeFile{}
	m.SetResumeId(f.ID.String())
	m.SetFileName(f.FileName)
	m.SetContentType(f.ContentType)
	m.SetFileSizeKb(domain.Int32(f.FileSizeKB))
	m.SetChecksumSha256(f.SHA256)
	m.SetDownloadUrl(f.DownloadURL)
	m.SetDownloadUrlExpiresAt(timestamppb.New(f.Expires))
	m.SetParseStatus(f.ParseStatus)
	return m, nil
}

// GetApplicationResume implements the apply snapshot read (FR-341).
func (s *Server) GetApplicationResume(ctx context.Context, req *userv1.GetApplicationResumeRequest) (*userv1.GetApplicationResumeResponse, error) {
	f, err := s.resumeFile(ctx, req.GetUserId(), req.GetResumeId(), req.GetUsePrimary())
	if err != nil {
		return nil, err
	}
	out := &userv1.GetApplicationResumeResponse{}
	out.SetResume(f)
	return out, nil
}

// GetResumeForAnalysis implements the AI resume read (FR-611).
func (s *Server) GetResumeForAnalysis(ctx context.Context, req *userv1.GetResumeForAnalysisRequest) (*userv1.GetResumeForAnalysisResponse, error) {
	f, err := s.resumeFile(ctx, req.GetUserId(), req.GetResumeId(), false)
	if err != nil {
		return nil, err
	}
	out := &userv1.GetResumeForAnalysisResponse{}
	out.SetResume(f)
	return out, nil
}

// GetSkills resolves at most 100 master skills by id (FR-301; caller: Job);
// unknown ids are omitted.
func (s *Server) GetSkills(ctx context.Context, req *userv1.GetSkillsRequest) (*userv1.GetSkillsResponse, error) {
	raw := req.GetSkillIds()
	if len(raw) > profile.MaxSkillLookup {
		return nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	}
	ids := make([]uuid.UUID, len(raw))
	for i, r := range raw {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	list, err := s.svc.SkillsByIDs(ctx, ids)
	if err != nil {
		return nil, grpcx.ToStatus(err)
	}
	out := make([]*userv1.Skill, len(list))
	for i, sk := range list {
		m := &userv1.Skill{}
		m.SetSkillId(sk.ID.String())
		m.SetName(sk.Name)
		m.SetCategory(sk.Category)
		out[i] = m
	}
	res := &userv1.GetSkillsResponse{}
	res.SetSkills(out)
	return res, nil
}

// GetUserSummaries returns the display data and role of at most 100 users
// (FR-402, FR-403; caller: Chat; S11). Users without a live profile are
// omitted.
func (s *Server) GetUserSummaries(ctx context.Context, req *userv1.GetUserSummariesRequest) (*userv1.GetUserSummariesResponse, error) {
	raw := req.GetUserIds()
	if len(raw) > profile.MaxUserSummaries {
		return nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	}
	ids := make([]uuid.UUID, len(raw))
	for i, r := range raw {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	list, err := s.svc.UserSummaries(ctx, ids)
	if err != nil {
		return nil, grpcx.ToStatus(err)
	}
	out := make([]*userv1.UserSummary, len(list))
	for i, u := range list {
		m := &userv1.UserSummary{}
		m.SetUserId(u.UserID.String())
		m.SetFullName(u.FullName)
		m.SetAvatarObjectKey(u.AvatarKey)
		m.SetRole(u.Role)
		out[i] = m
	}
	res := &userv1.GetUserSummariesResponse{}
	res.SetUsers(out)
	return res, nil
}
