package psql

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vibino-xyz/nexy/internal/core/organization"
)

type organizationRepository struct {
	db *pgxpool.Pool
}

func NewOrganizationRepository(db *pgxpool.Pool) organization.Repository {
	return &organizationRepository{db: db}
}

const organizationColumns = `id, name, slug, owner_id, description, profile_url, created_at, updated_at`

func scanOrganization(row pgx.Row) (*organization.Organization, error) {
	var o organization.Organization
	err := row.Scan(
		&o.Id,
		&o.Name,
		&o.Slug,
		&o.OwnerId,
		&o.Description,
		&o.ProfileUrl,
		&o.CreatedAt,
		&o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *organizationRepository) InsertOrganization(ctx context.Context, o *organization.Organization) error {
	const query = `
		INSERT INTO organization (id, name, slug, owner_id, description, profile_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(ctx, query,
		o.Id, o.Name, o.Slug, o.OwnerId, o.Description, o.ProfileUrl, o.CreatedAt, o.UpdatedAt,
	)
	return err
}

func (r *organizationRepository) GetOrganizationById(ctx context.Context, id string) (*organization.Organization, error) {
	query := `SELECT ` + organizationColumns + ` FROM organization WHERE id = $1`
	return scanOrganization(r.db.QueryRow(ctx, query, id))
}

func (r *organizationRepository) GetOrganizationBySlug(ctx context.Context, slug string) (*organization.Organization, error) {
	query := `SELECT ` + organizationColumns + ` FROM organization WHERE slug = $1`
	return scanOrganization(r.db.QueryRow(ctx, query, slug))
}

func (r *organizationRepository) UpdateOrganization(ctx context.Context, o *organization.Organization) error {
	const query = `
		UPDATE organization
		SET name = $2, description = $3, profile_url = $4, updated_at = $5
		WHERE id = $1`

	_, err := r.db.Exec(ctx, query, o.Id, o.Name, o.Description, o.ProfileUrl, o.UpdatedAt)
	return err
}

func (r *organizationRepository) InsertMember(ctx context.Context, m *organization.Member) error {
	const query = `
		INSERT INTO organization_member (id, organization_id, user_id, role_id, joined_at)
		VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.Exec(ctx, query, m.Id, m.OrganizationId, m.UserId, m.RoleId, m.JoinedAt)
	return err
}

func (r *organizationRepository) GetMember(ctx context.Context, organizationId, userId string) (*organization.Member, error) {
	const query = `
		SELECT id, organization_id, user_id, role_id, joined_at
		FROM organization_member
		WHERE organization_id = $1 AND user_id = $2`

	var m organization.Member
	err := r.db.QueryRow(ctx, query, organizationId, userId).Scan(
		&m.Id, &m.OrganizationId, &m.UserId, &m.RoleId, &m.JoinedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *organizationRepository) GetMemberById(ctx context.Context, id string) (*organization.Member, error) {
	const query = `
		SELECT id, organization_id, user_id, role_id, joined_at
		FROM organization_member
		WHERE id = $1`

	var m organization.Member
	err := r.db.QueryRow(ctx, query, id).Scan(
		&m.Id, &m.OrganizationId, &m.UserId, &m.RoleId, &m.JoinedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *organizationRepository) ListMembersByUser(ctx context.Context, userId string) ([]organization.Member, error) {
	const query = `
		SELECT id, organization_id, user_id, role_id, joined_at
		FROM organization_member
		WHERE user_id = $1
		ORDER BY joined_at ASC`

	return r.queryMembers(ctx, query, userId)
}

func (r *organizationRepository) ListMembersByOrg(ctx context.Context, organizationId string) ([]organization.Member, error) {
	const query = `
		SELECT id, organization_id, user_id, role_id, joined_at
		FROM organization_member
		WHERE organization_id = $1
		ORDER BY joined_at ASC`

	return r.queryMembers(ctx, query, organizationId)
}

func (r *organizationRepository) queryMembers(ctx context.Context, query, arg string) ([]organization.Member, error) {
	rows, err := r.db.Query(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []organization.Member
	for rows.Next() {
		var m organization.Member
		if err := rows.Scan(&m.Id, &m.OrganizationId, &m.UserId, &m.RoleId, &m.JoinedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *organizationRepository) UpdateMemberRole(ctx context.Context, memberId, roleId string) error {
	const query = `UPDATE organization_member SET role_id = $2 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, memberId, roleId)
	return err
}

func (r *organizationRepository) DeleteMember(ctx context.Context, memberId string) error {
	const query = `DELETE FROM organization_member WHERE id = $1`
	_, err := r.db.Exec(ctx, query, memberId)
	return err
}
