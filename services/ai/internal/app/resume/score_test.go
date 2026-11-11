package resume_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume/resumetest"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

func sample() string { return strings.Join(resumetest.SampleResume, "\n") }

// words returns n filler words.
func words(n int) string {
	w := make([]string, n)
	for i := range w {
		w[i] = "delivered"
	}
	return strings.Join(w, " ")
}

// TC-AI-612: the ATS score adds the keyword, section, format and length
// sub-scores (ADR-0024 §5).
func TestTC_AI_612_ScoreWellFormedResume(t *testing.T) {
	s := resume.Score(sample(), []string{"svelte", "TypeScript", "Docker", "Java"}, domain.LangEN)
	b := s.Breakdown
	if b.Keywords != 20 {
		t.Errorf("keywords %d, want 20 (2 of 4)", b.Keywords)
	}
	if b.Sections != 25 {
		t.Errorf("sections %d, want 25", b.Sections)
	}
	if b.Format != 20 {
		t.Errorf("format %d, want 20 (issues %v)", b.Format, s.Issues)
	}
	if b.Length <= 0 || b.Length >= 15 {
		t.Errorf("length %d, want between 1 and 14 for a short resume", b.Length)
	}
	if b.Total() != b.Keywords+b.Sections+b.Format+b.Length {
		t.Errorf("total %d", b.Total())
	}
}

func TestTC_AI_612_LengthBands(t *testing.T) {
	head := "a@b.co +62 812 3456 7890\nExperience\n- x\nEducation\nSkills\nSummary\n"
	for _, tc := range []struct {
		words int
		want  int
	}{
		{300, 15},
		{900, 15},
		{125, 8},
		{1450, 8},
		{2500, 0},
	} {
		got := resume.Score(head+words(tc.words), nil, domain.LangID).Breakdown.Length
		// The heading block adds a few words; allow one point of slack.
		if got < tc.want-1 || got > tc.want+1 {
			t.Errorf("%d words: length %d, want about %d", tc.words, got, tc.want)
		}
	}
}

func TestTC_AI_612_PoorResumeScoresZero(t *testing.T) {
	text := "BUDI SANTOSO WORKED AS INTERN JAN 2024 AND 03/2024 " + strings.ToUpper(words(2500))
	s := resume.Score(text, nil, domain.LangID)
	if s.Breakdown != (domain.ScoreBreakdown{}) {
		t.Fatalf("breakdown %+v, want all zero", s.Breakdown)
	}
	if s.Breakdown.Total() != 0 {
		t.Fatalf("total %d", s.Breakdown.Total())
	}
}

// TC-AI-614: found and missing keywords are checked in the text with word
// boundaries, case-insensitively, keeping the reference spelling.
func TestTC_AI_614_KeywordsFoundAndMissing(t *testing.T) {
	s := resume.Score(sample(), []string{"svelte", "TypeScript", "Docker", "Java", "CSS", "css"}, domain.LangEN)
	if !slices.Equal(s.Found, []string{"svelte", "TypeScript", "CSS"}) {
		t.Errorf("found %v", s.Found)
	}
	if !slices.Equal(s.Missing, []string{"Docker", "Java"}) {
		t.Errorf("missing %v (Java must not match JavaScript)", s.Missing)
	}
	s = resume.Score("Experienced with Node.js, C++ and CI/CD.", []string{"Node.js", "C++", "CI/CD", "C"}, domain.LangEN)
	if !slices.Equal(s.Found, []string{"Node.js", "C++", "CI/CD"}) || !slices.Equal(s.Missing, []string{"C"}) {
		t.Errorf("found %v missing %v", s.Found, s.Missing)
	}
	if s := resume.Score(sample(), nil, domain.LangEN); s.Breakdown.Keywords != 0 || s.Found == nil || s.Missing == nil {
		t.Errorf("empty reference: keywords %d found %v missing %v (want 0 and empty, non-nil lists)", s.Breakdown.Keywords, s.Found, s.Missing)
	}
}

// TC-AI-615: format problems are reported.
func TestTC_AI_615_FormatIssues(t *testing.T) {
	text := "BUDI SANTOSO WORKED AS INTERN JAN 2024 AND 03/2024 " + strings.ToUpper(words(300))
	s := resume.Score(text, nil, domain.LangEN)
	if len(s.Issues) < 5 {
		t.Fatalf("issues %v, want at least 5 (email, phone, bullets, caps, dates)", s.Issues)
	}
	if s.Breakdown.Format != 0 {
		t.Fatalf("format %d", s.Breakdown.Format)
	}
	if got := resume.Score(sample(), nil, domain.LangEN).Issues; len(got) != 0 {
		t.Fatalf("well-formed resume issues %v", got)
	}
	id := resume.Score(text, nil, domain.LangID).Issues
	if slices.Equal(id, s.Issues) {
		t.Fatalf("issues are not localized: %v", id)
	}
}

// TC-AI-613: deterministic suggestions cover missing sections and keywords.
func TestTC_AI_613_DeterministicSuggestions(t *testing.T) {
	s := resume.Score("Budi\nbudi@example.com\n"+words(300), []string{"Docker"}, domain.LangEN)
	var section, keyword bool
	for _, sg := range s.Suggestions {
		switch sg.Type {
		case domain.SuggestSection:
			section = true
			if sg.Severity != domain.PriorityHigh {
				t.Errorf("missing section severity %s", sg.Severity)
			}
		case domain.SuggestKeyword:
			keyword = strings.Contains(sg.Suggestion, "Docker")
		}
		if sg.Message == "" || sg.Suggestion == "" {
			t.Errorf("empty suggestion %+v", sg)
		}
	}
	if !section || !keyword {
		t.Fatalf("suggestions %+v", s.Suggestions)
	}
}

// TC-AI-612: a heading followed by a colon and its content on the same line
// ("Skills: Go, SQL") counts as the section.
func TestTC_AI_612_InlineHeadings(t *testing.T) {
	text := "budi@example.com\nSummary: Backend intern\nWork Experience: Intern at X\nPendidikan: S1 Informatika\nSkills: Go, SQL"
	if got := resume.Score(text, nil, domain.LangEN).Breakdown.Sections; got != 25 {
		t.Fatalf("sections %d, want 25", got)
	}
	if got := resume.Score("Experienced in Go", nil, domain.LangEN).Breakdown.Sections; got != 0 {
		t.Fatalf("a sentence starting with a heading word counted: %d", got)
	}
}

// TC-AI-612: dates and grades are not phone numbers, and only real month
// names make a month-name date.
func TestTC_AI_612_ContactAndDateHeuristics(t *testing.T) {
	head := "Experience\n- x\nEducation\nSkills\nSummary\n"
	for _, text := range []string{
		"S1 Informatika 2019 - 2023 (3.85)",
		"S1 Informatika, 2019 - 2023\n2023 Magang",
	} {
		s := resume.Score(head+"budi@example.com\n"+text, nil, domain.LangEN)
		if !slices.Contains(s.Issues, "No phone number found") {
			t.Errorf("%q counted as a phone number: issues %v", text, s.Issues)
		}
	}
	for _, phone := range []string{"+62 812 3456 7890", "0812-3456-7890", "62 812 3456 7890"} {
		s := resume.Score(head+"budi@example.com "+phone, nil, domain.LangEN)
		if slices.Contains(s.Issues, "No phone number found") {
			t.Errorf("%q not recognized as a phone number", phone)
		}
	}
	s := resume.Score(head+"budi@example.com +62 812 3456 7890\nDigital Marketing 2024, Desain 2023, 03/2024", nil, domain.LangEN)
	if slices.ContainsFunc(s.Issues, func(i string) bool { return strings.Contains(i, "date") }) {
		t.Errorf("words starting like a month made a mixed-date issue: %v", s.Issues)
	}
}

// TC-AI-615: a DOCX paragraph is one extracted line, so line length is not a
// format issue (the score must not depend on the file type).
func TestTC_AI_615_LongParagraphsAreNotIssues(t *testing.T) {
	para := strings.Repeat("Built and shipped features with a small team. ", 6)
	text := "budi@example.com +62 812 3456 7890\nSummary\n" + para + "\nExperience\n- " + para + "\n- " + para + "\nEducation\nSkills"
	if s := resume.Score(text, nil, domain.LangEN); len(s.Issues) != 0 || s.Breakdown.Format != 20 {
		t.Fatalf("issues %v format %d", s.Issues, s.Breakdown.Format)
	}
}
