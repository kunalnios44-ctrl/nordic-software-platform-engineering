package auth

import (
	"errors"
	"testing"

	pkgerrors "github.com/kunalnios44-ctrl/nordic-software-platform-engineering/pkg/errors"
)

func TestAuthorizeRole(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		principal   Principal
		allowed     []string
		wantErr     error
	}{
		{
			name:      "matching role is case insensitive",
			principal: Principal{ID: "user-1", Roles: []string{"Platform-Admin"}},
			allowed:   []string{"platform-admin"},
		},
		{
			name:      "matching one of multiple allowed roles",
			principal: Principal{ID: "user-1", Roles: []string{"reader"}},
			allowed:   []string{"operator", "reader"},
		},
		{
			name:      "empty principal ID is unauthorized",
			principal: Principal{Roles: []string{"admin"}},
			allowed:   []string{"admin"},
			wantErr:   pkgerrors.ErrUnauthorized,
		},
		{
			name:      "role mismatch is forbidden",
			principal: Principal{ID: "user-1", Roles: []string{"reader"}},
			allowed:   []string{"admin"},
			wantErr:   pkgerrors.ErrForbidden,
		},
		{
			name:      "no allowed roles is forbidden",
			principal: Principal{ID: "user-1", Roles: []string{"admin"}},
			wantErr:   pkgerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := AuthorizeRole(tt.principal, tt.allowed...)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("AuthorizeRole() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("AuthorizeRole() unexpected error: %v", err)
			}
		})
	}
}
