# Contratos, Clean Architecture e Critérios TDD — `mhc-ctl`

Este documento formaliza as fronteiras de arquitetura, contratos de API/CLI e critérios de aceite TDD do orquestrador `mhc-ctl` antes da implementação de novas funcionalidades.

---

## 1. Camadas (Clean Architecture)

```text
cmd/mhc-ctl/main.go          ──► Entrypoints (CLI + HTTP Server)
        │
        ├── internal/api     ──► Adapters HTTP + Middleware de Identidade (Headscale)
        ├── internal/reaper  ──► Worker periódico de expiração TTL
        │
        ▼
internal/incusclient         ──► Casos de uso (SafeManager) + Porta (InstanceClient)
        │
        ▼
internal/config              ──► Políticas, cotas e templates permitidos
```

### Invariantes Arquiteturais
- **Dependência unidirecional:** Camadas externas (`api`, `reaper`, `cmd`) dependem de `SafeManager`, nunca diretamente do SDK concreto do Incus.
- **Testabilidade sem daemon:** Toda interação com o Incus passa pela interface `InstanceClient`, permitindo testes determinísticos com mocks em memória no CI.

---

## 2. Contratos REST v1 (`127.0.0.1:8090`)

Todos os endpoints `/api/*` exigem o header `Tailscale-User-Login` (propagado pelo proxy reverso da malha **Headscale**). Ausência ou valor vazio retorna `401 Unauthorized`.

| Método & Rota | Autenticação | Request / Parâmetros | Respostas Esperadas |
| :--- | :---: | :--- | :--- |
| `GET /health` | Pública | — | `200 OK` `{"status":"ok","service":"mhc-orchestrator"}` |
| `GET /api/v1/labs` | Obrigatória | Header `Tailscale-User-Login` | `200 OK` Array JSON de `LabInfo` do membro |
| `POST /api/v1/labs` | Obrigatória | `{"name","template","type","ttl_hours"}` | `201 Created` (`LabInfo`) · `400 Bad Request` (template/cota/payload inválido) |
| `DELETE /api/v1/labs/{name}` | Obrigatória | Path `{name}` | `204 No Content` · `403 Forbidden` (outro dono) · `404 Not Found` |

---

## 3. Contratos CLI (`mhc-ctl`)

- `mhc-ctl serve`: Inicia daemon HTTP em `127.0.0.1:8090` + goroutine `TTL Reaper` (intervalo 5 min).
- `mhc-ctl lab list --owner <user>`: Lista instâncias no projeto `mhc-labs`.
- `mhc-ctl lab create --owner <user> --name <nome> [--template debian-13] [--type container] [--ttl 4]`: Provisiona lab aplicando `mhc-sandbox-restricted`.
- `mhc-ctl lab destroy --owner <user> --name <instancia>`: Destrói instância após validar propriedade.
- *Planejado (pós-arquitetura):* `mhc-ctl lab ssh` (via proxy seguro/Headscale, sem expor socket).

---

## 4. Critérios de Aceite TDD (Red → Green → Refactor)

Toda nova feature ou correção deve iniciar com teste que falha cobrindo:
1. **Sanitização de nomes:** remoção de `@`, `_` e caracteres inválidos, respeitando limite de tamanho e prefixo `lab-<owner>-<name>`.
2. **Allowlist de templates:** rejeição imediata de qualquer template fora de `AllowedTemplates`.
3. **Cota por membro:** bloqueio ao atingir `MaxLabsPerUser` (padrão `2`).
4. **Clamp de TTL:** valores `<= 0` ou `> MaxTTL` (`24h`) ajustados para `DefaultTTL` (`4h`).
5. **Isolamento de propriedade:** `DestroyLab` e `DELETE /api/v1/labs/{name}` retornam erro / `403 Forbidden` para não-proprietários.
6. **TTL Reaper:** destruição exclusiva de instâncias com `user.mhc.expires_at < now`, preservando labs ativos.
