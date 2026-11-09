package domain

import (
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Resume file types (ERD §5.7).
const (
	FilePDF  = "pdf"
	FileDOCX = "docx"
)

// Resume parse states (ERD §5.7).
const (
	ParsePending = "pending"
	ParseParsed  = "parsed"
	ParseFailed  = "parse_failed"
)

// Safe parse failure codes stored in parse_error_code; never resume content.
const (
	// ParseErrUnreadable: the file passed the upload checks but its text
	// could not be extracted (corrupt, encrypted or unsupported structure).
	ParseErrUnreadable = "UNREADABLE"
	// ParseErrNoText: the file has no extractable text (for example a
	// scanned image).
	ParseErrNoText = "NO_TEXT"
	// ParseErrStorage: the stored object could not be read.
	ParseErrStorage = "STORAGE_UNAVAILABLE"
	// ParseErrTimeout: parsing took longer than the parse timeout.
	ParseErrTimeout = "TIMEOUT"
)

// ParseError is a parse failure with a safe code.
type ParseError struct {
	Code string
}

func (e *ParseError) Error() string { return "resume parse failed: " + e.Code }

// ParsedExperience is one experience entry found in a resume.
type ParsedExperience struct {
	CompanyName string     `json:"company_name"`
	Position    string     `json:"position"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
}

// ParsedEducation is one education entry found in a resume.
type ParsedEducation struct {
	Institution string     `json:"institution"`
	Degree      *string    `json:"degree"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
}

// ParsedResume is the result of parsing a resume (FR-208), stored in
// resumes.parsed_data.
type ParsedResume struct {
	Name       *string            `json:"name"`
	Email      *string            `json:"email"`
	Skills     []string           `json:"skills"`
	Experience []ParsedExperience `json:"experience"`
	Education  []ParsedEducation  `json:"education"`
}

// Resume is a stored resume (ERD §5.7).
type Resume struct {
	ID                 uuid.UUID
	ProfileID          uuid.UUID
	ObjectKey          string
	FileName           string
	FileType           string
	FileSizeKB         int
	SHA256             string
	ParseStatus        string
	ParsedData         *ParsedResume
	ParseErrorCode     *string
	LastParseAttemptAt *time.Time
	IsPrimary          bool
	UploadedAt         time.Time
	UpdatedAt          time.Time
}

// ContentType returns the MIME type of the file.
func (r Resume) ContentType() string {
	if r.FileType == FileDOCX {
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
	return "application/pdf"
}

// ValidWebURL reports whether s is an absolute http(s) URL with a host.
func ValidWebURL(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}
