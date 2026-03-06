# Implementation Plan: Cadastro da Empresa e Convite de Usuários

**Branch**: `001-company-onboarding` | **Date**: 2026-03-02 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-company-onboarding/spec.md`

## Summary

Implementação do onboarding completo do Notinhas: registro de empresa via email+senha com criação
automática de workspace, e gestão de colaboradores pelo admin (adicionar, listar, desativar,
reativar, remover). Inclui aceite LGPD obrigatório, política de senha, unicidade global de número
WhatsApp, e mensagem de boas-vindas via mock do WhatsApp. Stack: Go (backend REST), Next.js +
TypeScript (dashboard), PostgreSQL (persistência).

## Technical Context

**Language/Version**: Go 1.22+ (backend), TypeScript 5+ / Next.js 14+ (frontend)
**Primary Dependencies**: chi (router), pgx/v5 (PostgreSQL driver), golang-jwt/jwt/v5 (auth),
bcrypt (senhas), shadcn/ui + Tailwind CSS (UI)
**Storage**: PostgreSQL 16 — shared schema com `company_id` em todas as tabelas de dados
**Testing**: Go: `testing` + testify + httptest; Frontend: Vitest + React Testing Library
**Target Platform**: Web service (API REST Linux/container) + Web app (Next.js, SSR)
**Project Type**: Multi-tenant SaaS web application
**Performance Goals**: Cadastro concluído em <3 min (SC-001); mensagem WhatsApp em <1 min (SC-002)
**Constraints**: Tenant isolation em toda query; LGPD consent com timestamp; WhatsApp mockado;
senhas mínimo 8 chars com letra+número; número WhatsApp globalmente único
**Scale/Scope**: MVP — equipes pequenas, estimado <50 usuários por empresa na validação inicial

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Princípio | Gate | Status | Evidência |
|-----------|------|--------|-----------|
| I. Segurança & Privacidade | Senhas DEVEM ser armazenadas com hash seguro | ✅ PASS | bcrypt com custo ≥12 |
| I. Segurança & Privacidade | Aceite LGPD DEVE ser registrado com timestamp | ✅ PASS | Tabela `consents` com timestamp e versão dos termos |
| I. Segurança & Privacidade | Nenhum dado pessoal em logs | ✅ PASS | Logs estruturados sem PII — IDs internos apenas |
| I. Segurança & Privacidade | Integrações externas recebem mínimo de dados | ✅ PASS | WhatsApp mock não envia dados para fora |
| II. Isolamento de Tenants | Toda query DEVE filtrar por `company_id` | ✅ PASS | Middleware injeta `company_id` em todo contexto autenticado |
| II. Isolamento de Tenants | Testes de isolamento obrigatórios | ✅ PASS | Suite de testes de isolamento de tenant prevista |
| II. Isolamento de Tenants | Novo tenant não afeta outros | ✅ PASS | Shared schema com constraints de FK por company_id |
| III. Simplicidade | Sem OAuth, sem multi-empresa, sem verificação de email | ✅ PASS | Email+senha apenas; fora de escopo documentado |
| III. Simplicidade | WhatsApp mockado com interface clara | ✅ PASS | Interface `NotificationService` mockada para Fase 1 |
| III. Simplicidade | YAGNI — sem refresh tokens, sem roles complexas | ✅ PASS | JWT simples, roles: admin/collaborator apenas |
| IV. UX Conversacional | Mensagem de boas-vindas em linguagem natural | ✅ PASS | Template de mensagem definido no contrato do mock |
| IV. UX Conversacional | Falha no WhatsApp não bloqueia cadastro | ✅ PASS | FR-009: usuário criado + aviso inline |
| V. TDD | Testes escritos antes da implementação | ✅ PASS | Tasks de teste precedem tasks de implementação |
| V. TDD | Mocks para integrações externas | ✅ PASS | `NotificationService` interface mockável |

**Resultado pré-Phase 0: APROVADO — sem violações. Pode prosseguir.**

### Re-verificação pós-Phase 1

| Princípio | Gate | Status | Evidência pós-design |
|-----------|------|--------|----------------------|
| I. Segurança | Tabela `consents` com 7 campos LGPD (research.md §5) | ✅ PASS | `consents` table: terms_version, policy_version, consented_at server-side, ip, user_agent, action |
| I. Segurança | Senha: bcrypt custo ≥12 definido no data-model | ✅ PASS | `password_hash` com nota de bcrypt mínimo 12 |
| I. Segurança | JWT com 8h expiry; tenant_id nos claims | ✅ PASS | research.md §2: Claims struct com UserID+TenantID |
| II. Tenant Isolation | Indexes compostos `(company_id, created_at)` em todas tabelas | ✅ PASS | data-model.md §Indexes |
| II. Tenant Isolation | 404 para recursos de outro tenant (nunca 403) | ✅ PASS | contracts/users.md §Notas de Segurança |
| III. Simplicidade | Framework: chi (stdlib-compatible, zero lock-in) | ✅ PASS | research.md §1 |
| III. Simplicidade | DB: pgx/v5 raw SQL (sem ORM, sem codegen) | ✅ PASS | research.md §4 |
| III. Simplicidade | WhatsApp mock via interface — substituível sem reescrita | ✅ PASS | research.md §6; `messaging.Sender` interface |
| IV. UX Conversacional | FR-009: falha WhatsApp → usuário criado + aviso inline | ✅ PASS | contracts/users.md POST /users: campo `whatsapp_warning` |
| V. TDD | Interface `messaging.Sender` testável sem mocking framework | ✅ PASS | research.md §6: `failingWhatsApp` inline test double |

**Resultado pós-Phase 1: APROVADO — design alinhado com todos os princípios.**

## Project Structure

### Documentation (this feature)

```text
specs/001-company-onboarding/
├── plan.md              # Este arquivo
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   ├── auth.md
│   └── users.md
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── domain/
│   │   ├── company.go
│   │   ├── user.go
│   │   └── consent.go
│   ├── handler/
│   │   ├── auth_handler.go
│   │   └── user_handler.go
│   ├── middleware/
│   │   ├── auth.go
│   │   └── tenant.go
│   ├── repository/
│   │   ├── company_repo.go
│   │   └── user_repo.go
│   ├── service/
│   │   ├── auth_service.go
│   │   └── user_service.go
│   └── notification/
│       ├── interface.go       # NotificationService interface
│       └── mock.go            # Mock para Fase 1
├── migrations/
│   ├── 001_create_companies.sql
│   ├── 002_create_users.sql
│   └── 003_create_consents.sql
└── tests/
    ├── integration/
    │   ├── auth_test.go
    │   └── user_test.go
    └── tenant_isolation_test.go

frontend/
├── src/
│   ├── app/
│   │   ├── (auth)/
│   │   │   ├── register/
│   │   │   └── login/
│   │   └── (dashboard)/
│   │       └── users/
│   ├── components/
│   │   ├── auth/
│   │   │   └── RegisterForm.tsx
│   │   └── users/
│   │       ├── UserList.tsx
│   │       ├── AddUserForm.tsx
│   │       └── UserActions.tsx
│   └── services/
│       ├── auth.ts
│       └── users.ts
└── tests/
    ├── components/
    └── services/
```

**Structure Decision**: Web application com backend Go separado do frontend Next.js. Backend expõe
API REST versionada (`/api/v1/`). Frontend consome a API via server actions ou fetch direto.
Separação clara de responsabilidades, cada camada testável independentemente.

## Complexity Tracking

> Nenhuma violação da constituição identificada — tabela não aplicável.
