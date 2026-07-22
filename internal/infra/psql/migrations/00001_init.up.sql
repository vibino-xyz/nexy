-- +goose Up
-- +goose StatementBegin
CREATE TYPE cred_token_type as ENUM ('EMAIL_VERIFICATION', 'PASSWORD_RESET');

CREATE TYPE invitation_status as ENUM ('PENDING', 'ACCEPTED', 'REVOKED', 'EXPIRED');

CREATE TYPE onboarding_step as ENUM ('PASSWORD', 'PROFILE', 'ORGANIZATION', 'COMPLETE');

CREATE TABLE IF NOT EXISTS "user" (
    id VARCHAR(36),
    first_name VARCHAR(255) NOT NULL DEFAULT '',
    last_name VARCHAR(255) NOT NULL DEFAULT '',
    email VARCHAR(255) NOT NULL,
    username VARCHAR(255),
    password_hash TEXT,
    profile_url TEXT,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    onboarding_step onboarding_step NOT NULL DEFAULT 'PASSWORD',
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_user_email_lower ON "user" (lower(email));

CREATE UNIQUE INDEX IF NOT EXISTS ux_user_username ON "user" (username) WHERE username IS NOT NULL;

CREATE TABLE IF NOT EXISTS credential_token (
    id VARCHAR(36),
    user_id VARCHAR(36) NOT NULL,
    type cred_token_type NOT NULL,
    token_hash TEXT NOT NULL,
    replaced_by_id VARCHAR(36),
    expires_at TIMESTAMP NOT NULL,
    used_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES "user"(id) ON DELETE CASCADE,
    FOREIGN KEY (replaced_by_id) REFERENCES credential_token(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS organization (
    id VARCHAR(36),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    owner_id VARCHAR(36) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    profile_url TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (owner_id) REFERENCES "user"(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS role (
    id VARCHAR(36),
    organization_id VARCHAR(36), -- NULL = system role
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_system BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE CASCADE
);

-- A role name is unique within an organization; system roles (org IS NULL)
-- are unique globally.
CREATE UNIQUE INDEX IF NOT EXISTS ux_role_org_name ON role (organization_id, name) WHERE organization_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS ux_role_system_name ON role (name) WHERE organization_id IS NULL;

CREATE TABLE IF NOT EXISTS permission (
    id VARCHAR(36),
    key VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS role_permission (
    role_id VARCHAR(36) NOT NULL,
    permission_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, permission_id),
    FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permission(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS organization_member (
    id VARCHAR(36),
    organization_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    role_id VARCHAR(36) NOT NULL,
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE (organization_id, user_id),
    FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES "user"(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS invitation (
    id VARCHAR(36),
    organization_id VARCHAR(36) NOT NULL,
    email VARCHAR(255) NOT NULL,
    role_id VARCHAR(36) NOT NULL,
    invited_by VARCHAR(36) NOT NULL,
    token_hash TEXT NOT NULL,
    status invitation_status NOT NULL DEFAULT 'PENDING',
    expires_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE RESTRICT,
    FOREIGN KEY (invited_by) REFERENCES "user"(id) ON DELETE CASCADE
);

-- At most one pending invite per (organization, email).
CREATE UNIQUE INDEX IF NOT EXISTS ux_invitation_org_email_pending ON invitation (organization_id, email) WHERE status = 'PENDING';

CREATE TABLE IF NOT EXISTS refresh_token (
    id VARCHAR(36),
    user_id VARCHAR(36) NOT NULL,
    organization_id VARCHAR(36),
    token_hash TEXT UNIQUE NOT NULL,
    user_agent TEXT,
    ip_address VARCHAR(45),
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES "user"(id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE CASCADE
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_credential_token_user_type ON credential_token(user_id, type);

CREATE INDEX IF NOT EXISTS idx_organization_owner ON organization(owner_id);

CREATE INDEX IF NOT EXISTS idx_role_org ON role(organization_id);

CREATE INDEX IF NOT EXISTS idx_role_permission_permission ON role_permission(permission_id);

CREATE INDEX IF NOT EXISTS idx_org_member_org ON organization_member(organization_id);

CREATE INDEX IF NOT EXISTS idx_org_member_user ON organization_member(user_id);

CREATE INDEX IF NOT EXISTS idx_org_member_role ON organization_member(role_id);

CREATE INDEX IF NOT EXISTS idx_invitation_org ON invitation(organization_id);

CREATE INDEX IF NOT EXISTS idx_invitation_email ON invitation(email);

CREATE INDEX IF NOT EXISTS idx_refresh_token_user ON refresh_token(user_id);
-- +goose StatementEnd
