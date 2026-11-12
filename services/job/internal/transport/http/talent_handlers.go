package httptransport

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// Talent pool and candidate invitations (API.md §6.13, FR-361–FR-363,
// S16, ADR-0028).

func talentActor(ctx context.Context) (talent.Actor, error) {
	a, err := actor(ctx)
	if err != nil {
		return talent.Actor{}, err
	}
	return talent.Actor{UserID: a.UserID, Role: a.Role}, nil
}

const msgNoTalentPool = "your plan does not include the talent pool"

// mapTalentErr is mapErr with the plan message for a missing talent pool
// feature (the employer is a member; only the plan refuses).
func mapTalentErr(err error) error {
	if errors.Is(err, domain.ErrForbidden) {
		return httpx.NewError(http.StatusForbidden, httpx.CodeForbidden, msgNoTalentPool)
	}
	return mapErr(err)
}

func talentPage(page *gen.Page, perPage *gen.TalentPerPage) (int32, int32) {
	return int32(orDefault(page, 1)), int32(orDefault(perPage, 20))
}

// SearchTalentPool implements gen.StrictServerInterface.
func (s *Server) SearchTalentPool(ctx context.Context, req gen.SearchTalentPoolRequestObject) (gen.SearchTalentPoolResponseObject, error) {
	a, err := talentActor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	page, perPage := talentPage(p.Page, p.PerPage)
	f := talent.Filter{
		Q: p.Q, SkillID: p.SkillId, BadgeSkillID: p.BadgeSkillId, MinAtsScore: p.MinAtsScore, LocationCity: p.LocationCity,
		Limit: int(perPage), Offset: (int(page) - 1) * int(perPage),
	}
	if p.EmploymentType != nil {
		v := string(*p.EmploymentType)
		f.EmploymentType = &v
	}
	if p.ExperienceLevel != nil {
		v := string(*p.ExperienceLevel)
		f.ExperienceLevel = &v
	}
	res, err := s.talent.Search(ctx, a, f)
	if err != nil {
		return nil, mapTalentErr(err)
	}
	items := make([]gen.TalentCandidate, len(res.Items))
	for i, v := range res.Items {
		skills := make([]gen.TalentSkill, len(v.Profile.Skills))
		for j, sk := range v.Profile.Skills {
			skills[j] = gen.TalentSkill{SkillId: sk.ID, Name: sk.Name, Level: gen.TalentSkillLevel(sk.Level), Verified: sk.Verified}
		}
		items[i] = gen.TalentCandidate{
			UserId: v.UserID, FullName: v.Profile.FullName, AvatarUrl: nval(v.AvatarURL), Headline: nval(v.Profile.Headline),
			LocationCity: nval(v.Profile.City), Skills: skills, AtsScore: nval(v.AtsScore),
			ProfileCompleteness: v.Profile.Completeness,
		}
	}
	return gen.SearchTalentPool200JSONResponse(gen.TalentCandidateListEnvelope{
		Success: true, Data: items,
		Meta: gen.PageMeta{Page: page, PerPage: perPage, Total: res.Total, TotalPages: totalPages(res.Total, perPage)},
	}), nil
}

func sentInvitation(inv talent.Invitation, s *Server) gen.SentInvitation {
	return gen.SentInvitation{
		Id: inv.ID, UserId: inv.UserID, JobId: inv.JobID, Message: nval(inv.Message),
		Status: gen.CandidateInvitationStatus(inv.Effective(s.talent.Now())), CreatedAt: inv.CreatedAt, ExpiresAt: inv.ExpiresAt,
	}
}

// InviteCandidate implements gen.StrictServerInterface.
func (s *Server) InviteCandidate(ctx context.Context, req gen.InviteCandidateRequestObject) (gen.InviteCandidateResponseObject, error) {
	a, err := talentActor(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, httpx.NewError(http.StatusBadRequest, httpx.CodeInvalidRequest, "missing body")
	}
	inv, created, err := s.talent.Invite(ctx, a, req.UserId, talent.InviteRequest{JobID: req.Body.JobId, Message: optional(req.Body.Message)})
	if err != nil {
		return nil, mapTalentErr(err)
	}
	env := gen.SentInvitationEnvelope{Success: true, Data: sentInvitation(inv, s)}
	if created {
		return gen.InviteCandidate201JSONResponse(env), nil
	}
	return gen.InviteCandidate200JSONResponse(env), nil
}

func (s *Server) candidateInvitation(v talent.InvitationView) gen.CandidateInvitation {
	return gen.CandidateInvitation{
		Id: v.ID,
		Job: gen.InvitationJob{
			Id: v.JobID, Slug: v.Job.Slug, Title: v.Job.Title, Status: gen.JobStatus(v.Job.Status),
		},
		Organization: gen.InvitationOrganization{Id: v.OrganizationID, Name: v.Org.Name, Slug: v.Org.Slug, LogoUrl: nval(v.LogoURL)},
		Message:      nval(v.Message),
		Status:       gen.CandidateInvitationStatus(v.Effective(s.talent.Now())),
		Applied:      v.Applied,
		CreatedAt:    v.CreatedAt,
		ExpiresAt:    v.ExpiresAt,
	}
}

// ListMyCandidateInvitations implements gen.StrictServerInterface.
func (s *Server) ListMyCandidateInvitations(ctx context.Context, req gen.ListMyCandidateInvitationsRequestObject) (gen.ListMyCandidateInvitationsResponseObject, error) {
	a, err := talentActor(ctx)
	if err != nil {
		return nil, err
	}
	page, perPage := talentPage(req.Params.Page, req.Params.PerPage)
	res, err := s.talent.MyInvitations(ctx, a, int(perPage), (int(page)-1)*int(perPage))
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.CandidateInvitation, len(res.Items))
	for i, v := range res.Items {
		items[i] = s.candidateInvitation(v)
	}
	return gen.ListMyCandidateInvitations200JSONResponse(gen.CandidateInvitationListEnvelope{
		Success: true, Data: items,
		Meta: gen.PageMeta{Page: page, PerPage: perPage, Total: res.Total, TotalPages: totalPages(res.Total, perPage)},
	}), nil
}

// RespondToCandidateInvitation implements gen.StrictServerInterface.
func (s *Server) RespondToCandidateInvitation(ctx context.Context, req gen.RespondToCandidateInvitationRequestObject) (gen.RespondToCandidateInvitationResponseObject, error) {
	a, err := talentActor(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, httpx.NewError(http.StatusBadRequest, httpx.CodeInvalidRequest, "missing body")
	}
	v, err := s.talent.Respond(ctx, a, uuid.UUID(req.InvitationId), string(req.Body.Status))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.RespondToCandidateInvitation200JSONResponse(gen.CandidateInvitationEnvelope{Success: true, Data: s.candidateInvitation(v)}), nil
}
