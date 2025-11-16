package auth

import (
	"context"
	"errors"
	"time"
)

type Service interface {
	GenerateAccessToken(ctx context.Context, userID string) (token string, expiresAt time.Time, err error)
	GenerateRefreshToken(ctx context.Context, userID string) (token string, err error)
	VerifyAccessToken(ctx context.Context, token string) (*Claims, error)
}

type Claims struct {
	UserID string `json:"user_id"`
	// add roles, team, etc
	ExpiresAt int64 `json:"exp"`
}

type Config struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

func NewConfigFromEnv() Config {
	// read from env and return config
	return Config{}
}

// NewJWTService should return an implementation that satisfies Service (implementation omitted)
func NewJWTService(cfg Config) Service {
	// TODO: implement HS256 signing/verification
	return nil
}

var ErrInvalidToken = errors.New("invalid token")