//go:build integration

package postgres_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

var jpgBytes = []byte("\xff\xd8\xff\xe0rest")

// submit uploads evidence and submits an affiliation.
func (e *env) submit(t *testing.T, a profile.Actor, campus uuid.UUID, number string) (profile.AffiliationView, error) {
	t.Helper()
	key := e.presignAndUpload(t, a, profile.UploadEvidence, "image/jpeg", jpgBytes)
	return e.svc.CreateAffiliation(t.Context(), a, domain.AffiliationInput{CampusOrgID: campus, StudentNumber: number}, key)
}

// staff registers a campus account that is a member of campus.
func (e *env) staff(t *testing.T, campus uuid.UUID) profile.Actor {
	t.Helper()
	a := e.register(t, domain.RoleCampus, "Staf Kampus")
	e.campuses.Join(a.UserID, campus)
	return a
}

func wantField(t *testing.T, err error, field, code string) {
	t.Helper()
	var ve *domain.ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) == 0 || ve.Fields[0].Field != field || ve.Fields[0].Code != code {
		t.Fatalf("err = %v, want %s %s", err, field, code)
	}
}

// TC-CAMPUS-803: a seeker submits an affiliation with a student number,
// an academic email and evidence; it starts pending and is listed with the
// campus name. Only seekers submit; the campus must exist; the evidence is
// checked; duplicates and the cap are refused; a rejected request reopens.
func TestAffiliationSubmit_TC_CAMPUS_803(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	ui := e.campuses.Add("Universitas Indonesia")
	seeker := e.register(t, domain.RoleSeeker, "Sari")

	email := " Sari@UI.ac.id "
	key := e.presignAndUpload(t, seeker, profile.UploadEvidence, "application/pdf", pdfBytes)
	v, err := e.svc.CreateAffiliation(ctx, seeker, domain.AffiliationInput{CampusOrgID: ui, StudentNumber: " 2106123456 ", AcademicEmail: &email}, key)
	if err != nil {
		t.Fatal(err)
	}
	if v.Status != domain.AffiliationPending || v.StudentNumber != "2106123456" || *v.AcademicEmail != "sari@ui.ac.id" ||
		v.EvidenceKey == nil || v.CampusName == nil || *v.CampusName != "Universitas Indonesia" || v.VerifiedAt != nil {
		t.Fatalf("created = %+v", v)
	}
	if !e.objects.Has(*v.EvidenceKey) {
		t.Fatal("evidence not promoted")
	}
	list, err := e.svc.ListAffiliations(ctx, seeker)
	if err != nil || len(list) != 1 || list[0].ID != v.ID || *list[0].CampusName != "Universitas Indonesia" {
		t.Fatalf("list = %+v, %v", list, err)
	}

	// The same campus again while pending: duplicate, and the new upload is
	// not consumed.
	_, err = e.submit(t, seeker, ui, "2106999999")
	mustErr(t, err, domain.ErrDuplicate)

	// Roles: employers and campus accounts cannot submit or upload.
	emp := e.register(t, domain.RoleEmployer, "HR")
	_, err = e.svc.CreateAffiliation(ctx, emp, domain.AffiliationInput{CampusOrgID: ui, StudentNumber: "123"}, "x")
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.PresignUpload(ctx, emp, profile.UploadEvidence, profile.UploadRequest{ContentType: "image/png", ContentLength: 10, FileName: "k.png"})
	mustErr(t, err, domain.ErrRoleNotAllowed)

	// Evidence type and size.
	_, err = e.svc.PresignUpload(ctx, seeker, profile.UploadEvidence, profile.UploadRequest{ContentType: "image/gif", ContentLength: 10, FileName: "k.gif"})
	mustErr(t, err, domain.ErrInvalidFile)
	_, err = e.svc.PresignUpload(ctx, seeker, profile.UploadEvidence, profile.UploadRequest{ContentType: "application/pdf", ContentLength: 5<<20 + 1, FileName: "k.pdf"})
	mustErr(t, err, domain.ErrInvalidFile)
	itb := e.campuses.Add("ITB")
	bad := e.presignAndUpload(t, seeker, profile.UploadEvidence, "image/png", []byte("not an image"))
	_, err = e.svc.CreateAffiliation(ctx, seeker, domain.AffiliationInput{CampusOrgID: itb, StudentNumber: "1351"}, bad)
	mustErr(t, err, domain.ErrInvalidFile)
	_, err = e.svc.CreateAffiliation(ctx, seeker, domain.AffiliationInput{CampusOrgID: itb, StudentNumber: "1351"}, "user/upload/evidence/unknown")
	mustErr(t, err, domain.ErrUploadNotFound)

	// Validation: unknown campus, student number, email.
	_, err = e.submit(t, seeker, uuid.Must(uuid.NewV7()), "1351")
	wantField(t, err, "campus_organization_id", "not_found")
	_, err = e.submit(t, seeker, itb, "12")
	wantField(t, err, "student_number", domain.CodeOutOfRange)
	_, err = e.submit(t, seeker, itb, "13 51")
	wantField(t, err, "student_number", domain.CodeInvalidFormat)
	bademail := "not-an-email"
	_, err = e.svc.CreateAffiliation(ctx, seeker, domain.AffiliationInput{CampusOrgID: itb, StudentNumber: "1351", AcademicEmail: &bademail}, "x")
	wantField(t, err, "academic_email", domain.CodeInvalidFormat)

	// Job unreachable is ErrUnavailable and nothing is stored.
	e.campuses.Fail(domain.ErrUnavailable)
	_, err = e.submit(t, seeker, itb, "1351")
	mustErr(t, err, domain.ErrUnavailable)
	e.campuses.Fail(nil)

	// A rejected request reopens with the same student number and new
	// evidence; the old evidence is deleted.
	staff := e.staff(t, ui)
	if _, err := e.svc.RejectAffiliation(ctx, staff, v.ID, "Foto KTM buram"); err != nil {
		t.Fatal(err)
	}
	again, err := e.submit(t, seeker, ui, "2106123456")
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != v.ID || again.Status != domain.AffiliationPending || again.RejectionReason != nil || again.VerifiedAt != nil ||
		!again.CreatedAt.After(v.CreatedAt) {
		t.Fatalf("reopened = %+v", again)
	}
	if !slices.Contains(e.objects.Deleted, *v.EvidenceKey) {
		t.Fatal("old evidence not deleted")
	}

	// The cap: 10 requests per seeker.
	other := e.register(t, domain.RoleSeeker, "Budi")
	for i := range domain.MaxAffiliations {
		c := e.campuses.Add("Kampus")
		if _, err := e.submit(t, other, c, "1000"+string(rune('0'+i))); err != nil {
			t.Fatal(err)
		}
	}
	_, err = e.submit(t, other, e.campuses.Add("Kampus"), "9999")
	mustErr(t, err, domain.ErrLimitReached)
}

// TC-CAMPUS-803: only staff of the affiliation's campus decide it, once;
// a rejection needs a reason; another campus sees nothing.
func TestAffiliationDecide_TC_CAMPUS_803(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	ui, itb := e.campuses.Add("UI"), e.campuses.Add("ITB")
	seeker := e.register(t, domain.RoleSeeker, "Sari")
	v, err := e.submit(t, seeker, ui, "2106123456")
	if err != nil {
		t.Fatal(err)
	}
	uiStaff, itbStaff := e.staff(t, ui), e.staff(t, itb)

	// Another campus: not found, for every action.
	_, err = e.svc.VerifyAffiliation(ctx, itbStaff, v.ID)
	mustErr(t, err, domain.ErrNotFound)
	_, err = e.svc.RejectAffiliation(ctx, itbStaff, v.ID, "bukan mahasiswa")
	mustErr(t, err, domain.ErrNotFound)
	_, err = e.svc.AffiliationEvidence(ctx, itbStaff, v.ID)
	mustErr(t, err, domain.ErrNotFound)
	// Other roles and campus users without an organization.
	_, err = e.svc.VerifyAffiliation(ctx, seeker, v.ID)
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.VerifyAffiliation(ctx, e.register(t, domain.RoleEmployer, "HR"), v.ID)
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.VerifyAffiliation(ctx, e.register(t, domain.RoleCampus, "Tanpa"), v.ID)
	mustErr(t, err, domain.ErrOrganizationNotFound)
	_, err = e.svc.VerifyAffiliation(ctx, uiStaff, uuid.Must(uuid.NewV7()))
	mustErr(t, err, domain.ErrNotFound)

	// The campus's staff downloads the evidence.
	u, err := e.svc.AffiliationEvidence(ctx, uiStaff, v.ID)
	if err != nil || u.URL == "" {
		t.Fatalf("evidence = %+v, %v", u, err)
	}

	// Reject validation.
	_, err = e.svc.RejectAffiliation(ctx, uiStaff, v.ID, "  ")
	wantField(t, err, "reason", domain.CodeRequired)
	_, err = e.svc.RejectAffiliation(ctx, uiStaff, v.ID, "abc")
	wantField(t, err, "reason", domain.CodeOutOfRange)

	got, err := e.svc.VerifyAffiliation(ctx, uiStaff, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.AffiliationVerified || got.VerifiedAt == nil || got.UserID != seeker.UserID || got.FullName != "Sari" {
		t.Fatalf("verified = %+v", got)
	}
	// Decided once.
	_, err = e.svc.VerifyAffiliation(ctx, uiStaff, v.ID)
	mustErr(t, err, domain.ErrInvalidState)
	_, err = e.svc.RejectAffiliation(ctx, uiStaff, v.ID, "terlambat ditolak")
	mustErr(t, err, domain.ErrInvalidState)
	// A verified affiliation blocks a new request to the same campus.
	_, err = e.submit(t, seeker, ui, "2106000000")
	mustErr(t, err, domain.ErrDuplicate)
}

// TC-CAMPUS-801: the dashboard counts the campus's affiliations by status
// and the list filters by status and name or number, page by page.
func TestCampusDashboard_TC_CAMPUS_801(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	ui, itb := e.campuses.Add("Universitas Indonesia"), e.campuses.Add("ITB")
	staff := e.staff(t, ui)
	var ids, users []uuid.UUID
	for _, n := range []string{"Ani", "Budi", "Citra"} {
		s := e.register(t, domain.RoleSeeker, n)
		v, err := e.submit(t, s, ui, "21"+n)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, v.ID)
		users = append(users, s.UserID)
	}
	if _, err := e.submit(t, e.register(t, domain.RoleSeeker, "Dewi"), itb, "13dewi"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.VerifyAffiliation(ctx, staff, ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.RejectAffiliation(ctx, staff, ids[1], "data tidak cocok"); err != nil {
		t.Fatal(err)
	}

	d, err := e.svc.CampusDashboard(ctx, staff)
	if err != nil {
		t.Fatal(err)
	}
	if d.Campus.ID != ui || d.Campus.Name != "Universitas Indonesia" ||
		d.Counts[domain.AffiliationPending] != 1 || d.Counts[domain.AffiliationVerified] != 1 || d.Counts[domain.AffiliationRejected] != 1 {
		t.Fatalf("dashboard = %+v", d)
	}

	all, err := e.svc.ListCampusStudents(ctx, staff, nil, "", 1, 2)
	if err != nil || all.Total != 3 || len(all.Items) != 2 {
		t.Fatalf("all = %+v, %v", all, err)
	}
	pending := domain.AffiliationPending
	q, err := e.svc.ListCampusStudents(ctx, staff, &pending, "", 1, 20)
	if err != nil || q.Total != 1 || q.Items[0].ID != ids[2] || q.Items[0].FullName != "Citra" {
		t.Fatalf("queue = %+v, %v", q, err)
	}
	byName, err := e.svc.ListCampusStudents(ctx, staff, nil, "bud", 1, 20)
	if err != nil || byName.Total != 1 || byName.Items[0].ID != ids[1] || *byName.Items[0].RejectionReason != "data tidak cocok" {
		t.Fatalf("by name = %+v, %v", byName, err)
	}
	byNumber, err := e.svc.ListCampusStudents(ctx, staff, nil, "21Ani", 1, 20)
	if err != nil || byNumber.Total != 1 || byNumber.Items[0].ID != ids[0] {
		t.Fatalf("by number = %+v, %v", byNumber, err)
	}
	// A wildcard in q is literal.
	none, err := e.svc.ListCampusStudents(ctx, staff, nil, "%", 1, 20)
	if err != nil || none.Total != 0 {
		t.Fatalf("wildcard = %+v, %v", none, err)
	}
	bad := domain.AffiliationStatus("done")
	_, err = e.svc.ListCampusStudents(ctx, staff, &bad, "", 1, 20)
	wantField(t, err, "status", domain.CodeInvalidValue)

	_, err = e.svc.CampusDashboard(ctx, e.register(t, domain.RoleSeeker, "X"))
	mustErr(t, err, domain.ErrRoleNotAllowed)
	e.campuses.Fail(domain.ErrUnavailable)
	_, err = e.svc.CampusDashboard(ctx, staff)
	mustErr(t, err, domain.ErrUnavailable)
	e.campuses.Fail(nil)

	// ListCampusStudentIDs: the verified students only, paged.
	more := e.register(t, domain.RoleSeeker, "Eka")
	v, err := e.submit(t, more, ui, "21eka")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.VerifyAffiliation(ctx, staff, v.ID); err != nil {
		t.Fatal(err)
	}
	first, hasMore, err := e.svc.CampusStudentIDs(ctx, ui, uuid.Nil, 1)
	if err != nil || len(first) != 1 || !hasMore {
		t.Fatalf("page 1 = %v %v %v", first, hasMore, err)
	}
	second, hasMore, err := e.svc.CampusStudentIDs(ctx, ui, first[0], 1)
	if err != nil || len(second) != 1 || hasMore {
		t.Fatalf("page 2 = %v %v %v", second, hasMore, err)
	}
	got := []uuid.UUID{first[0], second[0]}
	// Ani (verified above) and Eka; Budi was rejected, Citra is pending.
	if !slices.Contains(got, users[0]) || !slices.Contains(got, more.UserID) {
		t.Fatalf("ids = %v, want %v and %v", got, users[0], more.UserID)
	}
}

// TC-CAMPUS-802: CheckCampusAudienceAccess allows only a verified
// affiliation with the audience campus and lists every verifying campus.
func TestCampusAudience_TC_CAMPUS_802(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	ui, itb := e.campuses.Add("UI"), e.campuses.Add("ITB")
	seeker := e.register(t, domain.RoleSeeker, "Sari")
	v, err := e.submit(t, seeker, ui, "2106123456")
	if err != nil {
		t.Fatal(err)
	}
	// Pending does not grant access.
	ok, ids, err := e.svc.CampusAudience(ctx, seeker.UserID, ui)
	if err != nil || ok || len(ids) != 0 {
		t.Fatalf("pending = %v %v %v", ok, ids, err)
	}
	if _, err := e.svc.VerifyAffiliation(ctx, e.staff(t, ui), v.ID); err != nil {
		t.Fatal(err)
	}
	ok, ids, err = e.svc.CampusAudience(ctx, seeker.UserID, ui)
	if err != nil || !ok || !slices.Equal(ids, []uuid.UUID{ui}) {
		t.Fatalf("verified = %v %v %v", ok, ids, err)
	}
	ok, _, err = e.svc.CampusAudience(ctx, seeker.UserID, itb)
	if err != nil || ok {
		t.Fatalf("other campus = %v %v", ok, err)
	}
	ok, ids, err = e.svc.CampusAudience(ctx, seeker.UserID, uuid.Nil)
	if err != nil || ok || len(ids) != 1 {
		t.Fatalf("list only = %v %v %v", ok, ids, err)
	}
	ok, ids, err = e.svc.CampusAudience(ctx, uuid.Must(uuid.NewV7()), ui)
	if err != nil || ok || len(ids) != 0 {
		t.Fatalf("stranger = %v %v %v", ok, ids, err)
	}
}

// TC-CAMPUS-804: a verified affiliation shows as a "Verified Student"
// badge on the student's own profile and on the profile employers read;
// pending and rejected ones do not.
func TestVerifiedStudentBadge_TC_CAMPUS_804(t *testing.T) {
	// Names are not reused here, so the Job outage below is seen.
	e := newEnv(t, func(c *profile.Config) { c.CampusNameTTL = 0 })
	ctx := t.Context()
	ui, itb := e.campuses.AddVerified("Universitas Indonesia"), e.campuses.Add("ITB")
	seeker := e.register(t, domain.RoleSeeker, "Sari")
	emp := e.register(t, domain.RoleEmployer, "HR")

	v, err := e.submit(t, seeker, ui, "2106123456")
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.submit(t, seeker, itb, "1351")
	if err != nil {
		t.Fatal(err)
	}
	mine, err := e.svc.GetMine(ctx, seeker)
	if err != nil || len(mine.VerifiedCampuses) != 0 {
		t.Fatalf("pending badge = %+v, %v", mine.VerifiedCampuses, err)
	}
	if _, err := e.svc.VerifyAffiliation(ctx, e.staff(t, ui), v.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.RejectAffiliation(ctx, e.staff(t, itb), r.ID, "bukan mahasiswa"); err != nil {
		t.Fatal(err)
	}
	mine, err = e.svc.GetMine(ctx, seeker)
	if err != nil || len(mine.VerifiedCampuses) != 1 || mine.VerifiedCampuses[0].CampusID != ui ||
		*mine.VerifiedCampuses[0].Name != "Universitas Indonesia" || mine.VerifiedCampuses[0].VerifiedAt.IsZero() ||
		!mine.VerifiedCampuses[0].CampusVerified {
		t.Fatalf("own badge = %+v, %v", mine.VerifiedCampuses, err)
	}
	pub, err := e.svc.PublicProfile(ctx, emp, seeker.UserID)
	if err != nil || len(pub.VerifiedCampuses) != 1 || pub.VerifiedCampuses[0].CampusID != ui {
		t.Fatalf("public badge = %+v, %v", pub.VerifiedCampuses, err)
	}
	// Job unreachable: the badge stays, without a name.
	e.campuses.Fail(domain.ErrUnavailable)
	mine, err = e.svc.GetMine(ctx, seeker)
	if err != nil || len(mine.VerifiedCampuses) != 1 || mine.VerifiedCampuses[0].Name != nil {
		t.Fatalf("badge without job = %+v, %v", mine.VerifiedCampuses, err)
	}
	e.campuses.Fail(nil)
	// A badge from a campus no admin verified says so.
	self := e.campuses.Add("Kampus Mandiri")
	other := e.register(t, domain.RoleSeeker, "Dodi")
	sv, err := e.submit(t, other, self, "777")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.VerifyAffiliation(ctx, e.staff(t, self), sv.ID); err != nil {
		t.Fatal(err)
	}
	ov, err := e.svc.GetMine(ctx, other)
	if err != nil || len(ov.VerifiedCampuses) != 1 || ov.VerifiedCampuses[0].CampusVerified {
		t.Fatalf("unverified campus badge = %+v, %v", ov.VerifiedCampuses, err)
	}
	// Other roles carry no badge.
	empView, err := e.svc.GetMine(ctx, emp)
	if err != nil || len(empView.VerifiedCampuses) != 0 {
		t.Fatalf("employer = %+v, %v", empView.VerifiedCampuses, err)
	}
}

// ERD §15.3: the evidence of a decided affiliation is removed 30 days
// after the decision; pending evidence and recent decisions stay.
func TestTC_CAMPUS_803_EvidenceRetention(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	ui := e.campuses.Add("UI")
	staff := e.staff(t, ui)
	old, err := e.submit(t, e.register(t, domain.RoleSeeker, "A"), ui, "111")
	if err != nil {
		t.Fatal(err)
	}
	recent, err := e.submit(t, e.register(t, domain.RoleSeeker, "B"), ui, "222")
	if err != nil {
		t.Fatal(err)
	}
	pending, err := e.submit(t, e.register(t, domain.RoleSeeker, "C"), ui, "333")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []uuid.UUID{old.ID, recent.ID} {
		if _, err := e.svc.VerifyAffiliation(ctx, staff, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.pool.Exec(ctx, `UPDATE user_profile.student_affiliations SET verified_at = $2 WHERE id = $1`,
		old.ID, time.Now().Add(-31*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	n, err := e.svc.SweepEvidence(ctx)
	if err != nil || n != 1 {
		t.Fatalf("swept = %d, %v", n, err)
	}
	if e.objects.Has(*old.EvidenceKey) || !e.objects.Has(*recent.EvidenceKey) || !e.objects.Has(*pending.EvidenceKey) {
		t.Fatal("wrong objects removed")
	}
	_, err = e.svc.AffiliationEvidence(ctx, staff, old.ID)
	mustErr(t, err, domain.ErrNotFound)
	if n, err := e.svc.SweepEvidence(ctx); err != nil || n != 0 {
		t.Fatalf("second sweep = %d, %v", n, err)
	}
}
