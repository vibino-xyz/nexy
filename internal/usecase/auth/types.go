package auth

import (
	"time"

	"github.com/vibino-xyz/nexy/internal/core/user"
)

const (
	otpDigits       = 6
	otpTTL          = 10 * time.Minute
	invitationTTL   = 7 * 24 * time.Hour
	refreshTokenLen = 32 // bytes of entropy for opaque refresh tokens
)

type NextStep string

const (
	NextStepLogin  NextStep = "LOGIN"  // existing verified user -> ask password
	NextStepVerify NextStep = "VERIFY" // OTP sent -> ask for the code
)

type StartResult struct {
	Next NextStep `json:"next"`
}

type RequestMeta struct {
	UserAgent *string
	IpAddress *string
}

type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type AuthResult struct {
	User   *user.User `json:"user"`
	Tokens *TokenPair `json:"tokens"`
}

type InviteInput struct {
	Email string `json:"email"`
	Role  string `json:"role"` // system role name; defaults to MEMBER when empty
}
