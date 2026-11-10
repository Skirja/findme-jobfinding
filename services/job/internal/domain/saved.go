package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// AlertFrequency is how often a saved search alerts (FR-354, FR-355).
type AlertFrequency string

// Alert frequencies (ERD §6.9).
const (
	AlertInstant AlertFrequency = "instant"
	AlertDaily   AlertFrequency = "daily"
	AlertWeekly  AlertFrequency = "weekly"
	AlertOff     AlertFrequency = "off"
)

// Valid reports whether f is a known frequency.
func (f AlertFrequency) Valid() bool {
	switch f {
	case AlertInstant, AlertDaily, AlertWeekly, AlertOff:
		return true
	}
	return false
}

// SearchFilter is the filter_params of a saved search: the GET /jobs
// filters with the same meaning (ADR-0021). Absent fields are no filter,
// so they are omitted from the stored JSON.
type SearchFilter struct {
	Q                  string            `json:"q,omitempty"`
	EmploymentTypes    []EmploymentType  `json:"employment_type,omitempty"`
	ExperienceLevels   []ExperienceLevel `json:"experience_level,omitempty"`
	City               *string           `json:"location_city,omitempty"`
	Province           *string           `json:"location_province,omitempty"`
	IsRemote           *bool             `json:"is_remote,omitempty"`
	SalaryMin          *int64            `json:"salary_min,omitempty"`
	SalaryMax          *int64            `json:"salary_max,omitempty"`
	CategoryID         *uuid.UUID        `json:"category_id,omitempty"`
	OrganizationID     *uuid.UUID        `json:"organization_id,omitempty"`
	ExperienceYearsMin *int32            `json:"experience_years_min,omitempty"`
}

// Normalize trims the texts; a blank keyword or place is no filter.
func (f SearchFilter) Normalize() SearchFilter {
	f.Q = strings.TrimSpace(f.Q)
	trim := func(p *string) *string {
		if p == nil {
			return nil
		}
		s := strings.TrimSpace(*p)
		if s == "" {
			return nil
		}
		return &s
	}
	f.City, f.Province = trim(f.City), trim(f.Province)
	return f
}

// SavedSearch is a seeker's saved search (ERD §6.9).
type SavedSearch struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Filter      SearchFilter
	Frequency   AlertFrequency
	LastAlertAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// MaxSavedSearchName is the length of saved_searches.name.
const MaxSavedSearchName = 100

// Validate checks the rules the contract cannot state: a name that is not
// blank, a known frequency and a salary range that is not inverted.
func (s SavedSearch) Validate() error {
	var c checker
	name := strings.TrimSpace(s.Name)
	switch {
	case name == "":
		c.add("name", CodeRequired)
	case utf8.RuneCountInString(name) > MaxSavedSearchName:
		c.add("name", CodeOutOfRange)
	}
	if !s.Frequency.Valid() {
		c.add("alert_frequency", CodeInvalidValue)
	}
	f := s.Filter
	if f.SalaryMin != nil && f.SalaryMax != nil && *f.SalaryMin > *f.SalaryMax {
		c.add("filter_params.salary_min", CodeOutOfRange)
	}
	return c.err()
}

// AlertJob is one job named by an alert (the jobs_snapshot item and the
// event's jobs item).
type AlertJob struct {
	ID               uuid.UUID `json:"id"`
	Slug             string    `json:"slug"`
	Title            string    `json:"title"`
	OrganizationName string    `json:"organization_name"`
}
