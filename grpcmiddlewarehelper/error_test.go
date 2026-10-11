package grpcmiddlewarehelper

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/dangngochoainam/gopkg/responsehelper"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const testDomain = "gm-test"

// errorInfo returns the single ErrorInfo attached to st, failing the test if
// there is not exactly one.
func errorInfo(t *testing.T, st *status.Status) *errdetails.ErrorInfo {
	t.Helper()
	var found []*errdetails.ErrorInfo
	for _, d := range st.Details() {
		if info, ok := d.(*errdetails.ErrorInfo); ok {
			found = append(found, info)
		}
	}
	if len(found) != 1 {
		t.Fatalf("want exactly 1 ErrorInfo, got %d (details: %v)", len(found), st.Details())
	}
	return found[0]
}

func assertStatus(t *testing.T, st *status.Status, wantCode codes.Code, wantReason string) {
	t.Helper()
	if st.Code() != wantCode {
		t.Errorf("code = %v, want %v", st.Code(), wantCode)
	}
	info := errorInfo(t, st)
	if info.GetReason() != wantReason {
		t.Errorf("reason = %q, want %q", info.GetReason(), wantReason)
	}
	if info.GetDomain() != testDomain {
		t.Errorf("domain = %q, want %q", info.GetDomain(), testDomain)
	}
}

func TestToStatusSentinels(t *testing.T) {
	tests := []struct {
		err    error
		code   codes.Code
		reason string
	}{
		{context.DeadlineExceeded, codes.DeadlineExceeded, "DEADLINE_EXCEEDED"},
		{context.Canceled, codes.Canceled, "CANCELED"},
		{responsehelper.New(codes.InvalidArgument, "BAD_REQUEST", "bad request"), codes.InvalidArgument, "BAD_REQUEST"},
		{responsehelper.New(codes.NotFound, "PRODUCT_NOT_FOUND", "product not found"), codes.NotFound, "PRODUCT_NOT_FOUND"},
		{responsehelper.New(codes.AlreadyExists, "CONFLICT", "conflict"), codes.AlreadyExists, "CONFLICT"},
	}
	for _, tt := range tests {
		t.Run(tt.reason, func(t *testing.T) {
			assertStatus(t, ToStatus(tt.err, testDomain), tt.code, tt.reason)
		})
	}
}

func TestToStatusWrappedSentinel(t *testing.T) {
	errBadRequest := responsehelper.New(codes.InvalidArgument, "BAD_REQUEST", "bad request")
	err := fmt.Errorf("list: %w", fmt.Errorf("%w: sortBy must be created_at or name", errBadRequest))

	st := ToStatus(err, testDomain)

	assertStatus(t, st, codes.InvalidArgument, "BAD_REQUEST")
	if want := "list: bad request: sortBy must be created_at or name"; st.Message() != want {
		t.Errorf("message = %q, want %q", st.Message(), want)
	}
}

func TestToStatusUnknownError(t *testing.T) {
	st := ToStatus(errors.New("pq: connection refused"), testDomain)

	assertStatus(t, st, codes.Internal, "INTERNAL_SERVER_ERROR")
	if want := "pq: connection refused"; st.Message() != want {
		t.Errorf("message = %q, want %q", st.Message(), want)
	}
}

func TestToStatusContextErrors(t *testing.T) {
	assertStatus(t, ToStatus(fmt.Errorf("query: %w", context.DeadlineExceeded), testDomain), codes.DeadlineExceeded, "DEADLINE_EXCEEDED")
	assertStatus(t, ToStatus(fmt.Errorf("query: %w", context.Canceled), testDomain), codes.Canceled, "CANCELED")
}

func TestToStatusKeepsExistingStatus(t *testing.T) {
	st := ToStatus(status.Error(codes.NotFound, "x"), testDomain)

	if st.Code() != codes.NotFound {
		t.Errorf("code = %v, want NotFound", st.Code())
	}
	if st.Message() != "x" {
		t.Errorf("message = %q, want %q", st.Message(), "x")
	}
	if n := len(st.Details()); n != 0 {
		t.Errorf("details = %d, want 0", n)
	}
}

func TestErrorInterceptorPassesSuccess(t *testing.T) {
	interceptor := ErrorUnaryServerInterceptor(testDomain)

	resp, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/test/Ok"},
		func(context.Context, any) (any, error) { return "ok", nil })

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if resp != "ok" {
		t.Errorf("resp = %v, want ok", resp)
	}
}

func TestErrorInterceptorConvertsRecoveredPanic(t *testing.T) {
	outer := ErrorUnaryServerInterceptor(testDomain)
	inner := RecoveryUnaryServerInterceptor()
	info := &grpc.UnaryServerInfo{FullMethod: "/test/Panic"}

	_, err := outer(context.Background(), nil, info, func(ctx context.Context, req any) (any, error) {
		return inner(ctx, req, info, func(context.Context, any) (any, error) {
			panic("boom")
		})
	})

	assertStatus(t, status.Convert(err), codes.Internal, "INTERNAL_SERVER_ERROR")
}
