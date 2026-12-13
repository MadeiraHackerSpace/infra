# MadeiraHackerSpace / infra

Infraestrutura GitOps e orquestração própria de laboratórios efêmeros do **Madeira Hacker Club (MHC)**, construída sobre **Debian**, **Incus** (LXC + QEMU/KVM), **Ansible** e um daemon/CLI de segurança em **Go** (`mhc-ctl` / `mhc-orchestrator`).

## Visão Geral da Arquitetura

- **Motor de Virtualização e Containers:** [Incus](https://linuxcontainers.org/incus/) rodando nativamente em nós Debian, unificando containers de sistema e VMs leves.
- **Camada GitOps (`ansible/`):** Provisionamento declarativo dos hosts bare-metal, hardening base, configuração de rede isolada (`incusbr-labs` + `nftables`), `Projects` e `Profiles` do Incus.
- **Camada Opinativa e Proxy de Segurança (`orchestrator/`):** Daemon e CLI em Go (`mhc-ctl`) que media o acesso dos membros ao socket Unix do Incus (`/var/lib/incus/unix.socket`), aplicando:
  - Autenticação via malha self-hosted [Headscale](https://github.com/juanfont/headscale) (identidade propagada por proxy reverso).
  - Isolamento obrigatório no projeto `mhc-labs` com perfil restrito (`mhc-sandbox-restricted`, `security.privileged=false`).
  - Cotas rígidas de CPU, memória e número máximo de laboratórios simultâneos por membro.
  - **TTL Reaper** em background para destruição automática de ambientes expirados.

> **Segurança:** Inventários reais com IPs, chaves e Ansible Vaults ficam isolados no repositório privado [`MadeiraHackerSpace/infra-private`](https://github.com/MadeiraHackerSpace/infra-private).

## Estrutura do Repositório

```text
infra/
├── README.md
├── docs/
│   ├── MHC_INFRA_CONTEXT.md          # Fonte única de verdade (arquitetura e decisões)
│   └── ARCHITECTURE.md               # Diagramas de rede, VLANs e modelo de ameaças
├── ansible/
│   ├── ansible.cfg
│   ├── inventory/hosts.yml           # Exemplo/template de inventário público
│   ├── group_vars/all.yml            # Variáveis globais (pools ZFS, bridges, cotas)
│   └── playbooks/
│       ├── 01-bootstrap-debian.yml   # Hardening base, SSH, Tailscale, firewall
│       ├── 02-setup-incus.yml        # Instalação Incus, storage pools, networks e profiles
│       └── 03-deploy-mhc-ctl.yml     # Build/deploy do daemon Go e unit systemd
└── orchestrator/                     # Projeto Go (mhc-ctl & mhc-orchestrator)
    ├── go.mod
    ├── go.sum
    ├── cmd/mhc-ctl/main.go
    ├── internal/
    │   ├── config/config.go
    │   ├── incusclient/
    │   ├── reaper/ttl_reaper.go
    │   └── api/
    └── deploy/mhc-orchestrator.service
```

## Desenvolvimento Local (`orchestrator/`)

```bash
cd orchestrator
go test ./...
go build ./cmd/mhc-ctl
```

## Documentação

- [Contexto e Arquitetura (`docs/MHC_INFRA_CONTEXT.md`)](docs/MHC_INFRA_CONTEXT.md)
- [Arquitetura de Rede e Modelo de Ameaças (`docs/ARCHITECTURE.md`)](docs/ARCHITECTURE.md)
