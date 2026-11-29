# feat/seed-generic-email-lookup

## O que mudou e por quê

Adicionados dados de mock no seeder de desenvolvimento para testar tanto o lookup rápido por `account_domains` quanto o fallback paralelo para domínios genéricos (`@gmail.com` e `@outlook.com`):

- **`internal/infra/database/tenant_manager.go`**: adicionado `CreateTenantUser(ctx, accountID, email, name, username, password, role)` (com `CreateTenantOwner` delegando para ele).
- **`internal/infra/database/seeder.go`**:
  - Seedados `AccountDomain` para `demo.com` (`demo`) e `demot.com` (`demot`).
  - Seedado `joao@gmail.com` (`12345678`, role `operations`) em **ambos** os tenants (`demo` e `demot`) para testar retorno multi-tenant no `POST /v1/auth/lookup`.
  - Seedado `maria@outlook.com` (`12345678`, role `operations`) no tenant `demot`.
- **Postman e Documentação**:
  - Atualizado `docs/driploop.postman_collection.json` com três cenários prontos de lookup (`Gmail — Multi-Tenant`, `Outlook` e `Domain`).
  - Atualizado `docs/development/seeding-and-fake-data.md` com as novas credenciais e domínios seedados.

## Impacto para o front-end

Nenhuma alteração de contrato de API. Em ambiente local de desenvolvimento (após recriar/limpar o banco), já é possível testar o fluxo de seleção de conta no login com `joao@gmail.com` (2 contas) e `maria@outlook.com` (1 conta).
