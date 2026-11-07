//go:build integration

package testkit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcnats "github.com/testcontainers/testcontainers-go/modules/nats"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/valkey"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Images pinned to the versions in compose.yaml (TDD §10).
const (
	PostgresImage = "postgres:18.6"
	NATSImage     = "nats:2.15-alpine"
	ValkeyImage   = "valkey/valkey:9.0"
	GarageImage   = "dxflrs/garage:v2.5.0"
)

// Schemas maps each service to its Postgres schema (ERD §2).
var Schemas = map[string]string{
	"auth": "auth", "user": "user_profile", "job": "job", "chat": "chat",
	"payment": "payment", "ai": "ai", "admin": "admin", "notification": "notification",
}

// RolePassword is the password the test cluster gives role findme_<svc>.
func RolePassword(svc string) string { return "findme_" + svc + "_test" }

// Postgres is a running Postgres 18 with the FINDME roles and schemas from
// infra/postgres/init.
type Postgres struct {
	// SuperuserURL connects as the bootstrap superuser.
	SuperuserURL string
	host         string
	port         string
}

// ServiceURL returns a DSN for role findme_<svc>.
func (p *Postgres) ServiceURL(svc string) string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword("findme_"+svc, RolePassword(svc)),
		Host:     p.host + ":" + p.port,
		Path:     "/findme",
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

// RepoRoot walks up from the working directory to the folder holding
// go.work.
func RepoRoot(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("testkit: go.work not found")
		}
		dir = parent
	}
}

// StartPostgres runs Postgres with the infra init script and stops it when
// the test ends.
func StartPostgres(t testing.TB) *Postgres {
	t.Helper()
	ctx := context.Background()
	env := map[string]string{}
	for svc := range Schemas {
		env[fmt.Sprintf("FINDME_DB_%s_PASSWORD", upper(svc))] = RolePassword(svc)
	}
	c, err := postgres.Run(ctx, PostgresImage,
		postgres.WithDatabase("findme"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.WithInitScripts(filepath.Join(RepoRoot(t), "infra", "postgres", "init", "00-roles-schemas.sql")),
		testcontainers.WithEnv(env),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatalf("testkit: start postgres: %v", err)
	}
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	host, err := c.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := c.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}
	return &Postgres{SuperuserURL: dsn, host: host, port: port.Port()}
}

// StartNATS runs NATS with JetStream and returns its URL.
func StartNATS(t testing.TB) string {
	t.Helper()
	ctx := context.Background()
	c, err := tcnats.Run(ctx, NATSImage, testcontainers.WithCmdArgs("-js"))
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatalf("testkit: start nats: %v", err)
	}
	u, err := c.ConnectionString(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// StartValkey runs Valkey and returns a redis:// URL.
func StartValkey(t testing.TB) string {
	t.Helper()
	ctx := context.Background()
	c, err := valkey.Run(ctx, ValkeyImage)
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatalf("testkit: start valkey: %v", err)
	}
	u, err := c.ConnectionString(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// Garage is a running single-node Garage v2, the same S3 engine as dev and
// prod (ADR-0012; MinIO images are no longer pullable).
type Garage struct {
	Endpoint, Region, AccessKey, SecretKey string
}

const (
	garageAdminAuth = "testkit-admin-token"
	garageRPCHex    = "0f1e2d3c4b5a69788796a5b4c3d2e1f00f1e2d3c4b5a69788796a5b4c3d2e1f0"
	garageKeyID     = "GK0123456789abcdef01234567"
	garageSK        = "a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90"
)

// StartGarage runs Garage with the repo's infra/garage/garage.toml, assigns
// the layout, imports a test key and creates buckets with read/write/owner
// access for it.
func StartGarage(t testing.TB, buckets ...string) *Garage {
	t.Helper()
	ctx := context.Background()
	c, err := testcontainers.Run(ctx, GarageImage,
		testcontainers.WithEnv(map[string]string{"GARAGE_RPC_SECRET": garageRPCHex, "GARAGE_ADMIN_TOKEN": garageAdminAuth}),
		testcontainers.WithExposedPorts("3900/tcp", "3903/tcp"),
		testcontainers.WithFiles(testcontainers.ContainerFile{
			HostFilePath: filepath.Join(RepoRoot(t), "infra", "garage", "garage.toml"), ContainerFilePath: "/etc/garage.toml", FileMode: 0o644,
		}),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("3903/tcp").WithStartupTimeout(time.Minute)),
	)
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatalf("testkit: start garage: %v", err)
	}
	host, err := c.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s3Port, err := c.MappedPort(ctx, "3900/tcp")
	if err != nil {
		t.Fatal(err)
	}
	adminPort, err := c.MappedPort(ctx, "3903/tcp")
	if err != nil {
		t.Fatal(err)
	}
	admin := garageAdmin{base: "http://" + host + ":" + adminPort.Port(), t: t}

	var status struct {
		Nodes []struct {
			ID string `json:"id"`
		} `json:"nodes"`
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		if err := admin.call(http.MethodGet, "/v2/GetClusterStatus", nil, &status); err == nil && len(status.Nodes) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("testkit: garage admin API not ready")
		}
		time.Sleep(200 * time.Millisecond)
	}
	admin.must(http.MethodPost, "/v2/UpdateClusterLayout", map[string]any{
		"roles": []map[string]any{{"id": status.Nodes[0].ID, "zone": "dc1", "capacity": 1 << 30, "tags": []string{"test"}}},
	}, nil)
	admin.must(http.MethodPost, "/v2/ApplyClusterLayout", map[string]any{"version": 1}, nil)
	admin.must(http.MethodPost, "/v2/ImportKey", map[string]any{
		"accessKeyId": garageKeyID, "secretAccessKey": garageSK, "name": "testkit",
	}, nil)
	for _, b := range buckets {
		var info struct {
			ID string `json:"id"`
		}
		admin.must(http.MethodPost, "/v2/CreateBucket", map[string]any{"globalAlias": b}, &info)
		admin.must(http.MethodPost, "/v2/AllowBucketKey", map[string]any{
			"bucketId": info.ID, "accessKeyId": garageKeyID,
			"permissions": map[string]bool{"read": true, "write": true, "owner": true},
		}, nil)
	}
	return &Garage{Endpoint: "http://" + host + ":" + s3Port.Port(), Region: "garage", AccessKey: garageKeyID, SecretKey: garageSK}
}

type garageAdmin struct {
	base string
	t    testing.TB
}

func (g garageAdmin) call(method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, g.base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+garageAdminAuth)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("garage admin %s: %d %s", path, resp.StatusCode, msg)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (g garageAdmin) must(method, path string, body, out any) {
	g.t.Helper()
	if err := g.call(method, path, body, out); err != nil {
		g.t.Fatalf("testkit: %v", err)
	}
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}
