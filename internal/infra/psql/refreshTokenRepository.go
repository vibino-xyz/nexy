package psql

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vibino-xyz/nexy/internal/core/jwt"
)

type refreshTokenRepository struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepository(db *pgxpool.Pool) jwt.RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Insert(ctx context.Context, t *jwt.RefreshToken) error {
	const query = `
		INSERT INTO refresh_token (id, user_id, organization_id, token_hash, user_agent, ip_address, expires_at, revoked_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.Exec(ctx, query,
		t.Id, t.UserId, t.OrganizationId, t.TokenHash, t.UserAgent, t.IpAddress, t.ExpiresAt, t.RevokedAt, t.CreatedAt,
	)
	return err
}

func (r *refreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*jwt.RefreshToken, error) {
	const query = `
		SELECT id, user_id, organization_id, token_hash, user_agent, ip_address, expires_at, revoked_at, created_at
		FROM refresh_token
		WHERE token_hash = $1`

	var t jwt.RefreshToken
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&t.Id, &t.UserId, &t.OrganizationId, &t.TokenHash, &t.UserAgent, &t.IpAddress, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *refreshTokenRepository) Revoke(ctx context.Context, id string, revokedAt time.Time) error {
	const query = `UPDATE refresh_token SET revoked_at = $2 WHERE id = $1 AND revoked_at IS NULL`
	_, err := r.db.Exec(ctx, query, id, revokedAt)
	return err
}

func (r *refreshTokenRepository) RevokeAllForUser(ctx context.Context, userId string, revokedAt time.Time) error {
	const query = `UPDATE refresh_token SET revoked_at = $2 WHERE user_id = $1 AND revoked_at IS NULL`
	_, err := r.db.Exec(ctx, query, userId, revokedAt)
	return err
}
