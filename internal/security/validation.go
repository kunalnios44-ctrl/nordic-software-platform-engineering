package security

import (
	"fmt"
	"strings"
	"unicode"
)

func ValidateIdentifier(field, value string, maxLen int) error {
	v := strings.TrimSpace(value)
	if v == "" {
		return fmt.Errorf("%s must not be empty", field)
	}
	if len(v) > maxLen {
		return fmt.Errorf("%s exceeds max length of %d", field, maxLen)
	}
	for _, r := range v {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' && r != '.' {
			return fmt.Errorf("%s contains invalid character %q", field, r)
		}
	}
	return nil
}

func RejectControlChars(field, value string) error {
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return fmt.Errorf("%s contains invalid control character", field)
		}
	}
	return nil
}
