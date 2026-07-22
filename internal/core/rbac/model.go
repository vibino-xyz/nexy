package rbac

import "time"

const (
	RoleIDPrefix       = "rol"
	PermissionIDPrefix = "prm"
)

const (
	RoleOwner  = "OWNER"
	RoleAdmin  = "ADMIN"
	RoleMember = "MEMBER"
)

type Role struct {
	Id             string    `json:"id" db:"id"`
	OrganizationId *string   `json:"organization_id" db:"organization_id"` // NULL = system role
	Name           string    `json:"name" db:"name"`
	Description    *string   `json:"description" db:"description"`
	IsSystem       bool      `json:"is_system" db:"is_system"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type Permission struct {
	Id          string    `json:"id" db:"id"`
	Key         string    `json:"key" db:"key"`
	Description *string   `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type RolePermission struct {
	RoleId       string    `json:"role_id" db:"role_id"`
	PermissionId string    `json:"permission_id" db:"permission_id"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
