package user

import "time"

const IDPrefix = "usr"
const CredTokenIDPrefix = "ctk"

type CredTokenType string

const (
	CredTokenTypeEmailVerification CredTokenType = "EMAIL_VERIFICATION"
	CredTokenTypePasswordReset     CredTokenType = "PASSWORD_RESET"
)

type OnboardingStep string

const (
	OnboardingStepPassword     OnboardingStep = "PASSWORD"
	OnboardingStepProfile      OnboardingStep = "PROFILE"
	OnboardingStepOrganization OnboardingStep = "ORGANIZATION"
	OnboardingStepComplete     OnboardingStep = "COMPLETE"
)

type User struct {
	Id             string         `json:"id" db:"id"`
	FirstName      string         `json:"first_name" db:"first_name"`
	LastName       string         `json:"last_name" db:"last_name"`
	Email          string         `json:"email" db:"email"`
	Username       *string        `json:"username,omitempty" db:"username"`
	PasswordHash   *string        `json:"-" db:"password_hash"`
	ProfileUrl     *string        `json:"profile_url,omitempty" db:"profile_url"`
	IsVerified     bool           `json:"is_verified" db:"is_verified"`
	OnboardingStep OnboardingStep `json:"onboarding_step,omitempty" db:"onboarding_step"`
	LastLoginAt    *time.Time     `json:"last_login_at" db:"last_login_at"`
	CreatedAt      time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at" db:"updated_at"`
}

type CredentialToken struct {
	Id           string        `json:"id" db:"id"`
	UserId       string        `json:"user_id" db:"user_id"`
	Type         CredTokenType `json:"type" db:"type"`
	TokenHash    string        `json:"-" db:"token_hash"`
	ReplacedById *string       `json:"replaced_by_id" db:"replaced_by_id"`
	ExpiresAt    time.Time     `json:"expires_at" db:"expires_at"`
	UsedAt       *time.Time    `json:"used_at" db:"used_at"`
	CreatedAt    time.Time     `json:"created_at" db:"created_at"`
}
