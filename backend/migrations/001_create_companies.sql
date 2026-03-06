CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE companies (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    cnpj       TEXT        NULL,
    currency   TEXT        NOT NULL DEFAULT 'BRL',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- CNPJ unique among companies that provided it (NULLs not considered duplicates)
CREATE UNIQUE INDEX companies_cnpj_unique ON companies(cnpj) WHERE cnpj IS NOT NULL;
