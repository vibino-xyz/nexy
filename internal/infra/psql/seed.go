package psql

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vibino-xyz/nexy/internal/core/rbac"
)

// Stable ids for seeded system roles so they are consistent across every
// environment and microservice.
const (
	SeedRoleOwnerID  = "rol_system0000000000000000owner"
	SeedRoleAdminID  = "rol_system0000000000000000admin"
	SeedRoleMemberID = "rol_system000000000000000member"
)

// systemRoles maps the seed id to the well-known role name.
var systemRoles = []struct {
	id          string
	name        string
	description string
}{
	{SeedRoleOwnerID, rbac.RoleOwner, "Organization owner with full control"},
	{SeedRoleAdminID, rbac.RoleAdmin, "Administrator with management permissions"},
	{SeedRoleMemberID, rbac.RoleMember, "Standard member"},
}

// EnsureSeedData inserts the well-known system roles (organization_id NULL) if
// they do not already exist. It is idempotent.
func EnsureSeedData(ctx context.Context, db *pgxpool.Pool) error {
	now := time.Now().UTC()

	const insertRole = `
		INSERT INTO role (id, organization_id, name, description, is_system, created_at, updated_at)
		VALUES ($1, NULL, $2, $3, TRUE, $4, $4)
		ON CONFLICT (id) DO NOTHING`

	for _, sr := range systemRoles {
		if _, err := db.Exec(ctx, insertRole, sr.id, sr.name, sr.description, now); err != nil {
			return err
		}
	}

	return nil
}
