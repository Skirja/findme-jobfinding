package httptransport

import (
	"context"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

// AdminGetDashboard implements FR-701.
func (s *Server) AdminGetDashboard(ctx context.Context, _ gen.AdminGetDashboardRequestObject) (gen.AdminGetDashboardResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	d, err := s.svc.Dashboard(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	out := gen.AdminDashboard{
		TotalUsers: d.TotalUsers, TotalSeekers: d.TotalSeekers, TotalEmployers: d.TotalEmployers,
		TotalCampusUsers: d.TotalCampusUsers, TotalOrganizations: d.TotalOrganizations, TotalJobs: d.TotalJobs,
		TotalActiveJobs: d.TotalActiveJobs, TotalApplications: d.TotalApplications,
		PendingVerifications: d.PendingVerifications, PendingReports: d.PendingReports, RevenueThisMonth: d.RevenueThisMonth,
	}
	if g := d.Growth; g != nil {
		out.Growth = &gen.AdminGrowth{UsersGrowth: g.Users, JobsGrowth: g.Jobs, ApplicationsGrowth: g.Applications}
	}
	return gen.AdminGetDashboard200JSONResponse{Success: true, Data: out}, nil
}

// AdminListUsers implements FR-702.
func (s *Server) AdminListUsers(ctx context.Context, req gen.AdminListUsersRequestObject) (gen.AdminListUsersResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	f := domain.UserFilter{Role: str(p.Role), Status: str(p.Status), Query: str(p.Q), Sort: str(p.Sort)}
	res, err := s.svc.ListUsers(ctx, a, f, page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminUser, len(res.Items))
	for i, u := range res.Items {
		data[i] = user(u)
	}
	return gen.AdminListUsers200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// AdminGetUser implements FR-703.
func (s *Server) AdminGetUser(ctx context.Context, req gen.AdminGetUserRequestObject) (gen.AdminGetUserResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.svc.GetUser(ctx, a, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminGetUser200JSONResponse{Success: true, Data: user(u)}, nil
}

// AdminSuspendUser implements FR-704.
func (s *Server) AdminSuspendUser(ctx context.Context, req gen.AdminSuspendUserRequestObject) (gen.AdminSuspendUserResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.svc.SuspendUser(ctx, a, req.UserId, req.Body.Reason, req.Body.DurationDays)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminSuspendUser200JSONResponse{Success: true, Data: user(u)}, nil
}

// AdminBanUser implements FR-705.
func (s *Server) AdminBanUser(ctx context.Context, req gen.AdminBanUserRequestObject) (gen.AdminBanUserResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.svc.BanUser(ctx, a, req.UserId, req.Body.Reason)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminBanUser200JSONResponse{Success: true, Data: user(u)}, nil
}

// AdminRestoreUser implements FR-706.
func (s *Server) AdminRestoreUser(ctx context.Context, req gen.AdminRestoreUserRequestObject) (gen.AdminRestoreUserResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.svc.RestoreUser(ctx, a, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminRestoreUser200JSONResponse{Success: true, Data: user(u)}, nil
}

// AdminDeleteUser implements FR-707.
func (s *Server) AdminDeleteUser(ctx context.Context, req gen.AdminDeleteUserRequestObject) (gen.AdminDeleteUserResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.svc.DeleteUser(ctx, a, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminDeleteUser200JSONResponse{Success: true, Data: user(u)}, nil
}

// AdminListPendingOrganizations implements FR-708.
func (s *Server) AdminListPendingOrganizations(ctx context.Context, req gen.AdminListPendingOrganizationsRequestObject) (gen.AdminListPendingOrganizationsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	res, err := s.svc.ListPendingOrganizations(ctx, a, str(p.Type), page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminOrganization, len(res.Items))
	for i, o := range res.Items {
		data[i] = organization(o)
	}
	return gen.AdminListPendingOrganizations200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// AdminVerifyOrganization implements FR-709.
func (s *Server) AdminVerifyOrganization(ctx context.Context, req gen.AdminVerifyOrganizationRequestObject) (gen.AdminVerifyOrganizationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	var note *string
	if req.Body != nil {
		note = req.Body.Note
	}
	o, err := s.svc.VerifyOrganization(ctx, a, req.OrganizationId, note)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminVerifyOrganization200JSONResponse{Success: true, Data: organization(o)}, nil
}

// AdminRejectOrganization implements FR-710.
func (s *Server) AdminRejectOrganization(ctx context.Context, req gen.AdminRejectOrganizationRequestObject) (gen.AdminRejectOrganizationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	o, err := s.svc.RejectOrganization(ctx, a, req.OrganizationId, req.Body.Reason)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminRejectOrganization200JSONResponse{Success: true, Data: organization(o)}, nil
}

// AdminListJobs implements FR-711.
func (s *Server) AdminListJobs(ctx context.Context, req gen.AdminListJobsRequestObject) (gen.AdminListJobsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	var orgID *uuid.UUID
	if p.OrganizationId != nil {
		id := *p.OrganizationId
		orgID = &id
	}
	res, err := s.svc.ListJobs(ctx, a, str(p.Status), orgID, page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminJob, len(res.Items))
	for i, j := range res.Items {
		data[i] = job(j)
	}
	return gen.AdminListJobs200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// AdminApproveJob implements FR-712.
func (s *Server) AdminApproveJob(ctx context.Context, req gen.AdminApproveJobRequestObject) (gen.AdminApproveJobResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	j, err := s.svc.ApproveJob(ctx, a, req.JobId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminApproveJob200JSONResponse{Success: true, Data: job(j)}, nil
}

// AdminRemoveJob implements FR-713: action defaults to remove and
// notify_employer to true.
func (s *Server) AdminRemoveJob(ctx context.Context, req gen.AdminRemoveJobRequestObject) (gen.AdminRemoveJobResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	action := domain.JobRemove
	if req.Body.Action != nil {
		action = domain.JobAction(*req.Body.Action)
	}
	notify := true
	if req.Body.NotifyEmployer != nil {
		notify = *req.Body.NotifyEmployer
	}
	j, err := s.svc.RemoveJob(ctx, a, req.JobId, action, req.Body.Reason, notify)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminRemoveJob200JSONResponse{Success: true, Data: job(j)}, nil
}

// AdminListModerationLogs implements FR-721, with the masked admin email
// and the admin_email filter of U6.
func (s *Server) AdminListModerationLogs(ctx context.Context, req gen.AdminListModerationLogsRequestObject) (gen.AdminListModerationLogsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	f := domain.LogFilter{Action: str(p.Action), EntityType: str(p.EntityType)}
	if p.AdminEmail != nil {
		f.AdminEmail = string(*p.AdminEmail)
	}
	if p.AdminId != nil {
		id := *p.AdminId
		f.AdminID = &id
	}
	if p.EntityId != nil {
		id := *p.EntityId
		f.EntityID = &id
	}
	res, err := s.svc.ListLogs(ctx, a, f, page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.ModerationLog, len(res.Items))
	for i, l := range res.Items {
		data[i] = logEntry(l)
	}
	return gen.AdminListModerationLogs200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

func user(u domain.User) gen.AdminUser {
	return gen.AdminUser{
		Id: u.ID, Email: openapi_types.Email(u.Email), Role: gen.AdminUserRole(u.Role), Status: gen.AdminUserStatus(u.Status),
		EmailVerified: u.EmailVerified, LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt,
		DeletedAt: u.DeletedAt, SuspendedUntil: u.SuspendedUntil, StatusReason: u.StatusReason,
	}
}

func organization(o domain.Organization) gen.AdminOrganization {
	out := gen.AdminOrganization{
		Id: o.ID, Name: o.Name, Slug: o.Slug, Type: gen.AdminOrganizationType(o.Type), OwnerUserId: o.OwnerUserID,
		VerificationStatus: gen.AdminVerificationStatus(o.VerificationStatus), VerificationNote: o.VerificationNote,
		CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt, VerifiedAt: o.VerifiedAt, Description: o.Description,
		Industry: o.Industry, Website: o.Website, LocationCity: o.LocationCity, LocationProvince: o.LocationProvince,
		EmployeeCount: o.EmployeeCount, LogoUrl: o.LogoURL, PhotoUrls: o.PhotoURLs,
	}
	if out.PhotoUrls == nil {
		out.PhotoUrls = []string{}
	}
	if m := o.AcademicMetadata; m != nil {
		out.AcademicMetadata = &gen.AdminAcademicMetadata{
			Accreditation: m.Accreditation, Faculties: nonNil(m.Faculties), StudyPrograms: nonNil(m.StudyPrograms), StudentCount: m.StudentCount,
		}
	}
	return out
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func job(j domain.Job) gen.AdminJob {
	return gen.AdminJob{
		Id: j.ID, OrganizationId: j.OrganizationID, OrganizationName: j.OrganizationName, OrganizationSlug: j.OrganizationSlug,
		Title: j.Title, Slug: j.Slug, Description: j.Description, Requirements: j.Requirements,
		Status: gen.AdminJobStatus(j.Status), ModerationStatus: gen.AdminModerationStatus(j.ModerationStatus),
		ModerationReason: j.ModerationReason, EmploymentType: gen.AdminJobEmploymentType(j.EmploymentType),
		LocationCity: j.LocationCity, PostedAt: j.PostedAt, CreatedAt: j.CreatedAt, ModeratedAt: j.ModeratedAt,
	}
}

func logEntry(l domain.LogEntry) gen.ModerationLog {
	out := gen.ModerationLog{
		Id: l.ID, AdminId: l.AdminID, ActorEmail: l.ActorEmail, Action: gen.ModerationAction(l.Action), EntityType: gen.ModerationEntityType(l.EntityType),
		EntityId: l.EntityID, Note: l.Note, CreatedAt: l.CreatedAt,
	}
	if l.OldValue != nil {
		v := l.OldValue
		out.OldValue = &v
	}
	if l.NewValue != nil {
		v := l.NewValue
		out.NewValue = &v
	}
	return out
}
