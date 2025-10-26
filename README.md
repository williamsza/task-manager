# Task Manager (Arquitetura Hexagonal)

Estrutura de pastas sugerida para um projeto Go usando arquitetura hexagonal.

Pontos principais:
- `cmd/` - binários / entrypoints do aplicativo
- `internal/domain` - entidades e interfaces de domínio
- `internal/application` - casos de uso / serviços de aplicação
- `internal/adapters` - implementações de portas (persistence, http, etc.)
- `internal/ports` - definições das portas de entrada/saída
- `configs/`, `migrations/`, `docs/`, `scripts/` - utilitários e infra

Como usar:
1. `cd cmd/task-manager`
2. `go build` ou `go run main.go`

Essa estrutura serve como base — ajuste conforme necessidades do projeto.
