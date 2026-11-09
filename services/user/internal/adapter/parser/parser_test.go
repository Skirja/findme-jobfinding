package parser

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

var resumeLines = []string{
	"Budi Santoso",
	"budi.santoso@example.com | +628123456789",
	"Skills",
	"Go, JavaScript; Svelte",
	"Work Experience",
	"Frontend Intern at Tokopedia, Jun 2025 - Aug 2025",
	"Education",
	"S1 Computer Science, Universitas Indonesia, 2023 - Present",
}

// makeDOCX builds a minimal DOCX with one paragraph per line.
func makeDOCX(t *testing.T, lines []string) []byte {
	t.Helper()
	var body strings.Builder
	for _, l := range lines {
		fmt.Fprintf(&body, `<w:p><w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, l)
	}
	doc := `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
		body.String() + `</w:body></w:document>`
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range map[string]string{"[Content_Types].xml": "<Types/>", "word/document.xml": doc} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// makePDF builds a minimal one-page PDF (Helvetica, one text line per row)
// with a correct cross-reference table.
func makePDF(lines []string) []byte {
	var content strings.Builder
	content.WriteString("BT /F1 12 Tf 72 760 Td 16 TL\n")
	for _, l := range lines {
		l = strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(l)
		fmt.Fprintf(&content, "(%s) Tj T*\n", l)
	}
	content.WriteString("ET")
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", content.Len(), content.String()),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return buf.Bytes()
}

func day(s string) *time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return &d
}

func checkParsed(t *testing.T, got domain.ParsedResume) {
	t.Helper()
	if got.Name == nil || *got.Name != "Budi Santoso" {
		t.Fatalf("name = %v", got.Name)
	}
	if got.Email == nil || *got.Email != "budi.santoso@example.com" {
		t.Fatalf("email = %v", got.Email)
	}
	if strings.Join(got.Skills, "|") != "Go|JavaScript|Svelte" {
		t.Fatalf("skills = %q", got.Skills)
	}
	if len(got.Experience) != 1 {
		t.Fatalf("experience = %+v", got.Experience)
	}
	e := got.Experience[0]
	if e.CompanyName != "Tokopedia" || e.Position != "Frontend Intern" ||
		!e.StartDate.Equal(*day("2025-06-01")) || !e.EndDate.Equal(*day("2025-08-31")) {
		t.Fatalf("experience[0] = %+v", e)
	}
	if len(got.Education) != 1 {
		t.Fatalf("education = %+v", got.Education)
	}
	ed := got.Education[0]
	if ed.Institution != "Universitas Indonesia" || ed.Degree == nil || *ed.Degree != "S1" ||
		!ed.StartDate.Equal(*day("2023-01-01")) || ed.EndDate != nil {
		t.Fatalf("education[0] = %+v", ed)
	}
}

// TC-USER-208: PDF and DOCX resumes are parsed into name, email, skills,
// experience and education (FR-208).
func TestTC_USER_208_ParseResume(t *testing.T) {
	p := New()
	t.Run("docx", func(t *testing.T) {
		got, err := p.Parse(t.Context(), domain.FileDOCX, makeDOCX(t, resumeLines))
		if err != nil {
			t.Fatal(err)
		}
		checkParsed(t, got)
	})
	t.Run("pdf", func(t *testing.T) {
		got, err := p.Parse(t.Context(), domain.FilePDF, makePDF(resumeLines))
		if err != nil {
			t.Fatal(err)
		}
		checkParsed(t, got)
	})
}

// TC-USER-208: a valid file that cannot be parsed fails with a safe code
// and no partial result.
func TestTC_USER_208_ParseFailures(t *testing.T) {
	p := New()
	cases := []struct {
		name     string
		fileType string
		data     []byte
		code     string
	}{
		{"corrupt pdf", domain.FilePDF, []byte("%PDF-1.7\n\x00\x01garbage"), domain.ParseErrUnreadable},
		{"corrupt docx", domain.FileDOCX, []byte("PK\x03\x04garbage"), domain.ParseErrUnreadable},
		{"no text", domain.FileDOCX, makeDOCX(t, nil), domain.ParseErrNoText},
		{"pdf without text", domain.FilePDF, makePDF(nil), domain.ParseErrNoText},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := p.Parse(t.Context(), tc.fileType, tc.data)
			var pe *domain.ParseError
			if !errors.As(err, &pe) || pe.Code != tc.code {
				t.Fatalf("err = %v, want ParseError %s", err, tc.code)
			}
			if got.Name != nil || len(got.Skills) != 0 || len(got.Experience) != 0 {
				t.Fatalf("partial result returned: %+v", got)
			}
		})
	}
}

// Indonesian headings and date words are recognised too.
func TestParseIndonesianHeadings(t *testing.T) {
	lines := []string{
		"Siti Aminah",
		"Email: siti@example.co.id",
		"Keahlian",
		"Komunikasi • Microsoft Excel",
		"Pengalaman Kerja",
		"Staf Administrasi di PT Maju Jaya, Jan 2024 - Sekarang",
		"Pendidikan",
		"SMA Negeri 1 Bandung, 2019 - 2022",
	}
	got, err := New().Parse(t.Context(), domain.FileDOCX, makeDOCX(t, lines))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got.Skills, "|") != "Komunikasi|Microsoft Excel" {
		t.Fatalf("skills = %q", got.Skills)
	}
	if len(got.Experience) != 1 || got.Experience[0].CompanyName != "PT Maju Jaya" ||
		got.Experience[0].Position != "Staf Administrasi" || got.Experience[0].EndDate != nil {
		t.Fatalf("experience = %+v", got.Experience)
	}
	if len(got.Education) != 1 || got.Education[0].Institution != "SMA Negeri 1 Bandung" ||
		got.Education[0].Degree == nil || *got.Education[0].Degree != "SMA/SMK" ||
		!got.Education[0].EndDate.Equal(*day("2022-12-31")) {
		t.Fatalf("education = %+v", got.Education)
	}
}

// TC-USER-208: a word right before the year is not a month: the entry is
// parsed as a year-only range instead of being dropped.
func TestParseYearOnlyAfterName(t *testing.T) {
	lines := []string{
		"Budi Santoso",
		"Experience",
		"Intern at Google 2023 - 2024",
		"Education",
		"SMA Negeri 1 Bandung 2019 - 2022",
	}
	got, err := New().Parse(t.Context(), domain.FileDOCX, makeDOCX(t, lines))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Experience) != 1 || got.Experience[0].CompanyName != "Google" || got.Experience[0].Position != "Intern" ||
		!got.Experience[0].StartDate.Equal(*day("2023-01-01")) || !got.Experience[0].EndDate.Equal(*day("2024-12-31")) {
		t.Fatalf("experience = %+v", got.Experience)
	}
	if len(got.Education) != 1 || got.Education[0].Institution != "SMA Negeri 1 Bandung" ||
		!got.Education[0].StartDate.Equal(*day("2019-01-01")) {
		t.Fatalf("education = %+v", got.Education)
	}
}
