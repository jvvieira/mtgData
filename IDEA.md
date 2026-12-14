# mtgData

Inventário da coleção de Magic: The Gathering com want list automática, rodando
localmente no computador.

## Problema

Gerenciar uma coleção de Magic: The Gathering. As opções atuais são limitadas,
principalmente no gerenciamento e na visualização fácil das informações da
coleção.

Na prática:

- a coleção está organizada fisicamente em caixas e pastas, mas não existe
  inventário digital dela;
- as ferramentas atuais de coleção são voltadas a celular ou não oferecem uma
  versão para computador;
- as ferramentas de deck não cruzam a lista de um deck com a coleção (não têm
  auto-want);
- as ferramentas testadas não apresentam os dados com a ordenação e os filtros
  que fazem sentido para o usuário.

## Solução

Uma aplicação web local que:

- importa coleções e decks exportados de outros aplicativos, em formatos
  comuns (CSV e listas de texto), sem depender de um aplicativo específico;
- importa a coleção por local físico;
- permite criar e editar decks manualmente;
- organiza e confere a coleção espelhando a estrutura de caixas e pastas;
- mostra facilmente quais cartas faltam para completar cada deck (want
  individual) e o que falta no geral (want geral);
- mantém wish lists nomeadas, independentes de qualquer deck.

## Funcionalidades principais (v1)

- Importação de coleção (CSV) por localização, substituindo o conteúdo
  daquele local.
- Cadastro manual de cartas ao inventário pela busca do Scryfall.
- Inventário com busca por nome, filtros e ordenação por Nome (EN), Cor,
  Edição, Quantidade e CMC, com miniaturas das cartas.
- Navegação pela árvore de locais (caixas e pastas) com contagem de cartas.
- Decks com pool exclusiva ou compartilhada, criados por colagem de texto ou
  manualmente (adicionar, alterar e remover cartas).
- Want list por deck e want list geral consolidada.
- Wish lists nomeadas, com a mesma visão de tenho/falta, separadas da want
  geral.
- Imagens das cartas vindas do CDN do Scryfall.
- Tudo subindo com um comando, em Docker.

## Regras de negócio essenciais

- A disponibilidade é por **nome da carta em inglês**; qualquer impressão
  conta. Edição, condição e idioma não afetam a disponibilidade.
- A want individual de um deck ignora os outros decks: ter 1 cópia basta.
- Na want geral, decks de pool **exclusiva** somam demanda (2 decks = 2
  cópias); decks de pool **compartilhada** contam uma única vez.
- Básicos e tokens ficam fora da want por padrão, com opção de incluir.
- Importar um CSV substitui o conteúdo daquele local; itens adicionados
  manualmente são editáveis e excluíveis.
- Imagens não são baixadas: são carregadas por link, com placeholder quando não
  houver imagem ou internet.

## Requisitos técnicos

- Aplicação web de uso pessoal, executada no computador.
- Front-end: Vue.js.
- Back-end: Go, expondo API HTTP.
- Um container por serviço, orquestrados por `docker compose`.
- Armazenamento de dados: arquivos JSON na v1, com troca prevista para
  PostgreSQL quando os dados crescerem.
- Enriquecimento e busca de cartas pela API do Scryfall (CMC, cor, raridade,
  identificação e imagens), com cache local e sem bloquear a importação.

## Fora de escopo (v1)

- Preços e custo estimado da want list.
- Escaneamento de cartas por câmera.
- Aplicativo mobile.
- Multiusuário, login e sincronização em nuvem.
- Validação de legalidade/formato dos decks.
- Importação automática via API de outros aplicativos (a v1 usa texto/arquivo).

## Documentação

- Spec de design: `docs/superpowers/specs/2026-12-13-mtgdata-design.md`
- Workflow do projeto: `WORKFLOW.md`
- Issue do projeto: https://github.com/jvvieira/mtgData/issues/1
