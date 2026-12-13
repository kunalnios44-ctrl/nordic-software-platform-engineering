package api

import (
	"encoding/json"
	"net/http"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/policy"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/security"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/pkg/version"
)

type Handler struct {
	evaluator *policy.Evaluator
}

type evaluateRequest struct {
	Actor    string `json:"actor"`
	Action   string `json:"action"`
	Resource string `json:"resource"`
}

type evaluateResponse struct {
	Allowed   bool   `json:"allowed"`
	MatchedID string `json:"matched_id"`
	Reason    string `json:"reason"`
	RequestID string `json:"request_id"`
}

func NewHandler(evaluator *policy.Evaluator) *Handler {
	return &Handler{evaluator: evaluator}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"version": version.Current(),
	})
}

func (h *Handler) EvaluatePolicy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	var req evaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid json payload",
		})
		return
	}

	if err := security.ValidateIdentifier("actor", req.Actor, 128); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}
	if err := security.ValidateIdentifier("action", req.Action, 128); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}
	if err := security.ValidateIdentifier("resource", req.Resource, 256); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	reqID, _ := r.Context().Value(contextKey("request_id")).(string)
	decision := h.evaluator.Evaluate(policy.Request{
		Actor:     req.Actor,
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

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
