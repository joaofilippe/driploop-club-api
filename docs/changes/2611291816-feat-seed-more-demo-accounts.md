# feat/seed-generic-email-lookup (expansão do seeder)

## O que mudou e por quê

Adicionadas novas contas de demonstração e planos no seeder de desenvolvimento, além de refatorar o provisionamento em `SeedAll` para uma estrutura orientada a dados:

- **`internal/infra/database/seeder.go`**:
  - Adicionado plano `Pro` (R$ 99,90, até 1000 clientes, 20 planos e 100 produtos) além do `Demo`.
  - Adicionadas 3 novas accounts além de `Demo` (`demo`) e `Demot` (`demot`):
    - **Café do Norte** (`cafe-do-norte`, `cafedonorte.com.br`, status `active`, plano `Pro`)
    - **Torra Artesanal** (`torra-artesanal`, `torraartesanal.com.br`, status `active`, plano `Pro`)
    - **Clube do Grão** (`clube-do-grao`, `clubedograo.com.br`, status `trial`, plano `Demo`)
  - Cada conta recebe schema próprio (`account_<id>`), `AccountDomain`, owner admin e usuários com e-mails genéricos (`joao@gmail.com` em 3 tenants, `maria@outlook.com` em 2 tenants e `carlos@gmail.com` em 1 tenant), além dos 10 produtos, 3 planos, 50 clientes e 25 assinaturas via `SeedTenant`.
- **`docs/development/seeding-and-fake-data.md`**: atualizado com todas as contas, domínios e credenciais seedadas.

## Impacto para o front-end

Nenhuma alteração de contrato de API. Em ambiente local (após recriar o banco), o front-end passa a contar com 5 tenants completos e cenários variados de lookup (1, 2 ou 3 contas por e-mail) e status (`trial` e `active`).
