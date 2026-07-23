package auth

import (
	"time"

	"github.com/vibino-xyz/nexy/internal/core/organization"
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

// --- workspace (organization / member) views ---

// OrganizationMembership pairs an organization with the caller's role in it,
// used to render the org switcher.
type OrganizationMembership struct {
	Organization *organization.Organization `json:"organization"`
	Role         string                     `json:"role"`
	MemberCount  int                        `json:"member_count"`
}

// MemberView is a member enriched with the underlying user's public profile.
type MemberView struct {
	Id         string    `json:"id"`
	UserId     string    `json:"user_id"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Email      string    `json:"email"`
	Username   *string   `json:"username,omitempty"`
	ProfileUrl *string   `json:"profile_url,omitempty"`
	Role       string    `json:"role"`
	IsOwner    bool      `json:"is_owner"`
	JoinedAt   time.Time `json:"joined_at"`
}

// InvitationView is an invitation enriched with the role name and inviter email.
type InvitationView struct {
	Id             string    `json:"id"`
	Email          string    `json:"email"`
	Role           string    `json:"role"`
	Status         string    `json:"status"`
	InvitedByEmail string    `json:"invited_by_email"`
	ExpiresAt      time.Time `json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
}

// UpdateOrganizationInput carries the editable organization fields.
type UpdateOrganizationInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
