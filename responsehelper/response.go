package responsehelper

import (
	"errors"
)

const (
	StatusCodeAccept     = "ACCEPT"
	StatusCodeReject     = "REJECT"
	StatusCodeProcessing = "PROCESSING"
	StatusCodeError      = "ERROR"
)

type ReasonCode string

const (
	reasonCodeInternalServerError ReasonCode = "internal server error"
	reasonCodeBadRequest          ReasonCode = "bad request"
	reasonCodeUnauthorized        ReasonCode = "unauthorized"
	reasonCodeForbidden           ReasonCode = "forbidden"
	reasonCodeNotFound            ReasonCode = "not found"
	reasonCodeMethodNotAllowed    ReasonCode = "method not allowed"
	reasonCodeConflict            ReasonCode = "conflict"
	reasonCodeTooManyRequests     ReasonCode = "too many requests"
	reasonCodeEmailExisted        ReasonCode = "email existed"
	reasonCodeAuthAccountExisted  ReasonCode = "auth account existed"
	reasonCodeUserNotFound        ReasonCode = "user not found"
	reasonCodeSessionNotFound     ReasonCode = "session not found"
)

var reasonMessageMap = map[ReasonCode]string{
	reasonCodeInternalServerError: "Internal server error",
	reasonCodeBadRequest:          "Bad request",
	reasonCodeUnauthorized:        "Unauthorized",
	reasonCodeForbidden:           "Forbidden",
	reasonCodeNotFound:            "Not found",
	reasonCodeMethodNotAllowed:    "Method not allowed",
	reasonCodeConflict:            "Conflict",
	reasonCodeTooManyRequests:     "Too many requests",
	reasonCodeEmailExisted:        "Email existed",
	reasonCodeAuthAccountExisted:  "Auth account existed",
	reasonCodeUserNotFound:        "User not found",
	reasonCodeSessionNotFound:     "Session not found",
}

func (r ReasonCode) Code() string {
	return string(r)
}

func (r ReasonCode) Message() string {
	message, ok := reasonMessageMap[r]
	if ok {
		return message
	}
	return ""
}

type ReasonError error

var (
	ErrInternalServerError ReasonError = errors.New(string(reasonCodeInternalServerError))
	ErrBadRequest          ReasonError = errors.New(string(reasonCodeBadRequest))
	ErrUnauthorized        ReasonError = errors.New(string(reasonCodeUnauthorized))
	ErrForbidden           ReasonError = errors.New(string(reasonCodeForbidden))
	ErrNotFound            ReasonError = errors.New(string(reasonCodeNotFound))
	ErrMethodNotAllowed    ReasonError = errors.New(string(reasonCodeMethodNotAllowed))
	ErrConflict            ReasonError = errors.New(string(reasonCodeConflict))
	ErrTooManyRequests     ReasonError = errors.New(string(reasonCodeTooManyRequests))
	ErrEmailExisted        ReasonError = errors.New(string(reasonCodeEmailExisted))
	ErrAuthAccountExisted  ReasonError = errors.New(string(reasonCodeAuthAccountExisted))
	ErrUserNotFound        ReasonError = errors.New(string(reasonCodeUserNotFound))
	ErrSessionNotFound     ReasonError = errors.New(string(reasonCodeSessionNotFound))
)

func ParseError(err error) ReasonCode {
	return ReasonCode(err.Error())
}
