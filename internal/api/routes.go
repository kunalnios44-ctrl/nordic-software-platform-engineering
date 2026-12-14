package api

import (
	"net/http"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/auth"
)

// NewRouter registers the platform API endpoints and applies request-scoped
// middleware. Protected endpoints require a valid bearer token and one of the
// supplied roles.
func NewRouter(handler *Handler, authenticator *auth.TokenAuthenticator, allowedRoles ...string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.Health)
	mux.Handle(
		"POST /v1/policies/evaluate",
		AuthAndRoleMiddleware(authenticator, allowedRoles...)(
			http.HandlerFunc(handler.EvaluatePolicy),
		),
	)

	return RequestIDMiddleware(mux)
}
