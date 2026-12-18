# mtgData

Aplicativo web local para manter o inventário da coleção de Magic: The Gathering
espelhando a organização física (caixas e pastas) e responder "dado este deck, o
que eu ainda não tenho?".

A coleção entra por um export CSV do Delver Lens (padrão LigaMagic) e os decks
por texto colado (Moxfield, MTGGoldfish, MTGTop8). O app cruza os dois por nome
de carta e produz a want list.

## Estado atual

Backend Go (inventário/locais/import, decks/want, wish lists, Scryfall+enrichment, busca/filtro/paginação, itens manuais) e frontend Vue (rotas base, cliente API tipado, tela de inventário com filtros/ordenação/detalhe/ação manual) servidos via Docker Compose (`frontend` em `:8080`, proxy `/api` para backend).

## API

| Método | Rota | Função |
|---|---|---|
| GET | `/api/health` | health check |
| GET | `/api/locations` | lista locais com `directCount` e `totalCount` (inclui descendentes) |
| POST | `/api/locations` | cria local (`name` obrigatório; `type` padrão `outro`) |
| PATCH | `/api/locations/{id}` | renomeia/edita local |
| DELETE | `/api/locations/{id}` | exclui local; `?cascade=true` remove descendentes e itens |
| POST | `/api/locations/{id}/import` | importa CSV Delver Lens (multipart `file`) para o local |
| GET/POST | `/api/decks` | lista/cria decks (`name`, `pool` exclusive|shared, `text?`) |
| GET/PATCH/DELETE | `/api/decks/{id}` | lê/edita/remove deck (`text` no PATCH substitui a lista) |
| POST | `/api/decks/{id}/cards` | adiciona carta ao deck |
| PATCH/DELETE | `/api/decks/{id}/cards/{cardId}` | edita/remove carta do deck |
| GET | `/api/decks/{id}/want` | want do deck (`includeBasics=true` inclui básicos/tokens) |
| GET | `/api/want` | want geral consolidada (pools exclusive/shared) |
| GET/POST | `/api/wishlists` | lista/cria wish lists |
| GET/PATCH/DELETE | `/api/wishlists/{id}` | lê/edita/remove wish list |
| POST | `/api/wishlists/{id}/cards` | adiciona carta à wish list |
| PATCH/DELETE | `/api/wishlists/{id}/cards/{cardId}` | edita/remove carta da wish list |
| GET | `/api/wishlists/{id}/want` | want da wish list (básicos/tokens sempre contam) |
| POST | `/api/enrichment` | enriquece inventário/decks/wish lists via Scryfall (contagens) |
| GET | `/api/inventory` | busca/filtro/ordem/paginação do inventário (`q,color,set,minQty,maxQty,minCmc,maxCmc,sort,dir,page,pageSize`) |
| GET | `/api/cards/search?q=` | busca cartas no Scryfall |
| POST | `/api/locations/{id}/items` | adiciona item manual (enriquecido por set+número) |
| PATCH | `/api/items/{id}` | edita item manual (qty/local/condição/idioma) |
| DELETE | `/api/items/{id}` | remove item manual (importado retorna `409`) |

Regras de locais: a hierarquia é opcional (`parentId`); as contagens somam
quantidades de cartas; excluir um local com cartas (nele ou nos descendentes)
sem `?cascade=true` responde `409`.

Enriquecimento: o import de CSV, a criação/edição de deck (texto) e a inclusão
em wish list disparam resolução em segundo plano; `POST /api/enrichment` força a
execução e retorna contagens. O cache Scryfall persiste em `data/scryfall_cache.json`.

## Como rodar

Pré-requisitos: Docker e Docker Compose.

```bash
docker compose up --build
```

- Frontend (SPA): `http://localhost:8080`
- Backend (API direta): `http://localhost:8081` (porta interna `8080`)

```bash
curl http://localhost:8080/api/health
# {"status":"ok"}
```

Os dados persistem em `./data`, montado em `/data` no container. O diretório é
configurado por `MTGDATA_DIR` (padrão `/data`); cada entidade vive em um arquivo
JSON (`locations.json`, `inventory.json`).

### Testes

```bash
cd backend && go test ./...
cd frontend && npm test -- --run
./scripts/smoke-backend.sh
./scripts/smoke-full.sh
```

O smoke test sobe o backend com Docker Compose, espera o health responder e
derruba os containers ao final. Sem Go instalado no host, os testes podem rodar
no container:

```bash
docker run --rm -v "$PWD/backend":/src -w /src golang:1.22-alpine go test ./...
```

## Estrutura

```
backend/cmd/server/        entrada do servidor HTTP
backend/internal/api/      router e handlers HTTP
backend/internal/cardname/ normalização de nomes de cartas (chave de comparação)
backend/internal/decklist/ parser de listas de deck em texto
backend/internal/domain/   modelos de domínio
backend/internal/enrich/   enriquecimento Scryfall (inventário/decks/wish lists)
backend/internal/importer/ parser do CSV Delver Lens/LigaMagic
backend/internal/inventory/ busca/filtro/ordem/paginação do inventário
backend/internal/scryfall/ cliente Scryfall + cache persistente
backend/internal/store/    persistência JSON com escrita atômica
frontend/                  SPA Vue 3 + TS (Vite) servida por nginx
scripts/smoke-backend.sh   verificação de ponta a ponta do backend
scripts/smoke-full.sh      verificação full-stack (frontend + /api proxy)
docker-compose.yml         orquestração dos serviços
```

## Documentação

- Visão do produto e regras de negócio: [`IDEA.md`](IDEA.md)
- Spec da v1: [`docs/superpowers/specs/2026-12-13-mtgdata-design.md`](docs/superpowers/specs/2026-12-13-mtgdata-design.md)
- Plano de implementação: [`docs/superpowers/plans/2026-12-13-mtgdata.md`](docs/superpowers/plans/2026-12-13-mtgdata.md)
- Processo de trabalho: [`WORKFLOW.md`](WORKFLOW.md)

## Fora de escopo (v1)

Preços, escaneamento por câmera, app mobile, multiusuário/login, importação de
deck por URL e validação de legalidade de formato.
