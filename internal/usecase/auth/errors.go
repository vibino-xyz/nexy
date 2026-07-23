package auth

import "errors"

// Sentinel errors returned by the auth service. The HTTP layer maps these to
// status codes; they never leak internal details.
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailNotVerified   = errors.New("email is not verified")
	ErrAlreadyVerified    = errors.New("email is already verified")
	ErrInvalidOTP         = errors.New("invalid or expired verification code")
	ErrPasswordNotSet     = errors.New("password has not been set")
	ErrPasswordAlreadySet = errors.New("password has already been set")
	ErrUsernameTaken      = errors.New("username is already taken")
	ErrSlugTaken          = errors.New("organization slug is already taken")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrForbidden          = errors.New("not permitted")
	ErrInvitationExists   = errors.New("a pending invitation already exists for this email")
	ErrSystemRoleMissing  = errors.New("required system role is missing")
	ErrNotMember          = errors.New("you are not a member of this organization")
	ErrOrgNotFound        = errors.New("organization not found")
	ErrMemberNotFound     = errors.New("member not found")
	ErrInvitationNotFound = errors.New("invitation not found")
	ErrInvalidRole        = errors.New("invalid role")
	ErrCannotModifyOwner  = errors.New("the organization owner cannot be modified")
	ErrCannotModifySelf   = errors.New("you cannot change your own membership")
)
