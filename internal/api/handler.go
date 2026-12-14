package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/auth"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/policy"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/security"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/pkg/version"
)

const maxPolicyRequestBodyBytes = 16 << 10

type Handler struct {
	evaluator *policy.Evaluator
	readiness *Readiness
}

type evaluateRequest struct {
	Action   string `json:"action"`
	Resource string `json:"resource"`
}

type evaluateResponse struct {
	Allowed   bool   `json:"allowed"`
	MatchedID string `json:"matched_id"`
	Reason    string `json:"reason"`
	RequestID string `json:"request_id"`
}

func NewHandler(evaluator *policy.Evaluator, readiness ...*Readiness) *Handler {
	state := NewReadiness()
	if len(readiness) > 0 && readiness[0] != nil {
		state = readiness[0]
	}
	return &Handler{evaluator: evaluator, readiness: state}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"version": version.Version,
	})
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	if !h.readiness.IsReady() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *Handler) EvaluatePolicy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	principal, ok := r.Context().Value(principalContextKey).(auth.Principal)
	if !ok || principal.ID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPolicyRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var req evaluateRequest
	if err := decoder.Decode(&req); err != nil {
		writeDecodeError(w, err)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "exactly one JSON object is required"})
			return
		}
		writeDecodeError(w, err)
		return
	}

	if err := security.ValidateIdentifier("actor", principal.ID, 128); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "authenticated principal is invalid"})
		return
	}
	if err := security.ValidateIdentifier("action", req.Action, 128); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := security.ValidateIdentifier("resource", req.Resource, 256); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	reqID, _ := r.Context().Value(contextKey("request_id")).(string)
	decision := h.evaluator.Evaluate(policy.Request{
		Actor:     principal.ID,
		Action:    req.Action,
		Resource:  req.Resource,
		RequestID: reqID,
	})

	writeJSON(w, http.StatusOK, evaluateResponse{
		Allowed:   decision.Allowed,
		MatchedID: decision.MatchedID,
		Reason:    decision.Reason,
		RequestID: reqID,
	})
}

func writeDecodeError(w http.ResponseWriter, err error) {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request body too large"})
		return
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json payload"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
