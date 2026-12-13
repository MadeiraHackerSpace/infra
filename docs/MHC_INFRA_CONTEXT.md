# CONTEXTO E ARQUITETURA DO PROJETO: MHC-INFRA & MHC-CTL

> **Instrução para o Antigravity IDE:** Este documento consolida a visão arquitetural, decisões de engenharia, histórico de discussão e o esqueleto inicial do projeto de infraestrutura e orquestração própria do **Madeira Hacker Club (MHC)**. Use este arquivo como fonte única de verdade (Single Source of Truth) para gerar, refatorar e expandir o código do repositório `github.com/MadeiraHackerSpace/infra`.

---

## 1. Histórico e Decisões Arquiteturais (Contexto da Discussão)

1. **Avaliação de Hypervisors (ZSvirt vs. Proxmox VE vs. Incus):**
   * **Proxmox VE:** Excelente para nós principais de propósito geral devido à base Debian familiar aos membros do MHC e suporte híbrido a LXC + KVM.
   * **ZSvirt (GPLv3):** Analisado e reservado apenas para oficinas específicas de IaC/APIs (rodando nested), pois exige um nó de controle dedicado (alto overhead de RAM para mini-PCs do hackerspace) e não possui suporte nativo leve a containers de sistema LXC.
   * **Incus (Escolha para Orquestração Própria e Labs Efêmeros):** Selecionado como motor subjacente da infraestrutura automatizada do MHC por rodar nativamente sobre **Debian**, unificar containers de sistema (LXC) e VMs completas (QEMU/KVM), consumir o mínimo de recursos em hardware reaproveitado/mini-PCs e expor uma API REST completa com SDK oficial em **Go**.
2. **Estratégia de Gerenciamento Próprio (`MadeiraHackerSpace/infra`):**
   * **Não reinventar o hypervisor:** Delegar execução, storage (ZFS/Btrfs), rede (bridges/VLANs) e isolamento (Projects/cgroups) ao Incus.
   * **Camada GitOps (Ansible):** Configurar os hosts Debian bare-metal e o estado declarativo base do Incus via playbooks no repositório `infra`.
   * **Camada Opinativa em Go (`mhc-ctl` / `mhc-orchestrator`):** Desenvolver um daemon/CLI em Go que atua como *proxy de segurança* entre os membros do clube e o Unix socket do Incus (`/var/lib/incus/unix.socket`).
3. **Premissas Críticas de Segurança (Autodefesa Digital):**
   * **Nunca expor o Unix socket do Incus diretamente aos membros** (acesso ao socket equivale a `root` no host).
   * O serviço em Go valida a identidade do membro (via malha self-hosted [Headscale](https://github.com/juanfont/headscale) ou GitHub OAuth), força a criação dentro de um `Project` isolado (`mhc-labs`), aplica obrigatoriamente perfis restritos (`security.privileged=false`, cotas rígidas de CPU/RAM/Disco, rede isolada) e impõe **TTL (Time-To-Live)** para destruição automática de ambientes efêmeros.

---

## 2. Estrutura de Diretórios do Repositório (`MadeiraHackerSpace/infra`)

```text
infra/
├── README.md
├── docs/
│   ├── MHC_INFRA_CONTEXT.md          # Este arquivo (contexto para IA/Antigravity)
│   └── ARCHITECTURE.md               # Diagramas de rede, VLANs e modelo de ameaças
├── ansible/
│   ├── ansible.cfg
│   ├── inventory/
│   │   └── hosts.yml                 # Nós Debian do MHC (cerne, nodes-lab)
│   ├── group_vars/
│   │   └── all.yml                   # Variáveis globais (pools ZFS, bridges, cotas)
│   └── playbooks/
│       ├── 01-bootstrap-debian.yml   # Hardening base, SSH, Tailscale, firewall
│       ├── 02-setup-incus.yml        # Instalação Incus, storage pools e networks
│       └── 03-deploy-mhc-ctl.yml     # Build/deploy do daemon Go e unit systemd
└── orchestrator/                     # Projeto Go (mhc-ctl & mhc-daemon)
    ├── go.mod
    ├── go.sum
    ├── cmd/
    │   └── mhc-ctl/
    │       └── main.go               # Entrypoint CLI e servidor HTTP/API interna
    ├── internal/
    │   ├── config/
    │   │   └── config.go             # Carregamento de políticas, limites e templates
    │   ├── incusclient/
    │   │   ├── client.go             # Wrapper seguro sobre o SDK oficial do Incus
    │   │   └── lab.go                # Lógica de provisionamento, perfis e snapshots
    │   ├── reaper/
    │   │   └── ttl_reaper.go         # Worker em background que destrói labs expirados
    │   └── api/
    │       ├── handlers.go           # Endpoints REST para self-service dos membros
    │       └── middleware.go         # Autenticação (Tailscale/JWT) e rate-limit
    └── deploy/
        └── mhc-orchestrator.service  # Unit systemd hardened (ProtectSystem=strict)
```

---

## 3. Especificação Técnica da Arquitetura

### 3.1. Isolamento no Incus (Projects & Profiles)

* **Project `default`:** Reservado exclusivamente para infraestrutura permanente do clube (DNS interno, Wiki, Servidor de Counter-Strike, Gitea/mirrors), gerenciado apenas via Ansible/CI.
* **Project `mhc-labs`:** Destinado aos laboratórios efêmeros dos membros. Configurado com limites globais de recursos (`limits.cpu`, `limits.memory`, `limits.instances`).
* **Profile `mhc-sandbox-restricted`:**
  * `security.privileged: "false"`
  * `security.nesting: "false"` (habilitado apenas em templates específicos de Docker/oficinas)
  * `limits.cpu: "2"`
  * `limits.memory: "2GiB"`
  * Rede conectada exclusivamente à bridge isolada `incusbr-labs` (sem acesso à LAN administrativa do clube).

### 3.2. Ciclo de Vida de um Laboratório (TTL Reaper)

Toda instância criada pelo `mhc-ctl` recebe metadados obrigatórios na configuração da instância no Incus (dispensando banco de dados externo complexo na v1):

* `user.mhc.owner`: Identificador do membro (ex.: `@mendsec`).
* `user.mhc.expires_at`: Timestamp Unix (RFC3339) calculado a partir do TTL solicitado (máximo de 24h por padrão).
* `user.mhc.template`: Nome do template usado (ex.: `debian-13-base`, `kali-headless`, `ctf-target-01`).

Um goroutine (`reaper/ttl_reaper.go`) varre o projeto `mhc-labs` a cada 5 minutos, verifica `user.mhc.expires_at` e executa `Stop` + `Delete` nas instâncias vencidas.

---

## 4. Próximos Passos

1. **Playbook Ansible (`02-setup-incus.yml`):** Automatizar a criação do `Project` `mhc-labs`, da bridge isolada `incusbr-labs` (com regras `nftables` bloqueando acesso à LAN interna do clube) e do profile `mhc-sandbox-restricted`.
2. **Subcomandos CLI (`cobra` ou `flag`):** Expandir `cmd/mhc-ctl` para operar tanto como daemon (`mhc-ctl serve`) quanto cliente terminal para os membros (`mhc-ctl lab create`, `mhc-ctl lab list`, `mhc-ctl lab ssh`).
3. **Unit Systemd (`deploy/mhc-orchestrator.service`):** Configurar o serviço rodando sob um usuário dedicado (`mhc-orch`) pertencente exclusivamente ao grupo `incus-admin`, com diretivas de hardening (`NoNewPrivileges=yes`, `ProtectSystem=strict`, `ProtectHome=yes`).
4. **Testes Unitários com Mock:** Criar interface abstrata para o cliente Incus em `internal/incusclient` permitindo testar validações de cota, sanitização de nomes e expiração de TTL sem depender de um daemon Incus ativo no CI.
