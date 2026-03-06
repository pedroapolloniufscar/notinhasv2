# API Contract: Gestão de Usuários

**Feature**: `001-company-onboarding`
**Base URL**: `/api/v1`
**Autenticação**: Todos os endpoints requerem `Authorization: Bearer <jwt_token>` (role: admin)
**Tenant Scope**: `company_id` é extraído do JWT — nunca de parâmetro de URL ou body

---

## GET /users

Lista todos os usuários da empresa do admin autenticado.

### Headers
```
Authorization: Bearer <token>
```

### Query Parameters (opcionais)

| Parâmetro | Tipo | Descrição |
|-----------|------|-----------|
| `status` | string | Filtrar por status: `active`, `inactive`. Sem filtro = todos. |

### Response

**200 OK**
```json
{
  "users": [
    {
      "id": "uuid",
      "name": "string",
      "whatsapp_phone": "string",   // formato E.164, ex: "+5511999999999"
      "role": "admin | collaborator",
      "status": "active | inactive",
      "created_at": "2026-03-02T10:00:00Z"
    }
  ],
  "total": 3
}
```

**Notas**:
- Retorna apenas usuários da empresa do admin autenticado (tenant isolation).
- Admin também aparece na listagem.
- Ordenação: `created_at DESC` por padrão.

---

## POST /users

Adiciona um novo colaborador à empresa do admin autenticado. Dispara mensagem de boas-vindas
via WhatsApp (mock na Fase 1).

### Request Body

```json
{
  "name": "string",           // Obrigatório. 1–200 chars.
  "whatsapp_phone": "string"  // Obrigatório. Formato E.164 (+5511999999999). Único globalmente.
}
```

### Responses

**201 Created** — Colaborador criado com sucesso e mensagem de boas-vindas enviada.
```json
{
  "user": {
    "id": "uuid",
    "name": "string",
    "whatsapp_phone": "string",
    "role": "collaborator",
    "status": "active",
    "created_at": "2026-03-02T10:00:00Z"
  },
  "whatsapp_sent": true
}
```

**201 Created + Aviso** — Colaborador criado com sucesso, mas mensagem de boas-vindas falhou.
```json
{
  "user": {
    "id": "uuid",
    "name": "string",
    "whatsapp_phone": "string",
    "role": "collaborator",
    "status": "active",
    "created_at": "2026-03-02T10:00:00Z"
  },
  "whatsapp_sent": false,
  "whatsapp_warning": "Usuário criado com sucesso, mas a mensagem de boas-vindas não foi enviada."
}
```

**400 Bad Request** — Validação falhou.
```json
{
  "error": "validation_error",
  "fields": {
    "name": "required",
    "whatsapp_phone": "invalid_format",   // formato E.164 inválido
    "whatsapp_phone": "already_in_use"    // número já existe em qualquer empresa
  }
}
```

**403 Forbidden** — Usuário autenticado não é admin.
```json
{ "error": "forbidden" }
```

---

## PATCH /users/:id

Atualiza o status de um usuário (ativar ou desativar). Apenas admins podem executar.

### Path Parameters

| Parâmetro | Tipo | Descrição |
|-----------|------|-----------|
| `id` | UUID | ID do usuário a ser alterado |

### Request Body

```json
{
  "status": "active | inactive"  // Obrigatório.
}
```

### Responses

**200 OK**
```json
{
  "user": {
    "id": "uuid",
    "name": "string",
    "whatsapp_phone": "string",
    "role": "admin | collaborator",
    "status": "active | inactive",
    "created_at": "2026-03-02T10:00:00Z"
  }
}
```

**400 Bad Request** — Status inválido.
```json
{
  "error": "validation_error",
  "fields": { "status": "invalid_value" }
}
```

**403 Forbidden** — Tentativa de desativar o único admin ativo da empresa.
```json
{
  "error": "last_admin_protection",
  "message": "Não é possível desativar o único administrador ativo da empresa."
}
```

**404 Not Found** — Usuário não pertence à empresa do admin autenticado.
```json
{ "error": "not_found" }
```

---

## DELETE /users/:id

Remove permanentemente um colaborador da empresa. Registros de notas fiscais associados são
preservados para auditoria. Apenas admins podem executar.

### Path Parameters

| Parâmetro | Tipo | Descrição |
|-----------|------|-----------|
| `id` | UUID | ID do usuário a ser removido |

### Responses

**204 No Content** — Usuário removido com sucesso.

**403 Forbidden** — Tentativa de remover o único admin ativo da empresa.
```json
{
  "error": "last_admin_protection",
  "message": "Não é possível remover o único administrador ativo da empresa."
}
```

**404 Not Found** — Usuário não pertence à empresa do admin autenticado.
```json
{ "error": "not_found" }
```

---

## Notas Gerais de Segurança

- `404 Not Found` é retornado quando o usuário não pertence à empresa do token — mesmo que o ID
  exista em outro tenant. Nunca revelar existência de dados de outros tenants.
- Todas as operações são auditáveis via logs estruturados com `user_id`, `company_id`, e `action`.
- Colaboradores (role=collaborator) não têm acesso a estes endpoints — retornam 403.
