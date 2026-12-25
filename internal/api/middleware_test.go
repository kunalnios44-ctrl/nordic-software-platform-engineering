package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/auth"
)

func TestRequestIDMiddleware(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		incomingID string
		wantID     string
	}{
		{name: "preserves supplied request ID", incomingID: "client-request-123", wantID: "client-request-123"},
		{name: "generates request ID when missing"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var contextID string
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				contextID, _ = r.Context().Value(contextKey("request_id")).(string)
				w.WriteHeader(http.StatusNoContent)
			})
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.incomingID != "" {
				request.Header.Set("X-Request-ID", tt.incomingID)
			}

			RequestIDMiddleware(next).ServeHTTP(recorder, request)

			gotID := recorder.Header().Get("X-Request-ID")
			if gotID == "" {
				t.Fatal("response X-Request-ID header is empty")
			}
			if tt.wantID != "" && gotID != tt.wantID {
				t.Errorf("response request ID = %q, want %q", gotID, tt.wantID)
			}
			if tt.wantID == "" && !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(gotID) {
				t.Errorf("generated request ID %q is not 16 lowercase hexadecimal characters", gotID)
			}
			if contextID != gotID {
				t.Errorf("context request ID = %q, want %q", contextID, gotID)
			}
			if recorder.Code != http.StatusNoContent {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusNoContent)
			}
		})
	}
}

func TestAuthAndRoleMiddleware(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		token      string
		roles      []string
		header     string
		wantStatus int
	}{
		{name: "missing token", token: "secret-token", roles: []string{"platform-admin"}, wantStatus: http.StatusUnauthorized},
		{name: "invalid token", token: "secret-token", roles: []string{"platform-admin"}, header: "Bearer wrong-token", wantStatus: http.StatusUnauthorized},
		{name: "valid token and role", token: "secret-token", roles: []string{"platform-admin"}, header: "Bearer secret-token", wantStatus: http.StatusNoContent},
		{name: "valid token but forbidden role", token: "secret-token", roles: []string{"platform-admin"}, header: "Bearer secret-token", wantStatus: http.StatusForbidden},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			principalRoles := tt.roles
			if tt.name == "valid token but forbidden role" {
				principalRoles = []string{"reader"}
			}
			authenticator := auth.NewTokenAuthenticator(tt.token, auth.Principal{
				ID:    "test-user",
				Roles: principalRoles,
			})
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				principal, ok := r.Context().Value(principalContextKey).(auth.Principal)
				if !ok || principal.ID != "test-user" {
					t.Errorf("authenticated principal missing from request context: %#v", principal)
				}
				w.WriteHeader(http.StatusNoContent)
			})
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}

			AuthAndRoleMiddleware(authenticator, tt.roles...)(next).ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if called != (tt.wantStatus == http.StatusNoContent) {
				t.Errorf("next handler called = %t, want %t", called, tt.wantStatus == http.StatusNoContent)
			}
		})
	}
}

func TestRequestIDMiddlewareReplacesInvalidClientIDs(t *testing.T) {
	t.Parallel()
	invalidIDs := []string{"contains spaces", "has/slash", "comma,value", "line\nbreak", "\x00control", "é", strings.Repeat("a", 65)}
	for i, incomingID := range invalidIDs {
		incomingID := incomingID
		t.Run(fmt.Sprintf("invalid-%d", i), func(t *testing.T) {
			t.Parallel()
			var contextID string
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				contextID, _ = r.Context().Value(contextKey("request_id")).(string)
				w.WriteHeader(http.StatusNoContent)
			})
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("X-Request-ID", incomingID)
			requestIDMiddleware(next, func() (string, error) { return "0123456789abcdef", nil }).ServeHTTP(recorder, request)
			if got := recorder.Header().Get("X-Request-ID"); got != "0123456789abcdef" {
				t.Errorf("response request ID = %q", got)
			}
			if contextID != "0123456789abcdef" {
				t.Errorf("context request ID = %q", contextID)
			}
			if recorder.Code != http.StatusNoContent {
				t.Errorf("status = %d", recorder.Code)
			}
		})
	}
}

func TestRequestIDMiddlewareFailsClosedWhenGenerationFails(t *testing.T) {
	t.Parallel()
	called := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	requestIDMiddleware(next, func() (string, error) { return "", errors.New("random source unavailable") }).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	if called {
		t.Fatal("downstream handler must not run")
	}
	if got := recorder.Header().Get("X-Request-ID"); got != "" {
		t.Errorf("request ID header = %q", got)
	}
}
