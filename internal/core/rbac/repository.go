package rbac

import "context"

// Repository persists roles, permissions and their associations.
type Repository interface {
	InsertRole(ctx context.Context, r *Role) error
	GetRoleById(ctx context.Context, id string) (*Role, error)
	GetSystemRoleByName(ctx context.Context, name string) (*Role, error)
	ListRolesByOrg(ctx context.Context, organizationId string) ([]Role, error)

	InsertPermission(ctx context.Context, p *Permission) error
	GetPermissionByKey(ctx context.Context, key string) (*Permission, error)

	AddRolePermission(ctx context.Context, roleId, permissionId string) error
	ListPermissionsByRole(ctx context.Context, roleId string) ([]Permission, error)
}
