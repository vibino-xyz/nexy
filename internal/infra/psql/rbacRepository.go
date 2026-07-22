package psql

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vibino-xyz/nexy/internal/core/rbac"
)

type rbacRepository struct {
	db *pgxpool.Pool
}

func NewRBACRepository(db *pgxpool.Pool) rbac.Repository {
	return &rbacRepository{db: db}
}

func scanRole(row pgx.Row) (*rbac.Role, error) {
	var r rbac.Role
	err := row.Scan(&r.Id, &r.OrganizationId, &r.Name, &r.Description, &r.IsSystem, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

func (r *rbacRepository) InsertRole(ctx context.Context, role *rbac.Role) error {
	const query = `
		INSERT INTO role (id, organization_id, name, description, is_system, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.Exec(ctx, query,
		role.Id, role.OrganizationId, role.Name, role.Description, role.IsSystem, role.CreatedAt, role.UpdatedAt,
	)
	return err
}

func (r *rbacRepository) GetRoleById(ctx context.Context, id string) (*rbac.Role, error) {
	const query = `SELECT id, organization_id, name, description, is_system, created_at, updated_at FROM role WHERE id = $1`
	return scanRole(r.db.QueryRow(ctx, query, id))
}

func (r *rbacRepository) GetSystemRoleByName(ctx context.Context, name string) (*rbac.Role, error) {
	const query = `SELECT id, organization_id, name, description, is_system, created_at, updated_at FROM role WHERE organization_id IS NULL AND name = $1`
	return scanRole(r.db.QueryRow(ctx, query, name))
}

func (r *rbacRepository) ListRolesByOrg(ctx context.Context, organizationId string) ([]rbac.Role, error) {
	const query = `SELECT id, organization_id, name, description, is_system, created_at, updated_at FROM role WHERE organization_id = $1 ORDER BY created_at ASC`

	rows, err := r.db.Query(ctx, query, organizationId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []rbac.Role
	for rows.Next() {
		var role rbac.Role
		if err := rows.Scan(&role.Id, &role.OrganizationId, &role.Name, &role.Description, &role.IsSystem, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *rbacRepository) InsertPermission(ctx context.Context, p *rbac.Permission) error {
	const query = `
		INSERT INTO permission (id, key, description, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO NOTHING`

	_, err := r.db.Exec(ctx, query, p.Id, p.Key, p.Description, p.CreatedAt)
	return err
}

func (r *rbacRepository) GetPermissionByKey(ctx context.Context, key string) (*rbac.Permission, error) {
	const query = `SELECT id, key, description, created_at FROM permission WHERE key = $1`

	var p rbac.Permission
	err := r.db.QueryRow(ctx, query, key).Scan(&p.Id, &p.Key, &p.Description, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *rbacRepository) AddRolePermission(ctx context.Context, roleId, permissionId string) error {
	const query = `
		INSERT INTO role_permission (role_id, permission_id, created_at)
		VALUES ($1, $2, now())
		ON CONFLICT (role_id, permission_id) DO NOTHING`

	_, err := r.db.Exec(ctx, query, roleId, permissionId)
	return err
}

func (r *rbacRepository) ListPermissionsByRole(ctx context.Context, roleId string) ([]rbac.Permission, error) {
	const query = `
		SELECT p.id, p.key, p.description, p.created_at
		FROM permission p
		JOIN role_permission rp ON rp.permission_id = p.id
		WHERE rp.role_id = $1
		ORDER BY p.key ASC`

	rows, err := r.db.Query(ctx, query, roleId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []rbac.Permission
	for rows.Next() {
		var p rbac.Permission
		if err := rows.Scan(&p.Id, &p.Key, &p.Description, &p.CreatedAt); err != nil {
			return nil, err
		}
		permissions = append(permissions, p)
	}
	return permissions, rows.Err()
}
