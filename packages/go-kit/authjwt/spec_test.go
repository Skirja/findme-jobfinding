package authjwt_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

const specDoc = `
openapi: 3.1.0
info: {title: t, version: "1"}
servers: [{url: /api/v1}]
security: [{bearerAuth: []}]
paths:
  /public:
    post:
      security: []
      responses: {'200': {description: ok}}
  /private:
    get:
      responses: {'200': {description: ok}}
  /optional:
    get:
      security: [{}, {bearerAuth: []}]
      responses: {'200': {description: ok}}
  /.well-known/keys:
    servers: [{url: /}]
    get:
      security: []
      responses: {'200': {description: ok}}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
`

func TestSpecMiddleware(t *testing.T) {
	spec, err := openapi3.NewLoader().LoadFromData([]byte(specDoc))
	if err != nil {
		t.Fatal(err)
	}
	k := testkit.RSAKey(t)
	mw, err := authjwt.SpecMiddleware(spec, verifier(t))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := authjwt.FromContext(r.Context()); ok {
			w.Header().Set("X-Authed", "1")
		}
		w.WriteHeader(http.StatusOK)
	}))
	token := testkit.MintJWT(t, k, testkit.TokenOptions{})
	expired := testkit.MintJWT(t, k, testkit.TokenOptions{IssuedAt: time.Now().Add(-time.Hour), TTL: time.Minute})
	tests := []struct {
		name, method, path, token string
		want                      int
		authed                    bool
	}{
		{"public without token", http.MethodPost, "/api/v1/public", "", http.StatusOK, false},
		{"absolute public path", http.MethodGet, "/.well-known/keys", "", http.StatusOK, false},
		{"protected without token", http.MethodGet, "/api/v1/private", "", http.StatusUnauthorized, false},
		{"protected with token", http.MethodGet, "/api/v1/private", token, http.StatusOK, true},
		{"optional without token", http.MethodGet, "/api/v1/optional", "", http.StatusOK, false},
		{"optional with token", http.MethodGet, "/api/v1/optional", token, http.StatusOK, true},
		{"optional with a bad token is anonymous", http.MethodGet, "/api/v1/optional", "garbage", http.StatusOK, false},
		{"optional with an expired token", http.MethodGet, "/api/v1/optional", expired, http.StatusUnauthorized, false},
		{"unknown path passes to router", http.MethodGet, "/api/v1/nope", "", http.StatusOK, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.want || (rec.Header().Get("X-Authed") == "1") != tt.authed {
				t.Fatalf("got %d authed=%q", rec.Code, rec.Header().Get("X-Authed"))
			}
		})
	}
}
