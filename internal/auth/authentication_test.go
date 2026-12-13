package auth

import (
	"errors"
	"testing"

	pkgerrors "github.com/kunalnios44-ctrl/nordic-software-platform-engineering/pkg/errors"
)

func TestAuthenticateBearer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		configured string
		header     string
		wantErr    error
	}{
		{name: "valid bearer token", configured: "secret-token", header: "Bearer secret-token"},
		{name: "wrong token", configured: "secret-token", header: "Bearer wrong-token", wantErr: pkgerrors.ErrUnauthorized},
		{name: "missing bearer prefix", configured: "secret-token", header: "secret-token", wantErr: pkgerrors.ErrUnauthorized},
		{name: "empty bearer token", configured: "secret-token", header: "Bearer ", wantErr: pkgerrors.ErrUnauthorized},
		{name: "empty configured token", header: "Bearer secret-token", wantErr: pkgerrors.ErrUnauthorized},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			want := Principal{ID: "user-1", Roles: []string{"platform-admin"}}
			authenticator := NewTokenAuthenticator(tt.configured, want)
			got, err := authenticator.AuthenticateBearer(tt.header)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("AuthenticateBearer() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("AuthenticateBearer() unexpected error: %v", err)
			}
			if got.ID != want.ID {
				t.Errorf("principal ID = %q, want %q", got.ID, want.ID)
			}
			if len(got.Roles) != 1 || got.Roles[0] != want.Roles[0] {
				t.Errorf("principal roles = %v, want %v", got.Roles, want.Roles)
			}
		})
	}
}

func TestAuthenticatorDoesNotSharePrincipalRoles(t *testing.T) {
	t.Parallel()

	roles := []string{"reader"}
	authenticator := NewTokenAuthenticator("secret-token", Principal{ID: "user-1", Roles: roles})

	roles[0] = "attacker"
	roles = append(roles, "owner")

	first, err := authenticator.AuthenticateBearer("Bearer secret-token")
	if err != nil {
		t.Fatalf("first AuthenticateBearer() error: %v", err)
	}
	if len(first.Roles) != 1 || first.Roles[0] != "reader" {
		t.Fatalf("constructor retained caller-owned roles: %v", first.Roles)
	}

	first.Roles[0] = "mutated"
	first.Roles = append(first.Roles, "owner")

	second, err := authenticator.AuthenticateBearer("Bearer secret-token")
	if err != nil {
		t.Fatalf("second AuthenticateBearer() error: %v", err)
	}
	if len(second.Roles) != 1 || second.Roles[0] != "reader" {
		t.Fatalf("returned principal mutated authenticator state: %v", second.Roles)
	}
}
