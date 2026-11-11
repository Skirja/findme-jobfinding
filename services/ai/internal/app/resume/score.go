package resume

import (
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// ATS score algorithm (FR-612, ADR-0024 §5). The score is deterministic:
// the LLM only proposes the reference keywords and extra advice.
//
//	ats_score = keywords (0–40) + sections (0–25) + format (0–20) + length (0–15)
//
//   - keywords: 40 × found / reference, rounded; 0 for an empty reference.
//     A keyword is found when it occurs in the text case-insensitively with
//     word boundaries on both sides (a letter, digit, "+" or "#" right after
//     it is not a boundary, so "Java" is not found in "JavaScript" nor "C" in
//     "C++").
//   - sections: 5 each for contact details (an email address or a phone
//     number of 9–15 digits on one line, starting with "+", "0" or "62") and for an experience, education, skills and
//     summary/profile heading (a line that is only the heading, Indonesian or
//     English, optionally followed by a colon and the section's content on
//     the same line, as in "Skills: Go, SQL").
//   - format: 20 − 4 per issue, at least 0. Issues: no email, no phone, no
//     bullet points, at least
//     30 % of the words of three or more letters in capitals (10 such words at
//     least), and month-name dates mixed with numeric dates ("Jan 2024" and
//     "03/2024").
//   - length: words are fields with a letter or digit. 15 from 250 to 900
//     words; below 250, 15 × words / 250; above 900, 15 × (2000 − words) /
//     1100, at least 0; rounded.

// Score weights.
const (
	weightKeywords = 40
	weightSection  = 5
	weightFormat   = 20
	penaltyIssue   = 4
	weightLength   = 15
	idealMinWords  = 250
	idealMaxWords  = 900
	zeroAtWords    = 2000
)

var (
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	// A phone number starts with "+", "0" or "62" (Indonesian formats) and
	// stays on one line, so year ranges and grades are not phone numbers.
	phoneRe   = regexp.MustCompile(`(?:\+\d|\b0|\b62)[\d \t().-]{7,}\d`)
	monthRe   = regexp.MustCompile(`(?i)\b(jan|januari|january|feb|februari|february|mar|maret|march|apr|april|mei|may|jun|juni|june|jul|juli|july|agu|agt|agustus|aug|august|sep|sept|september|okt|oktober|oct|october|nov|november|des|desember|dec|december)\.?\s+(19|20)\d{2}\b`)
	numDateRe = regexp.MustCompile(`\b((0?[1-9]|1[0-2])[/.-](19|20)\d{2}|(19|20)\d{2}[/.-](0?[1-9]|1[0-2]))\b`)
)

type section int

const (
	secExperience section = iota
	secEducation
	secSkills
	secSummary
)

var headings = map[string]section{
	"experience": secExperience, "work experience": secExperience, "professional experience": secExperience,
	"employment history": secExperience, "internship experience": secExperience, "experiences": secExperience,
	"pengalaman": secExperience, "pengalaman kerja": secExperience, "pengalaman magang": secExperience,
	"riwayat pekerjaan": secExperience, "pengalaman organisasi": secExperience,
	"education": secEducation, "pendidikan": secEducation, "riwayat pendidikan": secEducation,
	"academic background": secEducation, "educations": secEducation,
	"skills": secSkills, "skill": secSkills, "technical skills": secSkills, "hard skills": secSkills,
	"soft skills": secSkills, "keahlian": secSkills, "keterampilan": secSkills, "kemampuan": secSkills,
	"summary": secSummary, "profile": secSummary, "professional summary": secSummary, "about": secSummary,
	"about me": secSummary, "objective": secSummary, "career objective": secSummary, "ringkasan": secSummary,
	"profil": secSummary, "tentang saya": secSummary, "profil singkat": secSummary,
}

// Scored is the deterministic part of an analysis.
type Scored struct {
	Breakdown domain.ScoreBreakdown
	// Found and Missing partition the reference keywords, in their order.
	Found   []string
	Missing []string
	// Issues are the deterministic format issues, localized.
	Issues      []string
	Suggestions []domain.Suggestion
}

// Score scores resume text against the reference keywords.
func Score(text string, keywords []string, lang domain.Language) Scored {
	msg := messagesFor(lang)
	lines := strings.Split(text, "\n")
	s := Scored{Found: []string{}, Missing: []string{}, Issues: []string{}, Suggestions: []domain.Suggestion{}}

	// Keywords.
	lower := strings.ToLower(text)
	seen := map[string]bool{}
	for _, k := range keywords {
		key := strings.ToLower(strings.TrimSpace(k))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if containsWord(lower, key) {
			s.Found = append(s.Found, k)
		} else {
			s.Missing = append(s.Missing, k)
		}
	}
	if total := len(s.Found) + len(s.Missing); total > 0 {
		s.Breakdown.Keywords = round(weightKeywords * float64(len(s.Found)) / float64(total))
	}

	// Sections.
	hasEmail := emailRe.MatchString(text)
	hasPhone := hasPhoneNumber(text)
	present := map[section]bool{}
	for _, l := range lines {
		key := strings.ToLower(strings.TrimRight(strings.TrimSpace(strings.Join(strings.Fields(l), " ")), ":"))
		if head, _, ok := strings.Cut(key, ":"); ok {
			// "Skills: Go, SQL" — a heading with its content on one line.
			key = strings.TrimSpace(head)
		}
		if sec, ok := headings[key]; ok {
			present[sec] = true
		}
	}
	if hasEmail || hasPhone {
		s.Breakdown.Sections += weightSection
	} else {
		s.Suggestions = append(s.Suggestions, msg.section("contact", domain.PriorityHigh))
	}
	for _, sec := range []section{secExperience, secEducation, secSkills, secSummary} {
		if present[sec] {
			s.Breakdown.Sections += weightSection
			continue
		}
		s.Suggestions = append(s.Suggestions, msg.section(sectionKey(sec), domain.PriorityHigh))
	}

	// Format.
	words := 0
	capsWords, longWords := 0, 0
	for _, w := range strings.Fields(text) {
		if !strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			continue
		}
		words++
		letters := 0
		upper := true
		for _, r := range w {
			if unicode.IsLetter(r) {
				letters++
				if !unicode.IsUpper(r) {
					upper = false
				}
			}
		}
		if letters >= 3 {
			longWords++
			if upper {
				capsWords++
			}
		}
	}
	// Line length is not checked: a DOCX paragraph is one extracted line and
	// a PDF row another, so it would make the score depend on the file type.
	bullets := false
	for _, l := range lines {
		if isBullet(strings.TrimSpace(l)) {
			bullets = true
		}
	}
	issues := []string{}
	if !hasEmail {
		issues = append(issues, "no_email")
	}
	if !hasPhone {
		issues = append(issues, "no_phone")
	}
	if !bullets {
		issues = append(issues, "no_bullets")
	}
	if capsWords >= 10 && float64(capsWords) >= 0.3*float64(longWords) {
		issues = append(issues, "all_caps")
	}
	if monthRe.MatchString(text) && numDateRe.MatchString(text) {
		issues = append(issues, "mixed_dates")
	}
	for _, code := range issues {
		s.Issues = append(s.Issues, msg.issue(code))
	}
	s.Breakdown.Format = max(weightFormat-penaltyIssue*len(issues), 0)

	// Length.
	switch {
	case words >= idealMinWords && words <= idealMaxWords:
		s.Breakdown.Length = weightLength
	case words < idealMinWords:
		s.Breakdown.Length = round(weightLength * float64(words) / idealMinWords)
		s.Suggestions = append(s.Suggestions, msg.length(true))
	default:
		s.Breakdown.Length = max(round(weightLength*float64(zeroAtWords-words)/(zeroAtWords-idealMaxWords)), 0)
		s.Suggestions = append(s.Suggestions, msg.length(false))
	}

	if len(s.Missing) > 0 {
		sev := domain.PriorityMedium
		if len(s.Found) < len(s.Missing) {
			sev = domain.PriorityHigh
		}
		s.Suggestions = append(s.Suggestions, msg.missingKeywords(s.Missing, sev))
	}
	return s
}

func sectionKey(s section) string {
	switch s {
	case secExperience:
		return "experience"
	case secEducation:
		return "education"
	case secSkills:
		return "skills"
	}
	return "summary"
}

func round(f float64) int { return int(math.Round(f)) }

// hasPhoneNumber finds a run of 9–15 digits written as a phone number.
func hasPhoneNumber(text string) bool {
	for _, m := range phoneRe.FindAllString(text, -1) {
		n := 0
		for _, r := range m {
			if r >= '0' && r <= '9' {
				n++
			}
		}
		if n >= 9 && n <= 15 {
			return true
		}
	}
	return false
}

func isBullet(line string) bool {
	if line == "" {
		return false
	}
	r, size := utf8.DecodeRuneInString(line)
	switch r {
	case '-', '•', '*', '·', '▪', '‣', '◦', '●', '–', '>':
		return size < len(line)
	}
	// "1." or "1)" numbering.
	i := 0
	for i < len(line) && line[i] >= '0' && line[i] <= '9' {
		i++
	}
	return i > 0 && i < 3 && i < len(line) && (line[i] == '.' || line[i] == ')')
}

// containsWord reports whether key occurs in text (both lower case) with a
// word boundary on both sides.
func containsWord(text, key string) bool {
	for from := 0; from < len(text); {
		i := strings.Index(text[from:], key)
		if i < 0 {
			return false
		}
		start, end := from+i, from+i+len(key)
		if boundaryBefore(text, start) && boundaryAfter(text, end) {
			return true
		}
		_, size := utf8.DecodeRuneInString(text[start:])
		from = start + size
	}
	return false
}

func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func boundaryBefore(text string, i int) bool {
	if i == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(text[:i])
	return !wordRune(r)
}

func boundaryAfter(text string, i int) bool {
	if i >= len(text) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(text[i:])
	return !wordRune(r) && r != '+' && r != '#'
}
