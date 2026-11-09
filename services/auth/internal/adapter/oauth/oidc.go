// Package oauth implements the Google and LinkedIn sign-in providers
// (FR-109, FR-110) as OpenID Connect authorization-code flows with PKCE
// S256, reading the identity from the provider's userinfo endpoint.
package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
)

// Provider endpoints.
const (
	googleAuthorizeURL   = "https://accounts.google.com/o/oauth2/v2/auth"
	googleExchangeURL    = "https://oauth2.googleapis.com/token"
	googleUserInfoURL    = "https://openidconnect.googleapis.com/v1/userinfo"
	linkedInAuthorizeURL = "https://www.linkedin.com/oauth/v2/authorization"
	linkedInExchangeURL  = "https://www.linkedin.com/oauth/v2/accessToken"
	linkedInUserInfoURL  = "https://api.linkedin.com/v2/userinfo"
)

// Provider is one OIDC provider.
type Provider struct {
	Config      oauth2.Config
	UserInfoURL string
	// HTTP is the client for the token and userinfo calls.
	HTTP *http.Client
}

// Google returns the Google provider; redirectURL is the absolute callback.
func Google(clientID, secret, redirectURL string) *Provider {
	return &Provider{
		Config: oauth2.Config{
			ClientID: clientID, ClientSecret: secret, RedirectURL: redirectURL,
			Endpoint: oauth2.Endpoint{
				AuthURL:   googleAuthorizeURL,
				TokenURL:  googleExchangeURL,
				AuthStyle: oauth2.AuthStyleInParams,
			},
			Scopes: []string{"openid", "email", "profile"},
		},
		UserInfoURL: googleUserInfoURL,
		HTTP:        &http.Client{Timeout: 10 * time.Second},
	}
}

// LinkedIn returns the LinkedIn provider (Sign In with LinkedIn using
// OpenID Connect).
func LinkedIn(clientID, secret, redirectURL string) *Provider {
	return &Provider{
		Config: oauth2.Config{
			ClientID: clientID, ClientSecret: secret, RedirectURL: redirectURL,
			Endpoint: oauth2.Endpoint{
				AuthURL:   linkedInAuthorizeURL,
				TokenURL:  linkedInExchangeURL,
				AuthStyle: oauth2.AuthStyleInParams,
			},
			Scopes: []string{"openid", "email", "profile"},
		},
		UserInfoURL: linkedInUserInfoURL,
		HTTP:        &http.Client{Timeout: 10 * time.Second},
	}
}

// AuthCodeURL implements auth.OAuthProvider.
func (p *Provider) AuthCodeURL(state, verifier string) string {
	return p.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
}

// Exchange implements auth.OAuthProvider: it swaps the code for a token and
// reads the userinfo claims sub, email, email_verified and name.
func (p *Provider) Exchange(ctx context.Context, code, verifier string) (auth.Identity, error) {
	ctx = context.WithValue(ctx, oauth2.HTTPClient, p.HTTP)
	tok, err := p.Config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return auth.Identity{}, fmt.Errorf("oauth: code exchange: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.UserInfoURL, nil)
	if err != nil {
		return auth.Identity{}, err
	}
	tok.SetAuthHeader(req)
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return auth.Identity{}, fmt.Errorf("oauth: userinfo: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return auth.Identity{}, fmt.Errorf("oauth: userinfo returned %d", resp.StatusCode)
	}
	var info struct {
		Sub           string          `json:"sub"`
		Email         string          `json:"email"`
		EmailVerified json.RawMessage `json:"email_verified"`
		Name          string          `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&info); err != nil {
		return auth.Identity{}, fmt.Errorf("oauth: userinfo body: %w", err)
	}
	if info.Sub == "" {
		return auth.Identity{}, errors.New("oauth: userinfo without sub")
	}
	// Some providers send email_verified as a string.
	verified := strings.Trim(string(info.EmailVerified), `"`) == "true"
	return auth.Identity{Subject: info.Sub, Email: info.Email, EmailVerified: verified, Name: info.Name}, nil
}
