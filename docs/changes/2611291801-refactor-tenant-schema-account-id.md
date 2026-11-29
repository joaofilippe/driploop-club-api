# refactor/tenant-schema-account-id

## O que mudou e por quê

Migração do nome dos schemas de tenant de `account_{slug}` para `account_{id}` (UUID da `Account` com `_` no lugar de `-`), garantindo imutabilidade do schema caso o `slug` mude e evitando colisões/limites de identificador no PostgreSQL:

- **`internal/infra/database/tenant_manager.go`**:
  - `tenantSchemaName(accountID)` agora gera `account_<uuid_com_underscores>`.
  - `GetOrCreate`, `CreateTenantSchema`, `CreateTenantOwner` e `newTenantClient` passaram a receber `accountID`.
  - Adicionado `ResolveAccountID(ctx, slug)` e atualizado `IsAccountAccessible(ctx, slug)` para retornar `(string, error)` com o `accountID` resolvido.
- **`internal/domain/account/schema.go` e `internal/application/service/account/service.go`**: `SchemaCreator` e `AccountService.Create` agora provisionam o schema e o owner usando `acc.ID`.
- **`internal/infra/middleware/auth.go`**: `AuthMiddleware` obtém o `accountID` via `IsAccountAccessible` e o passa para `GetOrCreate(accountID)`.
- **`internal/application/repository/tenantauth/ent.go`**: resolve `slug -> accountID` via `ResolveAccountID` antes de chamar `GetOrCreate`.
- **`internal/infra/database/seeder.go`**: `SeedAll` passa `demoAcc.ID.String()` e `demotAcc.ID.String()` ao provisionar os schemas e owners de desenvolvimento.
- **Testes e Docs**: adicionado `internal/infra/database/tenant_manager_test.go` e atualizados `docs/design/multi-tenant.md` e `docs/development/seeding-and-fake-data.md`.

## Impacto para o front-end

Nenhum impacto em rotas, payloads, JWT claims (`account_slug` continua sendo usado) ou respostas da API. Em bancos locais de desenvolvimento já existentes, recomenda-se recriar o banco (ou dropar os schemas antigos `account_demo` / `account_demot`) para que o seeder provisione os novos schemas baseados em ID.
