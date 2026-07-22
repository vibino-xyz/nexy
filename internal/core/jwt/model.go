package jwt

import "time"

const RefreshTokenIDPrefix = "rft"

type RefreshToken struct {
	Id             string     `json:"id" db:"id"`
	UserId         string     `json:"user_id" db:"user_id"`
	OrganizationId *string    `json:"organization_id" db:"organization_id"`
	TokenHash      string     `json:"-" db:"token_hash"`
	UserAgent      *string    `json:"user_agent" db:"user_agent"`
	IpAddress      *string    `json:"ip_address" db:"ip_address"`
	ExpiresAt      time.Time  `json:"expires_at" db:"expires_at"`
	RevokedAt      *time.Time `json:"revoked_at" db:"revoked_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}
