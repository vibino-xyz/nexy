package notification

import "context"

// Mailer sends transactional emails for the auth flows.
type Mailer interface {
	// SendOTP delivers a one-time verification code to an email address.
	SendOTP(ctx context.Context, email, code string) error
	// SendInvitation delivers an organization invitation link/token.
	SendInvitation(ctx context.Context, email, organizationName, token string) error
}
