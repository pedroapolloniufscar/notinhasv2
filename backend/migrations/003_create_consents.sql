CREATE TABLE consents (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID        NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    terms_version  TEXT        NOT NULL,
    policy_version TEXT        NOT NULL,
    consented_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    ip_address     INET        NOT NULL,
    user_agent     TEXT        NOT NULL,
    action         TEXT        NOT NULL DEFAULT 'accept' CHECK (action IN ('accept', 'withdraw'))
);

-- Audit trail lookup by user
CREATE INDEX consents_user_id_idx ON consents(user_id, consented_at DESC);
