package domain

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Errors of the billing administration (ADR-0030 §7).
var (
	// ErrSlugTaken is a plan slug used by another plan.
	ErrSlugTaken = errors.New("plan slug already taken")
	// ErrPlanInUse is a delete of a plan that a pending, active or
	// suspended subscription uses.
	ErrPlanInUse = errors.New("plan in use")
	// ErrPlanProtected is a change or delete of the campus partnership plan.
	ErrPlanProtected = errors.New("plan cannot be changed")
)

// Validation codes of the admin requests (API.md §15).
const (
	CodeRequired     = "required"
	CodeInvalidValue = "invalid_value"
	CodeOutOfRange   = "out_of_range"
)

// ValidationError lists the invalid fields of an admin request.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + ": " + f.Code
	}
	return "validation failed: " + strings.Join(parts, ", ")
}

// Invalid builds a ValidationError with one field.
func Invalid(field, code string) error {
	return &ValidationError{Fields: []FieldError{{Field: field, Code: code}}}
}

// Checker collects field errors.
type Checker struct{ fields []FieldError }

// Add records an invalid field.
func (c *Checker) Add(field, code string) {
	c.fields = append(c.fields, FieldError{Field: field, Code: code})
}

// Err is nil when nothing was recorded.
func (c *Checker) Err() error {
	if len(c.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: c.fields}
}

// Plan limits of the admin plan editor (ADR-0030 §7).
const (
	MaxPlanName     = 50
	MaxPlanSlug     = 50
	MaxPlanPrice    = 1_000_000_000
	MaxPlanDays     = 3650
	MaxPlanPosts    = 100_000
	MaxPlanFeatures = 20
	MaxFeatureLen   = 100
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CheckPlanName validates a plan name: 1-50 characters, not blank.
func CheckPlanName(c *Checker, name string) {
	switch {
	case strings.TrimSpace(name) == "":
		c.Add("name", CodeRequired)
	case utf8.RuneCountInString(name) > MaxPlanName:
		c.Add("name", CodeOutOfRange)
	}
}

// CheckPlanSlug validates a plan slug: kebab-case, at most 50 characters.
func CheckPlanSlug(c *Checker, slug string) {
	switch {
	case slug == "":
		c.Add("slug", CodeRequired)
	case len(slug) > MaxPlanSlug:
		c.Add("slug", CodeOutOfRange)
	case !slugPattern.MatchString(slug):
		c.Add("slug", CodeInvalidValue)
	}
}

// CheckPlanPrice validates a price of 0-1 000 000 000 IDR.
func CheckPlanPrice(c *Checker, price int64) {
	if price < 0 || price > MaxPlanPrice {
		c.Add("price_idr", CodeOutOfRange)
	}
}

// CheckPlanDuration validates a duration of 1-3650 days.
func CheckPlanDuration(c *Checker, days int32) {
	if days < 1 || days > MaxPlanDays {
		c.Add("duration_days", CodeOutOfRange)
	}
}

// CheckPlanPostLimit validates a post limit of 1-100 000.
func CheckPlanPostLimit(c *Checker, posts int32) {
	if posts < 1 || posts > MaxPlanPosts {
		c.Add("post_limit", CodeOutOfRange)
	}
}

// CheckPlanFeatures validates at most 20 lines of 1-100 characters.
func CheckPlanFeatures(c *Checker, features []string) {
	if len(features) > MaxPlanFeatures {
		c.Add("features", CodeOutOfRange)
		return
	}
	for _, f := range features {
		if strings.TrimSpace(f) == "" || utf8.RuneCountInString(f) > MaxFeatureLen {
			c.Add("features", CodeOutOfRange)
			return
		}
	}
}
