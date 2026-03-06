# API Contract: Autenticação

**Feature**: `001-company-onboarding`
**Base URL**: `/api/v1`
**Content-Type**: `application/json`

---

## POST /auth/register

Registra um novo admin e cria sua empresa (tenant) automaticamente. Não requer autenticação.

### Request Body

```json
{
  "name": "string",           // Nome do admin. Obrigatório. 1–200 chars.
  "email": "string",          // Email único. Obrigatório. Formato válido.
  "password": "string",       // Mín 8 chars, ≥1 letra e ≥1 número. Obrigatório.
  "company_name": "string",   // Nome da empresa. Obrigatório. 1–200 chars.
  "company_cnpj": "string",   // CNPJ da empresa. Opcional. Formato: XX.XXX.XXX/XXXX-XX ou 14 dígitos.
  "whatsapp_phone": "string", // Telefone WhatsApp do admin. Obrigatório. Formato E.164 (+5511999999999).
  "terms_accepted": true      // Aceite LGPD. Obrigatório. Deve ser true.
}
```

### Responses

**201 Created** — Cadastro realizado com sucesso.
```json
{
  "token": "string",          // JWT de acesso. Expira em 24h.
  "user": {
    "id": "uuid",
    "name": "string",
    "email": "string",
    "role": "admin",
    "company": {
      "id": "uuid",
      "name": "string",
      "cnpj": "string | null",
      "currency": "BRL"
    }
  }
}
```

**400 Bad Request** — Validação falhou.
```json
{
  "error": "validation_error",
  "fields": {
    "email": "already_in_use",          // email já cadastrado
    "password": "too_weak",             // não atende política de senha
    "company_cnpj": "invalid_format",   // CNPJ com formato inválido
    "whatsapp_phone": "invalid_format", // telefone inválido
    "whatsapp_phone": "already_in_use", // número já cadastrado no sistema
    "terms_accepted": "required"        // campo false ou ausente
  }
}
```

**500 Internal Server Error**
```json
{ "error": "internal_error" }
```

### Notas
- Criação de empresa e usuário é atômica (transação). Falha parcial não gera registros inconsistentes.
- Registro de consent é criado no mesmo momento com `accepted_at = now()` e `terms_version` corrente.
- Token JWT contém: `user_id`, `company_id`, `role`, `exp`.

---

## POST /auth/login

Autentica um admin existente e retorna token JWT.

### Request Body

```json
{
  "email": "string",    // Obrigatório.
  "password": "string"  // Obrigatório.
}
```

### Responses

**200 OK**
```json
{
  "token": "string",
  "user": {
    "id": "uuid",
    "name": "string",
    "email": "string",
    "role": "admin",
    "company": {
      "id": "uuid",
      "name": "string",
      "cnpj": "string | null",
      "currency": "BRL"
    }
  }
}
```

**401 Unauthorized** — Credenciais inválidas. Mesma mensagem para email não encontrado e senha errada (evita enumeração de usuários).
```json
{ "error": "invalid_credentials" }
```

**403 Forbidden** — Usuário inativo.
```json
{ "error": "account_inactive" }
```

---

## POST /auth/logout

Invalida o token atual. Requer autenticação.

### Headers
```
Authorization: Bearer <token>
```

### Responses

**204 No Content** — Logout realizado.

**401 Unauthorized** — Token inválido ou ausente.
```json
{ "error": "unauthorized" }
```

### Notas MVP
- No MVP, logout é client-side (descartar token). Sem blocklist de tokens no servidor.
- Futuramente: implementar token revocation list (Redis) se necessário.

---

## Autenticação nos Endpoints Protegidos

Todos os endpoints protegidos requerem:

```
Authorization: Bearer <jwt_token>
```

O middleware de autenticação:
1. Valida assinatura e expiração do JWT.
2. Injeta `user_id` e `company_id` no contexto do request.
3. Todo repository recebe `company_id` do contexto — nunca de parâmetro de URL diretamente.

Resposta para token inválido/ausente em qualquer endpoint protegido:
```json
{ "error": "unauthorized" }
```
