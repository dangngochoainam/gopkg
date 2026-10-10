package authhelper

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/metadata"
)

type sessionKey string

const SESSION_KEY sessionKey = "session"

type authHelper struct {
	passwordHashStrength        int
	secretKey                   string
	lifetimeAccessTokenMinutes  int
	lifetimeRefreshTokenMinutes int
	publicApiRoutes             []string
	isAppliedSession            bool
	session                     SessionHelper
}

type AuthHelper interface {
	HashPassword(password string) (string, error)
	ComparePassword(hashedPassword, password string) (bool, error)
	GenerateToken(payload map[string]interface{}) (string, error)
	GenerateRefreshToken(payload map[string]interface{}) (string, error)
	VerifyAndParseToken(token string) (map[string]interface{}, error)
	AuthFunc(ctx context.Context) (context.Context, error)
	IsAppliedSession() bool
	IsPublicRoute(path string) bool
	Session(ctx context.Context) SessionHelper
}

func NewAuthHelper(
	passwordHashStrength int,
	secretKey string,
	lifetimeAccessTokenMinutes int,
	lifetimeRefreshTokenMinutes int,
	publicApiRoutes []string,
	isAppliedSession bool,
	session SessionHelper,
) AuthHelper {
	return &authHelper{passwordHashStrength: passwordHashStrength,
		secretKey:                   secretKey,
		lifetimeAccessTokenMinutes:  lifetimeAccessTokenMinutes,
		lifetimeRefreshTokenMinutes: lifetimeRefreshTokenMinutes,
		publicApiRoutes:             publicApiRoutes,
		isAppliedSession:            isAppliedSession,
		session:                     session,
	}
}

func (a *authHelper) HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), a.passwordHashStrength)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func (a *authHelper) ComparePassword(hashedPassword, password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return false, err
	}
	return true, nil
}

func (a *authHelper) GenerateToken(payload map[string]interface{}) (string, error) {
	if payload != nil {
		_, ok := payload["exp"]
		if !ok {
			payload["exp"] = time.Now().Add(time.Minute * time.Duration(a.lifetimeAccessTokenMinutes)).Unix()
		}
		_, ok = payload["jti"]
		if !ok {
			payload["jti"] = uuid.New().String()
		}
		_, ok = payload["iat"]
		if !ok {
			payload["iat"] = time.Now().Unix()
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(payload))
	return token.SignedString([]byte(a.secretKey))
}

func (a *authHelper) GenerateRefreshToken(payload map[string]interface{}) (string, error) {
	if payload != nil {
		_, ok := payload["exp"]
		if !ok {
			payload["exp"] = time.Now().Add(time.Minute * time.Duration(a.lifetimeRefreshTokenMinutes)).Unix()
		}
		_, ok = payload["jti"]
		if !ok {
			payload["jti"] = uuid.New().String()
		}
		_, ok = payload["iat"]
		if !ok {
			payload["iat"] = time.Now().Unix()
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(payload))
	return token.SignedString([]byte(a.secretKey))
}

func (a *authHelper) VerifyAndParseToken(token string) (map[string]any, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		return []byte(a.secretKey), nil
	})
	if err != nil {
		return nil, err
	}
	if !parsedToken.Valid {
		return nil, errors.New("invalid token")
	}
	return parsedToken.Claims.(jwt.MapClaims), nil
}

func (a *authHelper) AuthFunc(ctx context.Context) (context.Context, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx, errors.New("missing metadata")
	}

	accessToken := md.Get("authorization")
	if len(accessToken) == 0 {
		return ctx, errors.New("missing access token")
	}
	parts := strings.Split(accessToken[0], " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ctx, errors.New("invalid authorization header format")
	}
	token := parts[1]

	parsedToken, err := a.VerifyAndParseToken(token)
	if err != nil {
		return ctx, err
	}

	exp, ok := parsedToken["exp"].(float64)
	if !ok {
		return ctx, errors.New("exp not found in token payload")
	}
	if time.Now().After(time.Unix(int64(exp), 0)) {
		return ctx, errors.New("token expired")
	}

	if a.isAppliedSession {
		sessionKey, err := a.session.GetSessionKeyFromTokenPayload(parsedToken)
		if err != nil {
			return ctx, err
		}

		isValid, err := a.session.IsSessionValid(ctx, sessionKey, parsedToken)
		if err != nil {
			return ctx, err
		}
		if !isValid {
			return ctx, errors.New("invalid session")
		}

		sessionData := a.session.GetSessionDataEmpty(ctx)
		err = a.session.GetSession(ctx, sessionKey, sessionData)
		if err != nil {
			return ctx, err
		}

		ctx = context.WithValue(ctx, SESSION_KEY, sessionData)
		return ctx, nil
	}

	ctx = context.WithValue(ctx, SESSION_KEY, parsedToken)
	return ctx, nil
}

func (a *authHelper) IsPublicRoute(path string) bool {
	return slices.Contains(a.publicApiRoutes, path)
}

func (a *authHelper) IsAppliedSession() bool {
	return a.isAppliedSession
}

func (a *authHelper) Session(ctx context.Context) SessionHelper {
	if !a.isAppliedSession {
		return nil
	}
	return a.session
}
