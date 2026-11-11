// Package resumefile downloads resumes from the presigned URLs User hands
// over and extracts their text (FR-611, ADR-0024 §4).
//
// Text extraction: DOCX paragraphs are read from word/document.xml with the
// standard library; PDF text is read row by row with
// github.com/ledongthuc/pdf (the library User's resume parser uses).
// Glyphs on one baseline form a line; a horizontal gap wider than 15 % of
// the font size becomes a space.
package resumefile

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Content types of resumes.
const (
	PDF  = "application/pdf"
	DOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
)

// downloadTimeout bounds one resume download.
const downloadTimeout = 15 * time.Second

// maxDocumentXML bounds the uncompressed word/document.xml read.
const maxDocumentXML = 8 << 20

var downloads = &http.Client{Timeout: downloadTimeout}

// Downloader implements resume.Files.
type Downloader struct {
	// HTTP downloads the presigned URLs; nil means a shared client with a
	// 15-second timeout.
	HTTP *http.Client
}

var _ resume.Files = Downloader{}

// Download implements resume.Files: a GET of the presigned URL, at most
// limit bytes (more is resume.ErrUnreadable). Any transport failure or
// non-200 answer is domain.ErrUnavailable.
func (d Downloader) Download(ctx context.Context, url string, limit int64) ([]byte, error) {
	c := d.HTTP
	if c == nil {
		c = downloads
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	res, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: resume download status %d", domain.ErrUnavailable, res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if int64(len(b)) > limit {
		return nil, resume.ErrUnreadable
	}
	return b, nil
}

// Extractor implements resume.Extractor.
type Extractor struct{}

var _ resume.Extractor = Extractor{}

// Extract implements resume.Extractor. Any panic of the PDF library on a
// malformed file is turned into resume.ErrUnreadable.
func (Extractor) Extract(contentType string, data []byte) (text string, err error) {
	defer func() {
		if recover() != nil {
			text, err = "", resume.ErrUnreadable
		}
	}()
	var lines []string
	switch contentType {
	case DOCX:
		lines, err = docxLines(data)
	case PDF:
		lines, err = pdfLines(data)
	default:
		err = errors.New("unsupported type")
	}
	if err != nil {
		return "", resume.ErrUnreadable
	}
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			out = append(out, l)
		}
	}
	if len(out) == 0 {
		return "", resume.ErrUnreadable
	}
	return strings.Join(out, "\n"), nil
}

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
