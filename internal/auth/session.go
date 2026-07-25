package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/gograbtask/gograbtask/internal/domain"
)

const sessionPrefix = "session:"

type Claims struct {
	Username string      `json:"username"`
	Role     domain.Role `json:"role"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret []byte
	ttl    time.Duration
	redis  *redis.Client
}

func NewManager(secret string, ttl time.Duration, redisClient *redis.Client) *Manager {
	return &Manager{secret: []byte(secret), ttl: ttl, redis: redisClient}
}

func (m *Manager) Issue(ctx context.Context, user domain.User) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(m.ttl)
	sessionID := uuid.NewString()
	claims := Claims{
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			ID:        sessionID,
			Issuer:    "gograbtask",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	if err := m.redis.Set(ctx, sessionPrefix+sessionID, user.ID, m.ttl).Err(); err != nil {
		return "", time.Time{}, fmt.Errorf("persist session: %w", err)
	}
	return token, expiresAt, nil
}

func (m *Manager) Validate(ctx context.Context, tokenString string) (Claims, error) {
	var claims Claims
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return m.secret, nil
	}, jwt.WithIssuer("gograbtask"), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return Claims{}, domain.ErrUnauthorized
	}
	userID, err := m.redis.Get(ctx, sessionPrefix+claims.ID).Result()
	if errors.Is(err, redis.Nil) || userID != claims.Subject {
		return Claims{}, domain.ErrUnauthorized
	}
	if err != nil {
		return Claims{}, err
	}
	return claims, nil
}

func (m *Manager) Revoke(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	return m.redis.Del(ctx, sessionPrefix+sessionID).Err()
}

func (m *Manager) RevokeUser(ctx context.Context, userID string) error {
	var cursor uint64
	for {
		keys, next, err := m.redis.Scan(ctx, cursor, sessionPrefix+"*", 100).Result()
		if err != nil {
			return err
		}
		for _, key := range keys {
			value, err := m.redis.Get(ctx, key).Result()
			if err == nil && value == userID {
				_ = m.redis.Del(ctx, key).Err()
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}
