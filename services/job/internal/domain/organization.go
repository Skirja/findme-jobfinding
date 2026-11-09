// Package domain holds the Job service model. This file covers
// organizations (SRS FR-221–FR-228): company and campus profiles, member
// roles per type, invitations and their validation rules. It does no I/O.
package domain

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

// Role is the account role carried by the access token.
type Role string

// Roles (API.md §2.3).
const (
	RoleSeeker   Role = "seeker"
	RoleEmployer Role = "employer"
	RoleCampus   Role = "campus"
	RoleAdmin    Role = "admin"
)

// OrgType is the organization type (FR-221).
type OrgType string

// Organization types.
const (
	TypeCompany OrgType = "company"
	TypeCampus  OrgType = "campus"
)

// MemberRole is a role inside an organization (FR-226).
type MemberRole string

// Member roles: company organizations use owner, hr and recruiter; campus
// organizations use owner, campus_admin and staff.
const (
	MemberOwner       MemberRole = "owner"
	MemberHR          MemberRole = "hr"
	MemberRecruiter   MemberRole = "recruiter"
	MemberCampusAdmin MemberRole = "campus_admin"
	MemberStaff       MemberRole = "staff"
)

// VerificationStatus is the admin verification state (FR-228).
type VerificationStatus string

// Verification states.
const (
	StatusUnverified VerificationStatus = "unverified"
	StatusPending    VerificationStatus = "pending"
	StatusVerified   VerificationStatus = "verified"
	StatusRejected   VerificationStatus = "rejected"
)

// Sentinel errors mapped by the transports.
var (
	ErrNotFound = errors.New("not found")
	// ErrOrganizationNotFound: the caller does not belong to an organization.
	ErrOrganizationNotFound = errors.New("organization not found")
	ErrRoleNotAllowed       = errors.New("role not allowed")
	// ErrForbidden: the caller's member role cannot do this.
	ErrForbidden = errors.New("forbidden")
	ErrDuplicate = errors.New("duplicate resource")
	// ErrConflict: the resource is not in a state that allows the action.
	ErrConflict       = errors.New("invalid state")
	ErrLimitReached   = errors.New("limit reached")
	ErrInvalidFile    = errors.New("invalid file")
	ErrUploadNotFound = errors.New("upload not found")
	// ErrInviteInvalid: the invitation token is unknown, used, revoked or
	// expired.
	ErrInviteInvalid = errors.New("invitation invalid")
	// ErrSlugTaken: a concurrent create took the slug; the caller retries.
	ErrSlugTaken = errors.New("slug taken")
)

// FieldError is one field-level validation failure.
type FieldError struct {
	Field string
	Code  string
}

// ValidationError lists the field errors of one request (422).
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

// Field error codes.
const (
	CodeRequired     = "required"
	CodeInvalidValue = "invalid_value"
	CodeOutOfRange   = "out_of_range"
	CodeInvalidURL   = "invalid_url"
)

// Culture is the company culture (FR-224).
type Culture struct {
	Values      []string `json:"values"`
	Description *string  `json:"description"`
}

// AcademicMetadata is the campus academic metadata (FR-224).
type AcademicMetadata struct {
	Accreditation *string  `json:"accreditation"`
	Faculties     []string `json:"faculties"`
	StudyPrograms []string `json:"study_programs"`
	StudentCount  *int32   `json:"student_count"`
}

// Photo is one gallery photo (FR-223); Key is its object key.
type Photo struct {
	ID  uuid.UUID `json:"id"`
	Key string    `json:"key"`
}

// Organization is a company or campus organization (ERD §6.1).
type Organization struct {
	ID                 uuid.UUID
	OwnerUserID        uuid.UUID
	Type               OrgType
	Name               string
	Slug               string
	LogoKey            *string
	Description        *string
	Industry           *string
	Website            *string
	City               *string
	Province           *string
	EmployeeCount      *int32
	Photos             []Photo
	Benefits           []string
	Culture            *Culture
	Academic           *AcademicMetadata
	VerificationStatus VerificationStatus
	VerificationNote   *string
	VerifiedAt         *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Verified reports whether the badge shows (FR-228).
func (o Organization) Verified() bool { return o.VerificationStatus == StatusVerified }

// Member is a user in an organization (ERD §6.2). Email is the address of
// the invitation the member accepted; nil for the owner.
type Member struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	UserID         uuid.UUID
	Role           MemberRole
	Email          *string
	InvitedAt      *time.Time
	JoinedAt       *time.Time
	CreatedAt      time.Time
}

// Invitation is an emailed, single-use invitation (ERD §6.3).
type Invitation struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Email          string
	Role           MemberRole
	TokenHash      string
	InvitedBy      uuid.UUID
	ExpiresAt      time.Time
	AcceptedAt     *time.Time
	AcceptedBy     *uuid.UUID
	RevokedAt      *time.Time
	CreatedAt      time.Time
}

// Usable reports whether the invitation can still be accepted at now.
func (i Invitation) Usable(now time.Time) bool {
	return i.AcceptedAt == nil && i.RevokedAt == nil && now.Before(i.ExpiresAt)
}

// TypeForRole is the organization type an account role may own or join:
// employer → company, campus → campus.
func TypeForRole(r Role) (OrgType, bool) {
	switch r {
	case RoleEmployer:
		return TypeCompany, true
	case RoleCampus:
		return TypeCampus, true
	}
	return "", false
}

var (
	invitable = map[OrgType][]MemberRole{
		TypeCompany: {MemberHR, MemberRecruiter},
		TypeCampus:  {MemberCampusAdmin, MemberStaff},
	}
	managers = map[OrgType][]MemberRole{
		TypeCompany: {MemberOwner, MemberHR},
		TypeCampus:  {MemberOwner, MemberCampusAdmin},
	}
)

// CanInvite reports whether role can be given by invitation in an
// organization of type t; the owner role never can.
func CanInvite(t OrgType, role MemberRole) bool { return slices.Contains(invitable[t], role) }

// CanManage reports whether role edits the profile and manages members and
// invitations in an organization of type t.
func CanManage(t OrgType, role MemberRole) bool { return slices.Contains(managers[t], role) }

// NormalizeEmail trims and lowercases an address for comparison.
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// MaxSlugBase is the longest slug Slugify returns, leaving room for a
// numeric suffix within the 255-character column.
const MaxSlugBase = 200

// fold maps common accented Latin letters to ASCII.
var fold = map[rune]string{
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'æ': "ae",
	'ç': "c", 'è': "e", 'é': "e", 'ê': "e", 'ë': "e",
	'ì': "i", 'í': "i", 'î': "i", 'ï': "i", 'ñ': "n",
	'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u", 'ý': "y", 'ÿ': "y", 'ß': "ss",
}

// Slugify turns a name into the base of a URL slug: lowercase ASCII
// letters and digits joined by single hyphens. A name without any becomes
// "organization".
func Slugify(name string) string {
	var b strings.Builder
	hyphen := false
	for _, r := range strings.ToLower(name) {
		var part string
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			part = string(r)
		default:
			part = fold[r]
		}
		if part == "" {
			hyphen = b.Len() > 0
			continue
		}
		if hyphen {
			b.WriteByte('-')
			hyphen = false
		}
		b.WriteString(part)
	}
	s := b.String()
	if len(s) > MaxSlugBase {
		s = strings.TrimRight(s[:MaxSlugBase], "-")
	}
	if s == "" {
		return "organization"
	}
	return s
}

func hasControl(s string) bool {
	return strings.IndexFunc(s, unicode.IsControl) >= 0
}

// trimOrNil trims an optional text; blank becomes nil.
func trimOrNil(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	if v == "" {
		return nil
	}
	return &v
}

// Normalize trims the texts of o; blank optional texts become null, so a
// field holding only spaces is stored as unset.
func Normalize(o *Organization) {
	o.Name = strings.TrimSpace(o.Name)
	o.Description = trimOrNil(o.Description)
	o.Industry = trimOrNil(o.Industry)
	o.Website = trimOrNil(o.Website)
	o.City = trimOrNil(o.City)
	o.Province = trimOrNil(o.Province)
	if o.Culture != nil {
		o.Culture.Description = trimOrNil(o.Culture.Description)
	}
	if o.Academic != nil {
		o.Academic.Accreditation = trimOrNil(o.Academic.Accreditation)
	}
}

// ValidHTTPURL reports whether s is an absolute http(s) URL.
func ValidHTTPURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

type checker struct{ fields []FieldError }

func (c *checker) add(field, code string) {
	c.fields = append(c.fields, FieldError{Field: field, Code: code})
}

func (c *checker) err() error {
	if len(c.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: c.fields}
}

// texts checks a list of short texts: none blank, no duplicates ignoring
// case.
func (c *checker) texts(field string, list []string) {
	seen := map[string]bool{}
	for _, v := range list {
		k := strings.ToLower(strings.TrimSpace(v))
		if k == "" {
			c.add(field, CodeRequired)
			return
		}
		if seen[k] {
			c.add(field, CodeInvalidValue)
			return
		}
		seen[k] = true
	}
}

// ValidateOrganization checks the rules the contract cannot express: a
// trimmed name of at least 2 characters, an http(s) website, the
// company-only fields (industry, employee_count, culture, benefits) empty on
// campus and the campus-only academic metadata empty on company, and lists
// without blank or duplicate entries.
func ValidateOrganization(o Organization) error {
	var c checker
	switch n := len([]rune(strings.TrimSpace(o.Name))); {
	case n == 0:
		c.add("name", CodeRequired)
	case n < 2:
		c.add("name", CodeOutOfRange)
	}
	// Single-line fields end up in email subjects and page titles: no
	// control characters (a newline would break the invitation email).
	for field, v := range map[string]*string{"name": &o.Name, "industry": o.Industry, "location_city": o.City, "location_province": o.Province} {
		if v != nil && hasControl(*v) {
			c.add(field, CodeInvalidValue)
		}
	}
	if o.Website != nil && !ValidHTTPURL(*o.Website) {
		c.add("website", CodeInvalidURL)
	}
	if o.EmployeeCount != nil && *o.EmployeeCount < 1 {
		c.add("employee_count", CodeOutOfRange)
	}
	if o.Type == TypeCampus {
		if o.Industry != nil {
			c.add("industry", CodeInvalidValue)
		}
		if o.EmployeeCount != nil {
			c.add("employee_count", CodeInvalidValue)
		}
		if o.Culture != nil {
			c.add("culture", CodeInvalidValue)
		}
		if len(o.Benefits) > 0 {
			c.add("benefits", CodeInvalidValue)
		}
	}
	if o.Type == TypeCompany && o.Academic != nil {
		c.add("academic_metadata", CodeInvalidValue)
	}
	if o.Culture != nil {
		c.texts("culture.values", o.Culture.Values)
	}
	c.texts("benefits", o.Benefits)
	if o.Academic != nil {
		c.texts("faculties", o.Academic.Faculties)
		c.texts("study_programs", o.Academic.StudyPrograms)
		if o.Academic.StudentCount != nil && *o.Academic.StudentCount < 0 {
			c.add("student_count", CodeOutOfRange)
		}
	}
	return c.err()
}
