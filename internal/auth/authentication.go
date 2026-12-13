package auth

import (
	"crypto/subtle"
	"strings"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/pkg/errors"
)

type Principal struct {
	ID    string
	Roles []string
}

type TokenAuthenticator struct {
	expectedToken string
	defaultActor  Principal
}

func NewTokenAuthenticator(expectedToken string, defaultActor Principal) *TokenAuthenticator {
	return &TokenAuthenticator{
		expectedToken: strings.TrimSpace(expectedToken),
		defaultActor:  defaultActor,
	}
}

func (a *TokenAuthenticator) AuthenticateBearer(authHeader string) (Principal, error) {
	if a.expectedToken == "" {
		return Principal{}, errors.ErrUnauthorized
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return Principal{}, errors.ErrUnauthorized
	}

	token := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	if token == "" {
		return Principal{}, errors.ErrUnauthorized
	}

	if subtle.ConstantTimeCompare([]byte(token), []byte(a.expectedToken)) != 1 {
		return Principal{}, errors.ErrUnauthorized
	}

	return a.defaultActor, nil
}
