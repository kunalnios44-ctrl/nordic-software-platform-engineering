package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/auth"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/policy"
)

func withPrincipal(r *http.Request, p auth.Principal) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), principalContextKey, p))
}

func TestHealthAndReadiness(t *testing.T) {
	state := NewReadiness()
	h := NewHandler(policy.NewEvaluator(nil, nil), state)

	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		want    int
	}{
		{"liveness independent of readiness", h.Health, http.StatusOK},
		{"initially not ready", h.Ready, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tc.handler(rec, httptest.NewRequest(http.MethodGet, "/", nil))
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d", rec.Code, tc.want)
			}
		})
	}
	state.SetReady()
	rec := httptest.NewRecorder()
	h.Ready(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ready status=%d want=%d", rec.Code, http.StatusOK)
	}
	state.SetNotReady()
	rec = httptest.NewRecorder()
	h.Ready(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("draining status=%d want=%d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestEvaluatePolicyUsesAuthenticatedPrincipal(t *testing.T) {
	h := NewHandler(policy.NewEvaluator([]policy.Rule{{ID: "trusted-principal-rule", Subject: "trusted-service", Action: "read", Resource: "reports", Effect: policy.EffectAllow}}, nil))
	body := `{"actor":"forged-actor","action":"read","resource":"reports"}`
	req := withPrincipal(httptest.NewRequest(http.MethodPost, "/v1/policies/evaluate", strings.NewReader(body)), auth.Principal{ID: "trusted-service"})
	rec := httptest.NewRecorder()
	h.EvaluatePolicy(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("body actor must be rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = withPrincipal(httptest.NewRequest(http.MethodPost, "/v1/policies/evaluate", strings.NewReader(`{"action":"read","resource":"reports"}`)), auth.Principal{ID: "trusted-service"})
	rec = httptest.NewRecorder()
	h.EvaluatePolicy(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response evaluateResponse
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !response.Allowed || response.MatchedID != "trusted-principal-rule" {
		t.Fatalf("decision = %+v; want authenticated principal rule", response)
	}
}

func TestEvaluatePolicyRejectsMissingPrincipal(t *testing.T) {
	h := NewHandler(policy.NewEvaluator(nil, nil))
	rec := httptest.NewRecorder()
	h.EvaluatePolicy(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"action":"read","resource":"x"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d want=%d", rec.Code, http.StatusUnauthorized)
	}
}

func TestEvaluatePolicyStrictBoundedSingleJSON(t *testing.T) {
	h := NewHandler(policy.NewEvaluator(nil, nil))
	tests := []struct {
		name, body string
		want       int
	}{
		{"unknown field", `{"action":"read","resource":"x","unexpected":true}`, http.StatusBadRequest},
		{"second object", `{"action":"read","resource":"x"} {}`, http.StatusBadRequest},
		{"trailing garbage", `{"action":"read","resource":"x"} trailing`, http.StatusBadRequest},
		{"oversized", `{"action":"read","resource":"` + strings.Repeat("a", maxPolicyRequestBodyBytes) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := withPrincipal(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body)), auth.Principal{ID: "trusted-service"})
			rec := httptest.NewRecorder()
			h.EvaluatePolicy(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestEvaluatePolicyResponseIsJSON(t *testing.T) {
	h := NewHandler(policy.NewEvaluator(nil, nil))
	req := withPrincipal(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"action":"read","resource":"reports"}`)), auth.Principal{ID: "trusted-service"})
	rec := httptest.NewRecorder()
	h.EvaluatePolicy(rec, req)
	var payload evaluateResponse
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Allowed {
		t.Fatal("empty policy set must default deny")
	}
}

func TestReadinessStateIsSafeForConcurrentAccess(t *testing.T) {
	state := NewReadiness()
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for j := 0; j < 1000; j++ {
				state.SetReady()
				_ = state.IsReady()
				state.SetNotReady()
				_ = state.IsReady()
			}
		}()
	}
	workers.Wait()
}
