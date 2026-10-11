package responsehelper

import (
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
)

func TestNewError(t *testing.T) {
	e := New(codes.NotFound, "PRODUCT_NOT_FOUND", "product not found")

	if got := e.Error(); got != "product not found" {
		t.Errorf("Error() = %q, want %q", got, "product not found")
	}
	if !errors.Is(fmt.Errorf("get: %w", e), e) {
		t.Error("errors.Is through %w = false, want true")
	}
}
