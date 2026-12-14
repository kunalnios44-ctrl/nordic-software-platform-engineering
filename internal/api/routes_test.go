package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/auth"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/policy"
)

func TestNewRouter(t *testing.T) {
	t.Parallel()

	authenticator := auth.NewTokenAuthenticator("test-token", auth.Principal{
		ID:    "test-user",
		Roles: []string{"platform-admin"},
	})
	router := NewRouter(
		NewHandler(policy.NewEvaluator(nil, nil)),
		authenticator,
		"platform-admin",
	)

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		body       string
		wantStatus int
	}{
		{
			name:       "health endpoint is public",
			method:     http.MethodGet,
			path:       "/healthz",
			wantStatus: http.StatusOK,
		},
		{
			name:       "policy evaluation requires authentication",
			method:     http.MethodPost,
			path:       "/v1/policies/evaluate",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "authenticated policy evaluation succeeds",
			method:     http.MethodPost,
			path:       "/v1/policies/evaluate",
			token:      "test-token",
			body:       `{"actor":"test-user","action":"read","resource":"platform"}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "unknown route is not found",
			method:     http.MethodGet,
			path:       "/missing",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.body != "" {
				request.Header.Set("Content-Type", "application/json")
			}
			if tt.token != "" {
				request.Header.Set("Authorization", "Bearer "+tt.token)
			}
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if got := recorder.Header().Get("X-Request-ID"); got == "" {
				t.Error("response is missing X-Request-ID")
			}
		})
	}
}
