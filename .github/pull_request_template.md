## Descrição

Resumo claro das mudanças e motivação.

Closes #

## Tipo de mudança
- [ ] Correção de bug (`fix`)
- [ ] Nova funcionalidade (`feat`)
- [ ] Segurança / DevSecOps (`sec` / `ci`)
- [ ] Documentação / Arquitetura (`docs`)

## Checklist DevSecOps & TDD
- [ ] Nenhum IP interno, segredo, token ou chave privada incluído (`gitleaks` verde)
- [ ] Alterações em `orchestrator/` cobertas por testes TDD (`go test -v -race ./...` + `golangci-lint`)
- [ ] Alterações em `ansible/` validadas com `ansible-lint`
- [ ] Nenhum template de lab solicita `security.privileged=true`
- [ ] Diagrama `docs/architecture/index.html` atualizado (se houve mudança arquitetural)
