package auth

import (
	"context"
	"strings"
	"time"

	"github.com/vibino-xyz/commons/id"
	"github.com/vibino-xyz/nexy/internal/core/jwt"
	"github.com/vibino-xyz/nexy/internal/core/notification"
	"github.com/vibino-xyz/nexy/internal/core/organization"
	"github.com/vibino-xyz/nexy/internal/core/rbac"
	"github.com/vibino-xyz/nexy/internal/core/security"
	"github.com/vibino-xyz/nexy/internal/core/user"
)

type Service struct {
	users         user.Repository
	orgs          organization.Repository
	invitations   organization.InvitationRepository
	roles         rbac.Repository
	refreshTokens jwt.RefreshTokenRepository
	tokens        *jwt.Service
	mailer        notification.Mailer
}

func NewService(
	users user.Repository,
	orgs organization.Repository,
	invitations organization.InvitationRepository,
	roles rbac.Repository,
	refreshTokens jwt.RefreshTokenRepository,
	tokens *jwt.Service,
	mailer notification.Mailer,
) *Service {
	return &Service{
		users:         users,
		orgs:          orgs,
		invitations:   invitations,
		roles:         roles,
		refreshTokens: refreshTokens,
		tokens:        tokens,
		mailer:        mailer,
	}
}

func (s *Service) Start(ctx context.Context, email string) (*StartResult, error) {
	email = normalizeEmail(email)

	existing, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if existing != nil && existing.IsVerified {
		return &StartResult{Next: NextStepLogin}, nil
	}

	u := existing
	if u == nil {
		newID, err := id.New(user.IDPrefix)
		if err != nil {
			return nil, err
		}
		u = &user.User{
			Id:             newID,
			Email:          email,
			IsVerified:     false,
			OnboardingStep: user.OnboardingStepPassword,
		}
		if err := s.users.Insert(ctx, u); err != nil {
			return nil, err
		}
	}

	if err := s.issueOTP(ctx, u); err != nil {
		return nil, err
	}

	return &StartResult{Next: NextStepVerify}, nil
}

func (s *Service) ResendOTP(ctx context.Context, email string) error {
	u, err := s.users.GetByEmail(ctx, normalizeEmail(email))
	if err != nil {
		return err
	}
	if u == nil {
		return ErrUserNotFound
	}
	if u.IsVerified {
		return ErrAlreadyVerified
	}
	return s.issueOTP(ctx, u)
}

func (s *Service) VerifyEmail(ctx context.Context, email, code string, meta RequestMeta) (*AuthResult, error) {
	u, err := s.users.GetByEmail(ctx, normalizeEmail(email))
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	if u.IsVerified {
		return nil, ErrAlreadyVerified
	}

	token, err := s.users.GetActiveCredentialToken(ctx, u.Id, user.CredTokenTypeEmailVerification)
	if err != nil {
		return nil, err
	}
	if token == nil || token.TokenHash != security.HashToken(code) {
		return nil, ErrInvalidOTP
	}

	if err := s.users.MarkCredentialTokenUsed(ctx, token.Id); err != nil {
		return nil, err
	}

	u.IsVerified = true
	u.UpdatedAt = time.Now().UTC()
	if err := s.users.Update(ctx, u); err != nil {
		return nil, err
	}

	return s.authResult(ctx, u, "", meta)
}

func (s *Service) SetPassword(ctx context.Context, userId, password string) (*user.User, error) {
	u, err := s.requireUser(ctx, userId)
	if err != nil {
		return nil, err
	}
	if !u.IsVerified {
		return nil, ErrEmailNotVerified
	}
	if u.PasswordHash != nil {
		return nil, ErrPasswordAlreadySet
	}

	hash, err := security.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u.PasswordHash = &hash
	if u.OnboardingStep == user.OnboardingStepPassword {
		u.OnboardingStep = user.OnboardingStepProfile
	}
	u.UpdatedAt = time.Now().UTC()

	if err := s.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) CompleteProfile(ctx context.Context, userId, firstName, lastName, username string) (*user.User, error) {
	u, err := s.requireUser(ctx, userId)
	if err != nil {
		return nil, err
	}

	username = strings.TrimSpace(username)
	if username != "" {
		taken, err := s.users.GetByUsername(ctx, username)
		if err != nil {
			return nil, err
		}
		if taken != nil && taken.Id != u.Id {
			return nil, ErrUsernameTaken
		}
	}

	u.FirstName = strings.TrimSpace(firstName)
	u.LastName = strings.TrimSpace(lastName)
	if username != "" {
		u.Username = &username
	}
	if u.OnboardingStep == user.OnboardingStepProfile {
		u.OnboardingStep = user.OnboardingStepOrganization
	}
	u.UpdatedAt = time.Now().UTC()

	if err := s.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) Me(ctx context.Context, userId string) (*user.User, error) {
	return s.requireUser(ctx, userId)
}

func (s *Service) Login(ctx context.Context, email, password string, meta RequestMeta) (*AuthResult, error) {
	u, err := s.users.GetByEmail(ctx, normalizeEmail(email))
	if err != nil {
		return nil, err
	}
	if u == nil || u.PasswordHash == nil {
		return nil, ErrInvalidCredentials
	}
	if !security.VerifyPassword(*u.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}

	now := time.Now().UTC()
	u.LastLoginAt = &now
	u.UpdatedAt = now
	if err := s.users.Update(ctx, u); err != nil {
		return nil, err
	}

	orgId, err := s.primaryOrganizationId(ctx, u.Id)
	if err != nil {
		return nil, err
	}

	return s.authResult(ctx, u, orgId, meta)
}

func (s *Service) Refresh(ctx context.Context, rawRefreshToken string, meta RequestMeta) (*AuthResult, error) {
	stored, err := s.refreshTokens.GetByTokenHash(ctx, security.HashToken(rawRefreshToken))
	if err != nil {
		return nil, err
	}
	if stored == nil || stored.RevokedAt != nil || time.Now().UTC().After(stored.ExpiresAt) {
		return nil, ErrInvalidToken
	}

	if err := s.refreshTokens.Revoke(ctx, stored.Id, time.Now().UTC()); err != nil {
		return nil, err
	}

	u, err := s.users.GetById(ctx, stored.UserId)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrInvalidToken
	}

	orgId := ""
	if stored.OrganizationId != nil {
		orgId = *stored.OrganizationId
	}
	return s.authResult(ctx, u, orgId, meta)
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	stored, err := s.refreshTokens.GetByTokenHash(ctx, security.HashToken(rawRefreshToken))
	if err != nil {
		return err
	}
	if stored == nil {
		return nil
	}
	return s.refreshTokens.Revoke(ctx, stored.Id, time.Now().UTC())
}

func (s *Service) CreateOrganization(ctx context.Context, userId, name, slug, description string, meta RequestMeta) (*organization.Organization, *AuthResult, error) {
	u, err := s.requireUser(ctx, userId)
	if err != nil {
		return nil, nil, err
	}

	slug = normalizeSlug(slug)
	existing, err := s.orgs.GetOrganizationBySlug(ctx, slug)
	if err != nil {
		return nil, nil, err
	}
	if existing != nil {
		return nil, nil, ErrSlugTaken
	}

	ownerRole, err := s.roles.GetSystemRoleByName(ctx, rbac.RoleOwner)
	if err != nil {
		return nil, nil, err
	}
	if ownerRole == nil {
		return nil, nil, ErrSystemRoleMissing
	}

	now := time.Now().UTC()
	orgID, err := id.New(organization.IDPrefix)
	if err != nil {
		return nil, nil, err
	}
	org := &organization.Organization{
		Id:          orgID,
		Name:        strings.TrimSpace(name),
		Slug:        slug,
		OwnerId:     u.Id,
		Description: strings.TrimSpace(description),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.orgs.InsertOrganization(ctx, org); err != nil {
		return nil, nil, err
	}

	memberID, err := id.New(organization.MemberIDPrefix)
	if err != nil {
		return nil, nil, err
	}
	member := &organization.Member{
		Id:             memberID,
		OrganizationId: org.Id,
		UserId:         u.Id,
		RoleId:         ownerRole.Id,
		JoinedAt:       now,
	}
	if err := s.orgs.InsertMember(ctx, member); err != nil {
		return nil, nil, err
	}

	u.OnboardingStep = user.OnboardingStepComplete
	u.UpdatedAt = now
	if err := s.users.Update(ctx, u); err != nil {
		return nil, nil, err
	}

	result, err := s.authResult(ctx, u, org.Id, meta)
	if err != nil {
		return nil, nil, err
	}
	return org, result, nil
}

func (s *Service) InviteMembers(ctx context.Context, userId, organizationId string, invites []InviteInput) ([]organization.Invitation, error) {
	member, err := s.orgs.GetMember(ctx, organizationId, userId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, ErrForbidden
	}

	org, err := s.orgs.GetOrganizationById(ctx, organizationId)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, ErrForbidden
	}

	created := make([]organization.Invitation, 0, len(invites))
	for _, in := range invites {
		email := normalizeEmail(in.Email)
		if email == "" {
			continue
		}

		pending, err := s.invitations.GetPendingInvitation(ctx, organizationId, email)
		if err != nil {
			return nil, err
		}
		if pending != nil {
			return nil, ErrInvitationExists
		}

		roleName := in.Role
		if roleName == "" {
			roleName = rbac.RoleMember
		}
		role, err := s.roles.GetSystemRoleByName(ctx, roleName)
		if err != nil {
			return nil, err
		}
		if role == nil {
			return nil, ErrSystemRoleMissing
		}

		rawToken, err := security.GenerateSecureToken(refreshTokenLen)
		if err != nil {
			return nil, err
		}
		invID, err := id.New(organization.InvitationIDPrefix)
		if err != nil {
			return nil, err
		}
		now := time.Now().UTC()
		inv := organization.Invitation{
			Id:             invID,
			OrganizationId: organizationId,
			Email:          email,
			RoleId:         role.Id,
			InvitedBy:      userId,
			TokenHash:      security.HashToken(rawToken),
			Status:         organization.InvitationStatusPending,
			ExpiresAt:      now.Add(invitationTTL),
			CreatedAt:      now,
		}
		if err := s.invitations.InsertInvitation(ctx, &inv); err != nil {
			return nil, err
		}
		if err := s.mailer.SendInvitation(ctx, email, org.Name, rawToken); err != nil {
			return nil, err
		}
		created = append(created, inv)
	}

	return created, nil
}

// --- helpers ---
func (s *Service) issueOTP(ctx context.Context, u *user.User) error {
	code, err := security.GenerateOTP(otpDigits)
	if err != nil {
		return err
	}

	tokenID, err := id.New(user.CredTokenIDPrefix)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	token := &user.CredentialToken{
		Id:        tokenID,
		UserId:    u.Id,
		Type:      user.CredTokenTypeEmailVerification,
		TokenHash: security.HashToken(code),
		ExpiresAt: now.Add(otpTTL),
		CreatedAt: now,
	}
	if err := s.users.InsertCredentialToken(ctx, token); err != nil {
		return err
	}
	if err := s.users.ReplaceActiveCredentialTokens(ctx, u.Id, user.CredTokenTypeEmailVerification, token.Id); err != nil {
		return err
	}

	return s.mailer.SendOTP(ctx, u.Email, code)
}

// authResult issues a token pair for the user and bundles it with user state.
func (s *Service) authResult(ctx context.Context, u *user.User, organizationId string, meta RequestMeta) (*AuthResult, error) {
	pair, err := s.issueTokens(ctx, u, organizationId, meta)
	if err != nil {
		return nil, err
	}
	return &AuthResult{User: u, Tokens: pair}, nil
}

// issueTokens signs an access token and persists a new opaque refresh token.
func (s *Service) issueTokens(ctx context.Context, u *user.User, organizationId string, meta RequestMeta) (*TokenPair, error) {
	role, err := s.roleInOrganization(ctx, u.Id, organizationId)
	if err != nil {
		return nil, err
	}

	access, accessExp, err := s.tokens.GenerateAccessToken(u.Id, organizationId, string(u.OnboardingStep), role)
	if err != nil {
		return nil, err
	}

	rawRefresh, err := security.GenerateSecureToken(refreshTokenLen)
	if err != nil {
		return nil, err
	}

	refreshID, err := id.New(jwt.RefreshTokenIDPrefix)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	rt := &jwt.RefreshToken{
		Id:             refreshID,
		UserId:         u.Id,
		OrganizationId: nilIfEmpty(organizationId),
		TokenHash:      security.HashToken(rawRefresh),
		UserAgent:      meta.UserAgent,
		IpAddress:      meta.IpAddress,
		ExpiresAt:      now.Add(s.tokens.RefreshTTL()),
		CreatedAt:      now,
	}
	if err := s.refreshTokens.Insert(ctx, rt); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  access,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresAt:    accessExp,
	}, nil
}

// primaryOrganizationId returns the user's first organization membership, or ""
// if they belong to none.
func (s *Service) primaryOrganizationId(ctx context.Context, userId string) (string, error) {
	members, err := s.orgs.ListMembersByUser(ctx, userId)
	if err != nil {
		return "", err
	}
	if len(members) == 0 {
		return "", nil
	}
	return members[0].OrganizationId, nil
}

func (s *Service) roleInOrganization(ctx context.Context, userId, organizationId string) (string, error) {
	if organizationId == "" {
		return "", nil
	}
	member, err := s.orgs.GetMember(ctx, organizationId, userId)
	if err != nil {
		return "", err
	}
	if member == nil {
		return "", nil
	}
	return s.roleName(ctx, member.RoleId)
}

func (s *Service) requireUser(ctx context.Context, userId string) (*user.User, error) {
	u, err := s.users.GetById(ctx, userId)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeSlug(slug string) string {
	return strings.ToLower(strings.TrimSpace(slug))
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
