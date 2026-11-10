package authjwt

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// SpecMiddleware applies v.Middleware to every operation of spec that needs a
// credential and lets public operations (`security: []`, API.md §2.1)
// through. An optional operation (an empty requirement `{}` next to the
// bearer one, API.md "Optional") gets the claims of a valid token; an
// expired token is 401 TOKEN_EXPIRED (so the client refreshes), and a
// missing, invalid or revoked token is served as anonymous. The security
// requirement comes from the contract, so a new
// operation is protected unless its spec says otherwise. Requests that
// match no operation pass through for the router to answer 404/405.
func SpecMiddleware(spec *openapi3.T, v *Verifier) (func(http.Handler) http.Handler, error) {
	cp := *spec
	if len(cp.Servers) == 0 || !strings.HasPrefix(cp.Servers[0].URL, "/") {
		cp.Servers = openapi3.Servers{{URL: "/"}}
	} else {
		cp.Servers = openapi3.Servers{{URL: cp.Servers[0].URL}}
	}
	router, err := gorillamux.NewRouter(&cp)
	if err != nil {
		return nil, fmt.Errorf("authjwt: openapi router: %w", err)
	}
	return func(next http.Handler) http.Handler {
		protected := v.Middleware(next)
		optional := v.Optional(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			route, _, err := router.FindRoute(r)
			if err != nil {
				if errors.Is(err, routers.ErrPathNotFound) || errors.Is(err, routers.ErrMethodNotAllowed) {
					next.ServeHTTP(w, r)
					return
				}
				protected.ServeHTTP(w, r)
				return
			}
			if isPublic(&cp, route.Operation) {
				next.ServeHTTP(w, r)
				return
			}
			if isOptional(&cp, route.Operation) {
				optional.ServeHTTP(w, r)
				return
			}
			protected.ServeHTTP(w, r)
		})
	}, nil
}

// isPublic reports whether op declares no security requirement: an
// explicit empty `security` on the operation, or none at all when the
// document has no global requirement.
func isPublic(spec *openapi3.T, op *openapi3.Operation) bool {
	if op.Security != nil {
		return len(*op.Security) == 0
	}
	return len(spec.Security) == 0
}

// isOptional reports whether op accepts an anonymous caller next to a
// credential: one of its security requirements is empty.
func isOptional(spec *openapi3.T, op *openapi3.Operation) bool {
	reqs := spec.Security
	if op.Security != nil {
		reqs = *op.Security
	}
	for _, r := range reqs {
		if len(r) == 0 {
			return true
		}
	}
	return false
}
