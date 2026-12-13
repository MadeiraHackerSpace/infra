# ADR-001: Incus sobre Debian como Motor de Laboratórios Efêmeros

- **Status:** Aceito
- **Data:** 2026-12-13
- **Issue:** #1

## Contexto

O Madeira Hacker Club (MHC) precisa prover ambientes de laboratório efêmeros (oficinas, CTFs, testes isolados) em hardware heterogêneo, incluindo mini-PCs e máquinas reaproveitadas, mantendo simplicidade operacional para voluntários.

## Alternativas Avaliadas

1. **Proxmox VE:** Excelente para nós principais de propósito geral (LXC + KVM sobre Debian), mas focado em gerenciamento via interface web/cluster tradicional e não otimizado para ser encapsulado por um orquestrador efêmero minimalista em Go.
2. **ZSvirt (GPLv3):** Exige nó de controle dedicado com maior overhead de RAM para mini-PCs e não oferece containers de sistema LXC leves nativamente; fica reservado para oficinas específicas de IaC/APIs em modo nested.
3. **Incus:** Roda nativamente sobre Debian, unifica containers de sistema (LXC) e VMs completas (QEMU/KVM), possui baixo consumo de recursos, isolamento nativo via `Projects` e `Profiles`, e expõe API REST completa com SDK oficial em Go.

## Decisão

Adotar **Incus sobre Debian** como motor subjacente dos laboratórios efêmeros (`Project: mhc-labs`), mantendo **Proxmox VE** apenas onde fizer sentido para nós de propósito geral e **ZSvirt** restrito a oficinas específicas.

## Consequências

- Provisionamento rápido de containers e VMs com a mesma interface de API.
- Dependência direta do SDK oficial `github.com/lxc/incus/v6` no orquestrador Go.
- Necessidade de proteger rigorosamente `/var/lib/incus/unix.socket` (tratado na [ADR-003](003-mhc-ctl-headscale-proxy.md)).
