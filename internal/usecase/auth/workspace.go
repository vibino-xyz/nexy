package auth

import (
	"context"
	"strings"
	"time"

	"github.com/vibino-xyz/nexy/internal/core/organization"
	"github.com/vibino-xyz/nexy/internal/core/rbac"
)

// roleRank orders the system roles so authority checks are a simple comparison.
// Higher rank can manage anyone at a strictly lower rank.
var roleRank = map[string]int{
	rbac.RoleMember: 1,
	rbac.RoleAdmin:  2,
	rbac.RoleOwner:  3,
}

const manageRank = 2 // ADMIN and above may manage the workspace

// ListOrganizations returns every organization the user belongs to, each tagged
// with the user's role, for the org switcher.
func (s *Service) ListOrganizations(ctx context.Context, userId string) ([]OrganizationMembership, error) {
	members, err := s.orgs.ListMembersByUser(ctx, userId)
	if err != nil {
		return nil, err
	}

	memberships := make([]OrganizationMembership, 0, len(members))
	for _, m := range members {
		org, err := s.orgs.GetOrganizationById(ctx, m.OrganizationId)
		if err != nil {
			return nil, err
		}
		if org == nil {
			continue
		}
		roleName, err := s.roleName(ctx, m.RoleId)
		if err != nil {
			return nil, err
		}
		count, err := s.orgs.ListMembersByOrg(ctx, org.Id)
		if err != nil {
			return nil, err
		}
		memberships = append(memberships, OrganizationMembership{
			Organization: org,
			Role:         roleName,
			MemberCount:  len(count),
		})
	}
	return memberships, nil
}

// GetOrganization returns a single organization the caller belongs to, with
// their role. Used to render the current workspace header.
func (s *Service) GetOrganization(ctx context.Context, userId, orgId string) (*OrganizationMembership, error) {
	member, err := s.orgs.GetMember(ctx, orgId, userId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, ErrNotMember
	}
	org, err := s.orgs.GetOrganizationById(ctx, orgId)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, ErrOrgNotFound
	}
	roleName, err := s.roleName(ctx, member.RoleId)
	if err != nil {
		return nil, err
	}
	all, err := s.orgs.ListMembersByOrg(ctx, orgId)
	if err != nil {
		return nil, err
	}
	return &OrganizationMembership{Organization: org, Role: roleName, MemberCount: len(all)}, nil
}

// SwitchOrganization issues a fresh token pair scoped to another organization
// the user is a member of.
func (s *Service) SwitchOrganization(ctx context.Context, userId, orgId string, meta RequestMeta) (*AuthResult, error) {
	member, err := s.orgs.GetMember(ctx, orgId, userId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, ErrNotMember
	}
	u, err := s.requireUser(ctx, userId)
	if err != nil {
		return nil, err
	}
	return s.authResult(ctx, u, orgId, meta)
}

// UpdateOrganization edits the organization's editable fields. Requires the
// caller to be an admin or owner.
func (s *Service) UpdateOrganization(ctx context.Context, userId, orgId string, input UpdateOrganizationInput) (*organization.Organization, error) {
	if _, err := s.requireManager(ctx, orgId, userId); err != nil {
		return nil, err
	}
	org, err := s.orgs.GetOrganizationById(ctx, orgId)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, ErrOrgNotFound
	}

	if name := strings.TrimSpace(input.Name); name != "" {
		org.Name = name
	}
	org.Description = strings.TrimSpace(input.Description)
	org.UpdatedAt = time.Now().UTC()

	if err := s.orgs.UpdateOrganization(ctx, org); err != nil {
		return nil, err
	}
	return org, nil
}

// ListMembers returns every member of the organization with their profile and
// role. Any member of the organization may view the roster.
func (s *Service) ListMembers(ctx context.Context, userId, orgId string) ([]MemberView, error) {
	caller, err := s.orgs.GetMember(ctx, orgId, userId)
	if err != nil {
		return nil, err
	}
	if caller == nil {
		return nil, ErrNotMember
	}
	org, err := s.orgs.GetOrganizationById(ctx, orgId)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, ErrOrgNotFound
	}

	members, err := s.orgs.ListMembersByOrg(ctx, orgId)
	if err != nil {
		return nil, err
	}

	views := make([]MemberView, 0, len(members))
	for _, m := range members {
		u, err := s.users.GetById(ctx, m.UserId)
		if err != nil {
			return nil, err
		}
		if u == nil {
			continue
		}
		roleName, err := s.roleName(ctx, m.RoleId)
		if err != nil {
			return nil, err
		}
		views = append(views, MemberView{
			Id:         m.Id,
			UserId:     u.Id,
			FirstName:  u.FirstName,
			LastName:   u.LastName,
			Email:      u.Email,
			Username:   u.Username,
			ProfileUrl: u.ProfileUrl,
			Role:       roleName,
			IsOwner:    u.Id == org.OwnerId,
			JoinedAt:   m.JoinedAt,
		})
	}
	return views, nil
}

// ChangeMemberRole updates a member's role. Only admins/owners may do so, the
// owner cannot be changed, roles are limited to ADMIN/MEMBER, and callers
// cannot change their own role.
func (s *Service) ChangeMemberRole(ctx context.Context, actorUserId, orgId, memberId, roleName string) (*MemberView, error) {
	if _, err := s.requireManager(ctx, orgId, actorUserId); err != nil {
		return nil, err
	}

	roleName = strings.ToUpper(strings.TrimSpace(roleName))
	if roleName != rbac.RoleAdmin && roleName != rbac.RoleMember {
		return nil, ErrInvalidRole
	}

	org, member, err := s.memberInOrg(ctx, orgId, memberId)
	if err != nil {
		return nil, err
	}
	if member.UserId == actorUserId {
		return nil, ErrCannotModifySelf
	}
	if member.UserId == org.OwnerId {
		return nil, ErrCannotModifyOwner
	}

	role, err := s.roles.GetSystemRoleByName(ctx, roleName)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, ErrSystemRoleMissing
	}

	if err := s.orgs.UpdateMemberRole(ctx, member.Id, role.Id); err != nil {
		return nil, err
	}

	u, err := s.users.GetById(ctx, member.UserId)
	if err != nil {
		return nil, err
	}
	return &MemberView{
		Id:         member.Id,
		UserId:     u.Id,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		Email:      u.Email,
		Username:   u.Username,
		ProfileUrl: u.ProfileUrl,
		Role:       roleName,
		IsOwner:    false,
		JoinedAt:   member.JoinedAt,
	}, nil
}

// RemoveMember removes a member from the organization. Only admins/owners may
// do so; the owner and the caller themselves cannot be removed here.
func (s *Service) RemoveMember(ctx context.Context, actorUserId, orgId, memberId string) error {
	if _, err := s.requireManager(ctx, orgId, actorUserId); err != nil {
		return err
	}
	org, member, err := s.memberInOrg(ctx, orgId, memberId)
	if err != nil {
		return err
	}
	if member.UserId == actorUserId {
		return ErrCannotModifySelf
	}
	if member.UserId == org.OwnerId {
		return ErrCannotModifyOwner
	}
	return s.orgs.DeleteMember(ctx, member.Id)
}

// ListInvitations returns the organization's invitations, newest first,
// enriched with role and inviter. Requires management rights.
func (s *Service) ListInvitations(ctx context.Context, userId, orgId string) ([]InvitationView, error) {
	if _, err := s.requireManager(ctx, orgId, userId); err != nil {
		return nil, err
	}

	invitations, err := s.invitations.ListInvitationsByOrg(ctx, orgId)
	if err != nil {
		return nil, err
	}

	views := make([]InvitationView, 0, len(invitations))
	for _, inv := range invitations {
		roleName, err := s.roleName(ctx, inv.RoleId)
		if err != nil {
			return nil, err
		}
		inviterEmail := ""
		if inviter, err := s.users.GetById(ctx, inv.InvitedBy); err == nil && inviter != nil {
			inviterEmail = inviter.Email
		}
		views = append(views, InvitationView{
			Id:             inv.Id,
			Email:          inv.Email,
			Role:           roleName,
			Status:         string(inv.Status),
			InvitedByEmail: inviterEmail,
			ExpiresAt:      inv.ExpiresAt,
			CreatedAt:      inv.CreatedAt,
		})
	}
	return views, nil
}

// RevokeInvitation marks a pending invitation as revoked. Requires management
// rights and the invitation must belong to the caller's organization.
func (s *Service) RevokeInvitation(ctx context.Context, userId, orgId, invitationId string) error {
	if _, err := s.requireManager(ctx, orgId, userId); err != nil {
		return err
	}
	inv, err := s.invitations.GetInvitationById(ctx, invitationId)
	if err != nil {
		return err
	}
	if inv == nil || inv.OrganizationId != orgId {
		return ErrInvitationNotFound
	}
	return s.invitations.UpdateInvitationStatus(ctx, inv.Id, organization.InvitationStatusRevoked, nil)
}

// --- helpers ---

// EnsureManager reports whether the user may manage the organization (ADMIN or
// OWNER). Exposed so other controllers (e.g. GitHub) can reuse the RBAC check.
func (s *Service) EnsureManager(ctx context.Context, orgId, userId string) error {
	_, err := s.requireManager(ctx, orgId, userId)
	return err
}

// EnsureMember reports whether the user belongs to the organization at all.
func (s *Service) EnsureMember(ctx context.Context, orgId, userId string) error {
	member, err := s.orgs.GetMember(ctx, orgId, userId)
	if err != nil {
		return err
	}
	if member == nil {
		return ErrNotMember
	}
	return nil
}

// requireManager verifies the caller is a member of the org with at least ADMIN
// authority, returning their membership.
func (s *Service) requireManager(ctx context.Context, orgId, userId string) (*organization.Member, error) {
	member, err := s.orgs.GetMember(ctx, orgId, userId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, ErrNotMember
	}
	roleName, err := s.roleName(ctx, member.RoleId)
	if err != nil {
		return nil, err
	}
	if roleRank[roleName] < manageRank {
		return nil, ErrForbidden
	}
	return member, nil
}

// memberInOrg loads the organization and a member by id, guarding that the
// member actually belongs to that organization.
func (s *Service) memberInOrg(ctx context.Context, orgId, memberId string) (*organization.Organization, *organization.Member, error) {
	org, err := s.orgs.GetOrganizationById(ctx, orgId)
	if err != nil {
		return nil, nil, err
	}
	if org == nil {
		return nil, nil, ErrOrgNotFound
	}
	member, err := s.orgs.GetMemberById(ctx, memberId)
	if err != nil {
		return nil, nil, err
	}
	if member == nil || member.OrganizationId != orgId {
		return nil, nil, ErrMemberNotFound
	}
	return org, member, nil
}

func (s *Service) roleName(ctx context.Context, roleId string) (string, error) {
	role, err := s.roles.GetRoleById(ctx, roleId)
	if err != nil {
		return "", err
	}
	if role == nil {
		return "", ErrSystemRoleMissing
	}
	return role.Name, nil
}
