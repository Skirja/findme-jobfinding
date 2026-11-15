//go:build integration

package s3x

import (
	"bytes"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

func TestPresignedUploadAndConfirm(t *testing.T) {
	garage := testkit.StartGarage(t, BucketResumes)
	c := New(Config{Endpoint: garage.Endpoint, Region: garage.Region, AccessKeyID: garage.AccessKey, SecretAccessKey: garage.SecretKey})
	ctx := t.Context()
	if err := c.Ping(BucketResumes)(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	upload := func(body []byte, contentType string) string {
		key := Key("user", "resume")
		p, err := c.PresignPut(ctx, PutRequest{Bucket: BucketResumes, Key: key, ContentType: contentType,
			ContentLength: int64(len(body)), MaxBytes: MaxResumeBytes, Allowed: ResumeKinds})
		if err != nil {
			t.Fatal(err)
		}
		req, _ := http.NewRequestWithContext(ctx, p.Method, p.URL, bytes.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Content-Length", strconv.Itoa(len(body)))
		req.ContentLength = int64(len(body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("presigned PUT status %d", resp.StatusCode)
		}
		return key
	}

	good := upload([]byte("%PDF-1.7\nhello"), "application/pdf")
	obj, err := c.Confirm(ctx, BucketResumes, good, MaxResumeBytes, ResumeKinds)
	if err != nil || obj.Kind != KindPDF || obj.Size != 14 {
		t.Fatalf("confirm: %+v %v", obj, err)
	}

	// Declared as PDF but the bytes are HTML: confirmation must reject it.
	spoofed := upload([]byte("<html><script>alert(1)</script>"), "application/pdf")
	if _, err := c.Confirm(ctx, BucketResumes, spoofed, MaxResumeBytes, ResumeKinds); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("spoofed upload: want ErrInvalidFile, got %v", err)
	}
	if err := c.Delete(ctx, BucketResumes, spoofed); err != nil {
		t.Fatal(err)
	}

	// TC-SEC-211: the bytes must be of the declared type, not just of an allowed one. A DOCX
	// header declared as PDF would be stored, and later served, as a PDF.
	docx := []byte("PK\x03\x04[Content_Types].xml word/document.xml")
	relabelled := upload(docx, "application/pdf")
	if _, err := c.Confirm(ctx, BucketResumes, relabelled, MaxResumeBytes, ResumeKinds); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("declared PDF with DOCX bytes: want ErrInvalidFile, got %v", err)
	}
	asDocx := upload(docx, MIME(KindDOCX))
	if obj, err := c.Confirm(ctx, BucketResumes, asDocx, MaxResumeBytes, ResumeKinds); err != nil || obj.Kind != KindDOCX {
		t.Fatalf("declared DOCX with DOCX bytes: %+v %v", obj, err)
	}

	body, err := c.Get(ctx, BucketResumes, good, MaxResumeBytes)
	if err != nil || string(body) != "%PDF-1.7\nhello" {
		t.Fatalf("get: %q %v", body, err)
	}
	if _, err := c.Get(ctx, BucketResumes, good, 4); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("get over limit: want ErrInvalidFile, got %v", err)
	}

	if _, err := c.Get(ctx, BucketResumes, "user/resume/missing", MaxResumeBytes); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get missing: want ErrNotFound, got %v", err)
	}
	if _, err := c.Confirm(ctx, BucketResumes, "user/resume/missing", MaxResumeBytes, ResumeKinds); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("confirm missing: want ErrInvalidFile, got %v", err)
	}
	copied := Key("user", "resume")
	if err := c.Copy(ctx, BucketResumes, good, copied); err != nil {
		t.Fatal(err)
	}
	if body, err := c.Get(ctx, BucketResumes, copied, MaxResumeBytes); err != nil || len(body) != 14 {
		t.Fatalf("copied object: %q %v", body, err)
	}

	put := Key("job", "applications")
	if err := c.Put(ctx, BucketResumes, put, "application/pdf", []byte("%PDF-1.7\nput")); err != nil {
		t.Fatal(err)
	}
	if obj, err := c.Confirm(ctx, BucketResumes, put, MaxResumeBytes, ResumeKinds); err != nil || obj.Size != 12 || obj.ContentType != "application/pdf" {
		t.Fatalf("put object: %+v %v", obj, err)
	}
	if keys, err := c.List(ctx, BucketResumes, "job/applications/", time.Now().Add(time.Minute)); err != nil || !slices.Contains(keys, put) {
		t.Fatalf("list = %v %v", keys, err)
	}
	if keys, err := c.List(ctx, BucketResumes, "job/applications/", time.Now().Add(-time.Hour)); err != nil || slices.Contains(keys, put) {
		t.Fatalf("list before = %v %v", keys, err)
	}

	g, err := c.PresignGet(ctx, BucketResumes, good, 0)
	if err != nil {
		t.Fatal(err)
	}
	getReq, err := http.NewRequestWithContext(ctx, http.MethodGet, g.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(getReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("presigned GET status %d", resp.StatusCode)
	}
}
