# mtgData

Aplicativo web local para manter o inventário da coleção de Magic: The Gathering
espelhando a organização física (caixas e pastas) e responder "dado este deck, o
que eu ainda não tenho?".

A coleção entra por um export CSV do Delver Lens (padrão LigaMagic) e os decks
por texto colado (Moxfield, MTGGoldfish, MTGTop8). O app cruza os dois por nome
de carta e produz a want list.

## O que faz

- Inventário por locais (caixas/pastas) com contagens (soma de quantidades, inclui descendentes).
- Importação de CSV Delver Lens por local; adição/edição/remoção de itens manuais.
- Busca/filtro/ordenação/paginação do inventário e imagens (Scryfall, cache local).
- Decks por texto colado (nome/pool exclusivo|compartilhado) e edição manual de cartas.
- Want por deck e want geral consolidada por identidade Oracle (`oracle_id`), com fallback por nome para registros legados.
- Wish lists nomeadas com progresso "tenho/falta".

## Regras de negócio

- **Identidade da carta**: itens de inventário e cartas de deck/wish list guardam o `id` da impressão no Scryfall (`scryfallId`, com set/número de colecionador) e o `oracle_id` (`oracleId`); a want usa `oracleId`, então ter a carta em qualquer edição abate a necessidade. Registros antigos sem `oracleId` usam a comparação normalizada por nome até o enriquecimento preencher os IDs (`POST /api/enrichment`).
- **Nome da carta**: comparação normalizada (caixa, acentos, espaços); carta dupla usa a face da esquerda (`A // B` → `A`).
- **Pool de deck**: `exclusive` soma a demanda entre decks; `shared` usa o máximo entre decks compartilhados. Want geral = soma(exclusivos) + max(compartilhados), depois subtrai o que você tem.
- **Básicos/tokens**: por padrão fora da want de decks/geral; toggle `incluir básicos/tokens` os inclui. Wish list sempre conta básicos/tokens.
- **Import**: importa para um local; reimportar no mesmo local substitui apenas a coleção daquele local (outros locais permanecem). Linhas inválidas geram warning e não abortam o lote.
- **Itens manuais**: criados/editados/removidos pela UI/API; itens importados não são editáveis/excluíveis individualmente (reimporte o local).

## Como rodar

Pré-requisitos: Docker e Docker Compose.

```bash
docker compose up --build
```

- Frontend (SPA): `http://localhost:8080`
- Backend (API direta): `http://localhost:8081` (porta interna `8080`)
- Health: `curl http://localhost:8080/api/health` → `{"status":"ok"}`

Os dados persistem em `./data` (montado em `/data` no container).

### Desenvolvimento com live reload (Docker)

O `docker-compose.yml` serve o frontend buildado (nginx), sem hot reload. Para desenvolvimento com live reload:

```bash
docker compose -f docker-compose.dev.yml up
```

- Frontend (Vite HMR): `http://localhost:8080`
- Backend (API): `http://localhost:8081`

Alterações em `frontend/src` recarregam automaticamente (polling habilitado no container).

## Variáveis de ambiente

| Variável | Padrão | Função |
|---|---|---|
| `MTGDATA_DIR` | `/data` | Diretório dos JSONs (`locations.json`, `inventory.json`, `decks.json`, `wishlists.json`, `scryfall_cache.json`) |

## Desenvolvimento

Backend (Go 1.22, stdlib `net/http`):

```bash
cd backend && go run ./cmd/server
cd backend && go test ./...
```

Frontend (Vue 3 + TS + Vite):

```bash
cd frontend && npm install
cd frontend && npm run dev
cd frontend && npm test -- --run
cd frontend && npm run build
```

Sem Go no host:

```bash
docker run --rm -v "$PWD/backend":/src -w /src golang:1.22-alpine go test ./...
```

## Testes e verificação

```bash
cd backend && go test ./...
cd frontend && npm test -- --run
./scripts/smoke-backend.sh
./scripts/smoke-full.sh
./scripts/check-docs.sh
```

## API (resumo)

| Método | Rota | Função |
|---|---|---|
| GET | `/api/health` | health check |
| GET/POST/PATCH/DELETE | `/api/locations...` | locais (árvore, contagens; `?cascade=true` no delete) |
| POST | `/api/locations/{id}/import` | importa CSV Delver Lens (multipart `file`) |
| GET | `/api/inventory` | busca/filtro/ordem/paginação |
| GET | `/api/cards/search?q=` | busca carta no Scryfall |
| POST | `/api/locations/{id}/items` | adiciona item manual |
| PATCH/DELETE | `/api/items/{id}` | edita/remove item manual (importado: 409) |
| GET/POST/PATCH/DELETE | `/api/decks...` | decks e cartas (`text` substitui lista) |
| GET | `/api/decks/{id}/want` | want do deck (`includeBasics=true`) |
| GET | `/api/want` | want geral consolidada |
| GET/POST/PATCH/DELETE | `/api/wishlists...` | wish lists e cartas |
| GET | `/api/wishlists/{id}/want` | want da wish list |
| POST | `/api/enrichment` | força enriquecimento Scryfall |

## Estrutura

```
backend/cmd/server/         entrada do servidor HTTP
backend/internal/api/       handlers/rotas
backend/internal/cardname/  normalização de nomes
backend/internal/decklist/  parser de decklist texto
backend/internal/domain/    modelos
backend/internal/enrich/    enriquecimento Scryfall
backend/internal/importer/  parser CSV Delver Lens
backend/internal/inventory/ busca/filtro/paginação
backend/internal/scryfall/  cliente + cache
backend/internal/store/     persistência JSON atômica
backend/internal/want/      cálculo de want
frontend/                   SPA Vue 3 + TS (nginx)
scripts/                    smoke/checks
docker-compose.yml
```

## Créditos e dados (Credits)

- Dados e imagens de cartas: [Scryfall](https://scryfall.com) (API). Este projeto não é afiliado à Scryfall.
- Magic: The Gathering é © Wizards of the Coast. Este é um projeto de fã, não oficial, conforme a Wizards of the Coast Fan Content Policy.
- CSV de coleção: export do [Delver Lens](https://delverlab.com/).

## Documentação

- Visão do produto e regras de negócio: [`IDEA.md`](IDEA.md)
- Spec da v1: [`docs/superpowers/specs/2026-12-13-mtgdata-design.md`](docs/superpowers/specs/2026-12-13-mtgdata-design.md)
- Plano de implementação: [`docs/superpowers/plans/2026-12-13-mtgdata.md`](docs/superpowers/plans/2026-12-13-mtgdata.md)
- Processo de trabalho: [`WORKFLOW.md`](WORKFLOW.md)
- Acompanhamento: [issue #1 (épico v1)](https://github.com/jvvieira/mtgData/issues/1)

## Fora de escopo (v1)

Preços, escaneamento por câmera, app mobile, multiusuário/login, importação de
deck por URL e validação de legalidade de formato.
