package jwt

import (
	"context"
	"time"
)

type RefreshTokenRepository interface {
	Insert(ctx context.Context, t *RefreshToken) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	Revoke(ctx context.Context, id string, revokedAt time.Time) error
	RevokeAllForUser(ctx context.Context, userId string, revokedAt time.Time) error
}
