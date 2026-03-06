# Feature Specification: Cadastro da Empresa e Convite de Usuários

**Feature Branch**: `001-company-onboarding`
**Created**: 2026-03-02
**Status**: Draft

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Registro e Criação de Empresa (Priority: P1)

Um novo cliente descobre o Notinhas e decide experimentar. Ele acessa a plataforma, preenche seus
dados e o nome da empresa e, ao concluir o cadastro, já entra direto no painel da sua empresa —
sem etapas extras. Ele é automaticamente o Admin do workspace criado.

**Why this priority**: É o ponto de entrada de todo o produto. Sem isso, nenhuma outra feature
funciona. É a validação fundamental do modelo PLG (Product-Led Growth): empresa cria conta e
começa a usar imediatamente, sem intervenção.

**Independent Test**: Pode ser testado completamente cadastrando uma nova conta com email e senha,
verificando que empresa e usuário admin são criados e vinculados, e que o usuário acessa o painel
já autenticado.

**Acceptance Scenarios**:

1. **Given** um visitante na tela de cadastro, **When** ele preenche nome, email, senha e nome da
   empresa e confirma, **Then** o sistema cria a empresa, cria o usuário admin vinculado a ela,
   e redireciona para o painel já autenticado — com moeda padrão BRL definida automaticamente.
2. **Given** um visitante tenta cadastrar com email já existente, **When** ele submete o
   formulário, **Then** o sistema exibe mensagem clara informando que o email já está em uso, sem
   criar registros duplicados.
3. **Given** um visitante preenche o campo CNPJ (opcional), **When** o valor informado tem formato
   inválido, **Then** o sistema rejeita o formulário com mensagem de validação antes do envio.
4. **Given** o cadastro é concluído, **When** o admin acessa o painel, **Then** os dados da
   empresa (nome, moeda BRL) são exibidos corretamente, e o CNPJ aparece apenas se tiver sido
   informado.
5. **Given** um visitante não marcou o checkbox de aceite dos Termos de Uso e Política de
   Privacidade, **When** ele tenta submeter o formulário de cadastro, **Then** o sistema bloqueia
   o envio com mensagem indicando que o aceite é obrigatório.

---

### User Story 2 — Convite e Gestão de Usuários (Priority: P2)

O admin quer adicionar os colaboradores que enviarão notas fiscais. Ele acessa a área de gestão de
usuários, informa nome e número de WhatsApp do colaborador e confirma. O colaborador recebe
automaticamente uma mensagem de boas-vindas no WhatsApp explicando como usar o Notinhas. O admin
também pode visualizar a lista de usuários e desativar ou remover quem não deve mais ter acesso.

**Why this priority**: Sem usuários convidados, o fluxo de envio de notas não existe. É o segundo
passo natural após o registro da empresa — o admin precisa montar sua equipe antes de operar.

**Independent Test**: Pode ser testado adicionando um usuário via painel, verificando que ele
aparece na listagem com status ativo, e que a mensagem de boas-vindas foi disparada (verificável
via mock do WhatsApp no MVP).

**Acceptance Scenarios**:

1. **Given** o admin está na área de gestão de usuários, **When** ele informa nome e número de
   WhatsApp de um colaborador e confirma, **Then** o usuário é criado vinculado à empresa do admin
   com status ativo, e a mensagem de boas-vindas é disparada via WhatsApp.
2. **Given** o admin informa um número de telefone com formato inválido, **When** ele submete o
   formulário, **Then** o sistema rejeita com mensagem de validação sem criar o usuário.
3. **Given** o admin está na listagem de usuários, **When** ele visualiza a tela, **Then** vê
   nome, telefone e status (ativo/inativo) de cada usuário — somente da sua empresa.
4. **Given** o admin seleciona um usuário ativo, **When** ele opta por desativar, **Then** o
   usuário é desativado e impedido de interagir com o sistema (ex: enviar notas).
5. **Given** o admin seleciona um usuário inativo, **When** ele opta por reativar, **Then** o
   usuário volta ao status ativo e pode interagir normalmente.
6. **Given** o admin seleciona um usuário, **When** ele opta por remover permanentemente,
   **Then** o usuário é removido da listagem; seus registros de notas fiscais são mantidos para
   auditoria, mas o acesso é revogado definitivamente.
7. **Given** o admin tenta desativar ou remover a si mesmo sendo o único admin ativo, **When** ele
   confirma a ação, **Then** o sistema rejeita com mensagem explicativa — a empresa deve ter sempre
   ao menos um admin ativo.
8. **Given** o admin adiciona um colaborador mas o serviço de WhatsApp está indisponível, **When**
   o cadastro é confirmado, **Then** o colaborador é criado com sucesso e a tela exibe um aviso
   inline informando que a mensagem de boas-vindas não foi enviada.

---

### Edge Cases

- O que acontece se dois usuários tentarem se cadastrar com o mesmo email simultaneamente?
- Se o número de WhatsApp já estiver cadastrado em qualquer empresa, o sistema rejeita o cadastro
  com mensagem clara — número é globalmente único no sistema.
- O que ocorre se a mensagem de boas-vindas falhar no envio (WhatsApp indisponível)?
- As notas fiscais de um usuário removido são preservadas para auditoria ou excluídas?
- O que acontece se o admin tentar adicionar um usuário com número já existente na mesma empresa?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE permitir cadastro de novo usuário com nome, email, senha e nome da
  empresa. A senha DEVE ter no mínimo 8 caracteres contendo pelo menos uma letra e um número;
  senhas que não atendam a esse critério DEVEM ser rejeitadas com mensagem de validação clara.
- **FR-001a**: O formulário de cadastro DEVE exigir aceite explícito via checkbox dos Termos de Uso
  e Política de Privacidade (LGPD). O cadastro DEVE ser bloqueado enquanto o checkbox não estiver
  marcado. O sistema DEVE registrar data e hora do aceite vinculado ao usuário criado.
- **FR-002**: O sistema DEVE criar automaticamente uma empresa vinculada ao usuário cadastrante,
  capturando nome da empresa (obrigatório), CNPJ (opcional) e definindo BRL como moeda padrão.
- **FR-003**: O sistema DEVE garantir unicidade de email — cadastros com email já existente DEVEM
  ser rejeitados com mensagem clara antes de criar qualquer registro.
- **FR-004**: O sistema DEVE validar o formato do CNPJ quando informado, rejeitando formatos
  inválidos com mensagem de validação.
- **FR-005**: O sistema DEVE capturar o número de WhatsApp do admin no cadastro (obrigatório),
  validando que é um número de telefone com formato válido.
- **FR-006**: O admin DEVE ser capaz de adicionar colaboradores informando nome e número de
  WhatsApp.
- **FR-007**: O sistema DEVE validar o formato do número de WhatsApp ao adicionar colaborador,
  rejeitando números inválidos antes de criar o registro.
- **FR-007a**: O número de WhatsApp DEVE ser globalmente único no sistema — tentativas de cadastrar
  um número já existente em qualquer empresa DEVEM ser rejeitadas com mensagem clara. O modelo de
  dados DEVE ser projetado para permitir migração futura do identificador de número para um
  Business Scope ID por integração WhatsApp, sem reescrever a lógica de negócio.
- **FR-008**: O sistema DEVE disparar automaticamente uma mensagem de boas-vindas via WhatsApp ao
  colaborador quando ele for adicionado, informando o nome da empresa e instruções básicas de uso.
- **FR-009**: O sistema DEVE garantir que a falha no envio da mensagem de boas-vindas não impeça
  o cadastro do colaborador — o usuário DEVE ser criado mesmo que o envio falhe. Em caso de falha,
  o sistema DEVE exibir um aviso inline na tela do admin informando que o colaborador foi criado
  mas a mensagem de boas-vindas não foi enviada.
- **FR-010**: O admin DEVE ser capaz de visualizar a listagem de usuários da sua empresa, com
  nome, telefone e status (ativo/inativo) de cada um.
- **FR-011**: O admin DEVE ser capaz de desativar um usuário, impedindo-o de interagir com o
  sistema.
- **FR-012**: O admin DEVE ser capaz de reativar um usuário previamente desativado.
- **FR-013**: O admin DEVE ser capaz de remover um usuário permanentemente da empresa.
- **FR-014**: O sistema DEVE impedir que o único admin ativo seja desativado ou removido,
  apresentando mensagem explicativa.
- **FR-015**: Dados de usuários e empresas DEVEM ser completamente isolados por tenant — nenhum
  usuário pode visualizar ou acessar dados de outra empresa.

### Key Entities

- **Empresa (Tenant)**: Representa o workspace de uma organização. Atributos: nome (obrigatório),
  CNPJ (opcional), moeda padrão. É a unidade fundamental de isolamento de todos os dados do
  sistema.
- **Usuário**: Pessoa vinculada a exatamente uma empresa. Atributos: nome, email (somente admin
  no MVP), telefone WhatsApp (obrigatório, globalmente único), papel (admin / colaborador), status
  (ativo / inativo). O campo de identidade WhatsApp deve ser projetado como referência substituível
  para suportar a migração futura para Business Scope ID por integração.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Um novo cliente conclui o cadastro da empresa e acessa o painel em menos de
  3 minutos, sem necessidade de suporte ou documentação adicional.
- **SC-002**: Colaboradores convidados recebem a mensagem de boas-vindas no WhatsApp em até
  1 minuto após serem adicionados pelo admin.
- **SC-003**: 100% das operações de leitura e escrita respeitam o isolamento de tenant — dados de
  uma empresa nunca são acessíveis a usuários de outra empresa.
- **SC-004**: O admin consegue adicionar, desativar, reativar e remover usuários sem necessidade
  de treinamento ou contato com suporte.
- **SC-005**: 100% das tentativas de cadastro com email duplicado, telefone inválido ou senha fora
  da política (menos de 8 caracteres ou sem letra+número) são rejeitadas com mensagem de erro
  clara, sem criar registros inconsistentes.

## Clarifications

### Session 2026-03-02

- Q: O número de WhatsApp é único por empresa ou globalmente no sistema? → A: Globalmente único no
  MVP. Um número só pode existir em uma empresa. No futuro, a API do WhatsApp deixará de usar
  número como identificador, passando a usar um Business Scope ID por integração — o modelo de
  dados deve suportar essa migração sem reescrita da lógica de negócio.
- Q: Qual é o requisito mínimo para a senha do admin? → A: Mínimo 8 caracteres, com pelo menos
  uma letra e um número.
- Q: O cadastro deve exigir aceite explícito de termos de uso e política de privacidade (LGPD)?
  → A: Sim. Checkbox obrigatório no formulário de cadastro: "Aceito os Termos de Uso e Política
  de Privacidade". O cadastro não pode ser concluído sem o aceite.
- Q: O admin precisa verificar o email antes de acessar o painel? → A: Não. Acesso imediato após
  cadastro. Verificação de email é fora do escopo do MVP.
- Q: Quando a mensagem de boas-vindas via WhatsApp falha, o admin é notificado ou é silenciosa?
  → A: Notificação inline — o colaborador é criado com sucesso, mas a tela exibe aviso claro de
  que a mensagem de boas-vindas não foi enviada.

## Assumptions

- Autenticação no MVP é exclusivamente via email + senha. OAuth e SSO são fora de escopo.
- Um usuário pertence a exatamente uma empresa no MVP. Multi-empresa é fora de escopo.
- Colaboradores (não-admin) não possuem email no sistema — são identificados pelo número de
  WhatsApp.
- A mensagem de boas-vindas é enviada via mock na Fase 1; integração real com WhatsApp Cloud API
  ocorre na Fase 2.
- Verificação de email após cadastro é fora do escopo do MVP — o admin acessa o painel imediatamente após criar a conta.
- Recuperação de senha é fora do escopo desta spec — pode ser adicionada como feature separada.
- Notas fiscais de usuário removido são mantidas vinculadas à empresa para fins de auditoria.
- A moeda padrão BRL pode ser alterada futuramente nas configurações da empresa (fora de escopo).
