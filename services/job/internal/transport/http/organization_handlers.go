package httptransport

import (
	"context"

	"github.com/oapi-codegen/nullable"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// Organization endpoints (API.md §6.1, FR-221–FR-228).

func toCulture(c *domain.Culture) nullable.Nullable[gen.NullableCulture] {
	if c == nil {
		return nullable.NewNullNullable[gen.NullableCulture]()
	}
	return nullable.NewNullableWithValue(gen.NullableCulture{Values: nonNil(c.Values), Description: nval(c.Description)})
}

func toAcademic(m *domain.AcademicMetadata) nullable.Nullable[gen.NullableAcademicMetadata] {
	if m == nil {
		return nullable.NewNullNullable[gen.NullableAcademicMetadata]()
	}
	return nullable.NewNullableWithValue(gen.NullableAcademicMetadata{
		Accreditation: nval(m.Accreditation), Faculties: nonNil(m.Faculties),
		StudyPrograms: nonNil(m.StudyPrograms), StudentCount: nval(m.StudentCount),
	})
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func toPhotos(p []organization.PhotoView) []gen.Photo {
	out := make([]gen.Photo, len(p))
	for i, ph := range p {
		out[i] = gen.Photo{Id: ph.ID, Url: ph.URL}
	}
	return out
}

func toOrganization(v organization.View) gen.Organization {
	o := v.Org
	return gen.Organization{
		Id: o.ID, Type: gen.OrganizationType(o.Type), Name: o.Name, Slug: o.Slug, LogoUrl: nval(v.LogoURL),
		Description: nval(o.Description), Industry: nval(o.Industry), Website: nval(o.Website),
		LocationCity: nval(o.City), LocationProvince: nval(o.Province), EmployeeCount: nval(o.EmployeeCount),
		Photos: toPhotos(v.Photos), Benefits: nonNil(o.Benefits),
		VerificationStatus: gen.VerificationStatus(o.VerificationStatus), VerificationNote: nval(o.VerificationNote),
		VerifiedAt: ntime(o.VerifiedAt), MyRole: gen.MemberRole(v.MyRole), CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt,
		Culture: toCulture(o.Culture), AcademicMetadata: toAcademic(o.Academic),
	}
}

func envelope(v organization.View) gen.OrganizationEnvelope {
	return gen.OrganizationEnvelope{Success: true, Data: toOrganization(v)}
}

// GetMyOrganization implements gen.StrictServerInterface.
func (s *Server) GetMyOrganization(ctx context.Context, _ gen.GetMyOrganizationRequestObject) (gen.GetMyOrganizationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.org.Mine(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetMyOrganization200JSONResponse(envelope(v)), nil
}

// CreateOrganization implements gen.StrictServerInterface.
func (s *Server) CreateOrganization(ctx context.Context, req gen.CreateOrganizationRequestObject) (gen.CreateOrganizationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	v, err := s.org.Create(ctx, a, organization.CreateInput{
		Type: domain.OrgType(b.Type), Name: b.Name, Description: optional(b.Description), Industry: optional(b.Industry),
		Website: optional(b.Website), City: optional(b.LocationCity), Province: optional(b.LocationProvince),
		EmployeeCount: optional(b.EmployeeCount),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreateOrganization201JSONResponse(envelope(v)), nil
}

// UpdateMyOrganization implements gen.StrictServerInterface.
func (s *Server) UpdateMyOrganization(ctx context.Context, req gen.UpdateMyOrganizationRequestObject) (gen.UpdateMyOrganizationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	v, err := s.org.Update(ctx, a, organization.UpdateInput{
		Name: b.Name, Description: opt(b.Description), Industry: opt(b.Industry), Website: opt(b.Website),
		City: opt(b.LocationCity), Province: opt(b.LocationProvince), EmployeeCount: opt(b.EmployeeCount),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateMyOrganization200JSONResponse(envelope(v)), nil
}

// UpdateOrganizationCulture implements gen.StrictServerInterface.
func (s *Server) UpdateOrganizationCulture(ctx context.Context, req gen.UpdateOrganizationCultureRequestObject) (gen.UpdateOrganizationCultureResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	var culture *domain.Culture
	if c := req.Body.Culture; c != nil {
		culture = &domain.Culture{Values: c.Values, Description: optional(c.Description)}
	}
	v, err := s.org.UpdateCulture(ctx, a, culture, req.Body.Benefits)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateOrganizationCulture200JSONResponse(envelope(v)), nil
}

// UpdateOrganizationAcademic implements gen.StrictServerInterface.
func (s *Server) UpdateOrganizationAcademic(ctx context.Context, req gen.UpdateOrganizationAcademicRequestObject) (gen.UpdateOrganizationAcademicResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	v, err := s.org.UpdateAcademic(ctx, a, domain.AcademicMetadata{
		Accreditation: optional(b.Accreditation), Faculties: b.Faculties, StudyPrograms: b.StudyPrograms, StudentCount: optional(b.StudentCount),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateOrganizationAcademic200JSONResponse(envelope(v)), nil
}

// RequestOrganizationVerification implements gen.StrictServerInterface.
func (s *Server) RequestOrganizationVerification(ctx context.Context, _ gen.RequestOrganizationVerificationRequestObject) (gen.RequestOrganizationVerificationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.org.RequestVerification(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.RequestOrganizationVerification200JSONResponse(envelope(v)), nil
}

func (s *Server) presign(ctx context.Context, kind organization.UploadKind, b *gen.UploadRequest) (gen.UploadTicketEnvelope, error) {
	a, err := actor(ctx)
	if err != nil {
		return gen.UploadTicketEnvelope{}, err
	}
	t, err := s.org.PresignUpload(ctx, a, kind, organization.UploadRequest{ContentType: b.ContentType, ContentLength: b.ContentLength, FileName: b.FileName})
	if err != nil {
		return gen.UploadTicketEnvelope{}, mapErr(err)
	}
	return gen.UploadTicketEnvelope{Success: true, Data: gen.UploadTicket{
		ObjectKey: t.ObjectKey, Url: t.URL, Method: gen.UploadTicketMethod(t.Method), Headers: t.Headers, ExpiresAt: t.Expires,
	}}, nil
}

// CreateOrganizationLogoUpload implements gen.StrictServerInterface.
func (s *Server) CreateOrganizationLogoUpload(ctx context.Context, req gen.CreateOrganizationLogoUploadRequestObject) (gen.CreateOrganizationLogoUploadResponseObject, error) {
	e, err := s.presign(ctx, organization.UploadLogo, req.Body)
	if err != nil {
		return nil, err
	}
	return gen.CreateOrganizationLogoUpload201JSONResponse(e), nil
}

// CreateOrganizationPhotoUpload implements gen.StrictServerInterface.
func (s *Server) CreateOrganizationPhotoUpload(ctx context.Context, req gen.CreateOrganizationPhotoUploadRequestObject) (gen.CreateOrganizationPhotoUploadResponseObject, error) {
	e, err := s.presign(ctx, organization.UploadPhoto, req.Body)
	if err != nil {
		return nil, err
	}
	return gen.CreateOrganizationPhotoUpload201JSONResponse(e), nil
}

// ConfirmOrganizationLogo implements gen.StrictServerInterface.
func (s *Server) ConfirmOrganizationLogo(ctx context.Context, req gen.ConfirmOrganizationLogoRequestObject) (gen.ConfirmOrganizationLogoResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.org.ConfirmLogo(ctx, a, req.Body.ObjectKey)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ConfirmOrganizationLogo200JSONResponse(envelope(v)), nil
}

// ConfirmOrganizationPhoto implements gen.StrictServerInterface.
func (s *Server) ConfirmOrganizationPhoto(ctx context.Context, req gen.ConfirmOrganizationPhotoRequestObject) (gen.ConfirmOrganizationPhotoResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.org.ConfirmPhoto(ctx, a, req.Body.ObjectKey)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ConfirmOrganizationPhoto201JSONResponse(envelope(v)), nil
}

// DeleteOrganizationPhoto implements gen.StrictServerInterface.
func (s *Server) DeleteOrganizationPhoto(ctx context.Context, req gen.DeleteOrganizationPhotoRequestObject) (gen.DeleteOrganizationPhotoResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.org.DeletePhoto(ctx, a, req.PhotoId); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteOrganizationPhoto200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// ListOrganizationMembers implements gen.StrictServerInterface.
func (s *Server) ListOrganizationMembers(ctx context.Context, _ gen.ListOrganizationMembersRequestObject) (gen.ListOrganizationMembersResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.org.Members(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]gen.Member, len(list))
	for i, m := range list {
		out[i] = gen.Member{Id: m.ID, UserId: m.UserID, Role: gen.MemberRole(m.Role), Email: nval(m.Email), JoinedAt: ntime(m.JoinedAt)}
	}
	return gen.ListOrganizationMembers200JSONResponse{Success: true, Data: out}, nil
}

func toInvitation(i domain.Invitation) gen.Invitation {
	return gen.Invitation{Id: i.ID, Email: i.Email, Role: gen.InviteRole(i.Role), ExpiresAt: i.ExpiresAt, CreatedAt: i.CreatedAt}
}

// InviteOrganizationMember implements gen.StrictServerInterface.
func (s *Server) InviteOrganizationMember(ctx context.Context, req gen.InviteOrganizationMemberRequestObject) (gen.InviteOrganizationMemberResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	inv, err := s.org.Invite(ctx, a, organization.InviteInput{
		Email: string(req.Body.Email), Role: domain.MemberRole(req.Body.Role), Locale: localeFrom(ctx),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.InviteOrganizationMember201JSONResponse{Success: true, Data: toInvitation(inv)}, nil
}

// ListOrganizationInvitations implements gen.StrictServerInterface.
func (s *Server) ListOrganizationInvitations(ctx context.Context, _ gen.ListOrganizationInvitationsRequestObject) (gen.ListOrganizationInvitationsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.org.Invitations(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]gen.Invitation, len(list))
	for i, inv := range list {
		out[i] = toInvitation(inv)
	}
	return gen.ListOrganizationInvitations200JSONResponse{Success: true, Data: out}, nil
}

// RevokeOrganizationInvitation implements gen.StrictServerInterface.
func (s *Server) RevokeOrganizationInvitation(ctx context.Context, req gen.RevokeOrganizationInvitationRequestObject) (gen.RevokeOrganizationInvitationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.org.RevokeInvitation(ctx, a, req.InvitationId); err != nil {
		return nil, mapErr(err)
	}
	return gen.RevokeOrganizationInvitation200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// RemoveOrganizationMember implements gen.StrictServerInterface.
func (s *Server) RemoveOrganizationMember(ctx context.Context, req gen.RemoveOrganizationMemberRequestObject) (gen.RemoveOrganizationMemberResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.org.RemoveMember(ctx, a, req.MemberId); err != nil {
		return nil, mapErr(err)
	}
	return gen.RemoveOrganizationMember200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// AcceptOrganizationInvitation implements gen.StrictServerInterface.
func (s *Server) AcceptOrganizationInvitation(ctx context.Context, req gen.AcceptOrganizationInvitationRequestObject) (gen.AcceptOrganizationInvitationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.org.AcceptInvitation(ctx, a, req.Body.Token)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AcceptOrganizationInvitation200JSONResponse(envelope(v)), nil
}

// GetPublicOrganization implements gen.StrictServerInterface.
func (s *Server) GetPublicOrganization(ctx context.Context, req gen.GetPublicOrganizationRequestObject) (gen.GetPublicOrganizationResponseObject, error) {
	p, err := s.org.Public(ctx, req.Slug)
	if err != nil {
		return nil, mapErr(err)
	}
	o := p.Org
	jobs := make([]gen.PublicJobSummary, len(p.ActiveJobs))
	for i, j := range p.ActiveJobs {
		jobs[i] = gen.PublicJobSummary{Id: j.ID, Slug: j.Slug, Title: j.Title}
	}
	return gen.GetPublicOrganization200JSONResponse{Success: true, Data: gen.PublicOrganization{
		Id: o.ID, Type: gen.OrganizationType(o.Type), Name: o.Name, Slug: o.Slug, LogoUrl: nval(p.LogoURL),
		Description: nval(o.Description), Industry: nval(o.Industry), Website: nval(o.Website),
		LocationCity: nval(o.City), LocationProvince: nval(o.Province), EmployeeCount: nval(o.EmployeeCount),
		Photos: toPhotos(p.Photos), Benefits: nonNil(o.Benefits), Culture: toCulture(o.Culture),
		AcademicMetadata: toAcademic(o.Academic), Verified: p.Verified, ActiveJobs: jobs,
	}}, nil
}
