# feat(seeder): tenant demo-out para @outlook.com

## O que mudou e por quê

Ajustado o seeder de desenvolvimento para manter `demo` e `demot` limpos de e-mails genéricos e isolar o cenário de `@outlook.com` em um tenant dedicado:

- **`internal/infra/database/seeder.go`**:
  - Removidos os usuários `gmail.com` e `outlook.com` de `demo`, `demot`, `cafe-do-norte`, `torra-artesanal` e `clube-do-grao`.
  - Adicionado o tenant **`Demo Out`** (`slug: "demo-out"`, owner `demo@outlook.com` / `12345678`), **sem** registro em `account_domains` para que o `POST /v1/auth/lookup` exercite o fallback de busca entre tenants.
- **`docs/driploop.postman_collection.json`**: atualizada a seção de lookup com `Lookup Accounts by Email (Outlook — demo-out)` (`demo@outlook.com`) e `Lookup Accounts by Email (Domain)` (`admin@demo.com`).
- **`docs/development/seeding-and-fake-data.md`**: atualizado com o tenant `demo-out`.

## Impacto para o front-end

Nenhuma alteração de contrato de API. Em ambiente local (após resetar o banco), `demo@outlook.com` retorna o tenant `demo-out` no `POST /v1/auth/lookup`.
