# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Usuário principal:** colecionador pessoal de Magic: The Gathering (uso próprio).
- **Contexto:** gerencia a própria coleção física (caixas/pastas), monta decks e decide o que comprar/trocar.
- **Situação de uso:** uso recorrente no computador (app web local), com necessidade de atualizar e consultar a coleção rapidamente.

## Product Purpose

O mtgData ajuda o colecionador a manter o inventário da coleção de Magic espelhando a organização física e a responder, com confiança, “o que falta para este deck?”.
Sucesso significa: encontrar/atualizar cartas com rapidez, importar a coleção sem retrabalho, e obter want lists corretas para orientar compras/trocas.

## Positioning

- App web **local/self-hosted** (Docker), com dados persistidos localmente em JSON (`/data`) — sem depender de serviço hospedado para o acervo.
- Cruza inventário físico + decklists em texto (Moxfield/MTGGoldfish/MTGTop8) com identidade por impressão/oracle (`scryfallId`/`oracleId`) e fallback por nome normalizado para registros legados.
- Want list consolidada por identidade Oracle (uma edição possuída abate a necessidade), com regras explícitas de pool de deck (exclusivo/compartilhado) e tratamento de básicos/tokens.

## Operating Context

- Coleção organizada em **pastas/caixas** (locais) que representam o armazenamento físico.
- Entrada de coleção via **CSV do Delver Lens (padrão LigaMagic)** importado por local.
- Entrada de decks via **texto colado** (decklist).
- Consulta de cartas/imagens via **Scryfall** (com cache local).
- Interface em **PT-BR**.
- Uso principal no navegador em ambiente local (`docker compose`), com frontend e API no mesmo projeto.

## Capabilities and Constraints

### Capacidades confirmadas
- Gerenciar locais/pastas e contagens de cartas.
- Importar CSV Delver Lens por local; adicionar/editar/remover itens manuais.
- Buscar/filtrar/ordenar/paginar inventário; visualizar imagens de cartas.
- Criar/editar/remover decks; colar decklist em texto; editar cartas do deck.
- Calcular want por deck e want geral consolidada; wish lists nomeadas com progresso “tenho/falta”.
- Enriquecimento de dados via Scryfall.

### Constraints e verdades de produto
- Identidade da carta: `scryfallId` (impressão) e `oracleId`; want usa `oracleId` com fallback por nome normalizado até enriquecimento.
- Nome normalizado (caixa/acentos/espaços); carta dupla usa face esquerda (`A // B` -> `A`).
- Pool de deck: `exclusive` soma demanda; `shared` usa máximo entre compartilhados. Want geral = soma(exclusivos) + max(compartilhados) - possuído.
- Básicos/tokens: fora da want de deck/geral por padrão (toggle inclui); wish list sempre conta básicos/tokens.
- Importação substitui apenas a coleção do local selecionado; linhas inválidas geram warning e não abortam.
- Itens importados não são editáveis/excluíveis individualmente (reimportar local); itens manuais são.
- Persistência local em arquivos JSON no diretório de dados (`MTGDATA_DIR`, padrão `/data`).

## Brand Commitments

- Nome do produto: **mtgData**.
- Idioma da interface/conteúdo: **PT-BR**.
- Sem identidade visual/marca formal definida além do nome e do produto existente.

## Evidence on Hand

- Código-fonte do frontend (Vue 3 + TypeScript + Vite + Nuxt UI/Tailwind) e backend (Go).
- `README.md` com funcionalidades, regras de negócio, API e instruções de execução.
- Schema/tipos da API no frontend (`frontend/src/api/client.ts`).
- Não inventar métricas, depoimentos, preços ou claims de marketing não presentes no produto.

## Product Principles

1. **Rapidez no uso diário**: priorizar fluxos curtos para cadastrar, buscar, filtrar e atualizar cartas/decks.
2. **Clareza acima de enfeite**: mostrar estado, origem e progresso (tenho/falta/importado/manual) de forma direta e sem ambiguidade.
3. **Confiabilidade dos dados**: respeitar as regras de identidade/importação/pool; evitar ações que causem perda acidental de contexto.
4. **Organização espelha o físico**: a estrutura de pastas/caixas e a navegação devem refletir como a coleção é guardada.
5. **Evolução incremental**: melhorias de UI devem preservar comportamento e fluxos existentes do colecionador.

## Accessibility & Inclusion

- Nenhum requisito formal de acessibilidade (ex.: WCAG alvo) foi definido ainda.
- Diretriz prática: manter contraste legível, foco visível, alvos clicáveis claros e uso por teclado nos fluxos principais.
