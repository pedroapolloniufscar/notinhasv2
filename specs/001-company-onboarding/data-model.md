# Data Model: Cadastro da Empresa e Convite de Usuários

**Feature**: `001-company-onboarding`
**Created**: 2026-03-02

## Entities

### Company (Tenant)

Unidade de isolamento de todos os dados do sistema. Criada automaticamente no cadastro do admin.

```
companies
├── id             UUID, PK, default gen_random_uuid()
├── name           TEXT, NOT NULL
├── cnpj           TEXT, NULL, UNIQUE (when not null)
├── currency       TEXT, NOT NULL, default 'BRL'
├── created_at     TIMESTAMPTZ, NOT NULL, default now()
└── updated_at     TIMESTAMPTZ, NOT NULL, default now()
```

**Validações**:
- `name`: obrigatório, 1–200 caracteres
- `cnpj`: opcional; quando presente, deve seguir formato brasileiro (14 dígitos, com dígitos verificadores válidos); UNIQUE ignora NULLs no PostgreSQL — comportamento correto
- `currency`: código ISO 4217; default BRL

**Estado**: sem estado explícito no MVP. Futuramente: active / suspended / cancelled.

---

### User

Representa tanto o admin (criador da empresa) quanto colaboradores convidados. Um usuário pertence
a exatamente uma empresa.

```
users
├── id                UUID, PK, default gen_random_uuid()
├── company_id        UUID, NOT NULL, FK → companies(id) ON DELETE RESTRICT
├── name              TEXT, NOT NULL
├── email             TEXT, NULL, UNIQUE (when not null)
├── password_hash     TEXT, NULL  -- apenas admin tem senha no MVP
├── whatsapp_phone    TEXT, NOT NULL, UNIQUE (globally)
├── role              TEXT, NOT NULL  -- 'admin' | 'collaborator'
├── status            TEXT, NOT NULL, default 'active'  -- 'active' | 'inactive'
├── created_at        TIMESTAMPTZ, NOT NULL, default now()
└── updated_at        TIMESTAMPTZ, NOT NULL, default now()
```

**Validações**:
- `name`: obrigatório, 1–200 caracteres
- `email`: obrigatório para role=admin; NULL para collaborators; UNIQUE global quando presente
- `password_hash`: obrigatório para role=admin; bcrypt, custo mínimo 12
- `whatsapp_phone`: obrigatório para todos; formato E.164 (ex: +5511999999999); UNIQUE global
- `role`: apenas 'admin' | 'collaborator'
- `status`: apenas 'active' | 'inactive'

**Regra de negócio**: toda empresa deve ter ao menos um usuário com role='admin' e status='active'.
Esta regra é verificada na camada de serviço antes de qualquer operação de desativação ou remoção.

**Estado do usuário**:
```
active ──desativar──→ inactive
inactive ──reativar──→ active
active | inactive ──remover──→ (registro excluído; notas fiscais mantidas)
```

**Nota de migração futura**: o campo `whatsapp_phone` será eventualmente acompanhado ou
substituído por `whatsapp_business_scope_id` quando a integração com WhatsApp Cloud API for
ativada (Fase 2). O design deve usar uma interface de identificação abstrata para facilitar essa
transição sem reescrever a lógica de negócio.

---

### Consent (LGPD)

Registro auditável do aceite dos Termos de Uso e Política de Privacidade. Imutável após criação.
Exigido pela LGPD Art. 8 para demonstrar consentimento específico (§2 e §4).

```
consents
├── id              UUID, PK, default gen_random_uuid()
├── user_id         UUID, NOT NULL, FK → users(id) ON DELETE RESTRICT
├── company_id      UUID, NOT NULL, FK → companies(id) ON DELETE RESTRICT
├── terms_version   TEXT, NOT NULL         -- ex: 'v1.0' — slug do documento publicado
├── policy_version  TEXT, NOT NULL         -- versão da Política de Privacidade (independente dos Termos)
├── consented_at    TIMESTAMPTZ, NOT NULL  -- definido server-side; nunca confiado do cliente
├── ip_address      INET, NOT NULL         -- IPv4 ou IPv6 do request de cadastro
├── user_agent      TEXT, NOT NULL         -- header User-Agent do request
└── action          TEXT, NOT NULL, default 'accept'  -- 'accept' | 'withdraw'
```

**Constraint**: `CHECK (action IN ('accept', 'withdraw'))`

**Validações**:
- `terms_version` e `policy_version`: obrigatórios; versionados pela aplicação; devem corresponder
  a documentos publicados e recuperáveis
- `consented_at`: imutável; definido server-side no momento do cadastro (`time.Now().UTC()`)
- `ip_address`: obrigatório; capturado de `X-Real-IP` ou `RemoteAddr`
- `user_agent`: obrigatório; capturado do header HTTP
- `action`: apenas 'accept' (cadastro) ou 'withdraw' (revogação futura, LGPD Art. 18, VI)

**Regra**: append-only — nunca atualizado. Revogação de consentimento é um novo registro com
`action = 'withdraw'`, nunca uma deleção ou UPDATE da linha original.

**Inserção atômica**: consent é inserido na mesma transação que cria o usuário. Rollback do
usuário = nenhum registro de consent órfão.

---

## Indexes

```sql
-- Isolamento de tenant: queries de usuários sempre filtram por company_id
CREATE INDEX idx_users_company_id ON users(company_id, created_at DESC);

-- Lookup por email (login do admin) — único globalmente entre emails não-nulos
CREATE UNIQUE INDEX idx_users_email ON users(email) WHERE email IS NOT NULL;

-- Lookup por telefone WhatsApp — único globalmente
CREATE UNIQUE INDEX idx_users_whatsapp_phone ON users(whatsapp_phone);

-- CNPJ único entre empresas que o informaram
CREATE UNIQUE INDEX idx_companies_cnpj ON companies(cnpj) WHERE cnpj IS NOT NULL;

-- Audit trail de consents por usuário
CREATE INDEX idx_consents_user_id ON consents(user_id, consented_at DESC);
```

---

## Relationships

```
companies 1 ──── N users       (company_id FK, ON DELETE RESTRICT)
users     1 ──── N consents    (user_id FK, ON DELETE RESTRICT)
companies 1 ──── N consents    (company_id FK, ON DELETE RESTRICT)
```

**ON DELETE RESTRICT** em todos os FKs: não é possível deletar uma empresa ou usuário enquanto
houver registros dependentes. Remoção de usuário é lógica (exclusão do registro `users`), não
física de cascade — as notas fiscais (feature futura) referenciarão `user_id` e serão preservadas.

---

## Tenant Isolation Rule

Toda query que acessa `users`, `consents`, ou qualquer tabela futura DEVE incluir `company_id`
como filtro explícito. O middleware de tenant no backend injeta `company_id` no contexto de cada
request autenticado. Repositories recebem `company_id` como parâmetro obrigatório — nunca o
inferem de outra forma.

---

## Migration Order

```
001_create_companies.sql   -- sem dependências
002_create_users.sql       -- depende de companies
003_create_consents.sql    -- depende de users e companies
```
