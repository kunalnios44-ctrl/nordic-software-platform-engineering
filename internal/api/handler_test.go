package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/policy"
)

func TestHealth(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	NewHandler(policy.NewEvaluator(nil, nil)).Health(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var payload map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&payload); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if payload["status"] != "ok" {
		t.Errorf("status field = %q, want ok", payload["status"])
	}
	if payload["version"] == "" {
		t.Error("version field must not be empty")
	}
}

func TestEvaluatePolicy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantAllow  bool
		wantReason string
	}{
		{
			name:       "valid request defaults to deny",
			method:     http.MethodPost,
			body:       `{"actor":"service-a","action":"read","resource":"reports"}`,
			wantStatus: http.StatusOK,
			wantAllow:  false,
			wantReason: "default deny: no matching rule",
		},
		{
			name:       "invalid JSON",
			method:     http.MethodPost,
			body:       `{"actor":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid identifier",
			method:     http.MethodPost,
			body:       `{"actor":"service/a","action":"read","resource":"reports"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "method not allowed",
			method:     http.MethodGet,
			body:       `{}`,
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler := NewHandler(policy.NewEvaluator(nil, nil))
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, "/v1/policies/evaluate", strings.NewReader(tt.body))

			handler.EvaluatePolicy(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if tt.wantStatus != http.StatusOK {
				return
			}

			var payload evaluateResponse
			if err := json.NewDecoder(recorder.Body).Decode(&payload); err != nil {
				t.Fatalf("decode evaluation response: %v", err)
			}
			if payload.Allowed != tt.wantAllow {
				t.Errorf("allowed = %t, want %t", payload.Allowed, tt.wantAllow)
			}
			if payload.Reason != tt.wantReason {
				t.Errorf("reason = %q, want %q", payload.Reason, tt.wantReason)
			}
		})
	}
}

func TestEvaluatePolicyIncludesRequestID(t *testing.T) {
	t.Parallel()

	handler := NewHandler(policy.NewEvaluator(nil, nil))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/policies/evaluate",
		strings.NewReader(`{"actor":"service-a","action":"read","resource":"reports"}`),
	)
	request = request.WithContext(context.WithValue(request.Context(), contextKey("request_id"), "request-123"))

	handler.EvaluatePolicy(recorder, request)

	var payload evaluateResponse
	if err := json.NewDecoder(recorder.Body).Decode(&payload); err != nil {
		t.Fatalf("decode evaluation response: %v", err)
	}
	if payload.RequestID != "request-123" {
		t.Errorf("request_id = %q, want request-123", payload.RequestID)
	}
}
