package grpcmiddlewarehelper

import (
	"fmt"
	"testing"

	"github.com/dangngochoainam/gopkg/responsehelper"
	"google.golang.org/grpc/codes"
)

func TestToStatusCustomErrorWrapped(t *testing.T) {
	err := fmt.Errorf("get: %w", responsehelper.New(codes.NotFound, "PRODUCT_NOT_FOUND", "product not found"))

	st := ToStatus(err, testDomain)

	assertStatus(t, st, codes.NotFound, "PRODUCT_NOT_FOUND")
	if want := "get: product not found"; st.Message() != want {
		t.Errorf("message = %q, want %q", st.Message(), want)
	}
}

func TestGenericReasons(t *testing.T) {
	for got, want := range map[string]string{
		ReasonValidationFailed: "VALIDATION_FAILED",
		ReasonDeadlineExceeded: "DEADLINE_EXCEEDED",
		ReasonCanceled:         "CANCELED",
		ReasonInternal:         "INTERNAL_SERVER_ERROR",
	} {
		if got != want {
			t.Errorf("reason = %q, want %q", got, want)
		}
	}
}
