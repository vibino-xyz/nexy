package psql

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vibino-xyz/nexy/internal/core/organization"
)

type invitationRepository struct {
	db *pgxpool.Pool
}

func NewInvitationRepository(db *pgxpool.Pool) organization.InvitationRepository {
	return &invitationRepository{db: db}
}

const invitationColumns = `id, organization_id, email, role_id, invited_by, token_hash, status, expires_at, accepted_at, created_at`

func scanInvitation(row pgx.Row) (*organization.Invitation, error) {
	var inv organization.Invitation
	err := row.Scan(
		&inv.Id,
		&inv.OrganizationId,
		&inv.Email,
		&inv.RoleId,
		&inv.InvitedBy,
		&inv.TokenHash,
		&inv.Status,
		&inv.ExpiresAt,
		&inv.AcceptedAt,
		&inv.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &inv, nil
}

func (r *invitationRepository) InsertInvitation(ctx context.Context, inv *organization.Invitation) error {
	const query = `
		INSERT INTO invitation (id, organization_id, email, role_id, invited_by, token_hash, status, expires_at, accepted_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.db.Exec(ctx, query,
		inv.Id, inv.OrganizationId, inv.Email, inv.RoleId, inv.InvitedBy,
		inv.TokenHash, inv.Status, inv.ExpiresAt, inv.AcceptedAt, inv.CreatedAt,
	)
	return err
}

func (r *invitationRepository) GetInvitationById(ctx context.Context, id string) (*organization.Invitation, error) {
	query := `SELECT ` + invitationColumns + ` FROM invitation WHERE id = $1`
	return scanInvitation(r.db.QueryRow(ctx, query, id))
}

func (r *invitationRepository) GetPendingInvitation(ctx context.Context, organizationId, email string) (*organization.Invitation, error) {
	query := `SELECT ` + invitationColumns + ` FROM invitation WHERE organization_id = $1 AND lower(email) = lower($2) AND status = 'PENDING'`
	return scanInvitation(r.db.QueryRow(ctx, query, organizationId, email))
}

func (r *invitationRepository) ListInvitationsByOrg(ctx context.Context, organizationId string) ([]organization.Invitation, error) {
	query := `SELECT ` + invitationColumns + ` FROM invitation WHERE organization_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, organizationId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invitations []organization.Invitation
	for rows.Next() {
		var inv organization.Invitation
		if err := rows.Scan(
			&inv.Id, &inv.OrganizationId, &inv.Email, &inv.RoleId, &inv.InvitedBy,
			&inv.TokenHash, &inv.Status, &inv.ExpiresAt, &inv.AcceptedAt, &inv.CreatedAt,
		); err != nil {
			return nil, err
		}
		invitations = append(invitations, inv)
	}
	return invitations, rows.Err()
}

func (r *invitationRepository) UpdateInvitationStatus(ctx context.Context, id string, status organization.InvitationStatus, acceptedAt *time.Time) error {
	const query = `UPDATE invitation SET status = $2, accepted_at = $3 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status, acceptedAt)
	return err
}
