package responsehelper

import (
	"google.golang.org/grpc/codes"
)

// Error is a domain error carrying the gRPC code and the ErrorInfo reason it
// maps to. Callers define their own sentinels with New.
type Error struct {
	Code    codes.Code
	Reason  string
	Message string
}

// New returns an Error whose Error() is message.
func New(code codes.Code, reason, message string) *Error {
	return &Error{Code: code, Reason: reason, Message: message}
}

func (e *Error) Error() string {
	return e.Message
}
