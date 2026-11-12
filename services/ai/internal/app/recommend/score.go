package recommend

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// The rule score (FR-602, ADR-0025 §2) is the sum of six deterministic
// parts, 100 in total:
//
//   - skills 45: required skills weigh 2 and nice-to-have skills 1, matched
//     by skill id; 45 × matched weight / total weight. A job that lists no
//     skills gets half (22.5).
//   - experience 20: level 10 (the preferred experience levels contain the
//     job's: 10, no preference: 5, else 0) plus years 10
//     (min(1, seeker years / experience_years_min) × 10, the full 10 when
//     the job asks for none). Seeker years are the summed duration of the
//     profile's experiences, current ones counted up to now and overlaps
//     counted once, in 365-day years.
//   - location 15: a remote job gets 15 when the seeker prefers remote and
//     10 otherwise; an on-site job gets 15 in the profile's city, 10 in its
//     province, 5 when the profile has no location, else 0.
//   - employment type 10: the preferred types contain the job's 10, no
//     preference 5, else 0.
//   - salary 5: the job's maximum reaches the preferred minimum 5, either
//     one unset 2.5, else 0.
//   - education 5: a word of at least 4 letters of an education's field of
//     study, other than generic ones such as "teknik" or "sistem", appears
//     in the job's title, description or requirements 5, any other
//     education 2, none 0.
const (
	weightSkills     = 45.0
	weightLevel      = 10.0
	weightYears      = 10.0
	weightLocation   = 15.0
	weightProvince   = 10.0
	weightRemote     = 10.0
	weightType       = 10.0
	weightSalary     = 5.0
	weightEducation  = 5.0
	educationOther   = 2.0
	minEducationWord = 4
	daysPerYear      = 365.0
)

// genericStudyWords are words of fields of study that say nothing about the
// subject ("Teknik Sipil" must not match "tim teknik"); they never count as
// an education match.
var genericStudyWords = map[string]bool{
	"teknik": true, "ilmu": true, "sistem": true, "manajemen": true, "studi": true, "program": true,
	"pendidikan": true, "sains": true, "terapan": true, "teknologi": true, "jurusan": true,
	"science": true, "sciences": true, "engineering": true, "studies": true, "technology": true,
	"management": true, "system": true, "systems": true, "applied": true, "education": true,
}

// Match is the rule-based match of one job.
type Match struct {
	Rule          float64
	Reasons       []domain.Reason
	MatchedSkills []string
	GapSkillIDs   []uuid.UUID
}

func same(a, b string) bool {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	return a != "" && strings.EqualFold(a, b)
}

// preferred scores a preference list: full when it contains v, half when
// empty, nothing otherwise.
func preferred(list []string, v string, full float64) (float64, bool) {
	if len(list) == 0 {
		return full / 2, false
	}
	if slices.Contains(list, v) {
		return full, true
	}
	return 0, false
}

// seekerYears is the time covered by the experiences in 365-day years;
// overlapping experiences count once.
func seekerYears(p Profile, now time.Time) float64 {
	type span struct{ from, to time.Time }
	var spans []span
	for _, e := range p.Experiences {
		end := e.End
		if e.Current || end.IsZero() {
			end = now
		}
		if !e.Start.IsZero() && end.After(e.Start) {
			spans = append(spans, span{e.Start, end})
		}
	}
	slices.SortFunc(spans, func(a, b span) int { return a.from.Compare(b.from) })
	days := 0.0
	var cur span
	for i, s := range spans {
		switch {
		case i == 0:
			cur = s
		case !s.from.After(cur.to):
			if s.to.After(cur.to) {
				cur.to = s.to
			}
		default:
			days += cur.to.Sub(cur.from).Hours() / 24
			cur = s
		}
	}
	if len(spans) > 0 {
		days += cur.to.Sub(cur.from).Hours() / 24
	}
	return days / daysPerYear
}

// words splits s into lower-case letter runs of at least n letters.
func words(s string, n int) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if utf8.RuneCountInString(w) >= n && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

func skillScore(p Profile, j Job, m *Match) float64 {
	have := make(map[uuid.UUID]string, len(p.Skills))
	for _, s := range p.Skills {
		have[s.ID] = s.Name
	}
	total, got := 0.0, 0.0
	var gapNice []uuid.UUID
	// Job de-duplicates each list but not across them: a skill listed as
	// both required and nice-to-have counts once, as required.
	seen := make(map[uuid.UUID]bool, len(j.RequiredSkills)+len(j.NiceSkills))
	for _, list := range []struct {
		ids    []uuid.UUID
		weight float64
	}{{j.RequiredSkills, 2}, {j.NiceSkills, 1}} {
		for _, id := range list.ids {
			if seen[id] {
				continue
			}
			seen[id] = true
			total += list.weight
			if name, ok := have[id]; ok {
				got += list.weight
				m.MatchedSkills = append(m.MatchedSkills, name)
				continue
			}
			if list.weight == 2 {
				m.GapSkillIDs = append(m.GapSkillIDs, id)
			} else {
				gapNice = append(gapNice, id)
			}
		}
	}
	m.GapSkillIDs = append(m.GapSkillIDs, gapNice...)
	if len(m.MatchedSkills) > 0 {
		m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonSkills, Values: slices.Clone(m.MatchedSkills)})
	}
	if total == 0 {
		return weightSkills / 2
	}
	return weightSkills * got / total
}

func locationScore(p Profile, j Job, m *Match) float64 {
	if j.IsRemote {
		if p.Preferences.Remote == nil || *p.Preferences.Remote {
			m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonRemote})
		}
		if p.Preferences.Remote != nil && *p.Preferences.Remote {
			return weightLocation
		}
		return weightRemote
	}
	switch {
	case same(p.City, j.City):
		m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonLocation, Values: []string{strings.TrimSpace(j.City)}})
		return weightLocation
	case same(p.Province, j.Province):
		m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonLocation, Values: []string{strings.TrimSpace(j.Province)}})
		return weightProvince
	case strings.TrimSpace(p.City) == "" && strings.TrimSpace(p.Province) == "":
		return weightLocation / 3
	}
	return 0
}

func experienceScore(p Profile, j Job, now time.Time, m *Match) float64 {
	level, ok := preferred(p.Preferences.ExperienceLevels, j.ExperienceLevel, weightLevel)
	if ok {
		m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonExperienceLevel, Values: []string{j.ExperienceLevel}})
	}
	if j.ExperienceYearsMin <= 0 {
		return level + weightYears
	}
	ratio := min(1, seekerYears(p, now)/float64(j.ExperienceYearsMin))
	if ratio >= 1 {
		m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonExperienceYears, Values: []string{fmt.Sprint(j.ExperienceYearsMin)}})
	}
	return level + ratio*weightYears
}

func educationScore(p Profile, j Job, m *Match) float64 {
	if len(p.Educations) == 0 {
		return 0
	}
	text := words(j.Title+" "+j.Description+" "+j.Requirements, 1)
	for _, e := range p.Educations {
		for _, w := range words(e.FieldOfStudy, minEducationWord) {
			if !genericStudyWords[w] && slices.Contains(text, w) {
				m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonEducation, Values: []string{strings.TrimSpace(e.FieldOfStudy)}})
				return weightEducation
			}
		}
	}
	return educationOther
}

// Score computes the rule-based match of a job against a profile at now.
func Score(p Profile, j Job, now time.Time) Match {
	var m Match
	score := skillScore(p, j, &m)
	score += locationScore(p, j, &m)
	score += experienceScore(p, j, now, &m)
	t, ok := preferred(p.Preferences.EmploymentTypes, j.EmploymentType, weightType)
	if ok {
		m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonEmploymentType, Values: []string{j.EmploymentType}})
	}
	score += t
	switch {
	case p.Preferences.SalaryMin <= 0 || j.SalaryMax <= 0:
		score += weightSalary / 2
	case j.SalaryMax >= p.Preferences.SalaryMin:
		m.Reasons = append(m.Reasons, domain.Reason{Kind: domain.ReasonSalary})
		score += weightSalary
	}
	score += educationScore(p, j, &m)
	m.Rule = min(100, max(0, score))
	return m
}

// ProfileHash fingerprints the matching inputs of a profile (ADR-0025 §5):
// any change to them regenerates the list. The order of the skills,
// educations and experiences does not matter.
func ProfileHash(p Profile) string {
	skills := make([]string, len(p.Skills))
	for i, s := range p.Skills {
		skills[i] = s.ID.String() + "|" + s.Name
	}
	edus := make([]string, len(p.Educations))
	for i, e := range p.Educations {
		edus[i] = e.Degree + "|" + e.FieldOfStudy
	}
	exps := make([]string, len(p.Experiences))
	for i, e := range p.Experiences {
		exps[i] = fmt.Sprintf("%s|%s|%s|%t", e.Position, e.Start.Format(time.DateOnly), e.End.Format(time.DateOnly), e.Current)
	}
	types, levels := slices.Clone(p.Preferences.EmploymentTypes), slices.Clone(p.Preferences.ExperienceLevels)
	industries := slices.Clone(p.Preferences.Industries)
	campuses := make([]string, len(p.Campuses))
	for i, c := range p.Campuses {
		campuses[i] = c.String()
	}
	for _, l := range [][]string{skills, edus, exps, types, levels, industries, campuses} {
		slices.Sort(l)
	}
	remote := "unset"
	if p.Preferences.Remote != nil {
		remote = fmt.Sprint(*p.Preferences.Remote)
	}
	b, _ := json.Marshal([]any{
		p.Headline, strings.ToLower(strings.TrimSpace(p.City)), strings.ToLower(strings.TrimSpace(p.Province)),
		skills, edus, exps, types, levels, industries, campuses, p.Preferences.SalaryMin, p.Preferences.SalaryMax, remote,
	})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

type phrase struct{ id, en string }

func (p phrase) in(lang domain.Language) string {
	if lang == domain.LangEN {
		return p.en
	}
	return p.id
}

var (
	reasonText = map[string]phrase{
		domain.ReasonSkills:          {"Skill cocok: %s", "Skills match: %s"},
		domain.ReasonLocation:        {"Lokasi cocok: %s", "Location match: %s"},
		domain.ReasonRemote:          {"Bisa bekerja remote", "Remote work"},
		domain.ReasonExperienceLevel: {"Level pengalaman cocok: %s", "Experience level match: %s"},
		domain.ReasonExperienceYears: {"Pengalaman memenuhi syarat minimal %s tahun", "Experience meets the %s-year minimum"},
		domain.ReasonEmploymentType:  {"Jenis pekerjaan cocok: %s", "Employment type match: %s"},
		domain.ReasonSalary:          {"Gaji sesuai ekspektasimu", "Salary meets your expectation"},
		domain.ReasonEducation:       {"Pendidikan relevan: %s", "Education match: %s"},
		domain.ReasonSemantic:        {"Profilmu sangat relevan dengan peran ini", "Your profile is closely related to this role"},
	}
	valueText = map[string]phrase{
		"internship":  {"magang", "internship"},
		"entry_level": {"entry level", "entry-level"},
		"full_time":   {"penuh waktu", "full-time"},
		"part_time":   {"paruh waktu", "part-time"},
		"contract":    {"kontrak", "contract"},
		"freelance":   {"freelance", "freelance"},
	}
)

// RenderReason writes a reason as a sentence in lang (ADR-0025 §4).
func RenderReason(r domain.Reason, lang domain.Language) string {
	p, ok := reasonText[r.Kind]
	if !ok {
		return ""
	}
	format := p.in(lang)
	if !strings.Contains(format, "%s") {
		return format
	}
	vals := make([]string, len(r.Values))
	for i, v := range r.Values {
		if t, ok := valueText[v]; ok && (r.Kind == domain.ReasonExperienceLevel || r.Kind == domain.ReasonEmploymentType) {
			v = t.in(lang)
		}
		vals[i] = v
	}
	return fmt.Sprintf(format, strings.Join(vals, ", "))
}
