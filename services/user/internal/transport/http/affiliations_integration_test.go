//go:build integration

package httptransport_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// evidence presigns an evidence upload over HTTP and stores the file as
// the browser would.
func (s *stackEnv) evidence(t *testing.T, token string) string {
	t.Helper()
	data := []byte("\x89PNG\r\n\x1a\nktm")
	r := s.do(t, http.MethodPost, "/api/v1/users/student-affiliations/evidence/uploads", token, map[string]any{
		"content_type": "image/png", "content_length": len(data), "file_name": "ktm.png",
	})
	want(t, r, 201, "")
	key := r.Body["data"].(map[string]any)["object_key"].(string)
	s.objects.Put(key, data)
	return key
}

// TC-CAMPUS-803, TC-CAMPUS-801, TC-CAMPUS-804: the affiliation and campus
// endpoints over HTTP: 201/200, 401, 403 ROLE_NOT_ALLOWED, 404
// ORGANIZATION_NOT_FOUND / NOT_FOUND, 409 DUPLICATE_RESOURCE /
// INVALID_STATE, 422 VALIDATION_FAILED / INVALID_FILE and 503
// SERVICE_UNAVAILABLE, and the badge on both profile reads.
func TestTC_CAMPUS_803_HTTP(t *testing.T) {
	s := newStackEnv(t)
	ui, itb := s.campuses.Add("Universitas Indonesia"), s.campuses.Add("ITB")
	seekerID, seeker := s.user(t, domain.RoleSeeker, "Sari")
	_, employer := s.user(t, domain.RoleEmployer, "HR")
	staffID, staff := s.user(t, domain.RoleCampus, "Staf UI")
	s.campuses.Join(staffID, ui)
	itbID, itbStaff := s.user(t, domain.RoleCampus, "Staf ITB")
	s.campuses.Join(itbID, itb)
	_, lone := s.user(t, domain.RoleCampus, "Tanpa Kampus")

	// Anonymous and wrong roles.
	want(t, s.do(t, http.MethodGet, "/api/v1/users/student-affiliations", "", nil), 401, "")
	want(t, s.do(t, http.MethodGet, "/api/v1/campus/dashboard", "", nil), 401, "")
	want(t, s.do(t, http.MethodGet, "/api/v1/users/student-affiliations", employer, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, s.do(t, http.MethodGet, "/api/v1/campus/dashboard", seeker, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, s.do(t, http.MethodGet, "/api/v1/campus/students", employer, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, s.do(t, http.MethodGet, "/api/v1/campus/dashboard", lone, nil), 404, "ORGANIZATION_NOT_FOUND")

	// Validation.
	r := s.do(t, http.MethodPost, "/api/v1/users/student-affiliations/evidence/uploads", seeker, map[string]any{
		"content_type": "image/gif", "content_length": 10, "file_name": "ktm.gif",
	})
	want(t, r, 422, "INVALID_FILE")
	r = s.do(t, http.MethodPost, "/api/v1/users/student-affiliations", seeker, map[string]any{
		"campus_organization_id": uuid.Must(uuid.NewV7()), "student_number": "2106123456", "evidence_object_key": s.evidence(t, seeker),
	})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["campus_organization_id"] != "not_found" {
		t.Fatalf("errors = %v", r.Body["errors"])
	}
	r = s.do(t, http.MethodPost, "/api/v1/users/student-affiliations", seeker, map[string]any{
		"campus_organization_id": ui, "student_number": "21 06", "evidence_object_key": "k",
	})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["student_number"] != "invalid_format" {
		t.Fatalf("errors = %v", r.Body["errors"])
	}
	// API.md §1: a missing required field is 422 naming the field.
	r = s.do(t, http.MethodPost, "/api/v1/users/student-affiliations", seeker, map[string]any{
		"campus_organization_id": ui, "student_number": "2106123456",
	})
	want(t, r, 422, "VALIDATION_FAILED")
	if _, ok := r.fieldCodes()["evidence_object_key"]; !ok {
		t.Fatalf("errors = %v", r.Body["errors"])
	}

	// Submit.
	r = s.do(t, http.MethodPost, "/api/v1/users/student-affiliations", seeker, map[string]any{
		"campus_organization_id": ui, "student_number": "2106123456", "academic_email": "sari@ui.ac.id",
		"evidence_object_key": s.evidence(t, seeker),
	})
	want(t, r, 201, "")
	af := r.Body["data"].(map[string]any)
	if af["status"] != "pending" || af["campus_name"] != "Universitas Indonesia" || af["has_evidence"] != true || af["verified_at"] != nil {
		t.Fatalf("affiliation = %v", af)
	}
	id := af["id"].(string)
	want(t, s.do(t, http.MethodPost, "/api/v1/users/student-affiliations", seeker, map[string]any{
		"campus_organization_id": ui, "student_number": "2106000000", "evidence_object_key": s.evidence(t, seeker),
	}), 409, "DUPLICATE_RESOURCE")
	r = s.do(t, http.MethodGet, "/api/v1/users/student-affiliations", seeker, nil)
	want(t, r, 200, "")
	if list := r.Body["data"].([]any); len(list) != 1 {
		t.Fatalf("list = %v", list)
	}

	// The campus queue.
	r = s.do(t, http.MethodGet, "/api/v1/campus/dashboard", staff, nil)
	want(t, r, 200, "")
	d := r.Body["data"].(map[string]any)
	if d["campus_name"] != "Universitas Indonesia" || d["affiliations"].(map[string]any)["pending"] != float64(1) {
		t.Fatalf("dashboard = %v", d)
	}
	r = s.do(t, http.MethodGet, "/api/v1/campus/students?status=pending", staff, nil)
	want(t, r, 200, "")
	if items := r.Body["data"].([]any); len(items) != 1 || items[0].(map[string]any)["full_name"] != "Sari" ||
		r.Body["meta"].(map[string]any)["total"] != float64(1) {
		t.Fatalf("queue = %v", r.Body)
	}
	want(t, s.do(t, http.MethodGet, "/api/v1/campus/students?status=done", staff, nil), 422, "VALIDATION_FAILED")
	r = s.do(t, http.MethodGet, "/api/v1/campus/student-affiliations/"+id+"/evidence", staff, nil)
	want(t, r, 200, "")
	if r.Body["data"].(map[string]any)["url"] == "" {
		t.Fatalf("evidence = %v", r.Body)
	}

	// Another campus never sees it.
	want(t, s.do(t, http.MethodGet, "/api/v1/campus/student-affiliations/"+id+"/evidence", itbStaff, nil), 404, "NOT_FOUND")
	want(t, s.do(t, http.MethodPost, "/api/v1/campus/student-affiliations/"+id+"/verify", itbStaff, nil), 404, "NOT_FOUND")
	r = s.do(t, http.MethodGet, "/api/v1/campus/students", itbStaff, nil)
	want(t, r, 200, "")
	if items := r.Body["data"].([]any); len(items) != 0 {
		t.Fatalf("other campus list = %v", items)
	}

	// Reject validation, verify, then the decision is final.
	r = s.do(t, http.MethodPost, "/api/v1/campus/student-affiliations/"+id+"/reject", staff, map[string]any{"reason": "    "})
	want(t, r, 422, "VALIDATION_FAILED")
	r = s.do(t, http.MethodPost, "/api/v1/campus/student-affiliations/"+id+"/verify", staff, nil)
	want(t, r, 200, "")
	if v := r.Body["data"].(map[string]any); v["status"] != "verified" || v["verified_at"] == nil {
		t.Fatalf("verified = %v", v)
	}
	want(t, s.do(t, http.MethodPost, "/api/v1/campus/student-affiliations/"+id+"/verify", staff, nil), 409, "INVALID_STATE")
	want(t, s.do(t, http.MethodPost, "/api/v1/campus/student-affiliations/"+id+"/reject", staff, map[string]any{"reason": "terlambat"}), 409, "INVALID_STATE")

	// FR-804: the badge on the own and the authorized profile reads.
	r = s.do(t, http.MethodGet, "/api/v1/users/profile", seeker, nil)
	want(t, r, 200, "")
	badges := r.Body["data"].(map[string]any)["verified_campuses"].([]any)
	if len(badges) != 1 || badges[0].(map[string]any)["name"] != "Universitas Indonesia" {
		t.Fatalf("own badges = %v", badges)
	}
	r = s.do(t, http.MethodGet, "/api/v1/users/"+seekerID.String(), employer, nil)
	want(t, r, 200, "")
	if b := r.Body["data"].(map[string]any)["verified_campuses"].([]any); len(b) != 1 {
		t.Fatalf("public badges = %v", b)
	}
	r = s.do(t, http.MethodGet, "/api/v1/users/profile", employer, nil)
	want(t, r, 200, "")
	if b := r.Body["data"].(map[string]any)["verified_campuses"].([]any); len(b) != 0 {
		t.Fatalf("employer badges = %v", b)
	}

	// Job unreachable.
	s.campuses.Fail(domain.ErrUnavailable)
	want(t, s.do(t, http.MethodGet, "/api/v1/campus/dashboard", staff, nil), 503, "SERVICE_UNAVAILABLE")
	want(t, s.do(t, http.MethodPost, "/api/v1/users/student-affiliations", seeker, map[string]any{
		"campus_organization_id": itb, "student_number": "1351", "evidence_object_key": s.evidence(t, seeker),
	}), 503, "SERVICE_UNAVAILABLE")
}
