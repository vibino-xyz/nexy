package user

import "context"

type Repository interface {
	Insert(ctx context.Context, u *User) error
	GetById(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	Update(ctx context.Context, u *User) error

	InsertCredentialToken(ctx context.Context, t *CredentialToken) error
	GetActiveCredentialToken(ctx context.Context, userId string, typ CredTokenType) (*CredentialToken, error)
	MarkCredentialTokenUsed(ctx context.Context, id string) error
	ReplaceActiveCredentialTokens(ctx context.Context, userId string, typ CredTokenType, newTokenId string) error
}
