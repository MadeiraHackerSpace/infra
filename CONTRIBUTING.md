# Contribuindo com o MadeiraHackerSpace / infra

Bem-vindo(a) à infraestrutura aberta do **Madeira Hacker Club (MHC)**! Este projeto segue a cultura de hackerspaces: transparência, autonomia com responsabilidade, documentação antes do código e autodefesa digital.

---

## 1. Fluxo de Contribuição (Arquitetura → TDD → PR)

1. **Discuta antes de codificar:**
   - Dúvidas ou ideias novas de oficinas/CTFs: abra uma tópico em [**Discussions**](https://github.com/MadeiraHackerSpace/infra/discussions).
   - Mudanças estruturais de arquitetura: proponha um **ADR** em `docs/adr/` (veja [docs/adr/README.md](docs/adr/README.md)).
2. **Crie ou assuma uma Issue:**
   - Acompanhe o roadmap no [**MHC Infra Roadmap**](https://github.com/orgs/MadeiraHackerSpace/projects/1).
   - Todo trabalho novo começa na coluna `Architecture / RFC` ou `Backlog (TDD Ready)`.
3. **Desenvolva com TDD + Clean Code + DevSecOps:**
   - Escreva primeiro o teste que falha usando mocks (`InstanceClient`) sem depender de daemon Incus ativo.
   - Garanta que `go test -v -race ./...` e `go vet ./...` passem em `orchestrator/`.
   - **Nunca** inclua IPs reais, chaves, tokens ou inventários de produção — esses dados pertencem exclusivamente ao repositório privado `MadeiraHackerSpace/infra-private`.
4. **Atualize a documentação visual:**
   - Sempre que alterar arquitetura, contratos ou fluxos, mantenha [docs/architecture/index.html](docs/architecture/index.html) sincronizado.
5. **Abra o Pull Request:**
   - Vincule a Issue correspondente (`Closes #<id>`) e aguarde os gates de CI (`gitleaks`, `go test -race`, `gosec`, `govulncheck`, `ansible-lint`).

---

## 2. Padrão para Templates de Oficinas e CTFs

Membros podem propor novos templates para o `AllowedTemplates` do `mhc-ctl` seguindo estas regras:

- **Imagem base explícita e confiável** (ex.: `images:debian/13`, `images:alpine/3.20`).
- **Sem privilégios elevados:** Todo template deve operar sob o perfil `mhc-sandbox-restricted` (`security.privileged=false`). Se uma oficina exigir `security.nesting=true` (ex.: Docker nested), a justificativa de risco deve ser aprovada em revisão `Security Review`.
- **Isolamento de rede:** O laboratório usará exclusivamente a bridge `incusbr-labs` (sem acesso à LAN administrativa do clube).
- **Zero credenciais estáticas:** Senhas padrão fracas ou chaves SSH privadas não devem ser embutidas no repositório público.

---

## 3. Código de Conduta

Respeite o estatuto e o código de conduta do **Madeira Hacker Club** em todas as interações nas Issues, Discussions e Pull Requests.
