# WORKFLOW.md — como o trabalho anda no mtgData

Guia de processo do repositório: como uma ideia vira spec, a spec vira tickets e cada ticket vira um PR. Vale para humanos e agentes. Se o processo real divergir deste documento, atualize o documento — ele é a fonte da verdade do fluxo.

Base: o fluxo de Spec-Driven Development de Matt Pocock
(`grill-with-docs → to-spec → to-tickets → implement → code-review → retro`),
adaptado às skills do Superpowers e ao tamanho deste projeto.

## Princípios

- **A spec é um registro de decisão.** Ela sintetiza o que já foi acordado e não abre novas decisões. Se a spec afirma algo que ninguém decidiu, isso é um defeito.
- **Seams antes da prosa.** Antes de escrever a spec, acorde onde o comportamento será testado. Prefira seams existentes, escolha o seam mais alto possível e busque o menor número de seams — o ideal é um.
- **Fatias verticais.** Cada ticket atravessa todas as camadas necessárias (dados, API, UI, teste) e termina demonstrável ou verificável sozinho. Um ticket é uma bala traçante, não uma lista de passos por camada.
- **TDD sempre.** Teste que falha → implementação mínima → teste que passa → commit. Sem código de produção antes do teste vermelho.
- **Um ticket, um PR.** Branches curtas, PR pequeno, review antes do merge. O PR fecha a issue correspondente.
- **Status é o estado real.** Começou a task? `In progress`. PR pronto? `In review`. Mergeou? `Done`.
- **Contexto limpo.** Descoberta, spec, plano e tickets vivem na mesma sessão. Cada implementação começa em contexto fresco, apontando para a issue e a spec em vez de colar o plano inteiro.
- **Documentação faz parte do pronto.** Mudou comportamento, o README muda no mesmo PR.

## O fluxo

```
ideia → descoberta → spec → plano → tickets → implementação → review → merge → retro
```

| Fase | Responde | Artefato | Gate para avançar |
|---|---|---|---|
| Descoberta | O que queremos e por quê? | Decisões na conversa | Perguntas abertas resolvidas |
| Spec | Qual é o comportamento acordado? | `docs/superpowers/specs/*-design.md` + issue épico | Aprovação explícita da spec |
| Plano | Como o trabalho será fatiado? | `docs/superpowers/plans/*.md` | Aprovação explícita do plano |
| Tickets | O que cada fatia entrega e o que a bloqueia? | Issues no GitHub | Breakdown aprovado |
| Implementação | A fatia funciona? | Código + testes + commit + PR | Testes do ticket verdes |
| Review | Está de acordo com o padrão e com a spec? | Relatório de review no PR | Achados resolvidos |
| Merge | Pode entrar na `main`? | PR mergeado, issue fechada | Suíte completa verde |
| Retro | O ambiente ajudou ou atrapalhou? | Ajustes em skills/docs | Opcional, após sessões difíceis |

## Ciclo de vida da issue

O status vem do campo **nativo** do GitHub (Backlog, Todo, In progress, In review, Done, Not planned, Duplicate). Labels continuam marcando área (`task`, `backend`, `frontend`), não estágio.

| Momento | Status | Como |
|---|---|---|
| Issue criada | Todo | definido na criação |
| Desenvolvimento começa | In progress | movido manualmente antes do primeiro código |
| PR linkado como draft | In progress | automático pelo GitHub |
| PR pronto para review | In review | automático ao marcar ready for review |
| Merge na `main` | Done | automático ao fechar a issue com `Closes #N` |
| Descartado | Not planned | ao fechar como not planned |

O primeiro passo de toda task é mover a issue para `In progress`. O PR usa `Closes #N` no corpo, então o merge fecha a issue como completed — e o GitHub define `Done`.

```bash
# ao começar a task
gh api -X PATCH repos/jvvieira/mtgData/issues/<n> -f status="In progress"

# ao abrir o PR (ou marcar ready for review)
gh api -X PATCH repos/jvvieira/mtgData/issues/<n> -f status="In review"

# após o merge: confirmar o fechamento e o status
gh api repos/jvvieira/mtgData/issues/<n> --jq '"\(.state) \(.status.name)"'

# listar o que está em andamento / em review
gh issue list --repo jvvieira/mtgData --search 'status:"In progress"'
gh issue list --repo jvvieira/mtgData --search 'status:"In review"'
```

> **Armadilha:** aplicar qualquer status de issue aberta em uma issue **fechada** a reabre. Nunca rode `PATCH status` em lote sobre todas as issues; confira `state` antes de tocar no status, e use `status="Done"` apenas para fechar como completed.

Depois do merge, o checklist do épico também muda no mesmo momento: marque `- [x] #N` na issue #1. O épico só fecha quando o checklist estiver completo.

### 1. Descoberta

Converse antes de escrever. Use `brainstorming` para extrair intenção, regras de negócio, limites e alternativas descartadas. Quando uma pergunta só se responde com código, faça um protótipo descartável e registre a decisão.

Termina quando todas as perguntas que mudariam o comportamento têm resposta e o usuário concordou com o rumo.

### 2. Spec

Escreva a spec em `docs/superpowers/specs/YYYY-MM-DD-<topico>-design.md` e registre no épico do GitHub. A spec descreve comportamento: telas, campos, fórmulas, entradas aceitas e limites. Caminhos de arquivo e trechos de código ficam para o plano.

Template mínimo:

```markdown
## Problema
## Solução
## Histórias de usuário
## Decisões de implementação
## Decisões de teste (seams)
## Fora de escopo
## Notas
```

O template é um piso, não um teto. Regras de negócio numeradas, fluxos e critérios de sucesso podem entrar quando ajudarem a remover ambiguidade.

**Gate:** o usuário aprova a spec explicitamente. Nenhum plano ou código de produto antes disso.

### 3. Plano e tickets

Use `writing-plans` para escrever `docs/superpowers/plans/YYYY-MM-DD-<topico>.md`. Cada task do plano declara arquivos, interfaces e o ciclo completo: teste que falha, comando e falha esperada, implementação, comando e sucesso, commit.

Depois quebre o plano em issues, uma por task, com:

- título `[Tn] <resultado>`;
- dependência explícita (`Depende de: #N`) quando houver;
- critérios de aceite verificáveis;
- referência à spec e ao plano.

Tickets que podem começar juntos não recebem dependência artificial. A ordem de execução é a ordem das dependências — para uma cadeia linear, de cima para baixo.

**Gate:** o usuário aprova o plano e o breakdown das issues.

### 4. Implementação

Para cada ticket:

1. Mova a issue para `In progress` e crie a branch a partir da `main`: `feat/<issue>-<slug>`.
2. Escreva o teste que falha e rode para ver a falha certa (feature ausente, não erro de sintaxe).
3. Implemente o mínimo para passar. Refatore com o teste verde.
4. Rode a suíte do projeto, não só o teste novo.
5. Atualize o README se o comportamento mudou.
6. Commit e PR que feche a issue (`Closes #N`); marque o PR como ready for review quando os testes estiverem verdes.

**Gate:** o ticket termina com os critérios de aceite verdes e a suíte inteira verde. Pare e peça o OK antes do próximo ticket.

### 5. Review

Rode `code-review` sobre o diff do PR em dois eixos: **Standards** (o código segue as convenções do repo?) e **Spec** (o código faz o que a issue e a spec pedem?). Corrija os achados em commits no mesmo PR.

**Gate:** nenhum achado aberto e suíte verde.

### 6. Merge e fechamento

Faça merge do PR na `main`. O `Closes #N` fecha a issue como completed e o GitHub define o status `Done`; confirme com `gh api repos/jvvieira/mtgData/issues/<n> --jq .status.name` e marque o item no checklist do épico. O épico só fecha quando todas as tasks estiverem mergeadas e a definição de pronto da v1 for verdadeira.

### 7. Retro

Depois de uma sessão difícil, registre o que o ambiente poderia ter evitado: um comando que faltou, uma convenção não escrita, um seam ruim. Melhore `WORKFLOW.md`, as skills ou os scripts de verificação — não só o código daquela feature.

## Artefatos do repositório

| Caminho | Papel |
|---|---|
| `IDEA.md` | Visão do produto, escopo e regras essenciais |
| `docs/superpowers/specs/` | Specs de design (comportamento acordado) |
| `docs/superpowers/plans/` | Planos de implementação (tasks e testes) |
| GitHub issue épico | Estado da versão, checklist de tasks e decisões |
| Issues `[Tn]` | Tickets executáveis, um por PR |
| `README.md` | Como rodar, regras de negócio e créditos |
| `WORKFLOW.md` | Este processo |

## Convenções de ticket

```markdown
## Objetivo
O comportamento que este ticket entrega.

Parte do épico #1. Depende de: #N.

## Escopo
- Criar/alterar ...

## Contrato
Interfaces, rotas, formatos e regras que o ticket fixa.

## Critérios de aceite (TDD)
- [ ] Teste escrito primeiro e falhando
- [ ] Implementação mínima
- [ ] Teste passando
- [ ] Suíte completa verde
- [ ] Commit ...
```

Labels: `task` sempre; `backend`, `frontend` ou `documentation` conforme a área; `epic` só no épico. Todo trabalho da versão entra no milestone correspondente.

## Branch, commit e PR

- **Branch:** `feat/<issue>-<slug>` (ex.: `feat/2-backend-skeleton`). Correções usam `fix/<issue>-<slug>`.
- **PR:** o que muda, por que, evidência antes/depois (testes e smoke), riscos e `Closes #N`. Inclua a menor evidência visual que mostre o comportamento quando houver UI.
- **Decisão de mão única** (contrato público, migração de dados, troca de persistência) merece destaque no PR; decisões de mão dupla seguem o fluxo normal.

### Commits

Todas as mensagens de commit seguem [Conventional Commits](https://www.conventionalcommits.org/):

```
<tipo>(<escopo opcional>): <descrição>
```

- **Tipos:** `feat`, `fix`, `test`, `refactor`, `docs`, `chore`, `build`, `ci`.
- **Descrição:** inglês, minúscula, imperativo, sem ponto final
  (`feat: atomic json file store`, `test: reject invalid quantity`).
- **Escopo:** opcional, quando ajuda a localizar a área
  (`feat(store): atomic json writes`).
- **Quebra de contrato:** `!` antes dos dois-pontos ou rodapé
  `BREAKING CHANGE: <o que quebrou>`.
- **Granularidade:** um commit por unidade lógica que compila e passa nos testes.

O título do PR pode repetir a intenção do commit principal; o corpo do PR explica o porquê.

## Seams e testes

O seam é o ponto onde o teste observa comportamento externo, não detalhe de implementação.

| Camada | Seam | Teste |
|---|---|---|
| Lógica de domínio | Pacote `backend/internal/<dominio>` | `<arquivo>_test.go` no mesmo pacote |
| Contrato HTTP | `api.NewRouter` com stores temporários | `httptest` em `backend/internal/api/*_test.go` |
| UI | Componente/view Vue | Vitest em `frontend/src/**/*.spec.ts` |
| Fluxo completo | `docker compose` | `scripts/smoke-full.sh` |

Comandos de verificação:

```bash
cd backend && go test ./...
cd frontend && npm test -- --run
./scripts/smoke-full.sh
./scripts/check-docs.sh
```

Teste comportamento: entrada, saída e efeitos observáveis. Evite asserção sobre estrutura interna, mock de si mesmo ou teste que passa sem a feature.

## Definição de pronto

**Ticket:**

- critérios de aceite marcados;
- cada teste novo foi visto falhando antes da implementação;
- suíte backend/frontend verde;
- README atualizado quando o comportamento mudou;
- PR revisado e issue fechada pelo merge, com status `Done`.

**Versão/épico:**

- todas as issues da versão fechadas;
- `docker compose up` sobe o app do zero e o fluxo principal funciona ponta a ponta;
- smoke, docs check e suítes verdes;
- README e `IDEA.md` refletem o que existe.

## Quando encurtar o fluxo

- **Bug reproduzível:** teste que falha primeiro (`systematic-debugging`), correção mínima, PR. Spec só se o comportamento esperado mudar.
- **Mudança de uma sessão:** implemente direto com TDD e PR; pule a spec formal, registrando a decisão na issue.
- **Trabalho de várias sessões:** fluxo completo com spec, plano e tickets.

O corte é por tamanho e risco, nunca por pressa. O gate de aprovação da spec existe para evitar retrabalho, não para burocratizar.

## Anti-padrões

| Sintoma | Prática correta |
|---|---|
| Spec que nomeia arquivo e assinatura | Descreva comportamento; o plano decide o layout |
| Ticket horizontal ("criar todo o backend") | Fatia vertical verificável de ponta a ponta |
| Teste escrito depois da implementação | Escreva o teste, veja falhar, implemente |
| PR que mistura várias tasks | Um ticket, um PR, um objetivo |
| Issue parada em Todo enquanto o código anda | Mova para `In progress` ao começar; `In review` com PR pronto; `Done` no merge |
| Plano colado inteiro no prompt de implementação | Aponte para a issue e a spec; carregue o resto sob demanda |
| README desatualizado "para depois" | Atualize no mesmo PR que muda o comportamento |

## Estado atual

- Spec da v1: `docs/superpowers/specs/2026-12-13-mtgdata-design.md`
- Plano da v1: `docs/superpowers/plans/2026-12-13-mtgdata.md`
- Épico e checklist: https://github.com/jvvieira/mtgData/issues/1
- Execução: inline, uma task por vez, com OK do usuário entre elas.
- Persistência da v1: arquivos JSON; PostgreSQL é evolução, mantendo a API.
