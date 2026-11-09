package s3x

import (
	"archive/zip"
	"bytes"
	"errors"
	"net/url"
	"strings"
	"testing"
)

func docx(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "word/document.xml"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("<x/>"))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func ooxml(t *testing.T, names ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("<x/>"))
	}
	_ = zw.Close()
	return buf.Bytes()
}

func plainZip(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("evil.exe")
	_, _ = w.Write([]byte("MZ"))
	_ = zw.Close()
	return buf.Bytes()
}

func TestSniffMagic(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		allowed []Kind
		want    Kind
	}{
		{"pdf", []byte("%PDF-1.7\n..."), ResumeKinds, KindPDF},
		{"docx", docx(t), ResumeKinds, KindDOCX},
		{"png", []byte("\x89PNG\r\n\x1a\nrest"), ImageKinds, KindPNG},
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0}, ImageKinds, KindJPEG},
		{"webp", []byte("RIFF\x00\x00\x00\x00WEBPVP8 "), ImageKinds, KindWEBP},
		{"mp4", []byte("\x00\x00\x00\x18ftypmp42"), VideoKinds, KindMP4},
		{"webm", []byte{0x1A, 0x45, 0xDF, 0xA3, 0x9F}, VideoKinds, KindWEBM},
		{"pdf not allowed as image", []byte("%PDF-1.7"), ImageKinds, ""},
		{"plain zip is not docx", plainZip(t), ResumeKinds, ""},
		{"xlsx is not docx", ooxml(t, "[Content_Types].xml", "xl/workbook.xml"), ResumeKinds, ""},
		{"pptx is not docx", ooxml(t, "[Content_Types].xml", "ppt/presentation.xml"), ResumeKinds, ""},
		{"zip with a word/ entry only", ooxml(t, "word/evil.exe"), ResumeKinds, ""},
		{"macro docm", ooxml(t, "[Content_Types].xml", "word/document.xml", "word/vbaProject.bin"), ResumeKinds, ""},
		{"heic is not mp4", []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'h', 'e', 'i', 'c'}, VideoKinds, ""},
		{"avif is not mp4", []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'a', 'v', 'i', 'f'}, VideoKinds, ""},
		{"exe renamed to pdf", []byte("MZ\x90\x00"), ResumeKinds, ""},
		{"html polyglot", []byte("<html><script>"), ImageKinds, ""},
		{"empty", nil, ResumeKinds, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SniffMagic(bytes.NewReader(tt.data), tt.allowed)
			if tt.want == "" {
				if !errors.Is(err, ErrInvalidFile) {
					t.Fatalf("want ErrInvalidFile, got %v %v", got, err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %v %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestPresignPut(t *testing.T) {
	c := New(Config{Endpoint: "http://localhost:3900", Region: "garage", AccessKeyID: "k", SecretAccessKey: "s"})
	key := Key("user", "resume")
	if !strings.HasPrefix(key, "user/resume/") || len(key) != len("user/resume/")+36 {
		t.Fatalf("key = %q", key)
	}
	p, err := c.PresignPut(t.Context(), PutRequest{
		Bucket: BucketResumes, Key: key, ContentType: "application/pdf",
		ContentLength: 1024, MaxBytes: MaxResumeBytes, Allowed: ResumeKinds,
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(p.URL)
	if err != nil {
		t.Fatal(err)
	}
	if p.Method != "PUT" || u.Host != "localhost:3900" || !strings.HasPrefix(u.Path, "/"+BucketResumes+"/user/resume/") {
		t.Fatalf("presigned url must be path-style: %s %s", p.Method, p.URL)
	}
	if !strings.Contains(u.Query().Get("X-Amz-SignedHeaders"), "content-length") {
		t.Fatalf("content-length must be signed: %s", u.Query().Get("X-Amz-SignedHeaders"))
	}

	for name, r := range map[string]PutRequest{
		"too large":  {ContentType: "application/pdf", ContentLength: MaxResumeBytes + 1, MaxBytes: MaxResumeBytes, Allowed: ResumeKinds},
		"empty":      {ContentType: "application/pdf", ContentLength: 0, MaxBytes: MaxResumeBytes, Allowed: ResumeKinds},
		"wrong mime": {ContentType: "text/html", ContentLength: 10, MaxBytes: MaxResumeBytes, Allowed: ResumeKinds},
	} {
		r.Bucket, r.Key = BucketResumes, key
		if _, err := c.PresignPut(t.Context(), r); !errors.Is(err, ErrInvalidFile) {
			t.Fatalf("%s: want ErrInvalidFile, got %v", name, err)
		}
	}
}

func TestMIME(t *testing.T) {
	if MIME(KindPDF) != "application/pdf" || !mimeAllowed("image/PNG; charset=binary", ImageKinds) {
		t.Fatal("mime mapping broken")
	}
}

// Presigned URLs go to the browser, so they are signed for PublicEndpoint
// when it is set, while the service itself talks to Endpoint.
func TestPresignUsesPublicEndpoint(t *testing.T) {
	c := New(Config{Endpoint: "http://garage:3900", PublicEndpoint: "http://localhost:3900", Region: "garage",
		AccessKeyID: "k", SecretAccessKey: "s"})
	put, err := c.PresignPut(t.Context(), PutRequest{Bucket: BucketMedia, Key: "user/avatar/x", ContentType: "image/png",
		ContentLength: 10, MaxBytes: MaxImageBytes, Allowed: ImageKinds})
	if err != nil {
		t.Fatal(err)
	}
	get, err := c.PresignGet(t.Context(), BucketMedia, "user/avatar/x", 0)
	if err != nil {
		t.Fatal(err)
	}
	internal, err := c.PresignGetInternal(t.Context(), BucketMedia, "user/avatar/x", 0)
	if err != nil {
		t.Fatal(err)
	}
	if u, _ := url.Parse(internal.URL); u.Host != "garage:3900" {
		t.Fatalf("internal presigned host = %q, want garage:3900", u.Host)
	}
	for _, raw := range []string{put.URL, get.URL} {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if u.Host != "localhost:3900" {
			t.Fatalf("presigned host = %q, want localhost:3900", u.Host)
		}
	}
}
