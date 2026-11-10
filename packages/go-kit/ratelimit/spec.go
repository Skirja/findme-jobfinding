package ratelimit

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// Extension is the OpenAPI operation extension that declares a
// service-level limit: `x-rate-limit: {per: ip|user, limit: <n>, window:
// <seconds>, bucket?: <name>, code?: <error code>}`. Operations that name the
// same bucket share one counter; code replaces RATE_LIMITED in the 429.
const Extension = "x-rate-limit"

type specLimit struct {
	Per    string `json:"per"`
	Limit  int    `json:"limit"`
	Window int    `json:"window"`
	Bucket string `json:"bucket"`
	Code   string `json:"code"`
}

// SpecMiddleware enforces the `x-rate-limit` of each operation in spec. Every
// operation gets its own bucket (the rule is named after its operationId)
// unless it names a shared one, so limits declared on different endpoints
// share a counter only when they say so. `per: ip`
// keys by ClientIP, `per: user` by UserOrIP; place it after the
// authentication middleware so the claims are known. Operations without the
// extension, and requests that match no operation, pass through.
func SpecMiddleware(spec *openapi3.T, l Limiter, logger *slog.Logger) (func(http.Handler) http.Handler, error) {
	cp := *spec
	if len(cp.Servers) == 0 || !strings.HasPrefix(cp.Servers[0].URL, "/") {
		cp.Servers = openapi3.Servers{{URL: "/"}}
	} else {
		cp.Servers = openapi3.Servers{{URL: cp.Servers[0].URL}}
	}
	router, err := gorillamux.NewRouter(&cp)
	if err != nil {
		return nil, fmt.Errorf("ratelimit: openapi router: %w", err)
	}
	limited := map[*openapi3.Operation]func(http.Handler) http.Handler{}
	for _, item := range cp.Paths.Map() {
		for _, op := range item.Operations() {
			raw, ok := op.Extensions[Extension]
			if !ok {
				continue
			}
			mw, err := operationLimit(op, raw, l, logger)
			if err != nil {
				return nil, err
			}
			limited[op] = mw
		}
	}
	return func(next http.Handler) http.Handler {
		wrapped := make(map[*openapi3.Operation]http.Handler, len(limited))
		for op, mw := range limited {
			wrapped[op] = mw(next)
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			route, _, err := router.FindRoute(r)
			if err != nil {
				if !errors.Is(err, routers.ErrPathNotFound) && !errors.Is(err, routers.ErrMethodNotAllowed) {
					logger.DebugContext(r.Context(), "rate limit route lookup", "error", err.Error())
				}
				next.ServeHTTP(w, r)
				return
			}
			if h, ok := wrapped[route.Operation]; ok {
				h.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}, nil
}

func operationLimit(op *openapi3.Operation, raw any, l Limiter, logger *slog.Logger) (func(http.Handler) http.Handler, error) {
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var sl specLimit
	if err := json.Unmarshal(b, &sl); err != nil {
		return nil, fmt.Errorf("ratelimit: %s of %s: %w", Extension, op.OperationID, err)
	}
	if op.OperationID == "" || sl.Limit <= 0 || sl.Window <= 0 {
		return nil, fmt.Errorf("ratelimit: %s of %q needs an operationId, limit > 0 and window > 0", Extension, op.OperationID)
	}
	var key KeyFunc
	switch sl.Per {
	case "ip":
		key = ClientIP
	case "user":
		key = UserOrIP
	default:
		return nil, fmt.Errorf("ratelimit: %s of %s: per must be ip or user, got %q", Extension, op.OperationID, sl.Per)
	}
	name := op.OperationID
	if sl.Bucket != "" {
		name = "bucket:" + sl.Bucket
	}
	rule := Rule{Name: name, Limit: sl.Limit, Window: time.Duration(sl.Window) * time.Second, Code: sl.Code}
	return Middleware(l, rule, key, logger), nil
}
