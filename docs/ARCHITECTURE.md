# Arquitetura de Rede, Isolamento e Modelo de Ameaças (MHC-INFRA)

## 1. Topologia de Rede

```text
[Membro MHC via Headscale (juanfont/headscale)]
          │ (HTTPS / Reverse Proxy)
          ▼
┌─────────────────────────────────────────┐
│ Host Debian (mhc-lab-node)              │
│                                         │
│  ┌───────────────────────────────────┐  │
│  │ mhc-orchestrator (127.0.0.1:8090) │  │
│  │ usuário: mhc-orch (grupo incus)   │  │
│  └───────────────┬───────────────────┘  │
│                  │ Unix Socket          │
│                  ▼                      │
│  ┌───────────────────────────────────┐  │
│  │ Incus Daemon                      │  │
│  │  ├── Project: default (infra MHC) │  │
│  │  └── Project: mhc-labs (efêmero)  │  │
│  │       └── bridge: incusbr-labs    │  │
│  │           (10.130.0.1/24 + NAT)   │  │
│  └───────────────────────────────────┘  │
│                                         │
│  nftables: DROP incusbr-labs -> LAN MHC │
└─────────────────────────────────────────┘
```

## 2. Segmentação de Projetos Incus

| Projeto | Finalidade | Gerenciamento | Acesso de Membros |
| :--- | :--- | :--- | :--- |
| `default` | Serviços permanentes do clube (DNS, Wiki, Gitea, CS) | Ansible / CI | Proibido |
| `mhc-labs` | Laboratórios efêmeros e CTFs | `mhc-orchestrator` | Via API/CLI autenticada |

## 3. Modelo de Ameaças e Controles

1. **Acesso direto ao Unix socket do Incus (`/var/lib/incus/unix.socket`)**:
   - *Risco:* Equivale a `root` no host (montagem arbitrária de `/` ou containers privilegiados).
   - *Controle:* Socket restrito ao grupo `incus-admin`; apenas o serviço `mhc-orchestrator` (usuário dedicado `mhc-orch`) possui acesso.
2. **Escapada de container / abuso de recursos**:
   - *Risco:* Fork bombs, consumo excessivo de disco/RAM, `security.privileged=true`.
   - *Controle:* Perfil obrigatório `mhc-sandbox-restricted` com `security.privileged=false`, `security.nesting=false`, cotas de CPU (`2`) e memória (`2GiB`), e limites globais no projeto `mhc-labs`.
3. **Movimentação lateral para a LAN administrativa do clube**:
   - *Risco:* Um laboratório comprometido ou de CTF varrer a rede interna do hackerspace.
   - *Controle:* Bridge dedicada `incusbr-labs` (`10.130.0.0/24`) com regras `nftables` bloqueando encaminhamento para RFC1918/LAN administrativa, permitindo apenas saída NAT para a internet e comunicação intra-lab conforme política.
4. **Abandono de recursos (resource exhaustion)**:
   - *Risco:* Membros criarem instâncias e esquecerem ligadas.
   - *Controle:* TTL máximo de 24h (`DefaultTTL: 4h`), cota de 2 labs simultâneos por membro e *TTL Reaper* executando a cada 5 minutos.
