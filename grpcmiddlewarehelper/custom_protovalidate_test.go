package grpcmiddlewarehelper

import (
	"strings"
	"testing"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	"buf.build/go/protovalidate"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/proto"
)

func fieldElement(name string) *validate.FieldPathElement {
	return validate.FieldPathElement_builder{FieldName: proto.String(name)}.Build()
}

func indexedElement(name string, index uint64) *validate.FieldPathElement {
	return validate.FieldPathElement_builder{FieldName: proto.String(name), Index: proto.Uint64(index)}.Build()
}

func violation(message string, elements ...*validate.FieldPathElement) *protovalidate.Violation {
	return &protovalidate.Violation{
		Proto: validate.Violation_builder{
			Field:   validate.FieldPath_builder{Elements: elements}.Build(),
			Message: proto.String(message),
		}.Build(),
	}
}

func badRequest(t *testing.T, details []any) *errdetails.BadRequest {
	t.Helper()
	for _, d := range details {
		if br, ok := d.(*errdetails.BadRequest); ok {
			return br
		}
	}
	t.Fatalf("no BadRequest in details: %v", details)
	return nil
}

func TestValidationStatus(t *testing.T) {
	valErr := &protovalidate.ValidationError{Violations: []*protovalidate.Violation{
		violation("value must be greater than or equal to 1", fieldElement("unit_price")),
	}}

	st := validationStatus(valErr, testDomain)

	if st.Code() != codes.InvalidArgument {
		t.Errorf("code = %v, want InvalidArgument", st.Code())
	}
	info := errorInfo(t, st)
	if info.GetReason() != "VALIDATION_FAILED" || info.GetDomain() != testDomain {
		t.Errorf("ErrorInfo = {%q, %q}, want {VALIDATION_FAILED, %q}", info.GetReason(), info.GetDomain(), testDomain)
	}
	fv := badRequest(t, st.Details()).GetFieldViolations()
	if len(fv) != 1 || fv[0].GetField() != "unit_price" || fv[0].GetDescription() != "value must be greater than or equal to 1" {
		t.Errorf("field violations = %v, want [{unit_price, value must be greater than or equal to 1}]", fv)
	}
	if !strings.HasPrefix(st.Message(), "validation error: ") {
		t.Errorf("message = %q, want prefix %q", st.Message(), "validation error: ")
	}
}

func TestValidationStatusIndexedPath(t *testing.T) {
	valErr := &protovalidate.ValidationError{Violations: []*protovalidate.Violation{
		violation("value is required", indexedElement("products", 0), fieldElement("code")),
	}}

	fv := badRequest(t, validationStatus(valErr, testDomain).Details()).GetFieldViolations()

	if len(fv) != 1 || fv[0].GetField() != "products[0].code" {
		t.Errorf("field violations = %v, want field products[0].code", fv)
	}
}

func TestValidationStatusKeepsAllViolations(t *testing.T) {
	valErr := &protovalidate.ValidationError{Violations: []*protovalidate.Violation{
		violation("value is required", fieldElement("name")),
		violation("value is required", fieldElement("code")),
	}}

	fv := badRequest(t, validationStatus(valErr, testDomain).Details()).GetFieldViolations()

	if len(fv) != 2 {
		t.Fatalf("field violations = %v, want 2", fv)
	}
	for i, want := range []string{"name", "code"} {
		if fv[i].GetField() != want || fv[i].GetDescription() != "value is required" {
			t.Errorf("field violations[%d] = {%q, %q}, want {%q, value is required}", i, fv[i].GetField(), fv[i].GetDescription(), want)
		}
	}
}
