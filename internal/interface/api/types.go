package api

import (
	"github.com/vibino-xyz/nexy/internal/core/organization"
	"github.com/vibino-xyz/nexy/internal/usecase/auth"
)

// --- request payloads ---

type startRequest struct {
	Email string `json:"email"`
}

type verifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type resendRequest struct {
	Email string `json:"email"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type setPasswordRequest struct {
	Password string `json:"password"`
}

type profileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

type createOrganizationRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

type inviteRequest struct {
	Invitations []auth.InviteInput `json:"invitations"`
}

// --- response payloads ---

type createOrganizationResponse struct {
	Organization *organization.Organization `json:"organization"`
	Tokens       *auth.TokenPair            `json:"tokens"`
}

type invitationsResponse struct {
	Invitations []organization.Invitation `json:"invitations"`
}
