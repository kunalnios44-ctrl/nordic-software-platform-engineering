package auth

import (
	"strings"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/pkg/errors"
)

func AuthorizeRole(p Principal, allowedRoles ...string) error {
	if strings.TrimSpace(p.ID) == "" {
		return errors.ErrUnauthorized
	}

	for _, userRole := range p.Roles {
		for _, allowed := range allowedRoles {
			if strings.EqualFold(strings.TrimSpace(userRole), strings.TrimSpace(allowed)) {
				return nil
			}
		}
	}

	return errors.ErrForbidden
}
