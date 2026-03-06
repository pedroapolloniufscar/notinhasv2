# Research: 001-company-onboarding

**Feature**: Cadastro da Empresa e Convite de Usuários
**Date**: 2026-03-02
**Status**: Complete

---

## 1. Go REST Framework

### Decision: chi v5

### Rationale

Chi is the correct choice for Notinhas at MVP phase and beyond. The deciding factor is its **zero-abstraction-over-stdlib** design: every handler is a plain `http.HandlerFunc`, every middleware is `func(http.Handler) http.Handler`. This means there is no framework-specific context type to learn, no custom `c.JSON()` calls, and no lock-in — the codebase reads as idiomatic Go from day one.

For a multi-tenant B2B API, the routing structure maps naturally to chi's `Route` groups and sub-router mounting. Tenant auth middleware is applied at the route group level, which is precise and explicit:

```go
r.Route("/v1", func(r chi.Router) {
    r.Post("/register", handler.Register)
    r.Post("/login", handler.Login)

    // Authenticated, tenant-scoped routes
    r.Group(func(r chi.Router) {
        r.Use(middleware.JWTAuth)
        r.Use(middleware.TenantScope)
        r.Route("/users", func(r chi.Router) {
            r.Get("/", handler.ListUsers)
            r.Post("/", handler.InviteUser)
            r.Delete("/{userID}", handler.RemoveUser)
        })
    })
})
```

Chi's built-in middleware covers all MVP needs without additional dependencies: `RequestID`, `Logger`, `Recoverer`, `Timeout`, `RealIP`. The `go-chi/jwtauth` companion package integrates cleanly. Community is active (used by Cloudflare, Heroku, 99Designs), and the radix-trie router is fast enough that performance is never a concern at B2B SaaS scale.

### Alternatives Considered

| Framework | Why Rejected |
|-----------|-------------|
| **Gin** | Custom `gin.Context` creates friction when using stdlib-compatible libraries. Handler signatures (`func(*gin.Context)`) are not portable. Faster benchmarks matter at millions of req/s, not at B2B SaaS scale. Adds framework knowledge tax. |
| **Echo** | Same problem as Gin: custom `echo.Context`. Echo adds Binder, Validator, and Renderer abstractions that overlap with explicit, testable service code. Good framework, but wrong philosophy for a lean B2B MVP. |
| **net/http (stdlib)** | Viable and zero-dependency, but lacks named route parameters (`/users/{userID}`), route grouping, and middleware composition without boilerplate. Writing a routing layer from scratch is not "simpler" — it is unfinished. Chi is stdlib + routing, nothing more. |

---

## 2. Go Authentication

### Decision: `golang-jwt/jwt/v5` with custom claims struct, 8-hour access token, no refresh token at MVP

### Rationale

`golang-jwt/jwt/v5` is the maintained fork of the original `dgrijalva/jwt-go` (which was abandoned) and is the de-facto standard for JWT in Go with 13,000+ dependents. It is RFC 7519 compliant, supports HMAC (HS256) and asymmetric (RS256/ES256) algorithms, and v5 adds functional options for issuer/audience validation and leeway.

**Token structure** — use a typed custom claims struct embedding `RegisteredClaims`. Never use `MapClaims` in application code; it trades compile-time safety for runtime panics.

```go
type Claims struct {
    UserID   uuid.UUID `json:"user_id"`
    TenantID uuid.UUID `json:"tenant_id"`
    Role     string    `json:"role"`     // "admin" | "collaborator"
    jwt.RegisteredClaims
}
```

**Placing `tenant_id` in JWT claims** is the correct pattern for multi-tenant APIs. Every authenticated request carries its tenant scope without a database round-trip. The middleware extracts `tenant_id` from the verified token and injects it into the request context. All downstream handlers and repository methods receive context and enforce `WHERE tenant_id = $1` without trusting any user-supplied header.

**Token expiry for a B2B dashboard**: 8 hours. B2B users work in business-hours sessions, not 24/7. Shorter than consumer apps (24h) because corporate data is higher sensitivity; longer than API keys (1h) because dashboard users expect a full workday without re-login. Refresh tokens are out of scope for MVP — implement when user sessions become a complaint.

**Algorithm**: HS256 with a 256-bit secret from environment variable for MVP. Migrate to RS256 (asymmetric) if/when a separate auth service or token introspection endpoint is needed.

**Security rules enforced at Parse time**:
```go
jwt.Parse(tokenString, keyFunc,
    jwt.WithValidMethods([]string{"HS256"}),  // Block alg=none attacks
    jwt.WithExpirationRequired(),             // Reject tokens without exp
    jwt.WithIssuer("notinhas"),
)
```

### Alternatives Considered

| Option | Why Rejected |
|--------|-------------|
| **`lestrrat-go/jwx/v2`** | Full JOSE suite (JWE, JWK, JWKS endpoint). Correct choice for multi-service architectures. Overkill for MVP with a single service and shared HMAC secret. |
| **Sessions (server-side)** | Requires Redis or DB-backed session store. Stateless JWTs are simpler operationally for MVP and align with REST principles. |
| **Refresh tokens at MVP** | Adds token rotation logic, storage of refresh token hashes, revocation table. Defer until user feedback confirms session UX is a problem. |
| **Opaque tokens** | Requires token introspection endpoint or DB lookup on every request. Eliminates the primary operational advantage of JWTs. |

---

## 3. PostgreSQL Multi-tenancy

### Decision: Shared schema with `tenant_id` column (Row-Level isolation)

### Rationale

For an MVP with a small team, shared schema with `tenant_id` is the correct starting point. Every table that holds tenant-owned data carries a `tenant_id UUID NOT NULL` column. Isolation is enforced in the application layer (always `WHERE tenant_id = $1` from JWT claims) and reinforced by indexing.

**Indexing requirements** — this is where shared schema fails teams that skip it:

1. **Composite index on every tenant-scoped table**: `(tenant_id, id)` or `(tenant_id, created_at)` depending on query patterns. A query with only `WHERE tenant_id = $1` will use this index efficiently.
2. **Unique constraints include `tenant_id`** where uniqueness is scoped per tenant (e.g., `UNIQUE (tenant_id, email)` for users).
3. **Global uniques without `tenant_id`** where the spec requires it (e.g., `UNIQUE (whatsapp_number)` — globally unique per FR-007a).

```sql
-- Users table indexes
CREATE UNIQUE INDEX users_email_unique ON users(email);
CREATE UNIQUE INDEX users_whatsapp_unique ON users(whatsapp_number);
CREATE INDEX users_tenant_id_idx ON users(tenant_id, created_at DESC);

-- Consent records
CREATE INDEX consents_user_id_idx ON consents(user_id, created_at DESC);
```

**Migration path**: Shared schema can be migrated to schema-per-tenant later with tooling (e.g., splitting by `tenant_id`). The reverse is much harder. Start simple.

### Alternatives Considered

| Approach | Why Rejected |
|----------|-------------|
| **Schema-per-tenant** (`SET search_path`) | Each tenant gets their own PostgreSQL schema. Eliminates accidental cross-tenant data leaks at DB level. However: migration complexity is O(n tenants), connection pooling (PgBouncer) is incompatible with `SET search_path` in session mode, and managing hundreds of schemas in a small team is operationally expensive. Correct for highly regulated multi-tenancy at scale; wrong for MVP. |
| **Database-per-tenant** | Extreme isolation. No connection pooling possible across tenants. Infeasible at MVP scale — prohibitive infrastructure cost and management overhead. |
| **Row-Level Security (PostgreSQL RLS)** | Enforces isolation at DB engine level with `SET app.tenant_id`. Excellent complement to shared schema. Can be layered on top of the chosen approach as a hardening measure. Not the primary strategy at MVP because it adds DB role management complexity and makes raw SQL debugging harder. |

---

## 4. Go Database Layer

### Decision: `pgx/v5` raw SQL with `pgx.CollectRows` and `pgx.RowToStructByName`

### Rationale

For Notinhas, the database layer choice maps directly to the Principle of Simplicidade. The stack is: **raw SQL queries as string constants + pgx/v5 for execution + `pgx.CollectRows`/`pgx.RowToStructByPos` for scanning**. No code generation pipeline, no ORM runtime, no migration abstraction layer.

pgx/v5 is the best PostgreSQL driver available for Go. It supports ~70 PostgreSQL types natively, has automatic statement caching, batched queries, and `pgxpool` for connection pooling. The v5 generics API eliminates error-prone manual scanning:

```go
// Repository pattern — explicit, testable, no magic
func (r *UserRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]User, error) {
    rows, err := r.db.Query(ctx, `
        SELECT id, name, whatsapp_number, role, status, created_at
        FROM users
        WHERE tenant_id = $1
        ORDER BY created_at DESC
    `, tenantID)
    if err != nil {
        return nil, err
    }
    return pgx.CollectRows(rows, pgx.RowToStructByName[User])
}
```

Every SQL statement is visible, reviewable, and debuggable. There are no hidden N+1 queries, no lazy loading surprises. The full PostgreSQL feature set is available without ORM workarounds.

**Connection pool setup**:
```go
pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
// pool.Config().MaxConns = 25 (default is fine for MVP)
```

### Alternatives Considered

| Option | Pros | Why Rejected |
|--------|------|-------------|
| **sqlc** | Generates typed Go code from SQL queries. Catches SQL errors at codegen time. Excellent type safety. | Adds a code generation step to the build pipeline (`sqlc generate`). Every schema change requires regeneration. For a team learning the domain, this friction during rapid schema iteration is counterproductive. Strongly recommended when schema stabilizes post-MVP. |
| **GORM** | Familiar to developers from Rails/Django backgrounds. Auto-migrations. Association handling. | Hides SQL, making multi-tenant `tenant_id` enforcement less explicit and more error-prone. GORM's `Where` clauses are stringly-typed until scopes are carefully defined. The "magic" is the opposite of Simplicidade. N+1 queries are easy to introduce silently. Not appropriate for a correctness-critical domain (financial reimbursements). |
| **Bun** | Modern ORM, closer to SQL than GORM, supports pgx. | Still an ORM abstraction. Adds a dependency whose value proposition (model-based query building) is not needed when SQL queries are simple and explicit. |
| **`database/sql` stdlib** | Zero dependency. | pgx/v5's native interface is strictly better for PostgreSQL: richer types, named parameters, better error messages, and `pgxpool` outperforms `database/sql`'s pool. No reason to prefer `database/sql` when the target is exclusively PostgreSQL. |

**sqlc revisit trigger**: When the schema is stable (post-feature 003), evaluate sqlc. The type safety at compile time is valuable for a financial application.

---

## 5. LGPD Consent Storage

### Decision: Dedicated `consents` table with seven fields, immutable append-only records

### Rationale

Brazil's LGPD (Lei Geral de Proteção de Dados — Law 13.709/2018) requires that consent be **free, informed, unambiguous, and specific** (Art. 8). Organizations must be able to **demonstrate** that consent was given (Art. 8, §2). This means the consent record must be a forensic-grade audit trail, not just a boolean flag on the user record.

**Required fields** for a legally defensible consent record:

```sql
CREATE TABLE consents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    tenant_id       UUID NOT NULL REFERENCES companies(id),

    -- What was accepted
    terms_version   TEXT NOT NULL,        -- e.g., "v1.2" — slug matching published document
    policy_version  TEXT NOT NULL,        -- Privacy Policy version, separate from Terms

    -- When and how acceptance happened
    consented_at    TIMESTAMPTZ NOT NULL, -- Server-side timestamp (not client-supplied)
    ip_address      INET NOT NULL,        -- IPv4 or IPv6 from X-Real-IP / RemoteAddr
    user_agent      TEXT NOT NULL,        -- Raw User-Agent header value

    -- What was accepted (for future revocation tracking)
    action          TEXT NOT NULL DEFAULT 'accept',  -- 'accept' | 'withdraw'

    -- Records are NEVER updated; revocation is a new row with action='withdraw'
    CONSTRAINT consents_action_check CHECK (action IN ('accept', 'withdraw'))
);

CREATE INDEX consents_user_id_idx ON consents(user_id, consented_at DESC);
```

**Field-by-field rationale**:

| Field | LGPD Basis | Notes |
|-------|-----------|-------|
| `user_id` | Links consent to the data subject (Art. 18) | Required for subject access requests |
| `terms_version` | Consent must be specific to the content accepted (Art. 8, §4) | Version slug must match a published, retrievable document |
| `policy_version` | Privacy Policy may version independently from Terms | Separate field avoids ambiguity |
| `consented_at` | Evidence of when consent was given (Art. 8, §2) | Always set server-side; never trust client timestamp |
| `ip_address` | Demonstrates that consent came from a real network interaction | Strengthens non-repudiation |
| `user_agent` | Corroborates the channel through which consent was expressed | Helps identify bot/automated submissions |
| `action` | Supports consent withdrawal (Art. 8, §5; Art. 18, VI) | Revocation creates a new row, never mutates old one |

**Implementation note**: At registration, before committing the `users` row, capture `consented_at = time.Now().UTC()`, `ip_address` from `r.RemoteAddr` (sanitized), and `user_agent` from `r.Header.Get("User-Agent")`. Both are inserted in the same database transaction as the user creation. If the transaction rolls back, the consent record is not persisted either — no orphaned consent records.

**Records are immutable**: Never `UPDATE` or `DELETE` a consent row. LGPD Art. 8, §5 gives users the right to withdraw consent, which is recorded as a new row with `action = 'withdraw'`, not a deletion.

### Alternatives Considered

| Option | Why Rejected |
|--------|-------------|
| **Boolean `agreed_at TIMESTAMPTZ` on `users` table** | Does not capture what version of terms was accepted. Cannot demonstrate consent to specific terms during a regulatory audit. Fails LGPD Art. 8, §4 requirement for specificity. |
| **Storing raw request body as JSON blob** | Overly broad. Captures more PII than necessary (violates data minimization, Art. 6, III). Harder to query. Not structured for audit tooling. |
| **No IP address storage** | Weakens non-repudiation. IP is not sensitive PII under LGPD when stored for security/audit purposes (legitimate interest, Art. 7, IX), but it must be treated as personal data. Document the purpose in the Privacy Policy. |

---

## 6. WhatsApp Mock Interface

### Decision: Go interface + dependency injection, two implementations (mock and real), resolved at startup

### Rationale

The spec requires (FR-008, FR-009, Assumption 4) that Phase 1 uses a mock WhatsApp sender and Phase 2 wires the real WhatsApp Cloud API — without rewriting business logic. This is the canonical use case for **interface-based dependency injection** in Go, without any DI framework.

**Interface definition** — kept narrow (only what the domain needs):

```go
// internal/messaging/whatsapp.go

package messaging

import "context"

// Sender is the port for outbound WhatsApp messaging.
// Implementations: MockSender (Phase 1), CloudAPISender (Phase 2).
type Sender interface {
    SendWelcome(ctx context.Context, toPhone, companyName string) error
}
```

**Mock implementation** (Phase 1 — logs to stdout, returns nil):

```go
// internal/messaging/mock.go

package messaging

import (
    "context"
    "log/slog"
)

type MockSender struct {
    Logger *slog.Logger
}

func (m *MockSender) SendWelcome(ctx context.Context, toPhone, companyName string) error {
    m.Logger.Info("whatsapp mock: send_welcome",
        "to", toPhone,
        "company", companyName,
    )
    return nil
}
```

**Real implementation** (Phase 2 — calls WhatsApp Cloud API):

```go
// internal/messaging/cloudapi.go

package messaging

import "context"

type CloudAPISender struct {
    PhoneNumberID string
    AccessToken   string
    HTTPClient    *http.Client
}

func (c *CloudAPISender) SendWelcome(ctx context.Context, toPhone, companyName string) error {
    // POST https://graph.facebook.com/v19.0/{phone-number-id}/messages
    // with template message payload
    // ...
    return nil
}
```

**Wiring at startup** (in `main.go` or the composition root):

```go
var whatsapp messaging.Sender
if cfg.WhatsApp.UseMock {
    whatsapp = &messaging.MockSender{Logger: logger}
} else {
    whatsapp = &messaging.CloudAPISender{
        PhoneNumberID: cfg.WhatsApp.PhoneNumberID,
        AccessToken:   cfg.WhatsApp.AccessToken,
        HTTPClient:    &http.Client{Timeout: 10 * time.Second},
    }
}

userService := service.NewUserService(userRepo, whatsapp)
```

**Failure handling** (FR-009): `SendWelcome` returns `error`. The `UserService.InviteUser` method creates the user in the DB, then calls `SendWelcome`. If `SendWelcome` returns a non-nil error, the user creation is NOT rolled back — the user is persisted and the error is surfaced to the handler as a domain-level warning (`user_created_whatsapp_failed`). The handler maps this to an HTTP 207 or a 201 with a warning field in the response body, per the spec.

**Testing**: The interface makes the mock trivially injectable in unit tests without any mocking framework:

```go
func TestInviteUser_WhatsAppFailure(t *testing.T) {
    // Inline test double — no gomock, no testify/mock
    failSender := &failingWhatsApp{}
    svc := service.NewUserService(fakeRepo, failSender)
    result, err := svc.InviteUser(ctx, req)
    assert.NoError(t, err)           // User was created
    assert.True(t, result.WhatsAppFailed) // Warning flag is set
}

type failingWhatsApp struct{}
func (f *failingWhatsApp) SendWelcome(_ context.Context, _, _ string) error {
    return errors.New("whatsapp unavailable")
}
```

### Alternatives Considered

| Option | Why Rejected |
|--------|-------------|
| **Global function variable** (`var SendWelcome = func(...) error`) | Testable, but a global mutable variable is a code smell. Not concurrency-safe if parallelized tests mutate it. Hides the dependency, making constructor signatures untruthful. |
| **Build tags (`//go:build mock`)** | Swaps implementations at compile time. Cannot switch at runtime, cannot test both paths in the same binary. Makes integration testing against mock harder in CI. |
| **Wire / Uber Fx DI framework** | Adds a dependency and a codegen step for a problem that three lines of `if cfg.UseMock` solve. Violates Simplicidade. Appropriate at 10+ services; premature at MVP. |
| **Embed mock in the real client with an env flag** | Conflates production and test code. Increases binary size in production. Hard to audit what actually runs in production. |

---

## Summary Table

| Topic | Decision | Key Constraint |
|-------|----------|---------------|
| REST Framework | chi v5 | stdlib-compatible, no framework lock-in |
| JWT Library | golang-jwt/jwt/v5 | Custom claims struct, HS256, 8h expiry |
| Multi-tenancy | Shared schema + `tenant_id` | Composite indexes mandatory |
| Database Layer | pgx/v5 raw SQL | No codegen at MVP; revisit sqlc post-MVP |
| LGPD Consent | 7-field immutable `consents` table | Server-side timestamp, never mutate rows |
| WhatsApp Mock | Interface + DI, two implementations | Swap at startup via config flag |
