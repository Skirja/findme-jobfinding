//go:build integration

package grpctransport_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	grpctransport "github.com/Skirja/findme-jobfinding/services/user/internal/transport/grpc"
)

// student inserts a seeker profile with an affiliation in status.
func (e *env) student(t *testing.T, campus uuid.UUID, status string) uuid.UUID {
	t.Helper()
	user, profile := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	ctx := t.Context()
	if _, err := e.pool.Exec(ctx, `INSERT INTO profiles (id, user_id, role, full_name) VALUES ($1, $2, 'seeker', 'Mhs')`, profile, user); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `
		INSERT INTO student_affiliations (profile_id, campus_organization_id, student_number, status, verified_at)
		VALUES ($1, $2, $3, $4::text, CASE WHEN $4::text = 'pending' THEN NULL ELSE now() END)`,
		profile, campus, user.String()[:12], status); err != nil {
		t.Fatal(err)
	}
	return user
}

// TC-CAMPUS-802, TC-CAMPUS-801: CheckCampusAudienceAccess and
// ListCampusStudentIDs answer Job only, from verified affiliations.
func TestTC_CAMPUS_802_AudienceRPCs(t *testing.T) {
	e := newEnv(t)
	srv := grpctransport.NewServer(e.svc)
	ctx := t.Context()
	ui, itb := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	verified := []uuid.UUID{e.student(t, ui, "verified"), e.student(t, ui, "verified"), e.student(t, ui, "verified")}
	pending := e.student(t, ui, "pending")
	e.student(t, ui, "rejected")
	e.student(t, itb, "verified")

	check := func(user, audience string) (*userv1.CheckCampusAudienceAccessResponse, error) {
		req := &userv1.CheckCampusAudienceAccessRequest{}
		req.SetUserId(user)
		req.SetAudienceOrganizationId(audience)
		return srv.CheckCampusAudienceAccess(ctx, req)
	}
	res, err := check(verified[0].String(), ui.String())
	if err != nil || !res.GetAllowed() || !slices.Equal(res.GetVerifiedOrganizationIds(), []string{ui.String()}) {
		t.Fatalf("verified = %v %v", res, err)
	}
	if res, err = check(verified[0].String(), itb.String()); err != nil || res.GetAllowed() {
		t.Fatalf("other campus = %v %v", res, err)
	}
	if res, err = check(pending.String(), ui.String()); err != nil || res.GetAllowed() || len(res.GetVerifiedOrganizationIds()) != 0 {
		t.Fatalf("pending = %v %v", res, err)
	}
	if res, err = check(verified[1].String(), ""); err != nil || res.GetAllowed() || len(res.GetVerifiedOrganizationIds()) != 1 {
		t.Fatalf("list only = %v %v", res, err)
	}
	if _, err = check("nope", ui.String()); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad id = %v", err)
	}

	var got []string
	token := ""
	for range 5 {
		req := &userv1.ListCampusStudentIDsRequest{}
		req.SetCampusOrganizationId(ui.String())
		page := &commonv1.PageRequest{}
		page.SetPageSize(2)
		page.SetPageToken(token)
		req.SetPage(page)
		res, err := srv.ListCampusStudentIDs(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, res.GetUserIds()...)
		if token = res.GetPage().GetNextPageToken(); token == "" {
			break
		}
	}
	want := make([]string, len(verified))
	for i, v := range verified {
		want[i] = v.String()
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}

	// AI reads a seeker's verified campuses for campus-only recommendations
	// (S13, ADR-0025); ListCampusStudentIDs stays Job-only.
	if got := grpctransport.Allowlist[userv1.ProfileService_CheckCampusAudienceAccess_FullMethodName]; !slices.Equal(got, []string{"job", "ai"}) {
		t.Fatalf("allowlist CheckCampusAudienceAccess = %v", got)
	}
	if got := grpctransport.Allowlist[userv1.ProfileService_ListCampusStudentIDs_FullMethodName]; !slices.Equal(got, []string{"job"}) {
		t.Fatalf("allowlist ListCampusStudentIDs = %v", got)
	}
}
