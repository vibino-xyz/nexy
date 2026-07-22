// Package mail contains Mailer implementations.
package mail

import (
	"context"
	"log/slog"

	"github.com/vibino-xyz/nexy/internal/core/notification"
)

// logMailer is a development Mailer that logs messages instead of sending
// them. Swap for a real SMTP/provider implementation in production.
type logMailer struct{}

// NewLogMailer returns a Mailer that logs OTPs and invitations via slog.
func NewLogMailer() notification.Mailer {
	return &logMailer{}
}

func (m *logMailer) SendOTP(_ context.Context, email, code string) error {
	slog.Info("Sending OTP email", "email", email, "code", code)
	return nil
}

func (m *logMailer) SendInvitation(_ context.Context, email, organizationName, token string) error {
	slog.Info("Sending invitation email", "email", email, "organization", organizationName, "token", token)
	return nil
}
