# MadeiraHackerSpace / infra

[![DevSecOps CI](https://github.com/MadeiraHackerSpace/infra/actions/workflows/ci-devsecops.yml/badge.svg)](https://github.com/MadeiraHackerSpace/infra/actions/workflows/ci-devsecops.yml)
[![CodeQL SAST](https://github.com/MadeiraHackerSpace/infra/actions/workflows/codeql.yml/badge.svg)](https://github.com/MadeiraHackerSpace/infra/actions/workflows/codeql.yml)
[![Security Scanners](https://github.com/MadeiraHackerSpace/infra/actions/workflows/security-scanners.yml/badge.svg)](https://github.com/MadeiraHackerSpace/infra/actions/workflows/security-scanners.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/MadeiraHackerSpace/infra?filename=orchestrator%2Fgo.mod&logo=go&logoColor=white)](orchestrator/go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/MadeiraHackerSpace/infra/orchestrator.svg)](https://pkg.go.dev/github.com/MadeiraHackerSpace/infra/orchestrator)
[![Arquitetura Interativa](https://img.shields.io/badge/Arquitetura-GitHub%20Pages-38bdf8?logo=githubpages&logoColor=white)](https://madeirahackerspace.github.io/infra/)
[![License: GPL-3.0](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE.md)

Infraestrutura aberta, GitOps e orquestração segura de laboratórios efêmeros do **Madeira Hacker Club (MHC)** — construída sobre **Debian**, **Incus** (LXC + QEMU/KVM), **Headscale** ([`juanfont/headscale`](https://github.com/juanfont/headscale)), **Ansible** e um proxy/CLI em **Go** (`mhc-ctl` / `mhc-orchestrator`).

---

## Mapa Interativo da Arquitetura (HTML5 + SVG + Canvas)

> **Explore a arquitetura ao vivo no navegador (GitHub Pages):**
> **[https://madeirahackerspace.github.io/infra/](https://madeirahackerspace.github.io/infra/)** · Código-fonte: [`docs/architecture/index.html`](docs/architecture/index.html)

O diagrama interativo autocontido do projeto inclui:
* **Topologia de Rede & Partículas SVG em Trânsito:** visualize os fluxos **Provisionar Lab**, **TTL Reaper (5m)** e **Bloqueio LAN Interna (`nftables`)** com controle de pausa acessível.
* **Gráficos Animados:** comparativo técnico de hypervisors (**Incus** vs. **Proxmox VE** vs. **ZSvirt**) e redução de superfície de ataque DevSecOps.
* **Simulador CLI (`mhc-ctl`) & Máquina de Estados TTL:** demonstração do ciclo efêmero sem banco de dados externo (metadados `user.mhc.*`).
* **Cards de ADRs (`ADR-001` a `ADR-004`):** decisões arquiteturais aceitas clicáveis em modais nativos.

Para visualizar localmente no navegador:

```bash
git clone https://github.com/MadeiraHackerSpace/infra.git
cd infra/docs/architecture
python3 -m http.server 8080
# Acesse http://localhost:8080
```

---

## Pilares da Arquitetura

* **Motor de Labs (`Incus` sobre Debian):** unifica containers de sistema (LXC) e VMs (KVM) com baixíssimo overhead para mini-PCs e hardware reaproveitado ([ADR-001](docs/adr/001-incus-hypervisor.md)).
* **Zero Exposição do Socket Root (`mhc-ctl`):** o daemon em Go media `/var/lib/incus/unix.socket` sob o usuário `mhc-orch`, validando identidade via malha self-hosted **Headscale**, cota de 2 labs simultâneos por membro, perfil restrito `mhc-sandbox-restricted` (`security.privileged=false`) e **TTL Reaper** ([ADR-003](docs/adr/003-mhc-ctl-headscale-proxy.md), [ADR-004](docs/adr/004-ephemeral-ttl-metadata.md)).
* **Separação GitOps Público vs. Privado:** código aberto, ADRs e templates aqui em `MadeiraHackerSpace/infra`; inventário real, Ansible Vault e ACLs do Headscale isolados no cofre privado [`MadeiraHackerSpace/infra-private`](https://github.com/MadeiraHackerSpace/infra-private) protegido por `.githooks/pre-commit` e CI `vault-guard` ([ADR-002](docs/adr/002-gitops-public-private-split.md)).

---

## Estrutura do Repositório

```text
infra/
├── README.md
├── CONTRIBUTING.md                   # Fluxo RFC -> ADR -> Issue -> TDD -> PR
├── docs/
│   ├── architecture/
│   │   └── index.html                # Diagrama interativo HTML5 + SVG + Canvas
│   ├── adr/                          # Architecture Decision Records (ADR-001 a ADR-004)
│   ├── ARCHITECTURE.md               # Topologia de rede e isolamento
│   ├── DEVSECOPS.md                  # Modelo de ameaças (STRIDE) e gates de CI
│   ├── CONTRACTS_AND_TDD.md          # Clean Architecture, contratos REST/CLI e TDD
│   └── MHC_INFRA_CONTEXT.md          # Contexto unificado e histórico de engenharia
├── ansible/
│   ├── ansible.cfg
│   ├── inventory/hosts.yml           # Template público (sem IPs reais)
│   ├── group_vars/all.yml            # Variáveis globais (bridges, cotas, perfis)
│   └── playbooks/
│       ├── 01-bootstrap-debian.yml   # Hardening base, SSH PQC, fail2ban, nftables
│       ├── 02-setup-incus.yml        # Incus, bridge incusbr-labs, nftables e profiles
│       ├── 03-deploy-mhc-ctl.yml     # Deploy do binário SemVer Go e unit systemd hardened
│       └── 04-setup-headscale-proxy.yml # Proxy reverso Caddy TLS 1.3 + Headscale forward_auth
└── orchestrator/                     # Projeto Go (mhc-ctl & mhc-orchestrator)
    ├── go.mod
    ├── cmd/mhc-ctl/main.go
    ├── internal/
    │   ├── api/                      # Endpoints REST v1 + Middleware Headscale
    │   ├── config/                   # Políticas, cotas e templates permitidos
    │   ├── incusclient/              # SafeManager + porta InstanceClient (mock TDD)
    │   └── reaper/                   # Worker TTL Reaper (5m)
    └── deploy/mhc-orchestrator.service
```

---

## Desenvolvimento e Testes Locais (`orchestrator/`)

```bash
cd orchestrator
go test -v -race ./...
go vet ./...
go build ./cmd/mhc-ctl
```

---

## Governança e Participação

* **Roadmap Público:** [MHC Infra Roadmap (GitHub Projects)](https://github.com/orgs/MadeiraHackerSpace/projects/1)
* **Debates e RFCs:** [GitHub Discussions](https://github.com/MadeiraHackerSpace/infra/discussions)
* **Guia de Contribuição:** [CONTRIBUTING.md](CONTRIBUTING.md)
* **Documentação Técnica:** [ADRs](docs/adr/README.md) · [DevSecOps](docs/DEVSECOPS.md) · [Contratos & TDD](docs/CONTRACTS_AND_TDD.md)

---

## Inspiração e Reconhecimento: Laboratório Hacker de Campinas (LHC)

Este repositório e a própria cultura aberta de projetos do **Madeira Hacker Club (MHC)** têm inspiração direta e profunda no [**Laboratório Hacker de Campinas (LHC)**](https://lhc.net.br/) e no projeto pioneiro [`lhc/infra`](https://github.com/lhc/infra).

Embora a implementação técnica do MHC tenha seguido um caminho próprio voltado a mini-PCs e laboratórios efêmeros com **Incus + Headscale + Go**, a filosofia colaborativa, a abertura do código de infraestrutura, o cuidado com documentação comunitária e o espírito hackerspace que orientam este trabalho nascem da referência construída pelo **LHC**. Nosso agradecimento público a toda a comunidade do LHC!
