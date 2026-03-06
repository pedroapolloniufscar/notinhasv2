# Quickstart: Cadastro da Empresa e Convite de Usuários

**Feature**: `001-company-onboarding`
**Objetivo**: Validar end-to-end que a feature está funcionando corretamente.

---

## Pré-requisitos

- Backend Go rodando em `http://localhost:8080`
- Frontend Next.js rodando em `http://localhost:3000`
- PostgreSQL acessível com migrations aplicadas
- Variável `WHATSAPP_USE_MOCK=true` configurada (Fase 1)

---

## Cenário 1: Registro de Nova Empresa (Happy Path)

### Passo 1 — Acessar tela de cadastro

Abrir `http://localhost:3000/register`. A tela deve exibir:
- Campos: Nome, Email, Senha, Nome da Empresa, CNPJ (opcional), Telefone WhatsApp
- Checkbox: "Aceito os Termos de Uso e Política de Privacidade"
- Botão "Criar conta" desabilitado até checkbox ser marcado

### Passo 2 — Preencher e submeter

```
Nome:            Pedro Apolloni
Email:           pedro@notinhas.com.br
Senha:           senha123
Nome da Empresa: Notinhas Ltda
CNPJ:            (deixar em branco)
WhatsApp:        +5511999990001
Aceite LGPD:     ✓ marcado
```

**Verificar**:
- [ ] Redirecionado para o painel (`/dashboard`) já autenticado
- [ ] Painel exibe "Notinhas Ltda" no cabeçalho
- [ ] Moeda exibida como BRL

### Passo 3 — Verificar no banco

```sql
-- Empresa criada
SELECT id, name, currency FROM companies WHERE name = 'Notinhas Ltda';

-- Usuário admin criado e vinculado
SELECT id, name, email, role, status, company_id
FROM users WHERE email = 'pedro@notinhas.com.br';

-- Consent registrado
SELECT terms_version, policy_version, consented_at, ip_address, action
FROM consents WHERE user_id = '<id do usuário acima>';
```

**Esperado**: 1 company, 1 user (role=admin, status=active), 1 consent (action=accept).

---

## Cenário 2: Adicionar Colaborador

### Passo 1 — Navegar para gestão de usuários

Acessar `/dashboard/users`. A listagem deve exibir apenas o próprio admin.

### Passo 2 — Adicionar colaborador

Clicar em "Adicionar usuário" e preencher:
```
Nome:      Ana Lima
WhatsApp:  +5511988880001
```

**Verificar**:
- [ ] Colaborador aparece na listagem com status "Ativo"
- [ ] No terminal do backend, log do mock: `whatsapp mock: send_welcome to=+5511988880001 company=Notinhas Ltda`

### Passo 3 — Verificar isolamento de tenant

Criar uma segunda empresa em uma aba anônima:
```
Nome:     Carlos Teste
Email:    carlos@outra.com
Senha:    senha456
Empresa:  Outra Empresa
WhatsApp: +5511977770001
```

Acessar `/dashboard/users` da segunda empresa. **Esperado**: apenas Carlos aparece — Ana não
está visível. Nenhum dado da primeira empresa é acessível.

---

## Cenário 3: Desativar e Reativar Usuário

1. Com o admin da Notinhas Ltda, desativar Ana Lima.
   - [ ] Status muda para "Inativo" na listagem.
2. Tentar desativar o próprio admin (Pedro).
   - [ ] Sistema exibe mensagem: "Não é possível desativar o único administrador ativo da empresa."
3. Reativar Ana Lima.
   - [ ] Status volta para "Ativo".

---

## Cenário 4: Validações de Erro

| Ação | Input | Resultado esperado |
|------|-------|--------------------|
| Cadastro com email já usado | `pedro@notinhas.com.br` | Erro: "Email já em uso" |
| Senha fraca | `abc` | Erro: política de senha (mín 8 chars, letra+número) |
| CNPJ inválido | `12345` | Erro: formato de CNPJ inválido |
| WhatsApp inválido | `99999` | Erro: formato de telefone inválido |
| WhatsApp já cadastrado | `+5511999990001` | Erro: "Número já cadastrado no sistema" |
| Sem aceite LGPD | checkbox desmarcado | Botão desabilitado / erro de validação |

---

## Cenário 5: Falha no WhatsApp (Simulação)

1. Temporariamente alterar `MockSender.SendWelcome` para retornar erro.
2. Adicionar novo colaborador.
   - [ ] Colaborador é criado na listagem com status "Ativo".
   - [ ] Tela exibe aviso inline: "Usuário criado com sucesso, mas a mensagem de boas-vindas não foi enviada."
3. Verificar no banco: usuário existe, sem mensagem enviada.

---

## Checklist de Validação Final

- [ ] SC-001: Cadastro completo em <3 minutos do zero
- [ ] SC-002: Log do mock mostra mensagem de boas-vindas em <1 minuto após adicionar colaborador
- [ ] SC-003: Isolamento de tenant — dados de empresas diferentes nunca se cruzam
- [ ] SC-004: Todas as ações de gestão de usuários executadas sem documentação adicional
- [ ] SC-005: 100% das validações de entrada rejeitadas com mensagens claras
