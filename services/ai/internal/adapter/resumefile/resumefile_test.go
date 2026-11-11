package resumefile_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/resumefile"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume/resumetest"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

const (
	pdfType  = "application/pdf"
	docxType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
)

// TC-AI-611: the analyzer extracts the text of PDF and DOCX resumes.
func TestTC_AI_611_ExtractText(t *testing.T) {
	for _, tc := range []struct {
		name, contentType string
		data              []byte
	}{
		{"pdf", pdfType, resumetest.PDF(resumetest.SampleResume)},
		{"docx", docxType, resumetest.DOCX(resumetest.SampleResume)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text, err := resumefile.Extractor{}.Extract(tc.contentType, tc.data)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Budi Santoso", "budi@example.com", "Experience", "TypeScript, Svelte"} {
				if !strings.Contains(text, want) {
					t.Fatalf("text misses %q:\n%s", want, text)
				}
			}
			if lines := strings.Split(text, "\n"); len(lines) < len(resumetest.SampleResume) {
				t.Fatalf("lines %d, want %d", len(lines), len(resumetest.SampleResume))
			}
		})
	}
}

// TC-AI-611: a file without text or a corrupt file is unreadable.
func TestTC_AI_611_UnreadableFiles(t *testing.T) {
	for _, tc := range []struct {
		name, contentType string
		data              []byte
	}{
		{"pdf without text", pdfType, resumetest.PDF(nil)},
		{"corrupt pdf", pdfType, []byte("%PDF-1.7\n\x00\x01garbage")},
		{"docx without text", docxType, resumetest.DOCX(nil)},
		{"corrupt docx", docxType, []byte("PK\x03\x04garbage")},
		{"other type", "text/plain", []byte("hello")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := (resumefile.Extractor{}).Extract(tc.contentType, tc.data); !errors.Is(err, resume.ErrUnreadable) {
				t.Fatalf("err %v, want ErrUnreadable", err)
			}
		})
	}
}

// TC-AI-611: the analyzer downloads the file from the presigned URL, at
// most the size limit.
func TestTC_AI_611_Download(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = io.WriteString(w, "0123456789")
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	d := resumefile.Downloader{}
	b, err := d.Download(t.Context(), srv.URL+"/ok", 10)
	if err != nil || string(b) != "0123456789" {
		t.Fatalf("body %q err %v", b, err)
	}
	if _, err := d.Download(t.Context(), srv.URL+"/ok", 9); !errors.Is(err, resume.ErrUnreadable) {
		t.Fatalf("oversize err %v", err)
	}
	if _, err := d.Download(t.Context(), srv.URL+"/missing", 10); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("missing err %v", err)
	}
}
