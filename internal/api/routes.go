package api

import (
	"net/http"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/auth"
)

// NewRouter registers public health probes and the authenticated policy API.
func NewRouter(handler *Handler, authenticator *auth.TokenAuthenticator, allowedRoles ...string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.Health)
	mux.HandleFunc("GET /readyz", handler.Ready)
	mux.Handle(
		"POST /v1/policies/evaluate",
		AuthAndRoleMiddleware(authenticator, allowedRoles...)(
			http.HandlerFunc(handler.EvaluatePolicy),
		),
	)
	return RequestIDMiddleware(mux)
}
