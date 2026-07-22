package organization

import (
	"context"
	"time"
)

type Repository interface {
	InsertOrganization(ctx context.Context, o *Organization) error
	GetOrganizationById(ctx context.Context, id string) (*Organization, error)
	GetOrganizationBySlug(ctx context.Context, slug string) (*Organization, error)

	InsertMember(ctx context.Context, m *Member) error
	GetMember(ctx context.Context, organizationId, userId string) (*Member, error)
	ListMembersByUser(ctx context.Context, userId string) ([]Member, error)
}

type InvitationRepository interface {
	InsertInvitation(ctx context.Context, inv *Invitation) error
	GetInvitationById(ctx context.Context, id string) (*Invitation, error)
	GetPendingInvitation(ctx context.Context, organizationId, email string) (*Invitation, error)
	ListInvitationsByOrg(ctx context.Context, organizationId string) ([]Invitation, error)
	UpdateInvitationStatus(ctx context.Context, id string, status InvitationStatus, acceptedAt *time.Time) error
}
