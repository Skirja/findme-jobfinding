package domain

import (
	"errors"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func date(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

// TC-USER-203: profile completeness is the weighted sum of SRS §3.2
// (FR-203): full_name 10, headline 10, bio 10, phone 5, location 5,
// avatar 10, educations 15, experiences 10, at least 3 skills 15, resume 10.
func TestTC_USER_203_Completeness(t *testing.T) {
	full := Profile{
		FullName: "Budi", Headline: ptr("CS"), Bio: ptr("bio"), Phone: ptr("+628123456789"),
		LocationCity: ptr("Bandung"), LocationProvince: ptr("Jawa Barat"), AvatarKey: ptr("user/avatar/x"),
	}
	all := Counts{Educations: 1, Experiences: 2, Skills: 3, Resumes: 1}
	cases := []struct {
		name string
		p    Profile
		c    Counts
		want int
	}{
		{"empty", Profile{}, Counts{}, 0},
		{"name only", Profile{FullName: "Budi"}, Counts{}, 10},
		{"blank strings do not count", Profile{FullName: "  ", Headline: ptr(" "), Bio: ptr("")}, Counts{}, 0},
		{"everything", full, all, 100},
		{"two skills are not enough", full, Counts{Educations: 1, Experiences: 1, Skills: 2, Resumes: 1}, 85},
		{"city without province", Profile{LocationCity: ptr("Bandung")}, Counts{}, 0},
		{"lists only", Profile{}, all, 50},
		{"avatar only", Profile{AvatarKey: ptr("k")}, Counts{}, 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Completeness(tc.p, tc.c); got != tc.want {
				t.Fatalf("Completeness = %d, want %d", got, tc.want)
			}
		})
	}
}

// TC-USER-203: the completeness items are the FR-203 components in the SRS
// order with their weights; the weights sum to 100 and the completed
// weights sum to the completeness score (U4 dashboard missions).
func TestTC_USER_203_CompletenessItems(t *testing.T) {
	full := Profile{
		FullName: "Budi", Headline: ptr("CS"), Bio: ptr("bio"), Phone: ptr("+628123456789"),
		LocationCity: ptr("Bandung"), LocationProvince: ptr("Jawa Barat"), AvatarKey: ptr("user/avatar/x"),
	}
	all := Counts{Educations: 1, Experiences: 2, Skills: 3, Resumes: 1}
	wantKeys := []CompletenessKey{
		"full_name", "headline", "bio", "phone", "location", "avatar", "education", "experience", "skills", "resume",
	}
	wantWeights := []int{10, 10, 10, 5, 5, 10, 15, 10, 15, 10}
	cases := []struct {
		name      string
		p         Profile
		c         Counts
		completed []CompletenessKey
		score     int
	}{
		{"empty", Profile{}, Counts{}, nil, 0},
		{"partial", Profile{FullName: "Budi", LocationCity: ptr("Bandung"), AvatarKey: ptr("k")},
			Counts{Educations: 1, Skills: 2}, []CompletenessKey{"full_name", "avatar", "education"}, 35},
		{"full", full, all, wantKeys, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items := CompletenessItems(tc.p, tc.c)
			if len(items) != len(wantKeys) {
				t.Fatalf("items = %+v, want %d", items, len(wantKeys))
			}
			total, done := 0, 0
			var completed []CompletenessKey
			for i, it := range items {
				if it.Key != wantKeys[i] || it.Weight != wantWeights[i] {
					t.Fatalf("item %d = %+v, want %s/%d", i, it, wantKeys[i], wantWeights[i])
				}
				total += it.Weight
				if it.Completed {
					done += it.Weight
					completed = append(completed, it.Key)
				}
			}
			if total != 100 {
				t.Fatalf("weights sum to %d, want 100", total)
			}
			if done != tc.score || done != Completeness(tc.p, tc.c) || CompletenessScore(items) != tc.score {
				t.Fatalf("completed weights = %d, Completeness = %d, want %d", done, Completeness(tc.p, tc.c), tc.score)
			}
			if len(completed) != len(tc.completed) {
				t.Fatalf("completed = %v, want %v", completed, tc.completed)
			}
			for i := range completed {
				if completed[i] != tc.completed[i] {
					t.Fatalf("completed = %v, want %v", completed, tc.completed)
				}
			}
		})
	}
}

func fieldCodes(t *testing.T, err error) map[string]string {
	t.Helper()
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want *ValidationError, got %v", err)
	}
	out := map[string]string{}
	for _, f := range ve.Fields {
		out[f.Field] = f.Code
	}
	return out
}

// TC-USER-204: education dates and GPA (FR-204).
func TestTC_USER_204_ValidateEducation(t *testing.T) {
	ok := EducationFields{Institution: "UI", Degree: "S1", StartDate: date("2023-08-01"), IsCurrent: true, GPA: ptr("3.75")}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid education: %v", err)
	}
	ended := ok
	ended.IsCurrent, ended.EndDate = false, ptr(date("2027-07-01"))
	if err := ended.Validate(); err != nil {
		t.Fatalf("finished education: %v", err)
	}

	cases := []struct {
		name  string
		edit  func(*EducationFields)
		field string
		code  string
	}{
		{"current with end date", func(e *EducationFields) { e.EndDate = ptr(date("2024-01-01")) }, "end_date", "must_be_null"},
		{"finished without end date", func(e *EducationFields) { e.IsCurrent = false }, "end_date", "required"},
		{"end before start", func(e *EducationFields) { e.IsCurrent, e.EndDate = false, ptr(date("2023-07-31")) }, "end_date", "date_range"},
		{"gpa above 4", func(e *EducationFields) { e.GPA = ptr("4.01") }, "gpa", "out_of_range"},
		{"gpa not a number", func(e *EducationFields) { e.GPA = ptr("A") }, "gpa", "invalid_format"},
		{"unknown degree", func(e *EducationFields) { e.Degree = "PhD" }, "degree", "invalid_value"},
		{"blank institution", func(e *EducationFields) { e.Institution = " " }, "institution", "required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := ok
			tc.edit(&e)
			if got := fieldCodes(t, e.Validate())[tc.field]; got != tc.code {
				t.Fatalf("%s code = %q, want %q", tc.field, got, tc.code)
			}
		})
	}
}

// TC-USER-205: experience dates, type and achievements (FR-205).
func TestTC_USER_205_ValidateExperience(t *testing.T) {
	ok := ExperienceFields{CompanyName: "Tokopedia", Position: "Intern", EmploymentType: "internship",
		StartDate: date("2025-06-01"), EndDate: ptr(date("2025-08-31")), Achievements: []string{"Shipped"}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid experience: %v", err)
	}
	bad := ok
	bad.EndDate = ptr(date("2025-05-01"))
	if got := fieldCodes(t, bad.Validate())["end_date"]; got != "date_range" {
		t.Fatalf("end_date code = %q", got)
	}
	bad = ok
	bad.EmploymentType = "contract"
	if got := fieldCodes(t, bad.Validate())["employment_type"]; got != "invalid_value" {
		t.Fatalf("employment_type code = %q", got)
	}
	bad = ok
	bad.Achievements = []string{"ok", " "}
	if got := fieldCodes(t, bad.Validate())["achievements[1]"]; got != "required" {
		t.Fatalf("achievements code = %q", got)
	}
}

// TC-USER-210: portfolio links must be absolute http(s) URLs (FR-210).
func TestTC_USER_210_ValidatePortfolio(t *testing.T) {
	ok := PortfolioFields{Title: "Site", URL: "https://budi.dev", Type: "website"}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid portfolio: %v", err)
	}
	for _, u := range []string{"javascript:alert(1)", "budi.dev", "ftp://x.y/z", "https://"} {
		p := ok
		p.URL = u
		if got := fieldCodes(t, p.Validate())["url"]; got != "invalid_url" {
			t.Fatalf("url %q code = %q", u, got)
		}
	}
	p := ok
	p.Type = "dribbble"
	if got := fieldCodes(t, p.Validate())["type"]; got != "invalid_value" {
		t.Fatalf("type code = %q", got)
	}
}

// TC-USER-214 / TC-USER-213: preferences and profile fields (FR-213, FR-214).
func TestTC_USER_214_ValidateProfileFields(t *testing.T) {
	ok := ProfileFields{FullName: "Budi", Language: "id", Phone: ptr("+628123456789"),
		Preferences: Preferences{SalaryMin: ptr(int64(5_000_000)), SalaryMax: ptr(int64(10_000_000)),
			EmploymentType: []string{"internship"}, ExperienceLevel: []string{"entry_level"}}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid fields: %v", err)
	}
	cases := []struct {
		name  string
		edit  func(*ProfileFields)
		field string
		code  string
	}{
		{"salary max below min", func(p *ProfileFields) { p.Preferences.SalaryMax = ptr(int64(1)) }, "preferences.salary_max", "salary_range"},
		{"blank name", func(p *ProfileFields) { p.FullName = "  " }, "full_name", "required"},
		{"phone not +62", func(p *ProfileFields) { p.Phone = ptr("08123456789") }, "phone", "invalid_format"},
		{"unknown language", func(p *ProfileFields) { p.Language = "fr" }, "language", "invalid_value"},
		{"unknown employment type", func(p *ProfileFields) { p.Preferences.EmploymentType = []string{"gig"} }, "preferences.employment_type", "invalid_value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := ok
			tc.edit(&p)
			if got := fieldCodes(t, p.Validate())[tc.field]; got != tc.code {
				t.Fatalf("%s code = %q, want %q", tc.field, got, tc.code)
			}
		})
	}
}

// TC-USER-211: a video CV is at most 60 seconds (FR-211).
func TestTC_USER_211_VideoDuration(t *testing.T) {
	for d, want := range map[int]bool{0: false, 1: true, 60: true, 61: false} {
		if got := ValidVideoDuration(d); got != want {
			t.Fatalf("ValidVideoDuration(%d) = %v, want %v", d, got, want)
		}
	}
}
