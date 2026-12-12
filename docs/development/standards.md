# Padrões

- TypeScript estrito e módulos ESM no frontend.
- O frontend segue arquitetura feature-based com rotas em `react-router-dom` e layout padrão `sidebar-01` do shadcn/ui.
- Sempre que possível, use componentes do shadcn/ui (`npx shadcn@latest add ...`) e implemente estados de carregamento (`Skeleton`), falha (`QueryErrorAlert` / `Alert`) e vazio (`EmptyState`) em componentes dependentes de rede.
- O backend Go concentra HTTP e usa structs JSON; a representação TypeScript/Zod fica em `packages/contracts`.
- Componentes React cuidam somente da apresentação e da comunicação necessária à tela via hooks e serviços da feature.
- ESLint verifica código TypeScript; `gofmt` e `go vet` verificam o backend; Prettier mantém a formatação restante.
- Antes de concluir mudanças, execute `make check`.
