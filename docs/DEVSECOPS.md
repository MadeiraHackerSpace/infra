# DevSecOps, Modelo de Ameaças e Gates de Segurança — MHC-INFRA

Este documento especifica o modelo de ameaças, a matriz de permissões, os controles de hardening e os gates de segurança obrigatórios antes da expansão de código e playbooks.

---

## 1. Modelo de Ameaças (STRIDE adaptado ao Hackerspace)

| Categoria | Ameaça | Vetor / Impacto | Controle Arquitetural |
| :--- | :--- | :--- | :--- |
| **Spoofing** | Forjamento de identidade na API `mhc-ctl` | Envio direto de `Tailscale-User-Login` para `127.0.0.1:8090` ou acesso sem proxy | API escuta exclusivamente em `127.0.0.1:8090`; apenas o proxy reverso autenticado pela malha **Headscale** (`juanfont/headscale`) injeta/sobrescreve o header de identidade. |
| **Tampering** | Alteração de instâncias de outros membros ou do projeto `default` | Chamada `DELETE` ou manipulação direta do socket Incus | `SafeManager` isola o cliente em `UseProject("mhc-labs")` e valida `inst.Config["user.mhc.owner"] == owner` antes de qualquer ação. |
| **Repudiation** | Ações destrutivas ou abuso sem rastreabilidade | Membro alegando não ter criado/destruído lab | Metadados `user.mhc.owner` + logs estruturados do `mhc-orchestrator` via `journald`. |
| **Info Disclosure** | Vazamento de segredos ou IPs reais no GitHub público | Commit acidental de chaves/inventário em `MadeiraHackerSpace/infra` | Separação estrita (`ADR-002`) com `infra-private` + `gitleaks` em pre-commit e CI. |
| **Denial of Service** | Exaustão de RAM/CPU/Disco em mini-PCs | Criação ilimitada de labs ou fork bombs | Cota de **2 labs simultâneos** por membro, profile `mhc-sandbox-restricted` (`2 CPU`, `2GiB RAM`), limites globais no projeto `mhc-labs` e **TTL Reaper** (5 min, máx 24h). |
| **Elevation of Privilege** | Escape de container / acesso `root` ao host | Acesso direto ao `/var/lib/incus/unix.socket` ou `security.privileged=true` | Socket restrito ao grupo `incus-admin` (apenas `mhc-orch`); perfil força `security.privileged=false` e `security.nesting=false`. |

---

## 2. Matriz de Permissões (Menor Privilégio)

| Papel / Identidade | `Project: default` | `Project: mhc-labs` | `/var/lib/incus/unix.socket` | Repositório `infra` | Repositório `infra-private` |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **Membro MHC** | Sem acesso | Criar/Listar/Destruir **próprios** labs via API/CLI | Sem acesso | Leitura / PRs | Sem acesso |
| **Usuário `mhc-orch`** | Sem acesso | Gerenciamento via `mhc-orchestrator` | Acesso (grupo `incus-admin`) | N/A | N/A |
| **Mantenedor / Ops** | Via Ansible/CI | Manutenção e auditoria | Admin (SSH via Headscale) | Merge / Review | Leitura / Escrita (Vault) |

---

## 3. Controles de Hardening

1. **Rede (`nftables` + `incusbr-labs`):**
   - Bridge dedicada `10.130.0.1/24` com NAT para saída à internet.
   - Regra `nftables` (`drop`) bloqueando qualquer encaminhamento de `incusbr-labs` para faixas privadas (`192.168.0.0/16`, `10.0.0.0/8`, `172.16.0.0/12`), impedindo movimentação lateral para a LAN administrativa do clube.
2. **Systemd (`mhc-orchestrator.service`):**
   - Execução sob usuário sem shell (`mhc-orch`, `/usr/sbin/nologin`).
   - Diretivas: `NoNewPrivileges=yes`, `ProtectSystem=strict`, `ProtectHome=yes`, `PrivateTmp=yes`, `PrivateDevices=yes`, `MemoryDenyWriteExecute=yes`, `RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6`, `ReadWritePaths=/var/lib/incus`.
3. **Host Debian (`01-bootstrap-debian.yml`):**
   - `PermitRootLogin no`, `PasswordAuthentication no`, `unattended-upgrades`, `fail2ban` e `nftables` ativo por padrão.

---

## 4. Gates Obrigatórios de CI/CD & Pre-commit

Todo Pull Request em `MadeiraHackerSpace/infra` deverá passar pelos seguintes gates antes do merge:

| Gate | Ferramenta | Escopo |
| :--- | :--- | :--- |
| **Detecção de Segredos** | `gitleaks` | Todo o histórico e diff do PR |
| **Testes & Race Detector** | `go test -v -race ./...` | `orchestrator/` (com mocks, sem daemon Incus) |
| **Análise Estática Go** | `go vet ./...` + `gosec` | `orchestrator/` |
| **Vulnerabilidades de Dependências** | `govulncheck ./...` | `orchestrator/go.mod` |
| **Lint de Infraestrutura** | `ansible-lint` | `ansible/` |
