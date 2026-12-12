# Padrões

- TypeScript estrito e módulos ESM no frontend.
- O backend Go concentra HTTP e usa structs JSON; a representação TypeScript/Zod fica em `packages/contracts`.
- Componentes React cuidam somente da apresentação e da comunicação HTTP necessária à tela.
- ESLint verifica código TypeScript; `gofmt` e `go vet` verificam o backend; Prettier mantém a formatação restante.
- Antes de concluir mudanças, execute `make check`.
