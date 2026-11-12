package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// RoleEmployer is the JWT role allowed to generate job descriptions
// (FR-641, ADR-0027 §1).
const RoleEmployer = "employer"

// PromptJobDescription is the prompt of the job description generator.
const PromptJobDescription = "job_description"

// Limits of the job description generator (ADR-0027 §2–§3). The title and
// the output lengths are the job rules of FR-310 and the job contract, so a
// draft can be saved as it is.
const (
	JobTitleMin        = 5
	JobTitleMax        = 255
	JobKeywordsMax     = 20
	JobKeywordMax      = 50
	CompanyNameMax     = 255
	JobDescriptionMin  = 50
	JobDescriptionMax  = 20000
	JobRequirementsMax = 10000
)

// CodeMaxItems is the field code of more than 20 keywords after dropping
// duplicates (ADR-0027 §2), the code the OpenAPI validator gives a list
// over its raw bound.
const CodeMaxItems = "maxItems"

// JobDescriptionInput is what the employer gives the generator.
type JobDescriptionInput struct {
	Title    string
	Keywords []string
	// EmploymentType, ExperienceLevel and CompanyName are optional (empty).
	EmploymentType  string
	ExperienceLevel string
	CompanyName     string
}

// JobDescriptionDraft is a generated description and requirements; nothing
// is stored.
type JobDescriptionDraft struct {
	Description  string
	Requirements string
	Language     Language
}

func hasControl(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}

// collapse trims s and collapses its runs of spaces.
func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// NormalizeJobDescriptionInput trims and collapses the spaces of the texts,
// drops duplicate keywords (ignoring case) and checks the limits: title
// 5–255 characters, keywords 1–50 characters each and at most 20 (maxItems), company
// name at most 255, and no control characters anywhere (422 field errors).
func NormalizeJobDescriptionInput(in JobDescriptionInput) (JobDescriptionInput, error) {
	if hasControl(in.Title) {
		return in, &FieldError{Field: "title", Code: CodeInvalid}
	}
	title := collapse(in.Title)
	switch n := utf8.RuneCountInString(title); {
	case n == 0:
		return in, &FieldError{Field: "title", Code: CodeRequired}
	case n < JobTitleMin:
		return in, &FieldError{Field: "title", Code: CodeTooShort}
	case n > JobTitleMax:
		return in, &FieldError{Field: "title", Code: CodeTooLong}
	}
	keywords := []string{}
	seen := map[string]bool{}
	for _, k := range in.Keywords {
		if hasControl(k) {
			return in, &FieldError{Field: "keywords", Code: CodeInvalid}
		}
		k = collapse(k)
		switch n := utf8.RuneCountInString(k); {
		case n == 0:
			return in, &FieldError{Field: "keywords", Code: CodeRequired}
		case n > JobKeywordMax:
			return in, &FieldError{Field: "keywords", Code: CodeTooLong}
		}
		if key := strings.ToLower(k); !seen[key] {
			seen[key] = true
			keywords = append(keywords, k)
		}
	}
	if len(keywords) > JobKeywordsMax {
		return in, &FieldError{Field: "keywords", Code: CodeMaxItems}
	}
	if hasControl(in.CompanyName) {
		return in, &FieldError{Field: "company_name", Code: CodeInvalid}
	}
	company := collapse(in.CompanyName)
	if utf8.RuneCountInString(company) > CompanyNameMax {
		return in, &FieldError{Field: "company_name", Code: CodeTooLong}
	}
	return JobDescriptionInput{
		Title: title, Keywords: keywords, EmploymentType: in.EmploymentType,
		ExperienceLevel: in.ExperienceLevel, CompanyName: company,
	}, nil
}
