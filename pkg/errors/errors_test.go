package errors

import (
	stderrors "errors"
	"testing"
)

func TestWrapPreservesSentinel(t *testing.T) {
	got := Wrap(ErrNotFound, "load user")
	if !stderrors.Is(got, ErrNotFound) {
		t.Fatalf("Wrap() = %v; want error wrapping ErrNotFound", got)
	}
}

func TestWrapNil(t *testing.T) {
	if got := Wrap(nil, "context"); got != nil {
		t.Fatalf("Wrap(nil) = %v; want nil", got)
	}
}

func TestWrapEmptyMessage(t *testing.T) {
	if got := Wrap(ErrForbidden, ""); got != ErrForbidden {
		t.Fatalf("Wrap() = %v; want original error", got)
	}
}
