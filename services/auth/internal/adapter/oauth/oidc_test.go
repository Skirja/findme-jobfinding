package oauth_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"golang.org/x/oauth2"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/oauth"
)

// fakeIDP is a minimal OIDC provider: it checks the PKCE verifier against
// the challenge of the authorize URL and serves userinfo.
func fakeIDP(t *testing.T, challenge *string, userinfo string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if r.Form.Get("code") != "good-code" || base64.RawURLEncoding.EncodeToString(sum[:]) != *challenge {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer", "expires_in": 60})
	})
	mux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer at" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(userinfo))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func provider(srv *httptest.Server) *oauth.Provider {
	return &oauth.Provider{
		Config: oauth2.Config{
			ClientID: "id", ClientSecret: "secret", RedirectURL: "https://findme.test/cb",
			Endpoint: oauth2.Endpoint{AuthURL: srv.URL + "/authorize", TokenURL: srv.URL + "/token", AuthStyle: oauth2.AuthStyleInParams},
		},
		UserInfoURL: srv.URL + "/userinfo",
		HTTP:        srv.Client(),
	}
}

// TC-AUTH-109, TC-AUTH-110: the provider uses PKCE S256 and reads the OIDC
// identity, including email_verified sent as a string.
func TestTC_AUTH_109_OIDCExchange(t *testing.T) {
	for _, info := range []string{
		`{"sub":"g-1","email":"rina@gmail.com","email_verified":true,"name":"Rina"}`,
		`{"sub":"g-1","email":"rina@gmail.com","email_verified":"true","name":"Rina"}`,
	} {
		var challenge string
		srv := fakeIDP(t, &challenge, info)
		p := provider(srv)
		u, _ := url.Parse(p.AuthCodeURL("st", "verifier-0123456789-0123456789-0123456789ab"))
		if u.Query().Get("state") != "st" || u.Query().Get("code_challenge_method") != "S256" {
			t.Fatalf("authorize url = %s", u)
		}
		challenge = u.Query().Get("code_challenge")
		id, err := p.Exchange(t.Context(), "good-code", "verifier-0123456789-0123456789-0123456789ab")
		if err != nil || id.Subject != "g-1" || id.Email != "rina@gmail.com" || !id.EmailVerified || id.Name != "Rina" {
			t.Fatalf("identity = %+v, %v", id, err)
		}
		if _, err := p.Exchange(t.Context(), "good-code", "wrong-verifier-0123456789-0123456789-01234"); err == nil {
			t.Fatal("a wrong PKCE verifier must fail")
		}
	}
}

func TestOIDCExchangeErrors(t *testing.T) {
	var challenge string
	srv := fakeIDP(t, &challenge, `{"email":"x@y.z"}`)
	p := provider(srv)
	u, _ := url.Parse(p.AuthCodeURL("st", "v-0123456789-0123456789-0123456789-0123456"))
	challenge = u.Query().Get("code_challenge")
	if _, err := p.Exchange(t.Context(), "good-code", "v-0123456789-0123456789-0123456789-0123456"); err == nil {
		t.Fatal("userinfo without sub accepted")
	}
	if _, err := p.Exchange(t.Context(), "bad-code", "v-0123456789-0123456789-0123456789-0123456"); err == nil {
		t.Fatal("bad code accepted")
	}
}
