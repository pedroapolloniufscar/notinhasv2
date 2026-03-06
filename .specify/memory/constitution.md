<!--
SYNC IMPACT REPORT
==================
Version change: 1.0.0 → 1.1.1 (PATCH — PostgreSQL confirmado; todos os TODOs resolvidos)

Modified principles:
  - Princípio I: TODO(STORAGE_POLICY) substituído por política de retenção configurável concreta

Modified sections:
  - Technology & Integration Constraints: Backend (Go) e Frontend (Next.js + TS) definidos;
    TODOs de stack removidos.

Added sections: N/A

Removed sections: N/A

Templates reviewed:
  ✅ .specify/templates/plan-template.md — Constitution Check section é genérico; compatível
  ✅ .specify/templates/spec-template.md — Sem referências específicas à constituição; compatível
  ✅ .specify/templates/tasks-template.md — Categorias de tarefas alinhadas com TDD e user stories
  ✅ .claude/commands/speckit.plan.md — Referencia .specify/memory/constitution.md corretamente
  ✅ .claude/commands/speckit.specify.md — Sem referências desatualizadas; compatível
  ✅ .claude/commands/speckit.tasks.md — Sem referências desatualizadas; compatível

Follow-up TODOs: N/A — todos os itens pendentes foram resolvidos.
-->

# Notinhas Constitution

## Core Principles

### I. Segurança e Privacidade por Design

Notinhas armazena documentos fiscais reais de empresas e colaboradores. Esses dados são sensíveis
por natureza e exigem proteção rigorosa em todas as camadas.

- Dados fiscais (imagens de notas, valores, CPF/CNPJ) DEVEM ser armazenados com criptografia em
  repouso e em trânsito. Nenhuma exceção.
- Acesso a dados de um tenant DEVE ser restrito exclusivamente a usuários autenticados e
  autorizados daquele tenant.
- Nenhuma informação pessoal ou fiscal DEVE ser exposta em logs, mensagens de erro, ou respostas
  de API que excedam o escopo do solicitante.
- Integrações externas (Gemini, n8n) DEVEM receber apenas o mínimo de dados necessário para
  executar sua função. Dados não devem ser retidos por esses serviços além do necessário.
- O período de retenção de dados fiscais DEVE ser configurável por empresa (tenant). Cada empresa
  define quanto tempo suas notas ficam armazenadas após o processamento.
- O sistema DEVE suportar o status "concluído" para notas fiscais — aplicável quando o reembolso
  já foi processado e os relatórios gerados. Notas marcadas como "concluídas" DEVEM ser excluídas
  automaticamente dentro do prazo configurado pela empresa (padrão sugerido: 7 dias).
- Antes da exclusão automática, o sistema DEVE notificar os responsáveis com antecedência
  suficiente. A exclusão é irreversível e DEVE ser confirmada explicitamente quando iniciada
  manualmente.
- Metadados não-identificáveis (valor total, categoria, data) PODEM ser retidos para fins de
  relatório agregado, mesmo após exclusão do documento original.

**Rationale**: A confiança das empresas clientes depende diretamente da segurança dos dados
fiscais que confiam ao sistema. Uma violação de dados pode comprometer a viabilidade do produto.

### II. Isolamento Total de Tenants (NÃO-NEGOCIÁVEL)

Notinhas é uma plataforma multi-tenant SaaS. Os dados de diferentes empresas JAMAIS devem se
misturar — nem acidentalmente, nem por design.

- Toda query ao banco de dados DEVE incluir o filtro de tenant como condição obrigatória.
- Nenhum endpoint DEVE retornar dados cruzados entre tenants, mesmo que por erro de parâmetro.
- Testes de isolamento de tenant DEVEM fazer parte da suite de testes de toda feature que acesse
  dados persistidos.
- A criação de novos tenants DEVE ser completamente isolada e não deve afetar tenants existentes.

**Rationale**: A mistura de dados entre empresas clientes é um falha catastrófica de privacidade e
confiança. Não há correção aceitável após esse tipo de incidente.

### III. Simplicidade Primeiro — Evolua Deliberadamente

Notinhas começa pequeno e cresce com intenção. Complexidade prematura é o inimigo do produto.

- Cada feature DEVE resolver um problema real e validado, não hipotético.
- YAGNI (You Aren't Gonna Need It) se aplica: não construa para requisitos futuros imaginados.
- O Fase 1 (MVP) DEVE ser concluído e validado antes de qualquer trabalho na Fase 2.
  Pulular fases requer aprovação explícita e emenda a este documento.
- Abstrações e padrões arquiteturais só DEVEM ser introduzidos quando servem dois ou mais casos
  de uso concretos e já existentes.
- Integrações externas que ainda não são necessárias (ex: WhatsApp Cloud API no início) DEVEM ser
  mockadas, com contratos claros que facilitem a substituição futura.

**Rationale**: O produto mais simples que valida a hipótese de negócio tem mais valor do que uma
arquitetura perfeita sem usuários. A evolução por fases é intencional e estratégica.

### IV. A Experiência Conversacional é o Produto

O diferencial do Notinhas é que o colaborador só precisa enviar uma foto pelo WhatsApp. Essa
simplicidade é inegociável.

- O fluxo conversacional no WhatsApp DEVE exigir o mínimo de interações do usuário para completar
  o envio de uma nota.
- O sistema DEVE sempre confirmar com o usuário os dados extraídos pela IA antes de submeter
  uma solicitação de reembolso.
- Mensagens enviadas pelo sistema DEVEM ser escritas em linguagem natural, simples e sem jargão
  técnico.
- O sistema NUNCA DEVE deixar o usuário em um estado conversacional sem saída — toda interação
  DEVE ter um caminho de escape claro.
- Erros de extração de IA DEVEM ser tratados graciosamente, solicitando informação faltante de
  forma conversacional, nunca expondo detalhes técnicos.

**Rationale**: Zero curva de aprendizado é o principal argumento de adoção. Se o colaborador
precisar de treinamento, o produto falhou em sua promessa central.

### V. Desenvolvimento Guiado por Testes (TDD)

TDD é obrigatório para toda lógica de negócio crítica: extração de dados, validação de regras,
isolamento de tenant, e fluxos de aprovação.

O ciclo Red-Green-Refactor DEVE ser seguido:

1. Escrever testes que descrevem o comportamento desejado.
2. Confirmar que os testes falham (fase vermelha) antes de qualquer implementação.
3. Implementar o mínimo de código para os testes passarem (fase verde).
4. Refatorar mantendo os testes verdes.

Código de integração com serviços externos (WhatsApp, Gemini, n8n) DEVE usar mocks/stubs nos
testes unitários. Testes de integração reais DEVEM ser separados e explicitamente marcados.

**Rationale**: A lógica de negócio de reembolso envolve dinheiro real e dados fiscais. Regressões
nessa área têm consequências financeiras e legais. TDD garante contratos claros e prevenção de
regressões.

## Technology & Integration Constraints

### Integrações Conhecidas

- **WhatsApp**: WhatsApp Cloud API — mockada na Fase 1, integração real na Fase 2+.
  Contratos da API DEVEM ser definidos desde o início para facilitar a substituição do mock.
- **IA / Extração**: Google Gemini — recebe imagens de notas fiscais e retorna dados extraídos
  e sugestão de categoria. DEVE receber apenas a imagem; nenhum dado de tenant deve ser enviado.
- **Automação / Orquestração**: n8n via webhook — recebe imagens/dados, processa o fluxo
  conversacional, e retorna a resposta a ser enviada ao WhatsApp.

### Stack

- **Backend**: Go — linguagem principal do servidor, APIs REST e workers.
- **Frontend (Dashboard)**: Next.js + TypeScript — SSR nativo, ótimo para dados sensíveis e
  dashboards B2B. UI com Tailwind CSS e shadcn/ui.
- **Banco de Dados**: PostgreSQL — padrão para persistência de todos os serviços backend.
- **Autenticação**: a definir — DEVE suportar isolamento por tenant desde o primeiro dia.

### Mocking Policy

Integrações externas não disponíveis ou não contratadas DEVEM ser mockadas com contratos
explícitos (interfaces/schemas) que documentam o comportamento esperado. O mock DEVE ser
substituível pela integração real sem alteração da lógica de negócio.

## Development Workflow

- Todo trabalho DEVE acontecer em uma branch de feature derivada de `main`. Commits diretos em
  `main` são proibidos.
- Toda feature DEVE ter `spec.md` e `plan.md` aprovados antes do início da implementação.
  Use os comandos `/speckit.*` para o ciclo de vida completo da feature.
- Code review é obrigatório para todos os merges. Auto-merge não é permitido.
- Todos os testes DEVEM passar no CI antes do merge. Sem exceções.
- O gate "Constitution Check" em `plan.md` DEVE ser preenchido antes da Fase 0 de pesquisa e
  re-verificado após a Fase 1 de design. Violações DEVEM ser documentadas na tabela Complexity
  Tracking com justificativa explícita.
- Features DEVEM ser implementadas seguindo a ordem de fases do roadmap: Fase 1 → Fase 2 → etc.
  Trabalho fora de ordem requer aprovação explícita.

## Governance

Esta constituição substitui todas as outras práticas informais do projeto e se aplica a todos os
contribuidores a partir da data de ratificação.

**Procedimento de Emenda**: Qualquer alteração DEVE:

1. Ser proposta como pull request com rationale claro.
2. Ser revisada por pelo menos um outro contribuidor.
3. Incluir plano de migração se specs ou plans existentes forem afetados.
4. Incrementar a versão da constituição conforme a política abaixo.

**Política de Versionamento**:

- MAJOR: Mudanças incompatíveis de governança, remoção ou redefinição de princípios.
- MINOR: Novos princípios ou seções adicionadas, ou orientação materialmente expandida.
- PATCH: Clarificações, correções de redação, refinamentos não-semânticos.

**Revisão de Conformidade**: O Constitution Check em `plan.md` é o mecanismo de conformidade.
Todo plano DEVE demonstrar como a feature respeita cada princípio relevante antes de prosseguir.

**Version**: 1.1.1 | **Ratified**: 2026-03-02 | **Last Amended**: 2026-03-02
