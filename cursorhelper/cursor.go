package cursorhelper

import (
	"encoding/base64"
	"encoding/json"
)

// Encode serializes v to JSON then base64url-encodes it.
// The resulting string is opaque to callers — never parse it directly.
func Encode(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Decode reverses Encode. T must be the same type that was passed to Encode.
func Decode[T any](s string) (*T, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return &v, nil
}
