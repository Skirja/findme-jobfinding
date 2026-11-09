package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

func ptr[T any](v T) *T { return &v }

func fieldCode(t *testing.T, err error, field string) string {
	t.Helper()
	var ve *domain.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want ValidationError, got %v", err)
	}
	for _, f := range ve.Fields {
		if f.Field == field {
			return f.Code
		}
	}
	t.Fatalf("fields = %+v, want %s", ve.Fields, field)
	return ""
}

// TC-ORG-221: the slug is derived from the name: lowercase ASCII words
// joined by single hyphens, accents folded, never empty.
func TestTC_ORG_221_Slugify(t *testing.T) {
	cases := map[string]string{
		"PT Tech Startup Indonesia":    "pt-tech-startup-indonesia",
		"  Universitas  Gadjah--Mada ": "universitas-gadjah-mada",
		"Café Résumé & Co.":            "cafe-resume-co",
		"Ünïvérsïtàs Ñ":                "universitas-n",
		"!!!":                          "organization",
		"数字":                           "organization",
		"ABC123":                       "abc123",
	}
	for in, want := range cases {
		if got := domain.Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
	long := domain.Slugify(strings.Repeat("abcdefghij ", 40))
	if len(long) > domain.MaxSlugBase || strings.HasSuffix(long, "-") {
		t.Fatalf("long slug = %q (%d)", long, len(long))
	}
}

// TC-ORG-221, TC-ORG-226: an employer owns or joins company organizations,
// a campus user campus organizations; seekers and admins never.
func TestTC_ORG_221_TypeForRole(t *testing.T) {
	for role, want := range map[domain.Role]domain.OrgType{domain.RoleEmployer: domain.TypeCompany, domain.RoleCampus: domain.TypeCampus} {
		got, ok := domain.TypeForRole(role)
		if !ok || got != want {
			t.Fatalf("TypeForRole(%s) = %s %v", role, got, ok)
		}
	}
	for _, role := range []domain.Role{domain.RoleSeeker, domain.RoleAdmin, "x"} {
		if _, ok := domain.TypeForRole(role); ok {
			t.Fatalf("TypeForRole(%s) allowed", role)
		}
	}
}

// TC-ORG-226: invitable roles and manager roles per organization type.
func TestTC_ORG_226_RolesPerType(t *testing.T) {
	invitable := map[domain.OrgType][]domain.MemberRole{
		domain.TypeCompany: {domain.MemberHR, domain.MemberRecruiter},
		domain.TypeCampus:  {domain.MemberCampusAdmin, domain.MemberStaff},
	}
	all := []domain.MemberRole{domain.MemberOwner, domain.MemberHR, domain.MemberRecruiter, domain.MemberCampusAdmin, domain.MemberStaff}
	for typ, ok := range invitable {
		for _, r := range all {
			want := false
			for _, o := range ok {
				want = want || o == r
			}
			if got := domain.CanInvite(typ, r); got != want {
				t.Errorf("CanInvite(%s, %s) = %v, want %v", typ, r, got, want)
			}
		}
	}
	managers := map[domain.OrgType][]domain.MemberRole{
		domain.TypeCompany: {domain.MemberOwner, domain.MemberHR},
		domain.TypeCampus:  {domain.MemberOwner, domain.MemberCampusAdmin},
	}
	for typ, ok := range managers {
		for _, r := range all {
			want := false
			for _, o := range ok {
				want = want || o == r
			}
			if got := domain.CanManage(typ, r); got != want {
				t.Errorf("CanManage(%s, %s) = %v, want %v", typ, r, got, want)
			}
		}
	}
}

// TC-ORG-221, TC-ORG-224: the campus type rejects company-only fields, and
// field rules hold for both types.
func TestTC_ORG_221_Validate(t *testing.T) {
	ok := domain.Organization{Type: domain.TypeCompany, Name: "Tech Startup", Website: ptr("https://tech.id"), EmployeeCount: ptr[int32](10), Industry: ptr("IT")}
	if err := domain.ValidateOrganization(ok); err != nil {
		t.Fatalf("valid company: %v", err)
	}
	campus := domain.Organization{Type: domain.TypeCampus, Name: "Universitas Indonesia", Website: ptr("http://ui.ac.id")}
	if err := domain.ValidateOrganization(campus); err != nil {
		t.Fatalf("valid campus: %v", err)
	}
	cases := []struct {
		name  string
		org   domain.Organization
		field string
		code  string
	}{
		{"blank name", domain.Organization{Type: domain.TypeCompany, Name: "  "}, "name", domain.CodeRequired},
		{"short name", domain.Organization{Type: domain.TypeCompany, Name: " a "}, "name", domain.CodeOutOfRange},
		{"ftp website", domain.Organization{Type: domain.TypeCompany, Name: "Tech", Website: ptr("ftp://x.id")}, "website", domain.CodeInvalidURL},
		{"relative website", domain.Organization{Type: domain.TypeCompany, Name: "Tech", Website: ptr("tech.id")}, "website", domain.CodeInvalidURL},
		{"campus industry", domain.Organization{Type: domain.TypeCampus, Name: "UI", Industry: ptr("Education")}, "industry", domain.CodeInvalidValue},
		{"campus employees", domain.Organization{Type: domain.TypeCampus, Name: "UI", EmployeeCount: ptr[int32](5)}, "employee_count", domain.CodeInvalidValue},
		{"campus culture", domain.Organization{Type: domain.TypeCampus, Name: "UI", Culture: &domain.Culture{Values: []string{"x"}}}, "culture", domain.CodeInvalidValue},
		{"campus benefits", domain.Organization{Type: domain.TypeCampus, Name: "UI", Benefits: []string{"x"}}, "benefits", domain.CodeInvalidValue},
		{"company academic", domain.Organization{Type: domain.TypeCompany, Name: "Tech", Academic: &domain.AcademicMetadata{}}, "academic_metadata", domain.CodeInvalidValue},
		{"newline in name", domain.Organization{Type: domain.TypeCompany, Name: "Tech\nStartup"}, "name", domain.CodeInvalidValue},
		{"control in city", domain.Organization{Type: domain.TypeCompany, Name: "Tech", City: ptr("Jakarta\r")}, "location_city", domain.CodeInvalidValue},
		{"blank benefit", domain.Organization{Type: domain.TypeCompany, Name: "Tech", Benefits: []string{"BPJS", " "}}, "benefits", domain.CodeRequired},
		{"duplicate culture value", domain.Organization{Type: domain.TypeCompany, Name: "Tech", Culture: &domain.Culture{Values: []string{"Open", "open "}}}, "culture.values", domain.CodeInvalidValue},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := fieldCode(t, domain.ValidateOrganization(tc.org), tc.field); got != tc.code {
				t.Fatalf("code = %s, want %s", got, tc.code)
			}
		})
	}
}

// TC-ORG-226: invitation emails are compared case-insensitively.
func TestTC_ORG_226_NormalizeEmail(t *testing.T) {
	if got := domain.NormalizeEmail("  HR@TechStartup.ID "); got != "hr@techstartup.id" {
		t.Fatalf("NormalizeEmail = %q", got)
	}
}

// TC-ORG-221: blank optional texts are stored as unset, texts are trimmed.
func TestTC_ORG_221_Normalize(t *testing.T) {
	o := domain.Organization{
		Name: "  Tech  ", Description: ptr("   "), Industry: ptr(" IT "), Website: ptr(""), City: ptr("Jakarta"),
		Culture:  &domain.Culture{Description: ptr(" \t ")},
		Academic: &domain.AcademicMetadata{Accreditation: ptr(" A ")},
	}
	domain.Normalize(&o)
	if o.Name != "Tech" || o.Description != nil || *o.Industry != "IT" || o.Website != nil || *o.City != "Jakarta" ||
		o.Culture.Description != nil || *o.Academic.Accreditation != "A" || o.Province != nil {
		t.Fatalf("normalized = %+v", o)
	}
}
