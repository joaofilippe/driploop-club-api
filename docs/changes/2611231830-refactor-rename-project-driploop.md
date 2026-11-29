# refactor/rename-project-driploop

## O que mudou e por quê

Renomeação do repositório GitHub e do módulo Go para **`driploop-club-api`**:

- **Repositório remoto e local**: repositório no GitHub renomeado de `joaofilippe/sub-club` para `joaofilippe/driploop-club-api` via `gh repo rename`, atualizando o remote `origin` local para `git@github.com:joaofilippe/driploop-club-api.git`.
- **Módulo Go e imports**: atualizado `go.mod` para `module github.com/joaofilippe/driploop-club-api` e todos os imports em `cmd/`, `internal/` e `ent/` (com `go generate ./ent`).
- **Lint, README e Swagger**: atualizados `.golangci.yml` (`local-prefixes`), `README.md` (URL de clone e diretório) e regenerados `docs/docs.go`, `docs/swagger.json` e `docs/swagger.yaml` com `make swagger`.

## Impacto para o front-end

Nenhuma alteração em rotas, métodos HTTP, payloads ou estrutura de respostas da API. Apenas os nomes internos dos tipos gerados no OpenAPI refletem o novo caminho do módulo Go (`github_com_joaofilippe_driploop-club-api_...`).
