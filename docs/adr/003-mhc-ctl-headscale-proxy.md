# ADR-003: Proxy de Segurança `mhc-ctl` em Go com Identidade via Headscale

- **Status:** Aceito
- **Data:** 2026-12-13
- **Issue:** #1

## Contexto

Conceder acesso direto ao Unix socket do Incus (`/var/lib/incus/unix.socket`) equivale a conceder acesso `root` no host Debian (via montagem arbitrária de diretórios ou containers privilegiados). Além disso, o hackerspace prioriza soluções self-hosted e soberania de rede.

## Decisão

1. **Zero exposição do socket:** Apenas o usuário de sistema dedicado `mhc-orch` (membro do grupo `incus-admin`) acessa `/var/lib/incus/unix.socket`, executando o serviço `mhc-orchestrator` com unit systemd hardened (`NoNewPrivileges=yes`, `ProtectSystem=strict`, `ProtectHome=yes`).
2. **Malha VPN e identidade self-hosted:** Utilizar **Headscale** ([`juanfont/headscale`](https://github.com/juanfont/headscale)) como control plane da rede privada do clube, propagando a identidade autenticada do membro para o `mhc-orchestrator` via proxy reverso (`127.0.0.1:8090`).
3. **Políticas obrigatórias:** Toda instância criada pelo `mhc-ctl` é forçada para o projeto `mhc-labs`, recebe obrigatoriamente o profile `mhc-sandbox-restricted` (`security.privileged=false`, `security.nesting=false`, cotas de CPU/RAM) e conecta-se apenas à bridge isolada `incusbr-labs`.

## Consequências

- Membros interagem apenas com a API/CLI autenticada do `mhc-ctl`, nunca com o daemon Incus diretamente.
- Independência de control plane proprietário externo graças ao Headscale.
