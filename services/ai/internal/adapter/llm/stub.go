package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Stub is a deterministic provider for tests and local development
// (AI_PROVIDER=stub, ADR-0024 §1). It reads the prompt's JSON input and
// answers from a small built-in role catalog: the same input always gives
// the same answer, which always matches the prompt schema.
type Stub struct{}

var _ Provider = Stub{}

type stubSkill struct {
	name string
	url  string
}

type stubRole struct {
	title   string
	aliases []string
	skills  []stubSkill
}

var (
	skHTML     = stubSkill{"HTML", "https://developer.mozilla.org/docs/Web/HTML"}
	skCSS      = stubSkill{"CSS", "https://developer.mozilla.org/docs/Web/CSS"}
	skJS       = stubSkill{"JavaScript", "https://developer.mozilla.org/docs/Web/JavaScript"}
	skTS       = stubSkill{"TypeScript", "https://www.typescriptlang.org/docs/"}
	skReact    = stubSkill{"React", "https://react.dev/learn"}
	skSvelte   = stubSkill{"Svelte", "https://svelte.dev/tutorial"}
	skGit      = stubSkill{"Git", "https://git-scm.com/doc"}
	skTesting  = stubSkill{"Testing", "https://vitest.dev/guide/"}
	skA11y     = stubSkill{"Accessibility", "https://www.w3.org/WAI/fundamentals/"}
	skREST     = stubSkill{"REST API", "https://developer.mozilla.org/docs/Web/HTTP"}
	skGo       = stubSkill{"Go", "https://go.dev/doc/"}
	skSQL      = stubSkill{"SQL", "https://www.postgresql.org/docs/current/tutorial.html"}
	skPostgres = stubSkill{"PostgreSQL", "https://www.postgresql.org/docs/"}
	skDocker   = stubSkill{"Docker", "https://docs.docker.com/get-started/"}
	skLinux    = stubSkill{"Linux", "https://ubuntu.com/tutorials/command-line-for-beginners"}
	skRedis    = stubSkill{"Redis", "https://redis.io/docs/latest/"}
	skPython   = stubSkill{"Python", "https://docs.python.org/3/tutorial/"}
	skExcel    = stubSkill{"Excel", "https://support.microsoft.com/excel"}
	skPandas   = stubSkill{"Pandas", "https://pandas.pydata.org/docs/getting_started/"}
	skStats    = stubSkill{"Statistics", "https://www.khanacademy.org/math/statistics-probability"}
	skViz      = stubSkill{"Data Visualization", "https://www.tableau.com/learn/training"}
	skML       = stubSkill{"Machine Learning", "https://developers.google.com/machine-learning/crash-course"}
	skKotlin   = stubSkill{"Kotlin", "https://kotlinlang.org/docs/home.html"}
	skFlutter  = stubSkill{"Flutter", "https://docs.flutter.dev/"}
	skDart     = stubSkill{"Dart", "https://dart.dev/guides"}
	skSwift    = stubSkill{"Swift", "https://www.swift.org/documentation/"}
	skFirebase = stubSkill{"Firebase", "https://firebase.google.com/docs"}
	skFigma    = stubSkill{"Figma", "https://help.figma.com/"}
	skResearch = stubSkill{"User Research", "https://www.nngroup.com/topic/user-research/"}
	skWire     = stubSkill{"Wireframing", "https://www.nngroup.com/articles/wireflows/"}
	skProto    = stubSkill{"Prototyping", "https://help.figma.com/hc/en-us/categories/360002051613"}
	skDesignSy = stubSkill{"Design Systems", "https://m3.material.io/"}
	skUsabil   = stubSkill{"Usability Testing", "https://www.nngroup.com/articles/usability-testing-101/"}
	skSEO      = stubSkill{"SEO", "https://developers.google.com/search/docs/fundamentals/seo-starter-guide"}
	skCopy     = stubSkill{"Copywriting", "https://www.hubspot.com/copywriting"}
	skSocial   = stubSkill{"Social Media Marketing", "https://www.facebook.com/business/learn"}
	skGA       = stubSkill{"Google Analytics", "https://support.google.com/analytics"}
	skContent  = stubSkill{"Content Strategy", "https://www.semrush.com/blog/content-strategy/"}
	skCanva    = stubSkill{"Canva", "https://www.canva.com/designschool/"}
	skK8s      = stubSkill{"Kubernetes", "https://kubernetes.io/docs/tutorials/"}
	skCICD     = stubSkill{"CI/CD", "https://docs.github.com/actions"}
	skTerraf   = stubSkill{"Terraform", "https://developer.hashicorp.com/terraform/tutorials"}
	skNet      = stubSkill{"Networking", "https://www.cloudflare.com/learning/"}
	skComm     = stubSkill{"Communication", "https://www.coursera.org/learn/wharton-communication-skills"}
	skTeam     = stubSkill{"Teamwork", "https://www.atlassian.com/team-playbook"}
	skProblem  = stubSkill{"Problem Solving", "https://www.mindtools.com/a2j08rt/problem-solving"}
	skOffice   = stubSkill{"Microsoft Office", "https://support.microsoft.com/training"}
	skEnglish  = stubSkill{"English", "https://learnenglish.britishcouncil.org/"}
	skTime     = stubSkill{"Time Management", "https://www.mindtools.com/arb6g5n/time-management"}
)

// stubRoles is matched in order, so the more specific roles come first.
var stubRoles = []stubRole{
	{"Fullstack Developer", []string{"fullstack", "full-stack", "full stack"},
		[]stubSkill{skJS, skTS, skHTML, skCSS, skSQL, skREST, skGit, skDocker, skTesting}},
	{"DevOps Engineer", []string{"devops", "cloud", "sre", "infrastructure", "platform engineer"},
		[]stubSkill{skLinux, skDocker, skK8s, skCICD, skTerraf, skGit, skNet}},
	{"Mobile Developer", []string{"mobile", "android", "ios", "flutter"},
		[]stubSkill{skKotlin, skFlutter, skDart, skSwift, skREST, skGit, skFirebase}},
	{"Frontend Developer", []string{"frontend", "front-end", "front end", "web developer", "react", "svelte", "ui developer"},
		[]stubSkill{skHTML, skCSS, skJS, skTS, skReact, skSvelte, skGit, skTesting, skA11y, skREST}},
	{"Backend Developer", []string{"backend", "back-end", "back end", "server", "api", "golang", "go developer", "java developer", "node"},
		[]stubSkill{skGo, skSQL, skPostgres, skREST, skDocker, skGit, skLinux, skTesting, skRedis}},
	{"Data Analyst", []string{"data", "analyst", "scientist", "machine learning", "business intelligence"},
		[]stubSkill{skSQL, skPython, skExcel, skPandas, skStats, skViz, skML, skGit}},
	{"UI/UX Designer", []string{"ui/ux", "ux", "ui", "designer", "design"},
		[]stubSkill{skFigma, skResearch, skWire, skProto, skDesignSy, skUsabil}},
	{"Digital Marketing", []string{"marketing", "seo", "content", "social media"},
		[]stubSkill{skSEO, skCopy, skSocial, skGA, skContent, skCanva}},
}

var generalRole = stubRole{"Entry-level Professional", nil, []stubSkill{skComm, skTeam, skProblem, skOffice, skEnglish, skTime}}

var generalResources = []map[string]string{
	{"type": "doc", "title": "roadmap.sh", "url": "https://roadmap.sh/"},
	{"type": "course", "title": "freeCodeCamp", "url": "https://www.freecodecamp.org/learn/"},
	{"type": "course", "title": "Dicoding Academy", "url": "https://www.dicoding.com/academies"},
}

// hasWord reports whether s contains w with non-letter boundaries.
func hasWord(s, w string) bool {
	for from := 0; ; {
		i := strings.Index(s[from:], w)
		if i < 0 {
			return false
		}
		start, end := from+i, from+i+len(w)
		before := start == 0 || !unicode.IsLetter(rune(s[start-1]))
		after := end == len(s) || !unicode.IsLetter(rune(s[end]))
		if before && after {
			return true
		}
		from = start + 1
	}
}

func roleFor(target string) stubRole {
	t := strings.ToLower(target)
	for _, r := range stubRoles {
		for _, a := range r.aliases {
			if hasWord(t, a) {
				return r
			}
		}
	}
	return generalRole
}

// roleOfText picks the role whose skills occur most in a resume.
func roleOfText(text string) stubRole {
	t := strings.ToLower(text)
	best, bestN := generalRole, 0
	for _, r := range stubRoles {
		n := 0
		for _, s := range r.skills {
			if hasWord(t, strings.ToLower(s.name)) {
				n++
			}
		}
		if n > bestN {
			best, bestN = r, n
		}
	}
	return best
}

type stubText struct{ id, en string }

func (s stubText) in(lang string) string {
	if lang == string(domain.LangEN) {
		return s.en
	}
	return s.id
}

func priorityOf(i int) (string, stubText) {
	switch {
	case i < 3:
		return "high", stubText{"4 minggu", "4 weeks"}
	case i < 6:
		return "medium", stubText{"2 minggu", "2 weeks"}
	}
	return "low", stubText{"1 minggu", "1 week"}
}

type stubInput struct {
	Language      string   `json:"language"`
	ResumeText    string   `json:"resume_text"`
	ProfileSkills []string `json:"profile_skills"`
	TargetRole    string   `json:"target_role"`
	CurrentSkills []struct {
		Name string `json:"name"`
	} `json:"current_skills"`
}

// Complete implements Provider.
func (Stub) Complete(ctx context.Context, p domain.Prompt, _ string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var in stubInput
	if err := json.Unmarshal([]byte(p.User), &in); err != nil {
		return "", fmt.Errorf("%w: stub input: %w", domain.ErrLLMFailed, err)
	}
	var out any
	switch p.Name {
	case domain.PromptResumeAnalysis:
		out = stubResume(in)
	case domain.PromptCareerGuide:
		out = stubCareer(in)
	case domain.PromptSkillGap:
		out = map[string]any{"required_skills": requiredSkills(roleFor(in.TargetRole), in.Language)}
	case domain.PromptJobMatch:
		m, err := stubJobMatch(p.User)
		if err != nil {
			return "", err
		}
		out = m
	case domain.PromptAssessmentQuestions:
		q, err := stubAssessment(p.User)
		if err != nil {
			return "", err
		}
		out = q
	case domain.PromptJobDescription:
		d, err := stubJobDescription(p.User)
		if err != nil {
			return "", err
		}
		out = d
	default:
		return "", fmt.Errorf("%w: stub has no answer for %s", domain.ErrLLMFailed, p.Name)
	}
	b, err := json.Marshal(out)
	return string(b), err
}

func requiredSkills(r stubRole, lang string) []map[string]string {
	out := make([]map[string]string, len(r.skills))
	for i, s := range r.skills {
		pr, t := priorityOf(i)
		out[i] = map[string]string{"name": s.name, "priority": pr, "estimated_time": t.in(lang)}
	}
	return out
}

func stubResume(in stubInput) map[string]any {
	r := roleOfText(in.ResumeText)
	keywords := make([]string, len(r.skills))
	for i, s := range r.skills {
		keywords[i] = s.name
	}
	suggestions := []map[string]string{{
		"type": "keyword", "severity": "low",
		"message":    stubText{"Sesuaikan resume dengan peran " + r.title, "Tailor the resume to the " + r.title + " role"}.in(in.Language),
		"suggestion": stubText{"Gunakan istilah yang sama dengan lowongan " + r.title + " yang kamu lamar.", "Use the same terms as the " + r.title + " postings you apply to."}.in(in.Language),
	}}
	if !strings.ContainsFunc(in.ResumeText, unicode.IsDigit) || !strings.Contains(in.ResumeText, "%") {
		suggestions = append(suggestions, map[string]string{
			"type": "content", "severity": "medium",
			"message":    stubText{"Pencapaian belum terukur", "Achievements are not quantified"}.in(in.Language),
			"suggestion": stubText{"Tambahkan angka pada pencapaian, misalnya \"mempercepat proses 30%\".", "Add numbers to your results, for example \"cut processing time by 30%\"."}.in(in.Language),
		})
	}
	issues := []string{}
	if strings.Contains(in.ResumeText, "|") {
		issues = append(issues, stubText{"Pemisah \"|\" bisa membingungkan parser ATS", "Separators like \"|\" can confuse ATS parsers"}.in(in.Language))
	}
	return map[string]any{"target_role": r.title, "expected_keywords": keywords, "suggestions": suggestions, "format_issues": issues}
}

func stubCareer(in stubInput) map[string]any {
	r := roleFor(in.TargetRole)
	have := map[string]bool{}
	for _, s := range in.CurrentSkills {
		have[strings.ToLower(strings.TrimSpace(s.Name))] = true
	}
	lang := in.Language
	resource := func(s stubSkill) map[string]string {
		return map[string]string{"type": "doc", "title": s.name, "url": s.url}
	}
	steps := []map[string]any{{
		"title":          stubText{"Pahami peran " + r.title, "Understand the " + r.title + " role"}.in(lang),
		"description":    stubText{"Baca beberapa lowongan " + r.title + " dan catat skill yang paling sering diminta.", "Read several " + r.title + " postings and note the skills they ask for most."}.in(lang),
		"estimated_time": stubText{"3 hari", "3 days"}.in(lang),
		"resources":      []map[string]string{generalResources[0]},
	}}
	var resources []map[string]string
	gaps := 0
	for i, s := range r.skills {
		if have[strings.ToLower(s.name)] {
			continue
		}
		resources = append(resources, resource(s))
		if gaps >= 5 {
			continue
		}
		gaps++
		_, t := priorityOf(i)
		steps = append(steps, map[string]any{
			"title":          stubText{"Pelajari " + s.name, "Learn " + s.name}.in(lang),
			"description":    stubText{"Pelajari dasar-dasar " + s.name + " lalu terapkan dalam proyek kecil.", "Study the fundamentals of " + s.name + " and use it in a small project."}.in(lang),
			"estimated_time": t.in(lang),
			"resources":      []map[string]string{resource(s)},
		})
	}
	steps = append(steps,
		map[string]any{
			"title":          stubText{"Bangun proyek portofolio", "Build a portfolio project"}.in(lang),
			"description":    stubText{"Gabungkan skill baru dalam satu proyek yang bisa kamu tunjukkan saat melamar.", "Combine the new skills in one project you can show in applications."}.in(lang),
			"estimated_time": stubText{"3 minggu", "3 weeks"}.in(lang),
			"resources":      []map[string]string{generalResources[1]},
		},
		map[string]any{
			"title":          stubText{"Melamar dan minta masukan", "Apply and ask for feedback"}.in(lang),
			"description":    stubText{"Lamar posisi magang atau entry-level, lalu perbaiki resume dari masukan yang kamu terima.", "Apply to internships or entry-level roles and refine your resume from the feedback."}.in(lang),
			"estimated_time": stubText{"2 minggu", "2 weeks"}.in(lang),
			"resources":      []map[string]string{},
		},
	)
	resources = append(resources, generalResources...)
	return map[string]any{"required_skills": requiredSkills(r, lang), "suggested_path": steps, "resources": resources}
}
