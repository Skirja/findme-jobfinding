// Package parser extracts profile data from PDF and DOCX resumes (FR-208).
//
// Text extraction: DOCX paragraphs are read from word/document.xml with the
// standard library; PDF text is read row by row with
// github.com/ledongthuc/pdf. A file whose text cannot be read fails with
// UNREADABLE, a file without text (for example a scan) with NO_TEXT.
//
// Heuristics over the extracted lines, in Indonesian and English:
//   - name: the first line, when it looks like a person's name;
//   - email: the first email address anywhere;
//   - sections start at a heading line (Skills / Keahlian / Keterampilan,
//     Experience / Work Experience / Pengalaman (Kerja), Education /
//     Pendidikan);
//   - skills: the items of the skills section, split on , ; | • and line
//     breaks;
//   - experience and education: lines of their section that end with a
//     date range ("Jun 2025 - Aug 2025", "2023 - Present", "Jan 2024 -
//     Sekarang"); the text before the range is split into position and
//     company ("Intern at Tokopedia", "Staf di PT X") or into degree,
//     field and institution ("S1 Computer Science, Universitas Indonesia").
//
// Month-year starts map to the first day of the month and ends to the last
// day; a year alone maps to 1 January and 31 December. "Present" or
// "Sekarang" leaves the end date empty.
package parser

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ledongthuc/pdf"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Limits that bound the work and the stored result.
const (
	maxDocumentXML = 8 << 20
	maxSkills      = 50
	maxEntries     = 20
	maxItemLen     = 100
)

// Parser implements profile.ResumeParser.
type Parser struct{}

// New returns a Parser.
func New() *Parser { return &Parser{} }

// Parse extracts the resume fields. Any panic of the PDF library on a
// malformed file is turned into UNREADABLE.
func (p *Parser) Parse(_ context.Context, fileType string, data []byte) (out domain.ParsedResume, err error) {
	defer func() {
		if recover() != nil {
			out, err = domain.ParsedResume{}, &domain.ParseError{Code: domain.ParseErrUnreadable}
		}
	}()
	var lines []string
	switch fileType {
	case domain.FileDOCX:
		lines, err = docxLines(data)
	case domain.FilePDF:
		lines, err = pdfLines(data)
	default:
		err = errors.New("unsupported file type")
	}
	if err != nil {
		return domain.ParsedResume{}, &domain.ParseError{Code: domain.ParseErrUnreadable}
	}
	lines = clean(lines)
	if len(lines) == 0 {
		return domain.ParsedResume{}, &domain.ParseError{Code: domain.ParseErrNoText}
	}
	return extract(lines), nil
}

func clean(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		l = strings.Join(strings.Fields(l), " ")
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// docxLines returns the text of each paragraph of word/document.xml.
func docxLines(data []byte) ([]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer func() { _ = rc.Close() }()
		return paragraphs(io.LimitReader(rc, maxDocumentXML))
	}
	return nil, errors.New("word/document.xml missing")
}

func paragraphs(r io.Reader) ([]string, error) {
	dec := xml.NewDecoder(r)
	var (
		lines []string
		cur   strings.Builder
		inT   bool
	)
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inT = true
			case "tab":
				cur.WriteString(" ")
			case "br":
				lines = append(lines, cur.String())
				cur.Reset()
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inT = false
			case "p":
				lines = append(lines, cur.String())
				cur.Reset()
			}
		case xml.CharData:
			if inT {
				cur.Write(t)
			}
		}
	}
	if cur.Len() > 0 {
		lines = append(lines, cur.String())
	}
	return lines, nil
}

// pdfLines returns the text lines of every page, top to bottom. Glyphs
// are grouped by baseline; a horizontal gap wider than a fraction of the
// font size between glyphs becomes a space.
func pdfLines(data []byte) ([]string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	var lines []string
	for i := 1; i <= r.NumPage(); i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		lines = append(lines, glyphLines(page.Content().Text)...)
	}
	return lines, nil
}

func glyphLines(glyphs []pdf.Text) []string {
	type line struct {
		y      float64
		glyphs []pdf.Text
	}
	var rows []*line
	for _, g := range glyphs {
		var row *line
		for _, r := range rows {
			if math.Abs(r.y-g.Y) < math.Max(g.FontSize, 1)*0.5 {
				row = r
				break
			}
		}
		if row == nil {
			row = &line{y: g.Y}
			rows = append(rows, row)
		}
		row.glyphs = append(row.glyphs, g)
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].y > rows[j].y })
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		sort.SliceStable(r.glyphs, func(i, j int) bool { return r.glyphs[i].X < r.glyphs[j].X })
		var b strings.Builder
		for k, g := range r.glyphs {
			if k > 0 {
				prev := r.glyphs[k-1]
				if g.X-(prev.X+prev.W) > math.Max(g.FontSize, 1)*0.15 && !strings.HasSuffix(prev.S, " ") && !strings.HasPrefix(g.S, " ") {
					b.WriteByte(' ')
				}
			}
			b.WriteString(g.S)
		}
		out = append(out, b.String())
	}
	return out
}

type section int

const (
	secNone section = iota
	secSkills
	secExperience
	secEducation
	secOther
)

var headings = map[string]section{
	"skills": secSkills, "skill": secSkills, "keahlian": secSkills, "keterampilan": secSkills,
	"technical skills": secSkills, "kemampuan": secSkills,
	"experience": secExperience, "work experience": secExperience, "professional experience": secExperience,
	"pengalaman": secExperience, "pengalaman kerja": secExperience, "riwayat pekerjaan": secExperience,
	"education": secEducation, "pendidikan": secEducation, "riwayat pendidikan": secEducation,
	"summary": secOther, "profile": secOther, "about": secOther, "ringkasan": secOther, "tentang saya": secOther,
	"projects": secOther, "proyek": secOther, "certifications": secOther, "sertifikasi": secOther,
	"organizations": secOther, "organisasi": secOther, "languages": secOther, "bahasa": secOther,
}

func headingOf(line string) (section, bool) {
	key := strings.ToLower(strings.TrimRight(strings.TrimSpace(line), ":"))
	s, ok := headings[key]
	return s, ok
}

var emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

func extract(lines []string) domain.ParsedResume {
	out := domain.ParsedResume{Skills: []string{}, Experience: []domain.ParsedExperience{}, Education: []domain.ParsedEducation{}}
	if name := lines[0]; looksLikeName(name) {
		out.Name = &name
	}
	for _, l := range lines {
		if m := emailPattern.FindString(l); m != "" {
			out.Email = &m
			break
		}
	}
	sec := secNone
	seen := map[string]bool{}
	for _, l := range lines {
		if s, ok := headingOf(l); ok {
			sec = s
			continue
		}
		switch sec {
		case secSkills:
			for _, item := range splitItems(l) {
				k := strings.ToLower(item)
				if !seen[k] && len(out.Skills) < maxSkills {
					seen[k] = true
					out.Skills = append(out.Skills, item)
				}
			}
		case secExperience:
			if e, ok := parseExperience(l); ok && len(out.Experience) < maxEntries {
				out.Experience = append(out.Experience, e)
			}
		case secEducation:
			if e, ok := parseEducation(l); ok && len(out.Education) < maxEntries {
				out.Education = append(out.Education, e)
			}
		}
	}
	return out
}

func looksLikeName(s string) bool {
	if len(s) > 60 || emailPattern.MatchString(s) {
		return false
	}
	words := strings.Fields(s)
	if len(words) == 0 || len(words) > 5 {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && r != ' ' && r != '.' && r != '\'' && r != '-' {
			return false
		}
	}
	return true
}

func splitItems(line string) []string {
	parts := strings.FieldsFunc(line, func(r rune) bool { return strings.ContainsRune(",;|•·", r) })
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(p), "-*"))
		if p != "" && len(p) <= maxItemLen {
			out = append(out, p)
		}
	}
	return out
}

var months = map[string]time.Month{
	"jan": 1, "january": 1, "januari": 1,
	"feb": 2, "february": 2, "februari": 2,
	"mar": 3, "march": 3, "maret": 3,
	"apr": 4, "april": 4,
	"may": 5, "mei": 5,
	"jun": 6, "june": 6, "juni": 6,
	"jul": 7, "july": 7, "juli": 7,
	"aug": 8, "august": 8, "agu": 8, "agt": 8, "agustus": 8,
	"sep": 9, "sept": 9, "september": 9,
	"oct": 10, "october": 10, "okt": 10, "oktober": 10,
	"nov": 11, "november": 11,
	"dec": 12, "december": 12, "des": 12, "desember": 12,
}

// monthWord matches only known month names and abbreviations, longest
// first, so a word such as a company name right before a year ("Google
// 2023 - 2024") is not taken for a month.
var monthWord = func() string {
	names := make([]string, 0, len(months))
	for m := range months {
		names = append(names, regexp.QuoteMeta(m))
	}
	sort.Slice(names, func(i, j int) bool {
		if len(names[i]) != len(names[j]) {
			return len(names[i]) > len(names[j])
		}
		return names[i] < names[j]
	})
	return `(?:` + strings.Join(names, "|") + `)\.?`
}()

// rangePattern matches "<start> - <end>" at the end of a line, optionally
// in parentheses; start is "[Month] YYYY", end is "[Month] YYYY" or a
// present word. Month names need a word boundary before them.
var rangePattern = regexp.MustCompile(`(?i)[\s,(|]*(?:\b(` + monthWord + `)\s+)?((?:19|20)\d{2})\s*(?:-|–|—|to|sampai|s/d)\s*(?:(?:\b(` + monthWord + `)\s+)?((?:19|20)\d{2})|(present|current|now|sekarang|saat ini))\)?\s*$`)

// dateRange cuts a trailing date range off line.
func dateRange(line string) (rest string, start, end *time.Time, ok bool) {
	m := rangePattern.FindStringSubmatchIndex(line)
	if m == nil {
		return "", nil, nil, false
	}
	sub := func(i int) string {
		if m[2*i] < 0 {
			return ""
		}
		return line[m[2*i]:m[2*i+1]]
	}
	sm, sy := sub(1), sub(2)
	em, ey := sub(3), sub(4)
	startMonth, okS := monthOf(sm, time.January)
	if !okS {
		return "", nil, nil, false
	}
	y, _ := strconv.Atoi(sy)
	s := time.Date(y, startMonth, 1, 0, 0, 0, 0, time.UTC)
	if ey != "" {
		endMonth, okE := monthOf(em, time.December)
		if !okE {
			return "", nil, nil, false
		}
		y2, _ := strconv.Atoi(ey)
		e := time.Date(y2, endMonth+1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
		end = &e
	}
	return strings.TrimSpace(line[:m[0]]), &s, end, true
}

// monthOf reads a month word; an empty word is def.
func monthOf(word string, def time.Month) (time.Month, bool) {
	if word == "" {
		return def, true
	}
	m, ok := months[strings.ToLower(strings.TrimSuffix(word, "."))]
	return m, ok
}

var companySeparators = []string{" at ", " di ", " @ ", " - ", " | ", ", "}

func parseExperience(line string) (domain.ParsedExperience, bool) {
	rest, start, end, ok := dateRange(line)
	if !ok {
		return domain.ParsedExperience{}, false
	}
	rest = strings.TrimRight(rest, " ,|-–(")
	for _, sep := range companySeparators {
		i := strings.Index(strings.ToLower(rest), sep)
		if i <= 0 {
			continue
		}
		pos, company := strings.TrimSpace(rest[:i]), strings.TrimSpace(rest[i+len(sep):])
		if pos != "" && company != "" {
			return domain.ParsedExperience{CompanyName: company, Position: pos, StartDate: start, EndDate: end}, true
		}
	}
	return domain.ParsedExperience{}, false
}

var degreePatterns = []struct {
	re     *regexp.Regexp
	degree string
}{
	{regexp.MustCompile(`(?i)\b(S1|Sarjana|Bachelor(?:'s)?|B\.?Sc|S\.Kom|S\.T)\b`), "S1"},
	{regexp.MustCompile(`(?i)\b(S2|Magister|Master(?:'s)?|M\.?Sc|M\.Kom)\b`), "S2"},
	{regexp.MustCompile(`(?i)\b(D3|Diploma(?:\s+III|\s+3)?|Ahli Madya)\b`), "D3"},
	{regexp.MustCompile(`(?i)\b(SMA|SMK|MA|High School)\b`), "SMA/SMK"},
}

var institutionWords = regexp.MustCompile(`(?i)\b(universitas|university|institut|institute|politeknik|polytechnic|sekolah|school|akademi|academy|college|SMA|SMK|STMIK|STIE)\b`)

func parseEducation(line string) (domain.ParsedEducation, bool) {
	rest, start, end, ok := dateRange(line)
	if !ok {
		return domain.ParsedEducation{}, false
	}
	rest = strings.TrimRight(rest, " ,|-–(")
	if rest == "" {
		return domain.ParsedEducation{}, false
	}
	e := domain.ParsedEducation{StartDate: start, EndDate: end}
	for _, d := range degreePatterns {
		if d.re.MatchString(rest) {
			deg := d.degree
			e.Degree = &deg
			break
		}
	}
	parts := strings.Split(rest, ",")
	e.Institution = strings.TrimSpace(parts[len(parts)-1])
	for _, p := range parts {
		if institutionWords.MatchString(p) {
			e.Institution = strings.TrimSpace(p)
			break
		}
	}
	return e, e.Institution != ""
}
