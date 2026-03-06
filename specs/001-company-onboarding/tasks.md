---
description: "Task list for 001-company-onboarding"
---

# Tasks: Cadastro da Empresa e Convite de Usuários

**Input**: Design documents from `/specs/001-company-onboarding/`
**Prerequisites**: plan.md ✅ | spec.md ✅ | research.md ✅ | data-model.md ✅ | contracts/ ✅ | quickstart.md ✅

**Tests**: Incluídos — TDD é obrigatório pela constituição (Princípio V) para toda lógica de negócio crítica.

**Organization**: Tasks agrupadas por user story. US1 e US2 podem rodar em paralelo após a Phase 2.

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Pode rodar em paralelo (arquivos diferentes, sem dependências pendentes)
- **[Story]**: User story correspondente ([US1], [US2])
- Caminhos relativos à raiz do repositório

## Path Conventions

- Backend Go: `backend/`
- Frontend Next.js: `frontend/`
- Migrations: `backend/migrations/`
- Tests backend: `backend/tests/` (integração) e junto ao código (unit)

---

## Phase 1: Setup (Estrutura do Projeto)

**Purpose**: Inicialização dos projetos backend e frontend. Sem dependências — pode começar imediatamente.

- [x] T001 Criar estrutura de diretórios do backend Go conforme plan.md: `backend/cmd/api/`, `backend/internal/{domain,handler,middleware,repository,service,messaging}/`, `backend/migrations/`, `backend/tests/integration/`
- [x] T002 [P] Inicializar módulo Go em `backend/go.mod` com `module notinhas/backend` e instalar dependências: `github.com/go-chi/chi/v5`, `github.com/jackc/pgx/v5`, `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto`
- [x] T003 [P] Criar projeto Next.js com TypeScript em `frontend/` via `npx create-next-app@latest --typescript --tailwind --app --src-dir` e instalar shadcn/ui
- [x] T004 [P] Criar `docker-compose.yml` na raiz com serviço PostgreSQL 16 (porta 5432, banco `notinhas_dev`, usuário `notinhas`, senha via `.env`)
- [x] T005 Criar arquivo de configuração de ambiente `backend/internal/config/config.go` com structs para DATABASE_URL, JWT_SECRET, JWT_EXPIRY_HOURS, WHATSAPP_USE_MOCK

---

## Phase 2: Foundational (Infraestrutura — Bloqueia Todas as User Stories)

**Purpose**: Infraestrutura compartilhada que DEVE estar completa antes de qualquer user story.

**⚠️ CRÍTICO**: Nenhuma user story pode começar até esta fase estar completa.

### Migrations

- [x] T006 [P] Criar migration `backend/migrations/001_create_companies.sql`: tabela `companies` (id UUID PK, name TEXT NOT NULL, cnpj TEXT UNIQUE NULLS NOT DISTINCT, currency TEXT NOT NULL DEFAULT 'BRL', created_at, updated_at) com índice parcial único no cnpj
- [x] T007 [P] Criar migration `backend/migrations/002_create_users.sql`: tabela `users` (id UUID PK, company_id UUID NOT NULL FK→companies, name TEXT NOT NULL, email TEXT UNIQUE NULLS NOT DISTINCT, password_hash TEXT, whatsapp_phone TEXT NOT NULL UNIQUE, role TEXT NOT NULL CHECK IN ('admin','collaborator'), status TEXT NOT NULL DEFAULT 'active' CHECK IN ('active','inactive'), created_at, updated_at) com índices em company_id e whatsapp_phone
- [x] T008 [P] Criar migration `backend/migrations/003_create_consents.sql`: tabela `consents` (id UUID PK, user_id UUID NOT NULL FK→users, company_id UUID NOT NULL FK→companies, terms_version TEXT NOT NULL, policy_version TEXT NOT NULL, consented_at TIMESTAMPTZ NOT NULL, ip_address INET NOT NULL, user_agent TEXT NOT NULL, action TEXT NOT NULL DEFAULT 'accept' CHECK IN ('accept','withdraw')) com índice em (user_id, consented_at DESC)

### Backend Core

- [x] T009 Configurar pool de conexão pgx em `backend/internal/db/pool.go` com `pgxpool.New` lendo DATABASE_URL do config
- [x] T010 [P] Definir tipos de domínio em `backend/internal/domain/company.go`: struct `Company` com todos os campos da tabela companies
- [x] T011 [P] Definir tipos de domínio em `backend/internal/domain/user.go`: struct `User` com todos os campos; constantes Role (`RoleAdmin`, `RoleCollaborator`) e Status (`StatusActive`, `StatusInactive`)
- [x] T012 [P] Definir tipos de domínio em `backend/internal/domain/consent.go`: struct `Consent` com todos os campos; constante Action (`ActionAccept`, `ActionWithdraw`)
- [x] T013 [P] Definir erros de domínio em `backend/internal/domain/errors.go`: `ErrEmailAlreadyInUse`, `ErrPhoneAlreadyInUse`, `ErrInvalidCredentials`, `ErrLastAdminProtection`, `ErrNotFound`, `ErrWeakPassword`
- [x] T014 Implementar middleware JWT em `backend/internal/middleware/auth.go`: validar token com `golang-jwt/jwt/v5`, algoritmo HS256, bloquear alg=none, injetar `user_id` e `company_id` no contexto
- [x] T015 Implementar middleware de tenant em `backend/internal/middleware/tenant.go`: extrair `company_id` do contexto JWT e disponibilizar via helper `TenantID(ctx)` para repositories
- [x] T016 [P] Definir interface `messaging.Sender` em `backend/internal/messaging/interface.go` com método `SendWelcome(ctx context.Context, toPhone, companyName string) error`
- [x] T017 [P] Implementar `MockSender` em `backend/internal/messaging/mock.go`: logar via `log/slog` sem envio real; retornar nil
- [x] T018 Inicializar roteador chi com middleware stack em `backend/cmd/api/main.go`: RequestID, RealIP, Logger, Recoverer, Timeout(30s); wiring de config, pool, e messaging.Sender (mock ou real via config)

**Checkpoint**: Infraestrutura pronta — user stories podem começar em paralelo.

---

## Phase 3: User Story 1 — Registro e Criação de Empresa (Priority: P1) 🎯 MVP

**Goal**: Admin se cadastra com email+senha, empresa é criada automaticamente, acessa o painel imediatamente.

**Independent Test**: `POST /api/v1/auth/register` com dados válidos retorna 201 com JWT; banco contém 1 company, 1 user (role=admin), 1 consent. Frontend: formulário de cadastro redireciona para `/dashboard`.

### Tests para User Story 1 (TDD — escrever ANTES da implementação) ⚠️

> **Escrever estes testes PRIMEIRO e confirmar que FALHAM antes de implementar**

- [x] T019 [P] [US1] Escrever testes unitários para `AuthService.Register` em `backend/internal/service/auth_service_test.go`: cenários de sucesso, email duplicado, telefone duplicado, senha fraca, CNPJ inválido, terms_accepted=false, criação atômica (rollback se consent falhar)
- [x] T020 [P] [US1] Escrever testes unitários para `AuthService.Login` em `backend/internal/service/auth_service_test.go`: credenciais válidas retornam token, email inexistente retorna ErrInvalidCredentials, senha errada retorna ErrInvalidCredentials, usuário inativo retorna erro
- [x] T021 [P] [US1] Escrever teste de integração para `POST /auth/register` em `backend/tests/integration/auth_test.go`: happy path, campos obrigatórios ausentes, email duplicado, JWT retornado é válido
- [x] T022 [US1] Escrever teste de isolamento de tenant em `backend/tests/tenant_isolation_test.go`: registrar duas empresas, confirmar que users de uma não aparecem na query filtrada por company_id da outra

### Implementação para User Story 1

- [x] T023 [P] [US1] Implementar `CompanyRepository` em `backend/internal/repository/company_repo.go`: métodos `Create(ctx, company)` e `FindByCNPJ(ctx, cnpj)` com pgx/v5; toda query usa company_id explicitamente
- [x] T024 [P] [US1] Implementar `UserRepository` (parte 1) em `backend/internal/repository/user_repo.go`: métodos `Create(ctx, user)`, `FindByEmail(ctx, email)`, `FindByWhatsApp(ctx, phone)`
- [x] T025 [P] [US1] Implementar `ConsentRepository` em `backend/internal/repository/consent_repo.go`: método `Create(ctx, consent)` — insert simples; nunca atualiza registros existentes
- [x] T026 [US1] Implementar `AuthService` em `backend/internal/service/auth_service.go`: `Register(ctx, req)` — validar senha (≥8 chars, ≥1 letra e ≥1 número), hash bcrypt custo 12, criar company+user+consent em transação única; `Login(ctx, req)` — comparar hash, gerar JWT 8h com user_id+company_id+role; depende de T023, T024, T025
- [x] T027 [US1] Implementar `AuthHandler` em `backend/internal/handler/auth_handler.go`: `POST /auth/register` (201 com token+user+company), `POST /auth/login` (200 com token), `POST /auth/logout` (204); usar helper de resposta de erro com campos de validação conforme contracts/auth.md; depende de T026
- [x] T028 [US1] Registrar rotas de auth em `backend/cmd/api/main.go`: `r.Post("/api/v1/auth/register", ...)`, `r.Post("/api/v1/auth/login", ...)`, `r.Post("/api/v1/auth/logout", ...)`; depende de T027
- [x] T029 [P] [US1] Criar componente `RegisterForm` em `frontend/src/components/auth/RegisterForm.tsx`: campos nome, email, senha, nome da empresa, CNPJ (opcional), WhatsApp; checkbox LGPD obrigatório; botão desabilitado até checkbox marcado; exibir erros por campo conforme contract
- [x] T030 [P] [US1] Implementar cliente de API de auth em `frontend/src/services/auth.ts`: funções `register(data)` e `login(data)` chamando `/api/v1/auth/*`; armazenar JWT no cookie httpOnly via Next.js server action
- [x] T031 [US1] Criar página de cadastro em `frontend/src/app/(auth)/register/page.tsx`: renderizar `RegisterForm`; on success redirecionar para `/dashboard`; depende de T029, T030
- [x] T032 [US1] Criar página de login em `frontend/src/app/(auth)/login/page.tsx`: form email+senha; on success redirecionar para `/dashboard`; depende de T030
- [x] T033 [US1] Criar layout do dashboard em `frontend/src/app/(dashboard)/layout.tsx`: verificar JWT no cookie (redirecionar para /login se ausente); exibir nome da empresa no header; depende de T030

**Checkpoint**: Neste ponto, User Story 1 é completamente funcional e testável de forma independente. Validar com quickstart.md Cenário 1.

---

## Phase 4: User Story 2 — Convite e Gestão de Usuários (Priority: P2)

**Goal**: Admin adiciona colaboradores via nome+WhatsApp, recebem boas-vindas, e pode listar/desativar/reativar/remover.

**Independent Test**: `POST /api/v1/users` com dados válidos cria colaborador e retorna `whatsapp_sent: true` (mock); listagem `GET /api/v1/users` retorna apenas usuários da empresa do token. Frontend: página `/dashboard/users` exibe lista e formulário de adição.

### Tests para User Story 2 (TDD — escrever ANTES da implementação) ⚠️

> **Escrever estes testes PRIMEIRO e confirmar que FALHAM antes de implementar**

- [x] T034 [P] [US2] Escrever testes unitários para `UserService` em `backend/internal/service/user_service_test.go`: InviteUser sucesso, InviteUser com WhatsApp duplicado, InviteUser com falha no WhatsApp (usuário criado + flag whatsapp_failed=true), Deactivate sucesso, proteção de último admin (Deactivate e Remove), Reactivate, Remove
- [x] T035 [P] [US2] Escrever teste de integração para endpoints de usuários em `backend/tests/integration/user_test.go`: GET /users retorna só própria empresa, POST /users cria colaborador, PATCH desativa, DELETE remove
- [x] T036 [US2] Expandir teste de isolamento em `backend/tests/tenant_isolation_test.go`: confirmar que GET /users com token da empresa A não retorna usuários da empresa B

### Implementação para User Story 2

- [x] T037 [US2] Expandir `UserRepository` em `backend/internal/repository/user_repo.go`: adicionar `ListByCompany(ctx, companyID, statusFilter)`, `FindByID(ctx, id, companyID)`, `UpdateStatus(ctx, id, companyID, status)`, `Delete(ctx, id, companyID)`, `CountAdminsByCompany(ctx, companyID)` — toda query filtra por company_id; depende de T024
- [x] T038 [US2] Implementar `UserService` em `backend/internal/service/user_service.go`: `InviteUser` (validar phone único global, criar user, chamar messaging.Sender, retornar warning se sender falhar — não fazer rollback), `Deactivate` e `Remove` (verificar CountAdminsByCompany ≥2 antes de prosseguir), `Reactivate`; injetar `messaging.Sender` via construtor; depende de T037
- [x] T039 [US2] Implementar `UserHandler` em `backend/internal/handler/user_handler.go`: `GET /users` (com filtro opcional por status), `POST /users` (201 com user+whatsapp_sent+warning opcional), `PATCH /users/:id` (200 com user atualizado), `DELETE /users/:id` (204); 404 para user de outro tenant — nunca 403; conforme contracts/users.md; depende de T038
- [x] T040 [US2] Registrar rotas de usuários no grupo autenticado em `backend/cmd/api/main.go`: grupo com middleware JWTAuth e TenantScope aplicados, sub-rota `/api/v1/users`; depende de T039
- [x] T041 [P] [US2] Criar componente `UserList` em `frontend/src/components/users/UserList.tsx`: tabela com nome, telefone, status (badge colorido ativo/inativo); suporte a filtro por status
- [x] T042 [P] [US2] Criar componente `AddUserForm` em `frontend/src/components/users/AddUserForm.tsx`: campos nome e WhatsApp; exibir aviso inline se `whatsapp_sent: false` na resposta (conforme FR-009)
- [x] T043 [P] [US2] Criar componente `UserActions` em `frontend/src/components/users/UserActions.tsx`: botões desativar/reativar/remover com diálogo de confirmação; exibir mensagem de erro quando sistema rejeitar última proteção de admin
- [x] T044 [US2] Implementar cliente de API de usuários em `frontend/src/services/users.ts`: funções `listUsers(statusFilter?)`, `inviteUser(data)`, `updateUserStatus(id, status)`, `removeUser(id)` chamando `/api/v1/users/*` com JWT do cookie
- [x] T045 [US2] Criar página de usuários em `frontend/src/app/(dashboard)/users/page.tsx`: renderizar UserList + AddUserForm + UserActions; gerenciar estado de lista; depende de T041, T042, T043, T044

**Checkpoint**: Neste ponto, User Stories 1 e 2 são funcionais e testáveis independentemente. Validar com quickstart.md Cenários 2, 3, 4 e 5.

---

## Phase 5: Polish & Cross-Cutting Concerns

**Purpose**: Melhorias que afetam ambas as user stories.

- [x] T046 [P] Adicionar helper de resposta de erro padronizado em `backend/internal/handler/response.go`: funções `RespondJSON(w, status, data)`, `RespondError(w, status, code, fields)` usadas por todos os handlers
- [x] T047 [P] Adicionar middleware CORS em `backend/cmd/api/main.go`: permitir origem `http://localhost:3000` em dev, configurável via env
- [x] T048 Adicionar logging estruturado (`log/slog`) em `backend/internal/service/auth_service.go` e `backend/internal/service/user_service.go`: logar operações críticas (register, login, invite, deactivate, remove) com user_id e company_id; nunca logar senha, hash, ou dados pessoais completos
- [x] T049 Executar todos os cenários do `specs/001-company-onboarding/quickstart.md` end-to-end e documentar resultados; corrigir qualquer divergência encontrada

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: Sem dependências — iniciar imediatamente
- **Foundational (Phase 2)**: Depende da conclusão do Setup — BLOQUEIA todas as user stories
- **US1 (Phase 3)**: Depende da conclusão da Phase 2 — sem dependência de US2
- **US2 (Phase 4)**: Depende da conclusão da Phase 2 e de T024 (UserRepository parte 1) — sem dependência de US1
- **Polish (Phase 5)**: Depende da conclusão das user stories desejadas

### User Story Dependencies

- **US1 (P1)**: Pode iniciar após Phase 2 — independente de US2
- **US2 (P2)**: Pode iniciar após Phase 2 + T024 — independente de US1 (exceto pelo UserRepository compartilhado)

### Within Each User Story

- Tests DEVEM ser escritos e FALHAR antes da implementação (TDD)
- Repositories antes de Services
- Services antes de Handlers
- Handlers antes de rotas em main.go
- Componentes frontend antes de páginas

---

## Parallel Opportunities

### Phase 2 — Foundational (executar em paralelo)

```
# Migrations (3 arquivos independentes):
T006: backend/migrations/001_create_companies.sql
T007: backend/migrations/002_create_users.sql
T008: backend/migrations/003_create_consents.sql

# Domain types (3 arquivos independentes):
T010: backend/internal/domain/company.go
T011: backend/internal/domain/user.go
T012: backend/internal/domain/consent.go

# Messaging interface + mock:
T016: backend/internal/messaging/interface.go
T017: backend/internal/messaging/mock.go
```

### Phase 3 — US1 (executar em paralelo)

```
# Tests (escrever todos juntos, falhar juntos):
T019: backend/internal/service/auth_service_test.go (Register)
T020: backend/internal/service/auth_service_test.go (Login)
T021: backend/tests/integration/auth_test.go

# Repositories (todos independentes entre si):
T023: backend/internal/repository/company_repo.go
T024: backend/internal/repository/user_repo.go
T025: backend/internal/repository/consent_repo.go

# Frontend (independente do backend):
T029: frontend/src/components/auth/RegisterForm.tsx
T030: frontend/src/services/auth.ts
```

### Phase 4 — US2 (executar em paralelo)

```
# Tests:
T034: backend/internal/service/user_service_test.go
T035: backend/tests/integration/user_test.go

# Frontend components (todos independentes):
T041: frontend/src/components/users/UserList.tsx
T042: frontend/src/components/users/AddUserForm.tsx
T043: frontend/src/components/users/UserActions.tsx
T044: frontend/src/services/users.ts
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Completar Phase 1: Setup
2. Completar Phase 2: Foundational (CRÍTICO — bloqueia tudo)
3. Completar Phase 3: US1
4. **PARAR E VALIDAR**: Testar US1 com quickstart.md Cenário 1
5. Deploy/demo se pronto

### Incremental Delivery

1. Setup + Foundational → Base pronta
2. US1 → Validar com quickstart.md Cenários 1 e 4 → Demo (MVP!)
3. US2 → Validar com quickstart.md Cenários 2, 3, 4 e 5 → Demo
4. Polish → Logging, CORS, quickstart completo

### Parallel Team Strategy

Com dois desenvolvedores após Phase 2:
- Dev A: US1 (auth — backend + frontend de cadastro/login)
- Dev B: US2 (users — backend + frontend de gestão) — pode iniciar após T024

---

## Notes

- `[P]` = arquivos diferentes, sem dependências pendentes entre si
- `[US1]`/`[US2]` mapeiam para as user stories da spec.md
- TDD obrigatório: testes escritos antes, confirmados falhando, então implementar
- Cada checkpoint valida a user story de forma independente antes de avançar
- Toda query de repository que acessa dados de tenant DEVE filtrar por `company_id` — sem exceção
- Nunca logar dados pessoais (email, senha, WhatsApp) — apenas IDs internos
- Falha no WhatsApp mock não deve bloquear criação de usuário (FR-009)
