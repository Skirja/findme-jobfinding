// Package s3x talks to Garage (or MinIO in tests) over the S3 API
// (TDD §5.5, ADR-0012): presigned PUT after a type and size check,
// HEAD plus magic-byte confirmation before metadata is saved, and
// short-lived presigned GET after an ownership check.
package s3x

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/google/uuid"
)

// Buckets (ADR-0012). All are private.
const (
	BucketResumes = "findme-resumes"
	BucketMedia   = "findme-media"
	BucketChat    = "findme-chat"
	BucketVideo   = "findme-video"
)

// Size limits (TDD §5.5).
const (
	MaxResumeBytes int64 = 5 << 20
	MaxImageBytes  int64 = 2 << 20
	MaxVideoBytes  int64 = 50 << 20
)

// Config holds the S3 connection settings (FINDME_S3_*).
type Config struct {
	Endpoint string
	// PublicEndpoint is the endpoint browsers use for presigned URLs
	// (FINDME_S3_PUBLIC_ENDPOINT); empty means Endpoint.
	PublicEndpoint  string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
}

// Client wraps an S3 client and its presigners: one signs for the
// browser-facing PublicEndpoint, the other for Endpoint, which other
// services reach.
type Client struct {
	s3       *s3.Client
	presign  *s3.PresignClient
	internal *s3.PresignClient
}

// New builds a path-style client for Garage. Presigned URLs are signed for
// PublicEndpoint when it is set.
func New(cfg Config) *Client {
	client := func(endpoint string) *s3.Client {
		return s3.New(s3.Options{
			Region:       cfg.Region,
			BaseEndpoint: aws.String(endpoint),
			UsePathStyle: true,
			Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		})
	}
	c := client(cfg.Endpoint)
	public := c
	if cfg.PublicEndpoint != "" && cfg.PublicEndpoint != cfg.Endpoint {
		public = client(cfg.PublicEndpoint)
	}
	return &Client{s3: c, presign: s3.NewPresignClient(public), internal: s3.NewPresignClient(c)}
}

// Key builds an object key "<service>/<entity>/<uuidv7>".
func Key(service, entity string) string {
	return service + "/" + entity + "/" + uuid.Must(uuid.NewV7()).String()
}

// ErrNotFound is returned when an object does not exist.
var ErrNotFound = errors.New("s3x: object not found")

// isNotFound reports a missing object (HEAD 404 or NoSuchKey).
func isNotFound(err error) bool {
	var nf *types.NotFound
	var nk *types.NoSuchKey
	var re *smithyhttp.ResponseError
	return errors.As(err, &nf) || errors.As(err, &nk) || (errors.As(err, &re) && re.HTTPStatusCode() == 404)
}

// ErrInvalidFile is returned when a declared type or size is not allowed,
// or the stored object fails confirmation. Transports map it to
// 422 INVALID_FILE.
var ErrInvalidFile = errors.New("s3x: invalid file")

// PutRequest describes an upload the client is about to make.
type PutRequest struct {
	Bucket        string
	Key           string
	ContentType   string
	ContentLength int64
	MaxBytes      int64
	Allowed       []Kind
	TTL           time.Duration
}

// Presigned is a URL the browser calls directly.
type Presigned struct {
	URL     string
	Method  string
	Headers map[string]string
	Expires time.Time
}

// PresignPut validates the declared type and size, then signs a PUT whose
// Content-Type and Content-Length are bound into the signature.
func (c *Client) PresignPut(ctx context.Context, r PutRequest) (Presigned, error) {
	if r.ContentLength <= 0 || r.ContentLength > r.MaxBytes || !mimeAllowed(r.ContentType, r.Allowed) {
		return Presigned{}, ErrInvalidFile
	}
	ttl := r.TTL
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	out, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(r.Bucket),
		Key:           aws.String(r.Key),
		ContentType:   aws.String(r.ContentType),
		ContentLength: aws.Int64(r.ContentLength),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return Presigned{}, fmt.Errorf("s3x: presign put: %w", err)
	}
	return Presigned{
		URL:    out.URL,
		Method: out.Method,
		Headers: map[string]string{
			"Content-Type": r.ContentType,
		},
		Expires: time.Now().Add(ttl),
	}, nil
}

// PresignGet signs a short-lived download URL (default 5 minutes) for a
// browser (PublicEndpoint).
func (c *Client) PresignGet(ctx context.Context, bucket, key string, ttl time.Duration) (Presigned, error) {
	return presignGet(ctx, c.presign, bucket, key, ttl)
}

// PresignGetInternal signs a short-lived download URL (default 5 minutes)
// for another service (Endpoint), for example a file handed over by gRPC.
func (c *Client) PresignGetInternal(ctx context.Context, bucket, key string, ttl time.Duration) (Presigned, error) {
	return presignGet(ctx, c.internal, bucket, key, ttl)
}

func presignGet(ctx context.Context, p *s3.PresignClient, bucket, key string, ttl time.Duration) (Presigned, error) {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	out, err := p.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)},
		s3.WithPresignExpires(ttl))
	if err != nil {
		return Presigned{}, fmt.Errorf("s3x: presign get: %w", err)
	}
	return Presigned{URL: out.URL, Method: out.Method, Expires: time.Now().Add(ttl)}, nil
}

// Object is the confirmed metadata of an uploaded object.
type Object struct {
	Size        int64
	ContentType string
	Kind        Kind
}

// Confirm checks an uploaded object: HEAD for size, then the first bytes
// for a magic number from allowed that matches the stored Content-Type (the
// type declared for the ticket and bound into the presigned PUT), so a file
// is never stored, and later served, as a type other than its bytes. A
// missing object (never uploaded) is ErrInvalidFile too; on ErrInvalidFile
// the caller should delete the object.
// Other errors are transient storage failures.
func (c *Client) Confirm(ctx context.Context, bucket, key string, maxBytes int64, allowed []Kind) (Object, error) {
	head, err := c.s3.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if isNotFound(err) {
		return Object{}, ErrInvalidFile
	}
	if err != nil {
		return Object{}, fmt.Errorf("s3x: head: %w", err)
	}
	size := aws.ToInt64(head.ContentLength)
	if size <= 0 || size > maxBytes {
		return Object{}, ErrInvalidFile
	}
	get, err := c.s3.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(key), Range: aws.String(fmt.Sprintf("bytes=0-%d", sniffLen-1)),
	})
	if err != nil {
		return Object{}, fmt.Errorf("s3x: read head bytes: %w", err)
	}
	defer func() { _ = get.Body.Close() }()
	kind, err := SniffMagic(get.Body, allowed)
	if err != nil {
		return Object{}, err
	}
	if !mimeAllowed(aws.ToString(head.ContentType), []Kind{kind}) {
		return Object{}, ErrInvalidFile
	}
	return Object{Size: size, ContentType: aws.ToString(head.ContentType), Kind: kind}, nil
}

// Get reads a whole object of at most maxBytes; a larger object is
// ErrInvalidFile and a missing one ErrNotFound.
func (c *Client) Get(ctx context.Context, bucket, key string, maxBytes int64) ([]byte, error) {
	out, err := c.s3.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if isNotFound(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("s3x: get: %w", err)
	}
	defer func() { _ = out.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(out.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("s3x: read: %w", err)
	}
	if int64(len(b)) > maxBytes {
		return nil, ErrInvalidFile
	}
	return b, nil
}

// Put stores body under key, for a file the service received from another
// service (for example the resume snapshot of an application, ADR-0020).
func (c *Client) Put(ctx context.Context, bucket, key, contentType string, body []byte) error {
	_, err := c.s3.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(key), ContentType: aws.String(contentType),
		ContentLength: aws.Int64(int64(len(body))), Body: bytes.NewReader(body),
	})
	if err != nil {
		return fmt.Errorf("s3x: put: %w", err)
	}
	return nil
}

// List returns the keys under prefix last modified before cutoff, for
// example copies a sweeper may remove once nothing refers to them.
func (c *Client) List(ctx context.Context, bucket, prefix string, before time.Time) ([]string, error) {
	var out []string
	p := s3.NewListObjectsV2Paginator(c.s3, &s3.ListObjectsV2Input{Bucket: aws.String(bucket), Prefix: aws.String(prefix)})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("s3x: list: %w", err)
		}
		for _, o := range page.Contents {
			if o.LastModified != nil && o.LastModified.Before(before) {
				out = append(out, aws.ToString(o.Key))
			}
		}
	}
	return out, nil
}

// Copy copies an object within a bucket on the server (no download).
func (c *Client) Copy(ctx context.Context, bucket, src, dst string) error {
	_, err := c.s3.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(dst), CopySource: aws.String(bucket + "/" + src),
	})
	if isNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("s3x: copy: %w", err)
	}
	return nil
}

// Delete removes an object, for example one that failed confirmation.
func (c *Client) Delete(ctx context.Context, bucket, key string) error {
	if _, err := c.s3.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)}); err != nil {
		return fmt.Errorf("s3x: delete: %w", err)
	}
	return nil
}

// Ping is a readiness probe: the bucket is reachable with our credentials.
func (c *Client) Ping(bucket string) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := c.s3.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucket)})
		return err
	}
}

func mimeAllowed(ct string, allowed []Kind) bool {
	ct = strings.ToLower(strings.TrimSpace(strings.SplitN(ct, ";", 2)[0]))
	for _, k := range allowed {
		if mimeOf[k] == ct {
			return true
		}
	}
	return false
}

// readUpTo reads at most n bytes.
func readUpTo(r io.Reader, n int) ([]byte, error) {
	buf := make([]byte, n)
	m, err := io.ReadFull(r, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return buf[:m], nil
}
