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
   - **Prontidão Pós-Quântica (PQC):** KEX híbrido `mlkem768x25519-sha256` (fallback `sntrup761x25519-sha512@openssh.com`), chave de host `Ed25519` (`HostKey /etc/ssh/ssh_host_ed25519_key`) e autenticação de usuário restrita a `ssh-ed25519,sk-ssh-ed25519@openssh.com,rsa-sha2-512,rsa-sha2-256` (bloqueando `ssh-rsa` SHA-1 e ECDSA legado sem causar lockout de admins com chaves RSA-SHA2).
4. **Transporte Headscale & TLS 1.3 (PQC — automação rastreada na Issue #10):**
   - O transporte WireGuard/Noise (`Curve25519`) da malha **Headscale** é um risco monitorado até padronização PQC no protocolo; como mitigação em profundidade contra *harvest-now-decrypt-later*, o proxy reverso de borda (Caddy/Go 1.24+, Issue #10) deve terminar **TLS 1.3 com troca de chaves híbrida `X25519MLKEM768`** sobre a malha antes de encaminhar para `127.0.0.1:8090`.
   - **Verificação operacional pós-deploy:** `openssl s_client -connect <host-headscale>:443 -tls1_3 -brief </dev/null` (confirmar `Protocol version: TLSv1.3` e grupo `X25519MLKEM768`).

---

## 4. Stack AppSec, SAST, SCA, Secrets e SemVer (CI/CD)

Todo Pull Request e push na `main` em `MadeiraHackerSpace/infra` passa pelos seguintes controles sem sobreposição nem infraestrutura dedicada extra:

| Camada | Ferramenta | Escopo / Saída |
| :--- | :--- | :--- |
| **Secret Scanning** | GitHub Secret Scanning + Push Protection + **Gitleaks** | Histórico e diffs em PRs (`.github/workflows/ci-devsecops.yml`) |
| **SAST Profundo** | **GitHub CodeQL** (`go`, `actions`) | Fluxo de dados e vulnerabilidades em Go/Workflows → GitHub Security (`.github/workflows/codeql.yml`) |
| **SAST Rápido (Regras)** | **Semgrep Community Edition** (`p/golang`, `p/security-audit`) | Padrões de segurança em Go/HTTP → SARIF no GitHub Security |
| **SCA & IaC Misconfig** | **Trivy** (`vuln,misconfig`) + **`govulncheck`** + **Dependabot** | Dependências `go.mod`, GitHub Actions e misconfigs Ansible → SARIF + PRs semanais |
| **TDD & Lint** | `go test -v -race -cover ./...`, `go vet`, `ansible-lint` | Qualidade de código e playbooks |
| **Versionamento** | **SemVer** (`vMAJOR.MINOR.PATCH`) | Tags imutáveis para releases do binário `mhc-ctl` |

### Ferramentas Avaliadas e Não Adotadas na v1
- **OWASP DefectDojo** e **OWASP Dependency-Track:** exigem servidores dedicados (bancos de dados + workers) com alto custo de manutenção para uma equipe voluntária. Na v1, o **GitHub Security Tab (SARIF)** já consolida os achados de CodeQL, Semgrep e Trivy, enquanto **Dependabot + `govulncheck` + Trivy** cobrem SCA sem servidor adicional.
- **TruffleHog:** dispensado por redundância com **Gitleaks + GitHub Secret Scanning / Push Protection**.
