package authhelper

import (
	"context"
	"time"
)

type SessionData interface {
	SerializeSession() ([]byte, error)
	DeserializeSession(data []byte) error
}

type SessionHelper interface {
	SetSession(ctx context.Context, key string, data SessionData, expire time.Duration) error
	GetSession(ctx context.Context, key string, dest SessionData) error
	GetListSession(ctx context.Context, pattern string) ([]string, error)
	GetSessionDataEmpty(ctx context.Context) SessionData
	DeleteSession(ctx context.Context, key string) error
	IsSessionValid(ctx context.Context, key string, tokenPayload any) (bool, error)
	GenerateSessionKey(userId string, id string) string
	GetSessionKeyFromTokenPayload(tokenPayload map[string]interface{}) (string, error)
	GenerateSessionKeyForRefreshToken(userId string, id string) string
	GetSessionKeyFromRefreshTokenPayload(refreshTokenPayload map[string]interface{}) (string, error)
}
