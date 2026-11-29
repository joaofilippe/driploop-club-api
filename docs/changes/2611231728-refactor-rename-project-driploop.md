# refactor/rename-project-driploop

## O que mudou e por quê

Renomeação completa do projeto de **SubClub** (`subclub`) para **Drip Loop** (`driploop`):

- **Módulo Go e imports**: atualizado `go.mod` para `github.com/joaofilippe/driploop` e todos os imports em `cmd/`, `internal/` e `ent/` (com `go generate ./ent`).
- **CLI e entrypoint**: renomeado `cmd/subclub/` para `cmd/driploop/`, atualizando `rootCmd` (`Use: "driploop"`), descrições da CLI e anotações `@title`/`@description` do Swagger em `cmd/driploop/main.go`.
- **Build, lint, Docker e config**: atualizados `Makefile` (`bin/driploop`, `./cmd/driploop`), `.air.toml`, `.golangci.yml` (migrado para o formato v2 do `golangci-lint`), `docker-compose.yml` (`POSTGRES_DB: driploop` e `DATABASE_URL`) e URL padrão em `internal/config/config.go`.
- **Documentação, Swagger e Postman**:
  - Renomeada a collection para `docs/driploop.postman_collection.json`.
  - Regenerados `docs/docs.go`, `docs/swagger.json` e `docs/swagger.yaml` com `swag init`.
  - Atualizados `README.md`, `docs/design/*.md`, `docs/development/*.md` e `.agents/rules/*.md`.

## Impacto para o front-end

Nenhuma alteração em rotas, métodos HTTP, payloads ou estrutura de respostas da API. Apenas o título/descrição da documentação OpenAPI (`Drip Loop API`) e o nome da collection Postman foram atualizados.
