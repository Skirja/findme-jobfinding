package recommend_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

var (
	now = time.Date(2026, 11, 12, 8, 0, 0, 0, time.UTC)

	skSvelte    = uuid.MustParse("00000000-0000-7000-8000-000000000001")
	skTS        = uuid.MustParse("00000000-0000-7000-8000-000000000002")
	skGo        = uuid.MustParse("00000000-0000-7000-8000-000000000003")
	skSvelteKit = uuid.MustParse("00000000-0000-7000-8000-000000000004")
	skTailwind  = uuid.MustParse("00000000-0000-7000-8000-000000000005")
	skPostgres  = uuid.MustParse("00000000-0000-7000-8000-000000000006")

	orgA = uuid.MustParse("00000000-0000-7000-8000-0000000000a1")
	orgB = uuid.MustParse("00000000-0000-7000-8000-0000000000b1")
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// fixtureProfile is a frontend internship seeker in Jakarta with six months
// (184 days) of experience.
func fixtureProfile() recommend.Profile {
	return recommend.Profile{
		Exists: true, Headline: "Frontend developer", City: "Jakarta", Province: "DKI Jakarta",
		Skills:      []recommend.Skill{{ID: skSvelte, Name: "Svelte"}, {ID: skTS, Name: "TypeScript"}, {ID: skGo, Name: "Go"}},
		Educations:  []recommend.Education{{Degree: "S1", FieldOfStudy: "Teknik Informatika"}},
		Experiences: []recommend.Experience{{Position: "Frontend Intern", Start: date(2025, 5, 1), End: date(2025, 11, 1)}},
		Preferences: recommend.Preferences{
			EmploymentTypes: []string{"internship"}, ExperienceLevels: []string{"internship"}, SalaryMin: 3_000_000,
		},
	}
}

// jobA fits the profile well: same city, type and level, two of three
// required skills, salary above the minimum, "informatika" in the text.
func jobA() recommend.Job {
	return recommend.Job{
		ID: uuid.MustParse("00000000-0000-7000-8000-00000000a001"), OrganizationID: orgA,
		Slug: "frontend-intern", Title: "Frontend Intern",
		Description:    "Bangun UI untuk mahasiswa informatika.",
		EmploymentType: "internship", ExperienceLevel: "internship", City: "Jakarta", Province: "DKI Jakarta",
		SalaryMin: 3_000_000, SalaryMax: 5_000_000,
		RequiredSkills: []uuid.UUID{skSvelte, skTS, skSvelteKit}, NiceSkills: []uuid.UUID{skTailwind},
	}
}

// jobB fits poorly: other city and province, full time, entry level, one
// year of experience, no salary.
func jobB() recommend.Job {
	return recommend.Job{
		ID: uuid.MustParse("00000000-0000-7000-8000-00000000b001"), OrganizationID: orgB,
		Slug: "backend-developer", Title: "Backend Developer", Description: "Membangun API.",
		EmploymentType: "full_time", ExperienceLevel: "entry_level", City: "Bandung", Province: "Jawa Barat",
		ExperienceYearsMin: 1, RequiredSkills: []uuid.UUID{skGo, skPostgres},
	}
}

// jobC is remote with no skills listed.
func jobC() recommend.Job {
	return recommend.Job{
		ID: uuid.MustParse("00000000-0000-7000-8000-00000000c001"), OrganizationID: orgB,
		Slug: "data-entry", Title: "Data Entry", Description: "Input data.",
		EmploymentType: "contract", ExperienceLevel: "entry_level", IsRemote: true,
	}
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }

func kinds(rs []domain.Reason) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Kind
	}
	return out
}

// TC-AI-602: the rule score is deterministic for fixture profiles and jobs
// (ADR-0025 §2).
func TestTC_AI_602_DeterministicScore(t *testing.T) {
	p := fixtureProfile()
	cases := []struct {
		name string
		job  recommend.Job
		want float64
	}{
		// skills 45×4/7 + experience 10+10 + location 15 + type 10 + salary 5 + education 5.
		{"good fit", jobA(), 80.71},
		// skills 45×2/4 + experience 0 + 10×184/365 + location 0 + type 0 + salary 2.5 + education 2.
		{"poor fit", jobB(), 32.04},
		// skills 22.5 (none listed) + experience 0+10 + remote 10 + type 0 + salary 2.5 + education 2.
		{"remote without skills", jobC(), 47.0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := recommend.Score(p, c.job, now)
			if got := round2(m.Rule); got != c.want {
				t.Fatalf("score %v, want %v", got, c.want)
			}
			if again := recommend.Score(p, c.job, now); again.Rule != m.Rule {
				t.Fatalf("score not deterministic: %v vs %v", again.Rule, m.Rule)
			}
			if m.Rule < 0 || m.Rule > 100 {
				t.Fatalf("score out of range: %v", m.Rule)
			}
		})
	}
}

// TC-AI-602: preferences that are not set give the neutral half credit.
func TestTC_AI_602_NeutralWithoutPreferences(t *testing.T) {
	p := recommend.Profile{Exists: true}
	j := jobA()
	j.Description = ""
	// skills 0 + level 5 + years 10 + no location 5 + type 5 + salary 2.5 + education 0.
	if got := round2(recommend.Score(p, j, now).Rule); got != 27.5 {
		t.Fatalf("score %v, want 27.5", got)
	}
	remote := true
	p.Preferences.Remote = &remote
	// A remote job for a seeker who prefers remote gets the full 15.
	if got := round2(recommend.Score(p, jobC(), now).Rule); got != 22.5+5+10+15+5+2.5 {
		t.Fatalf("remote score %v", got)
	}
}

// TC-AI-603: the reasons name the skills, the location and the experience
// level that fit.
func TestTC_AI_603_Reasons(t *testing.T) {
	m := recommend.Score(fixtureProfile(), jobA(), now)
	got := kinds(m.Reasons)
	for _, k := range []string{domain.ReasonSkills, domain.ReasonLocation, domain.ReasonExperienceLevel, domain.ReasonEmploymentType, domain.ReasonSalary, domain.ReasonEducation} {
		if !slices.Contains(got, k) {
			t.Fatalf("reason %s missing: %v", k, got)
		}
	}
	if m.Reasons[0].Kind != domain.ReasonSkills || !slices.Equal(m.Reasons[0].Values, []string{"Svelte", "TypeScript"}) {
		t.Fatalf("skills reason first with the matched names: %+v", m.Reasons[0])
	}
	for _, r := range m.Reasons {
		if r.Kind == domain.ReasonLocation && !slices.Equal(r.Values, []string{"Jakarta"}) {
			t.Fatalf("location reason %+v", r)
		}
	}
	if b := kinds(recommend.Score(fixtureProfile(), jobB(), now).Reasons); slices.Contains(b, domain.ReasonLocation) || slices.Contains(b, domain.ReasonEmploymentType) {
		t.Fatalf("a poor fit must not claim location or type: %v", b)
	}
	if c := kinds(recommend.Score(fixtureProfile(), jobC(), now).Reasons); !slices.Contains(c, domain.ReasonRemote) {
		t.Fatalf("remote reason missing: %v", c)
	}
}

// TC-AI-603: reasons render in Indonesian and English.
func TestTC_AI_603_RenderedReasons(t *testing.T) {
	r := domain.Reason{Kind: domain.ReasonSkills, Values: []string{"Svelte", "TypeScript"}}
	en := recommend.RenderReason(r, domain.LangEN)
	id := recommend.RenderReason(r, domain.LangID)
	if !strings.Contains(en, "Svelte, TypeScript") || !strings.HasPrefix(en, "Skills match") {
		t.Fatalf("en %q", en)
	}
	if !strings.Contains(id, "Svelte, TypeScript") || en == id {
		t.Fatalf("id %q", id)
	}
	for _, k := range []string{domain.ReasonLocation, domain.ReasonRemote, domain.ReasonExperienceLevel, domain.ReasonExperienceYears, domain.ReasonEmploymentType, domain.ReasonSalary, domain.ReasonEducation, domain.ReasonSemantic} {
		r := domain.Reason{Kind: k, Values: []string{"x"}}
		if recommend.RenderReason(r, domain.LangEN) == "" || recommend.RenderReason(r, domain.LangID) == "" {
			t.Fatalf("reason %s has no text", k)
		}
	}
}

// TC-AI-604: matched skills are the job's skills on the profile; gap
// skills are the missing required ones, then the missing nice-to-have ones.
func TestTC_AI_604_MatchedAndGapSkills(t *testing.T) {
	m := recommend.Score(fixtureProfile(), jobA(), now)
	if !slices.Equal(m.MatchedSkills, []string{"Svelte", "TypeScript"}) {
		t.Fatalf("matched %v", m.MatchedSkills)
	}
	if !slices.Equal(m.GapSkillIDs, []uuid.UUID{skSvelteKit, skTailwind}) {
		t.Fatalf("gap %v", m.GapSkillIDs)
	}
}

// TC-AI-606: the profile hash changes with every matching input and not
// with the order of skills.
func TestTC_AI_606_ProfileHash(t *testing.T) {
	base := fixtureProfile()
	h := recommend.ProfileHash(base)
	if h == "" || h != recommend.ProfileHash(fixtureProfile()) {
		t.Fatal("hash must be stable")
	}
	swapped := fixtureProfile()
	swapped.Skills[0], swapped.Skills[1] = swapped.Skills[1], swapped.Skills[0]
	if recommend.ProfileHash(swapped) != h {
		t.Fatal("skill order must not matter")
	}
	changes := []func(*recommend.Profile){
		func(p *recommend.Profile) { p.City = "Bandung" },
		func(p *recommend.Profile) { p.Skills = p.Skills[:2] },
		func(p *recommend.Profile) { p.Preferences.SalaryMin = 1 },
		func(p *recommend.Profile) { p.Educations[0].FieldOfStudy = "Hukum" },
		func(p *recommend.Profile) { p.Experiences = nil },
		func(p *recommend.Profile) { p.Headline = "Data analyst" },
		func(p *recommend.Profile) { p.Preferences.Industries = []string{"finance"} },
		func(p *recommend.Profile) { p.Campuses = []uuid.UUID{orgA} },
	}
	for i, ch := range changes {
		p := fixtureProfile()
		ch(&p)
		if recommend.ProfileHash(p) == h {
			t.Fatalf("change %d not detected", i)
		}
	}
}

// TC-AI-602: overlapping experiences count once toward the years of
// experience.
func TestTC_AI_602_OverlappingExperienceCountsOnce(t *testing.T) {
	p := fixtureProfile()
	// Two overlapping half-year roles cover 184 days, not 368.
	p.Experiences = []recommend.Experience{
		{Position: "A", Start: date(2025, 5, 1), End: date(2025, 11, 1)},
		{Position: "B", Start: date(2025, 5, 1), End: date(2025, 11, 1)},
	}
	if got := round2(recommend.Score(p, jobB(), now).Rule); got != 32.04 {
		t.Fatalf("score %v, want 32.04", got)
	}
}

// TC-AI-602, TC-AI-604: a skill listed as both required and nice-to-have
// counts once, as required, and its name appears once.
func TestTC_AI_604_SkillInBothListsCountsOnce(t *testing.T) {
	j := jobA()
	j.NiceSkills = append(j.NiceSkills, skSvelte, skSvelteKit)
	m := recommend.Score(fixtureProfile(), j, now)
	if !slices.Equal(m.MatchedSkills, []string{"Svelte", "TypeScript"}) {
		t.Fatalf("matched %v", m.MatchedSkills)
	}
	if !slices.Equal(m.GapSkillIDs, []uuid.UUID{skSvelteKit, skTailwind}) {
		t.Fatalf("gap %v", m.GapSkillIDs)
	}
	if got := round2(m.Rule); got != 80.71 {
		t.Fatalf("score %v, want the jobA score 80.71", got)
	}
}

// TC-AI-603: generic words of a field of study ("teknik") are not an
// education match.
func TestTC_AI_603_GenericStudyWordsDoNotMatch(t *testing.T) {
	p := fixtureProfile()
	p.Educations = []recommend.Education{{Degree: "S1", FieldOfStudy: "Teknik Sipil"}}
	j := jobB()
	j.Description = "Bergabung dengan tim teknik kami."
	m := recommend.Score(p, j, now)
	if slices.Contains(kinds(m.Reasons), domain.ReasonEducation) {
		t.Fatalf("generic word matched: %v", m.Reasons)
	}
	j.Description = "Proyek infrastruktur sipil."
	if !slices.Contains(kinds(recommend.Score(p, j, now).Reasons), domain.ReasonEducation) {
		t.Fatal("the subject word must still match")
	}
}
