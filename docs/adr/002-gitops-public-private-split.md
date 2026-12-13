# ADR-002: Separação GitOps entre Repositório Público (`infra`) e Privado (`infra-private`)

- **Status:** Aceito
- **Data:** 2026-12-13
- **Issue:** #1

## Contexto

A cultura de hackerspaces valoriza transparência, documentação aberta e contribuição comunitária. Ao mesmo tempo, práticas de DevSecOps proíbem a exposição de IPs internos, chaves de acesso, políticas privadas e credenciais em repositórios públicos.

## Decisão

Dividir a infraestrutura GitOps em dois repositórios na organização `MadeiraHackerSpace`:

1. **`MadeiraHackerSpace/infra` (Público):** Contém arquitetura, ADRs, playbooks Ansible genéricos, inventário de exemplo, templates de laboratórios e o código-fonte + testes do orquestrador `mhc-ctl`.
2. **`MadeiraHackerSpace/infra-private` (Privado):** Contém o inventário real dos nós (`inventory/hosts.yml`), variáveis criptografadas com Ansible Vault (`group_vars/vault.yml`), preauth keys e ACLs operacionais do Headscale.

## Consequências

- Membros podem auditar, abrir RFCs e contribuir com código/templates no repositório público sem risco de exposição de segredos.
- Execuções em produção exigem checkout conjunto dos dois repositórios e desbloqueio do Ansible Vault.
