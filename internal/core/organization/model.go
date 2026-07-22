package organization

import "time"

const (
	IDPrefix           = "org" // organization ids
	MemberIDPrefix     = "mem" // organization_member ids
	InvitationIDPrefix = "inv" // invitation ids
)

type InvitationStatus string

const (
	InvitationStatusPending  InvitationStatus = "PENDING"
	InvitationStatusAccepted InvitationStatus = "ACCEPTED"
	InvitationStatusRevoked  InvitationStatus = "REVOKED"
	InvitationStatusExpired  InvitationStatus = "EXPIRED"
)

type Organization struct {
	Id          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Slug        string    `json:"slug" db:"slug"`
	OwnerId     string    `json:"owner_id" db:"owner_id"`
	Description string    `json:"description" db:"description"`
	ProfileUrl  string    `json:"profile_url" db:"profile_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Member struct {
	Id             string    `json:"id" db:"id"`
	OrganizationId string    `json:"organization_id" db:"organization_id"`
	UserId         string    `json:"user_id" db:"user_id"`
	RoleId         string    `json:"role_id" db:"role_id"`
	JoinedAt       time.Time `json:"joined_at" db:"joined_at"`
}

type Invitation struct {
	Id             string           `json:"id" db:"id"`
	OrganizationId string           `json:"organization_id" db:"organization_id"`
	Email          string           `json:"email" db:"email"`
	RoleId         string           `json:"role_id" db:"role_id"`
	InvitedBy      string           `json:"invited_by" db:"invited_by"`
	TokenHash      string           `json:"-" db:"token_hash"`
	Status         InvitationStatus `json:"status" db:"status"`
	ExpiresAt      time.Time        `json:"expires_at" db:"expires_at"`
	AcceptedAt     *time.Time       `json:"accepted_at" db:"accepted_at"`
	CreatedAt      time.Time        `json:"created_at" db:"created_at"`
}
