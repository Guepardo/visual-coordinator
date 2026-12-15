# Diretrizes para agentes e desenvolvedores

Este documento define como organizar e evoluir o Visual Coordinator. As regras marcadas como **obrigatórias** devem ser seguidas em toda mudança. As estruturas descritas como “pretendidas” são padrões para novas funcionalidades; não significam que todas as camadas já existam.

## Antes de alterar o código

- Leia `docs/architecture/` e `docs/decisions/` antes de modificar a arquitetura.
- Consulte o código e os padrões já existentes antes de criar abstrações ou novos diretórios.
- Identifique a responsabilidade arquitetural da mudança e mantenha o escopo mínimo necessário.
- Preserve a separação entre `apps/desktop`, `apps/backend` e `apps/desktop/src-tauri`.
- Atualize a documentação quando uma decisão arquitetural mudar.

## Estado atual do repositório

O monorepo Bun contém quatro partes independentes:

- `apps/desktop`: frontend React/TypeScript servido pelo Vite e empacotado pelo Tauri v2.
- `apps/backend`: servidor HTTP independente em Go, com API de planos/tarefas e persistência em SQLite.
- `apps/cli`: cliente CLI (`vc`) em Go que consome a API HTTP do backend; não acessa banco nem replica regras de negócio.
- `packages/contracts`: schemas e tipos compartilhados para contratos externos, atualmente usando Zod.

O frontend comunica-se com o backend por HTTP REST local em `127.0.0.1:4317`. Ele não acessa banco de dados nem chama Rust diretamente. O Tauri somente inicia, monitora e encerra o backend como sidecar. O backend não deve depender de Tauri. O CLI também se comunica apenas por HTTP com o backend.

Neste momento, o frontend já adota arquitetura baseada em features (com a feature `plans`, roteamento via `react-router-dom` e layout padrão `sidebar-01` do shadcn/ui). O backend e o CLI devem seguir Clean Architecture em Go, com camadas criadas somente quando houver responsabilidade real. Não crie camadas vazias apenas para antecipar crescimento.

## Frontend: Feature-Based Architecture

O frontend usa Tauri v2, React, TypeScript estrito, Tailwind CSS v4, shadcn/ui (design default), `react-router-dom`, TanStack Query e React Flow. A organização deve ser prioritariamente por domínio funcional, e não por uma árvore global de tipos técnicos.

Estrutura de referência:

```text
apps/desktop/src/
├── app/                 # composição da aplicação: providers, layout (sidebar-01), sidebar e router
│   ├── AppLayout.tsx
│   ├── AppProviders.tsx
│   ├── AppSidebar.tsx
│   ├── NotFoundPage.tsx
│   └── router.tsx
├── features/
│   ├── plans/
│   │   ├── components/
│   │   ├── hooks/
│   │   ├── pages/
│   │   ├── services/
│   │   └── index.ts
│   └── tasks/           # padrão pretendido quando a feature existir
│       ├── components/
│       ├── hooks/
│       ├── pages/
│       ├── services/
│       ├── types/
│       └── index.ts
├── components/          # apenas UI genérica e compartilhada
│   ├── ui/              # componentes gerados pelo shadcn/ui
│   └── shared/          # composições compartilhadas de UI (ex: QueryErrorAlert, EmptyState)
├── lib/
├── hooks/
└── main.tsx
```

### Regras do frontend

- Cada feature concentra páginas (`pages/`), componentes, hooks, serviços e tipos do seu domínio, expondo somente o necessário via `index.ts`.
- Uma feature não acessa a implementação interna de outra. Compartilhamentos devem ser explícitos, justificados e expostos por uma API pública da feature quando necessário.
- Componentes genéricos ficam fora das features; `shared` não deve virar depósito de código e `components/` nunca importa de `features/`.
- O shell padrão da aplicação usa o layout `sidebar-01` do shadcn/ui (`AppLayout` + `AppSidebar`), mantendo navegação e seleção de contexto na sidebar e visualização principal nas rotas dentro de `SidebarInset`.
- As rotas da aplicação devem ser bem definidas e centralizadas em `src/app/router.tsx` com `react-router-dom`; páginas pertencem à respectiva feature em `features/<domínio>/pages/`.
- Componentes devem ter uma responsabilidade clara. Prefira composição e extraia partes apenas quando houver responsabilidade independente ou reutilização real.
- Não crie abstrações genéricas, diretórios ou camadas vazias prematuramente.
- Componentes não fazem chamadas HTTP diretamente. A comunicação fica em serviços da feature, e TanStack Query gerencia consultas, mutations, cache e sincronização do estado remoto.
- Não espalhe URLs nem detalhes de transporte pela interface. O frontend consome os contratos HTTP do backend e não reproduz suas regras de negócio.
- Estado local usa `useState`/`useReducer`; estado remoto usa TanStack Query; estado global só existe quando houver compartilhamento real entre áreas independentes; estado derivado deve ser calculado, não duplicado.
- Não replique dados do servidor desnecessariamente em estado local ou global.
- **Sempre que possível, utilize os componentes e blocos do shadcn/ui** (`src/components/ui/`) e os tokens do tema padrão (`src/styles.css`). Adicione novos primitives via CLI (`npx shadcn@latest add ...`) em vez de recriar componentes ou introduzir estilos isolados.
- **Todo componente ou página que depende de rede deve implementar explicitamente os estados**:
  - **Carregando**: usar `Skeleton` (ou `SidebarMenuSkeleton`) do shadcn/ui mantendo proporções próximas ao conteúdo final.
  - **Falhou**: apresentar mensagem de erro clara (como `Alert` / `QueryErrorAlert`) com ação de nova tentativa (`refetch`).
  - **Empty (vazio)**: exibir estado vazio explícito (`EmptyState` ou equivalente) quando não houver itens ou resultados.
- React Flow deve ser usado somente quando a visualização de DAG for necessária ao domínio, respeitando os tokens do tema padrão.
- Use TypeScript strict, evite `any`, prefira tipos explícitos nas fronteiras e não use casts apenas para esconder erros. Valide dados externos quando necessário.
- Teste comportamentos relevantes, componentes e hooks com lógica significativa e fluxos de integração com a API; evite testes acoplados à estrutura interna do componente.

## Backend e CLI: Clean Architecture em Go

O backend e o CLI devem manter responsabilidades separadas e dependências apontando para dentro, em direção às regras e casos de uso da própria aplicação. A regra fundamental é que detalhes externos (HTTP, terminal, banco, parsing de flags, formatação) não contaminem o núcleo.

### Backend

O backend mantém as regras de negócio independentes de HTTP, banco de dados, frameworks e demais detalhes de infraestrutura.

Estrutura de referência (ajuste à complexidade real):

```text
apps/backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── domain/
│   │   └── plan/
│   ├── application/
│   │   └── plan/
│   ├── adapters/
│   │   ├── http/
│   │   └── persistence/
│   └── infrastructure/
│       ├── database/
│       └── config/
└── go.mod
```

### CLI

O CLI é um cliente HTTP fino, mas também deve seguir Clean Architecture. Ele **não** replica regras de negócio do backend; sua “regra” é orquestrar comandos do usuário, validar entrada local necessária para uso correto da interface e delegar operações ao backend.

Estrutura de referência (ajuste à complexidade real):

```text
apps/cli/
├── src/                 # entrypoint/composição (main)
├── internal/
│   ├── application/     # casos de uso/comandos; define portas (ex.: gateway da API)
│   ├── adapters/
│   │   ├── cli/         # parsing de args/flags e dispatch de comandos
│   │   ├── httpapi/     # cliente HTTP que implementa a porta da aplicação
│   │   └── output/      # formatação human/json
│   └── infrastructure/  # configuração/env/wiring concreto (quando necessário)
└── go.mod
```

Diretrizes específicas do CLI:

- `main`/composição apenas monta dependências e executa o fluxo; não contém lógica de comando.
- Parsing de flags/args, mapeamento de comandos e códigos de saída ficam em adapter de entrada (`adapters/cli`), não no cliente HTTP.
- A aplicação define a interface consumida para falar com o backend (porta/gateway) e recebe dados já normalizados; não importa `net/http`, não formata saída e não lê `os.Args` diretamente.
- O adapter `httpapi` concentra transporte HTTP, headers, serialização JSON, status code e tradução de erros de transporte/resposta.
- A formatação `human/json` fica isolada (presenter/output), facilitando teste sem depender de stdout global.
- Não crie camada de domínio no CLI sem invariantes reais. O CLI não deve duplicar máquinas de estado, validações de integridade ou regras do backend.

### Responsabilidades

- **Domain:** conceitos, invariantes e comportamentos centrais. Não conhece HTTP, JSON, SQL ou persistência e não depende de infraestrutura. Protege o estado quando houver invariantes importantes.
- **Application:** orquestra casos de uso, coordena o domínio e declara as dependências externas que consome. Interfaces devem ficar preferencialmente próximas do consumidor. Não contém apresentação nem detalhes concretos de infraestrutura.
- **Adapters:** traduz dados entre o mundo externo e a aplicação. Inclui handlers HTTP, DTOs, implementações de repositórios, clientes HTTP, parsing de CLI e mapeamentos explícitos. Handlers/adapters de entrada são finos e não contêm regras de negócio.
- **Infrastructure:** inicializa e compõe dependências, configuração, logging, banco e demais integrações técnicas. Não espalhe inicialização pelo código.

Não confunda Entity, Model e DTO: uma Entity tem identidade e comportamento de domínio; Model pode representar persistência ou transporte; nem todo Model é Entity e nem toda Entity precisa de Model separado.

### Regras idiomáticas de Go

- Prefira pacotes curtos, claros e em singular, organizados por coesão. Evite `utils`, `common`, `helpers` e pacotes artificiais.
- Prefira interfaces pequenas, definidas pelo consumidor. Não crie interfaces apenas para mocks ou por hábito.
- Retorne erros explicitamente, adicione contexto com `%w` quando apropriado e use `errors.Is`/`errors.As` para inspeção. Não ignore erros nem use `panic` para fluxo normal.
- Traduza erros internos para respostas HTTP na camada apropriada.
- Propague `context.Context` em I/O, cancelamento e deadlines; não o armazene em structs de longa duração.
- Use goroutines somente quando necessário, defina seu ciclo de vida, evite data races e respeite cancelamentos.
- Prefira testes unitários para domínio e casos de uso, e testes de integração para adapters e infraestrutura. Teste comportamentos observáveis e evite mocks excessivamente complexos.

## Contratos entre frontend e backend

- O backend define os contratos da API e usa DTOs próprios quando necessário; não exponha estruturas internas do domínio diretamente.
- Use convenções REST e respostas de sucesso e erro consistentes. Documente endpoints novos.
- Mantenha os tipos do frontend compatíveis com os contratos em `packages/contracts` e atualize schemas e testes quando o contrato mudar.
- Evite duplicação desnecessária de tipos e regras de validação.
- A validação obrigatória e de integridade existe no backend. Validações no frontend servem à experiência do usuário e nunca são fronteira de segurança ou integridade do domínio.
- O frontend não acessa banco de dados diretamente.

## Anti-patterns proibidos

- Regras de negócio no frontend, em handlers HTTP ou no CLI.
- Handlers/commands executando operações de banco ou HTTP diretamente.
- Domínio/aplicação dependendo de frameworks, HTTP, terminal, SQL ou infraestrutura concreta.
- Features importando detalhes internos umas das outras.
- Interfaces, repositórios genéricos ou camadas criados sem uma fronteira real.
- Componentes React gigantes ou estado global para dados que pertencem ao estado remoto.
- Pacotes `utils` acumulando responsabilidades.
- Duplicação desnecessária de contratos, validações ou estado do servidor.

## Definição de pronto (obrigatória)

- **Sempre criar ou atualizar testes para arquivos e funcionalidades adicionadas/modificadas**, em todas as partes do projeto (frontend, backend, CLI e packages).
- Para Go (backend/CLI), cubra o comportamento relevante com testes unitários nas camadas de aplicação/adapters e mantenha testes de integração quando a mudança tocar I/O real (HTTP, SQLite, composição).
- Para frontend, cubra comportamentos relevantes de componentes/hooks/serviços e fluxos de integração com a API quando aplicável.
- Não finalize uma tarefa sem testes cobrindo o comportamento alterado, exceto quando não houver mecanismo de teste viável no projeto; nesse caso, documente a lacuna e o motivo na entrega.

## Validação antes de concluir

Execute:

```sh
make check
```

Esse comando deve passar antes de concluir uma tarefa. Inclua testes para comportamentos relevantes e, se uma mudança alterar uma decisão arquitetural, atualize `docs/architecture/` ou `docs/decisions/` na mesma alteração.
