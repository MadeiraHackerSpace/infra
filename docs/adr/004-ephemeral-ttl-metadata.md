# ADR-004: Ciclo de Vida Efêmero via Metadados Incus e TTL Reaper na v1

- **Status:** Aceito
- **Data:** 2026-12-13
- **Issue:** #1

## Contexto

Laboratórios de hackerspace costumam ser esquecidos ligados após oficinas ou sessões de estudo, esgotando CPU e memória dos mini-PCs. Introduzir um banco de dados relacional separado (PostgreSQL/SQLite) na v1 adicionaria complexidade de backup, migrações e sincronização de estado com o Incus.

## Decisão

Armazenar os metadados de ciclo de vida diretamente na configuração de cada instância no Incus:
- `user.mhc.owner`: identificador do membro proprietário.
- `user.mhc.template`: alias do template utilizado.
- `user.mhc.expires_at`: timestamp UTC em formato `RFC3339` (TTL padrão de 4h, máximo de 24h).

Uma goroutine em background (`TTL Reaper`) varre o projeto `mhc-labs` a cada 5 minutos e executa `Stop(force)` + `Delete` nas instâncias cujo `expires_at` já venceu.

## Consequências

- Fonte única de verdade no próprio estado do Incus, eliminando dessincronização entre banco externo e hypervisor.
- Caso seja necessário histórico de auditoria ou billing/reservas avançadas na v2, um armazenamento externo poderá ser adicionado sem alterar o contrato de metadados.
