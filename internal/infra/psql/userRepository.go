package psql

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vibino-xyz/nexy/internal/core/user"
)

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) user.Repository {
	return &userRepository{db: db}
}

const userColumns = `id, first_name, last_name, email, username, password_hash, profile_url, is_verified, onboarding_step, last_login_at, created_at, updated_at`

func scanUser(row pgx.Row) (*user.User, error) {
	var u user.User
	err := row.Scan(
		&u.Id,
		&u.FirstName,
		&u.LastName,
		&u.Email,
		&u.Username,
		&u.PasswordHash,
		&u.ProfileUrl,
		&u.IsVerified,
		&u.OnboardingStep,
		&u.LastLoginAt,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) Insert(ctx context.Context, u *user.User) error {
	const query = `
		INSERT INTO "user" (id, first_name, last_name, email, username, password_hash, profile_url, is_verified, onboarding_step)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.Exec(ctx, query,
		u.Id,
		u.FirstName,
		u.LastName,
		u.Email,
		u.Username,
		u.PasswordHash,
		u.ProfileUrl,
		u.IsVerified,
		u.OnboardingStep,
	)
	return err
}

func (r *userRepository) GetById(ctx context.Context, id string) (*user.User, error) {
	query := `SELECT ` + userColumns + ` FROM "user" WHERE id = $1`
	return scanUser(r.db.QueryRow(ctx, query, id))
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	query := `SELECT ` + userColumns + ` FROM "user" WHERE lower(email) = lower($1)`
	return scanUser(r.db.QueryRow(ctx, query, email))
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*user.User, error) {
	query := `SELECT ` + userColumns + ` FROM "user" WHERE username = $1`
	return scanUser(r.db.QueryRow(ctx, query, username))
}

func (r *userRepository) Update(ctx context.Context, u *user.User) error {
	const query = `
		UPDATE "user" SET
			first_name = $2,
			last_name = $3,
			email = $4,
			username = $5,
			password_hash = $6,
			profile_url = $7,
			is_verified = $8,
			onboarding_step = $9,
			last_login_at = $10,
			updated_at = $11
		WHERE id = $1`

	_, err := r.db.Exec(ctx, query,
		u.Id,
		u.FirstName,
		u.LastName,
		u.Email,
		u.Username,
		u.PasswordHash,
		u.ProfileUrl,
		u.IsVerified,
		u.OnboardingStep,
		u.LastLoginAt,
		time.Now().UTC(),
	)
	return err
}

func (r *userRepository) InsertCredentialToken(ctx context.Context, t *user.CredentialToken) error {
	const query = `
		INSERT INTO credential_token (id, user_id, type, token_hash, replaced_by_id, expires_at, used_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(ctx, query,
		t.Id,
		t.UserId,
		t.Type,
		t.TokenHash,
		t.ReplacedById,
		t.ExpiresAt,
		t.UsedAt,
		t.CreatedAt,
	)
	return err
}

func (r *userRepository) GetActiveCredentialToken(ctx context.Context, userId string, typ user.CredTokenType) (*user.CredentialToken, error) {
	const query = `
		SELECT id, user_id, type, token_hash, replaced_by_id, expires_at, used_at, created_at
		FROM credential_token
		WHERE user_id = $1 AND type = $2 AND used_at IS NULL AND expires_at > now()
		ORDER BY created_at DESC
		LIMIT 1`

	var t user.CredentialToken
	err := r.db.QueryRow(ctx, query, userId, typ).Scan(
		&t.Id,
		&t.UserId,
		&t.Type,
		&t.TokenHash,
		&t.ReplacedById,
		&t.ExpiresAt,
		&t.UsedAt,
		&t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *userRepository) MarkCredentialTokenUsed(ctx context.Context, id string) error {
	const query = `UPDATE credential_token SET used_at = now() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *userRepository) ReplaceActiveCredentialTokens(ctx context.Context, userId string, typ user.CredTokenType, newTokenId string) error {
	const query = `
		UPDATE credential_token
		SET used_at = now(), replaced_by_id = $3
		WHERE user_id = $1 AND type = $2 AND used_at IS NULL AND id <> $3`
	_, err := r.db.Exec(ctx, query, userId, typ, newTokenId)
	return err
}
