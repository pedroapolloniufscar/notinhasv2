CREATE TABLE users (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    name           TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    email          TEXT        NULL,
    password_hash  TEXT        NULL,
    whatsapp_phone TEXT        NOT NULL,
    role           TEXT        NOT NULL CHECK (role IN ('admin', 'collaborator')),
    status         TEXT        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Email unique globally among users that have one (admins only)
CREATE UNIQUE INDEX users_email_unique ON users(email) WHERE email IS NOT NULL;

-- WhatsApp phone globally unique across all tenants (FR-007a)
CREATE UNIQUE INDEX users_whatsapp_unique ON users(whatsapp_phone);

-- Tenant isolation: composite index for listing users by company
CREATE INDEX users_company_id_idx ON users(company_id, created_at DESC);
