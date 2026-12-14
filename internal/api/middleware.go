package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/auth"
)

type contextKey string

const principalContextKey contextKey = "principal"

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func RequestIDMiddleware(next http.Handler) http.Handler {
	return requestIDMiddleware(next, generateRequestID)
}

// requestIDMiddleware accepts a generator so entropy failures can be tested
// deterministically without mutable package-global state.
func requestIDMiddleware(next http.Handler, generate func() (string, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		if !requestIDPattern.MatchString(reqID) {
			var err error
			reqID, err = generate()
			if err != nil {
				http.Error(w, `{"error":"request ID generation failed"}`, http.StatusInternalServerError)
				return
			}
		}
		w.Header().Set("X-Request-ID", reqID)
		ctx := context.WithValue(r.Context(), contextKey("request_id"), reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AuthAndRoleMiddleware(authenticator *auth.TokenAuthenticator, allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, err := authenticator.AuthenticateBearer(r.Header.Get("Authorization"))
			if err != nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			if len(allowedRoles) > 0 {
				if err := auth.AuthorizeRole(principal, allowedRoles...); err != nil {
					http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
					return
				}
			}
			ctx := context.WithValue(r.Context(), principalContextKey, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func generateRequestID() (string, error) {
	b := make([]byte, 8)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", errors.New("secure random source unavailable")
	}
	return hex.EncodeToString(b), nil
}
