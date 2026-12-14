# mtgData — Coleção de Magic com want list automática

**Status:** rascunho para aprovação
**Data:** 2026-12-13

## 1. Ideia

Um aplicativo web de uso pessoal, rodando localmente no computador, que mantém o
inventário da coleção de Magic: The Gathering espelhando a organização física
(caixas e pastas) e responde à pergunta que nenhuma ferramenta atual responde
sozinha: **"dado este deck, o que eu ainda não tenho?"**

A coleção entra por um export CSV do Delver Lens (padrão LigaMagic). Os decks
entram como texto colado (export do Moxfield para Commander; listas do
MTGGoldfish/MTGTop8 para Pauper e Modern). O aplicativo cruza os dois por nome
de carta e produz a want list.

## 2. Problema e motivação

- A coleção existe fisicamente organizada em caixas e pastas, mas não existe
  inventário digital — hoje o usuário não usa nenhum aplicativo para isso.
- Delver Lens só existe para celular; não há versão para computador.
- Moxfield não tem "auto-want": não cruza a lista de um deck com a coleção.
- As ferramentas testadas apresentam a informação de um jeito que não serve;
  ordenação e filtros pelos campos que o usuário usa são requisito, não luxo.
- O objetivo secundário é conferir e organizar a coleção por local físico,
  simulando a estrutura das caixas/pastas no mundo virtual.

## 3. Objetivos

1. Importar o inventário a partir de exports do Delver Lens, associando cada
   arquivo a uma localização física (caixa/pasta).
2. Adicionar cartas manualmente ao inventário, buscando no Scryfall.
3. Visualizar, buscar, ordenar e filtrar o inventário por Nome (EN), Cor,
   Edição, Quantidade e CMC, com imagens das cartas.
4. Navegar pela estrutura física de localizações e ver o que há em cada uma.
5. Criar decks colando listas de texto de Moxfield, MTGGoldfish e MTGTop8, e
   criar/editar decks também manualmente, carta a carta.
6. Manter wish lists nomeadas, separadas dos decks.
7. Gerar a want list de um deck individual.
8. Gerar a want list geral, consolidando todos os decks.
9. Rodar tudo com um comando, em Docker, com persistência local em JSON.

## 4. Não-objetivos (v1)

- Preços, custo total ou integração com marketplaces (LigaMagic, etc.).
- Leitura/escaneamento de cartas por câmera.
- Aplicativo mobile.
- Multiusuário, login, autenticação, sincronização em nuvem.
- Importação automática de decks por URL ou API; v1 aceita texto colado.
- Validação de legalidade/formato dos decks (singleton de Commander, 60 cartas
  de Modern, etc.).

## 5. Anti-objetivos

- Ser um gerenciador de preços ou de vendas.
- Exigir internet para consultar o inventário (Scryfall é enriquecimento, não
  dependência de leitura).
- Perder dados do inventário em uma reimportação (reimportar substitui apenas
  a localização importada).
- Transformar a want list em algo que exija manutenção manual.

## 6. Decisões de tecnologia (fixadas pelo usuário)

- **Frontend:** Vue.js (SPA).
- **Backend:** Go, expondo API HTTP.
- **Execução:** Docker + `docker compose`.
- **Persistência inicial:** arquivos JSON em volume Docker; camada de dados
  isolada para permitir troca por SQLite/bancos depois sem mudar a API.
- **Dados externos:** Scryfall para busca de cartas, enriquecimento (CMC,
  cor, raridade, identificação) e links de imagem do CDN, com cache local dos
  dados (não das imagens).

O layout de arquivos, módulos e a divisão do código são decisão do plano de
implementação, não desta spec.

## 7. Conceitos e entidades

### 7.1 Local (localização física)

Recipiente físico onde cartas ficam guardadas: uma caixa ou uma pasta/binder.
Um local pode conter outros locais (hierarquia opcional), permitindo simular
"caixa → pasta" quando fizer sentido. A posição exata dentro do recipiente
(página, bolso, fileira) **não** é rastreada.

A hierarquia é organizacional. Consequências: importar em um local afeta
apenas os itens diretos dele, nunca os descendentes; as contagens exibidas
incluem os descendentes; e um local só pode ser excluído quando ele e todos os
seus descendentes estão vazios (ou o usuário confirma a remoção em cascata).

Campos: identificador, nome, tipo opcional (`caixa`, `pasta`, `outro`), local
pai opcional, ordem de exibição.

### 7.2 Item de inventário

Uma impressão específica de uma carta em um local.

Campos: nome em inglês, nome em português, sigla da edição, nome da edição
(PT/EN), número na edição, quantidade (≥ 1), condição, idioma, raridade, cor,
CMC (via Scryfall), extras, comentário, local, indicador de "enriquecido".

A mesma impressão pode existir em locais diferentes (itens separados). A mesma
carta pode aparecer em impressões diferentes no mesmo local.

### 7.3 Deck

Campos: identificador, nome, tipo de pool (`exclusiva` | `compartilhada`),
lista de cartas (nome, quantidade, seção de origem), data de criação. As
cartas do deck podem ser adicionadas, alteradas e removidas individualmente
pela interface.

### 7.4 Wish list

Lista de desejos nomeada, independente de qualquer deck. Campos:
identificador, nome, lista de cartas (nome, quantidade), data de criação.
Pode existir mais de uma wish list.

### 7.5 Identidade de carta

A chave de comparação entre coleção e decks é o **nome em inglês normalizado**
(caixa, acentos e espaços normalizados). Edição, número, condição e idioma não
participam da comparação de disponibilidade.

Canonicalização aplicada nos dois lados antes de comparar:

- caixa alta/baixa, acentos, `Æ`/`Ae` e espaços repetidos são normalizados;
- sufixos de exportador (`(SET) 123`, `[SET] 123`, `*F*`, `FOIL`) são
  removidos;
- cartas de face dupla (`A // B`) são consultadas pelo nome completo; se não
  existirem, tenta-se a face frontal;
- quando o Scryfall resolve a carta, o nome canônico dele passa a valer para
  exibição e para o casamento.

Dois nomes que normalizam para a mesma chave são a mesma carta; o primeiro
nome canônico resolvido é usado na apresentação.

## 8. Fluxos funcionais

### 8.1 Importar coleção

1. O usuário cria/escolhe um local.
2. Envia um CSV exportado do Delver Lens no padrão LigaMagic, contendo apenas
   o conteúdo daquele local (o app exporta/importa local por local).
3. O sistema valida o cabeçalho e lê o arquivo como ISO-8859-1.
4. Cada linha vira um item naquele local; linhas com a mesma impressão (sigla +
   número) são somadas.
5. A importação **substitui** todo o conteúdo do local escolhido.
6. O sistema enriquece os itens via Scryfall e mostra um resumo: itens
   importados, cartas sem enriquecimento e avisos.

Colunas usadas do CSV: Edicao (PTBR), Edicao (EN), Edicao (Sigla), Card (PT),
Card (EN), Quantidade, Qualidade, Idioma, Raridade, Cor, Extras, Card #,
Comentario.

Contrato observado em um export real (exemplo versionado em
`docs/samples/delver-lens-ligamagic-sample.csv`):

- arquivo CSV delimitado por vírgula, codificação **ISO-8859-1**, campos com
  vírgula entre aspas;
- cabeçalho exato:
  `"Edicao (PTBR)","Edicao (EN)","Edicao (Sigla)","Card (PT)","Card (EN)",Quantidade,"Qualidade (M NM SP MP HP D)","Idioma (BR EN DE ES FR IT JP KO RU TW)","Raridade (M R U C)","Cor (W U B R G M A L)",Extras,"Card #",Comentario`;
- vocabulários do próprio cabeçalho: qualidade `M NM SP MP HP D`; idioma
  `BR EN DE ES FR IT JP KO RU TW`; raridade `M R U C`; cor
  `W U B R G M A L` (multicor = `M`, incolor/artefato = `A`, terreno = `L`,
  especial = `S`);
- campos opcionais podem vir vazios; `Qualidade`, `Idioma` e `Comentario`
  vieram vazios no exemplo.

### 8.2 Criar e editar deck

1. O usuário informa nome e escolhe o tipo de pool.
2. A lista pode ser adicionada de dois jeitos: colando o texto do export
   (Moxfield/MTGGoldfish/MTGTop8) ou manualmente, carta a carta.
3. Na edição manual, a carta é buscada no Scryfall (autocomplete), informa-se a
   quantidade e a seção; dá para alterar quantidade, trocar de seção e remover
   a carta.
4. Na colagem, o sistema interpreta linhas no formato `N Nome`, tolerando
   sufixos de edição e número (`(SET) 123`, `[SET]`), marcadores de foil e
   cabeçalhos de seção.
5. Seções que contam como demanda: `Commander`, `Mainboard`/`Deck` e
   `Sideboard`. Seções ignoradas: `Maybeboard`, `Considering` e similares.
6. Linhas repetidas para o mesmo nome são somadas.
7. Recolar uma lista em um deck existente substitui a lista anterior.
8. Nomes não encontrados no Scryfall são aceitos como texto, com aviso.

### 8.3 Want list do deck (individual)

Para cada carta do deck: quantidade pedida, quantidade na coleção (soma de
todas as impressões e locais, por nome) e quantidade faltante. Uma carta está
completa quando a coleção tem pelo menos a quantidade pedida. Outros decks não
influenciam este cálculo. A tela mostra o deck completo ou apenas as faltas
(filtro "só faltantes", ligado por padrão).

**Básicos e tokens:** terrenos básicos e tokens ficam fora da want por padrão,
com opção de incluí-los na tela. A identificação usa o Scryfall quando o item
está enriquecido e, como fallback, uma lista de nomes de básicos; tokens são
reconhecidos por serem de edições de tokens ou por virem com a marcação de
token.

### 8.4 Want list geral

Consolida todos os decks não excluídos por nome de carta:

- Demanda dos decks de **pool exclusiva** é somada (dois decks exclusivos que
  pedem 1 cópia exigem 2 cópias).
- Demanda dos decks de **pool compartilhada** conta a maior quantidade pedida
  entre eles uma única vez (dois decks compartilhados que pedem 1 cópia exigem
  1 cópia).
- O total geral é a soma dessas duas parcelas.
- Para cada carta: demanda total, quantidade na coleção, faltante ("tenho 1 de
  2"), e a lista de decks que usam aquela carta com o tipo de pool.

A regra de básicos e tokens é a mesma da want individual: fora por padrão, com
opção de incluir.

### 8.5 Inventário

Tabela de itens com busca por nome e:

- **Ordenação** por Nome (EN), Cor, Edição, Quantidade ou CMC, com direção.
- **Filtros** pelos mesmos campos: cor (seleção), edição (seleção),
  quantidade (faixa) e CMC (faixa).
- Cor: usa o valor do Scryfall quando o item está enriquecido e o valor do CSV
  quando não está. Multicolor (`M`) entra no filtro como "contém" — selecionar
  vermelho mostra também cartas multicolor com vermelho; terrenos (`L`) e
  incolores/artefatos (`A`) têm filtros próprios.
- Totais exibidos: soma de cartas, nomes distintos e cartas por local.

### 8.6 Localizações

Árvore de locais com contagem de cartas por local (incluindo descendentes),
permitindo criar, renomear, reordenar e excluir. Excluir um local com cartas
exige confirmação explícita e remove em cascata os itens dele e dos
descendentes.

### 8.7 Adicionar carta manualmente

Além do CSV, o inventário pode receber cartas manualmente — útil para cartas
novas, compras avulsas ou correções pontuais.

1. O usuário digita o nome e recebe sugestões da busca do Scryfall.
2. Escolhe a impressão exata (edição + número), a quantidade e o local.
3. Condição e idioma são opcionais; o padrão é "não informado".
4. O item já nasce enriquecido com os dados do Scryfall e passa a contar em
   todas as somas de disponibilidade.

### 8.8 Operações do inventário na v1

- Itens **adicionados manualmente** podem ser editados (quantidade, local,
  condição, idioma) e excluídos pela interface.
- Itens **vindos de importação** não são editáveis individualmente; o conteúdo
  do local é substituído pela próxima importação do CSV daquele local (o que
  também apaga itens manuais daquele local).
- Há uma ação global de **reenriquecimento**, que tenta de novo todos os itens
  ainda sem dados do Scryfall (útil após importar sem internet).

### 8.9 Imagens das cartas

As imagens vêm do CDN do Scryfall, usando os links devolvidos no enriquecimento
(`image_uris`); nada é baixado para o volume local.

- Miniatura (`thumb`, 146×204 WEBP) na tabela do inventário e na want list.
- Imagem média (`grid`, 488×680 WEBP) na abertura do detalhe; cartas de face
  dupla mostram as duas faces no detalhe.
- Itens sem imagem (`image_status` `missing`/`placeholder`) ou sem internet
  mostram um placeholder neutro; a imagem nunca bloqueia a tela.
- O detalhe também exibe a impressão (edição, número, raridade e CMC).

### 8.10 Wish lists

Wish list é uma lista de desejos independente de deck — mesma ideia de
"tenho/falta" da want, mas sem pool e sem entrar na want geral.

- Podem existir várias wish lists, cada uma com nome próprio; dá para criar,
  renomear e excluir.
- Cartas entram pela busca do Scryfall, com quantidade; dá para alterar a
  quantidade e remover.
- A visão de cada wish list mostra, por carta: quantidade desejada, quantidade
  na coleção e faltante ("tenho 1 de 2"), com a miniatura da carta.
- Wish lists não interferem em decks nem na want geral.
- Cartas adicionadas explicitamente a uma wish list contam sempre, inclusive
  terrenos básicos e tokens.

## 9. Regras de negócio

- **RN1.** Disponibilidade é por nome (EN); qualquer impressão conta.
- **RN2.** Want individual considera apenas a coleção; ignora outros decks.
- **RN3.** Pool exclusiva soma demanda entre decks; pool compartilhada conta a
  maior demanda entre decks compartilhados uma única vez.
- **RN4.** A quantidade "que tenho" é a soma de todas as cópias da carta em
  todos os locais.
- **RN5.** Importar um CSV substitui o conteúdo daquela localização apenas.
- **RN6.** Itens sem enriquecimento não bloqueiam nada e aparecem por último em
  ordenações por CMC.
- **RN7.** Condição e idioma não afetam disponibilidade.
- **RN8.** Deck excluído não entra na want geral.
- **RN9.** Quantidades são inteiras e positivas; importação de quantidade zero
  ou inválida é rejeitada com aviso por linha.
- **RN10.** Terrenos básicos e tokens não entram na want por padrão; incluir é
  uma opção por consulta.
- **RN11.** A coleção é da ordem de 5.000 a 20.000 cartas; o inventário precisa
  se manter utilizável nessa escala.
- **RN12.** Item adicionado manualmente é enriquecido na hora (dados do
  Scryfall) e conta como qualquer outro na disponibilidade.
- **RN13.** Só itens manuais são editáveis/excluíveis; reimportar um local
  substitui todo o conteúdo dele, incluindo itens manuais ali adicionados.
- **RN14.** Imagens são carregadas do CDN do Scryfall por link; não há cópia
  local. Sem imagem ou sem internet, exibe-se placeholder.
- **RN15.** Wish lists são independentes: não entram na want geral nem mudam a
  demanda de decks.
- **RN16.** Cartas postas explicitamente numa wish list contam sempre,
  inclusive básicos e tokens.
- **RN17.** Deck pode ser editado carta a carta; colar uma lista nova substitui
  a lista inteira do deck.

## 10. Arquitetura básica

```
 navegador
    │  HTTP (SPA Vue)
    ▼
 frontend (build estático servido por nginx no container)
    │  /api/*
    ▼
 backend Go (API HTTP, regras de negócio)
    │                         └──► Scryfall API (enriquecimento, com cache)
    ▼
 volume Docker com arquivos JSON
   (locais, itens de inventário, decks, cache Scryfall)
```

- **Frontend** consome a API; em desenvolvimento usa proxy para o backend.
- **Backend** concentra parsing, casamento por nome, cálculo de want e acesso
  aos dados; não há lógica de negócio no front.
- **Persistência** em arquivos JSON com escrita atômica; uma única instância do
  backend. A forma dos dados fica atrás de uma camada de repositório. A escala
  esperada (5k–20k cartas, alguns decks) cabe em arquivos JSON; a listagem do
  inventário precisa suportar paginação/virtualização na interface.
- **Scryfall** é consultado **carta a carta** durante e após a importação, e
  também na busca manual de cartas, com cache local e respeitando o limite de
  requisições do serviço. O enriquecimento roda em segundo plano: a importação
  responde assim que os itens brutos entram, e o inventário já fica utilizável. Sem internet, o app
  continua lendo e calculando com o que já tem em cache; os itens novos ficam
  pendentes até o reenriquecimento.

### 10.1 Superfície da API (inicial)

| Método | Rota | Função |
|---|---|---|
| GET/POST | `/api/locations` | listar/criar locais |
| PATCH/DELETE | `/api/locations/{id}` | editar/excluir local |
| POST | `/api/locations/{id}/import` | importar CSV para o local |
| GET | `/api/cards/search?q=` | busca de cartas/impressões no Scryfall |
| POST | `/api/locations/{id}/items` | adicionar item manualmente |
| PATCH/DELETE | `/api/items/{id}` | editar/excluir item manual |
| GET | `/api/inventory` | listar/buscar/filtrar/ordenar itens |
| GET/POST | `/api/decks` | listar/criar decks |
| PATCH/DELETE | `/api/decks/{id}` | editar/excluir deck |
| POST | `/api/decks/{id}/cards` | adicionar carta ao deck |
| PATCH/DELETE | `/api/decks/{id}/cards/{cardId}` | editar/remover carta do deck |
| GET/POST | `/api/wishlists` | listar/criar wish lists |
| PATCH/DELETE | `/api/wishlists/{id}` | renomear/excluir wish list |
| POST | `/api/wishlists/{id}/cards` | adicionar carta à wish list |
| PATCH/DELETE | `/api/wishlists/{id}/cards/{cardId}` | editar/remover carta |
| GET | `/api/decks/{id}/want` | want do deck |
| GET | `/api/want` | want geral |
| POST | `/api/enrichment` | reenriquecer itens pendentes |

A API responde JSON. Erros de validação retornam mensagens por linha/campo.
Detalhes de contratos (payloads, códigos) são do plano.

## 11. Decisões tomadas por mim (revisáveis)

1. Locais têm hierarquia opcional (pai), com tipo `caixa`/`pasta`/`outro`.
2. Importação substitui o conteúdo do local (não soma ao existente).
3. Mesma impressão repetida no CSV é somada.
4. Condição e idioma não restringem disponibilidade.
5. Sideboard conta como demanda; Maybeboard/Considering não.
6. Recolar lista substitui a lista inteira do deck; com a edição manual
   disponível, dá para ajustar carta a carta depois.
7. Ordenação é por uma coluna por vez, com alternância de direção.
8. Cartas sem enriquecimento são mantidas e sinalizadas.
9. Deck não tem campo de formato na v1 (só nome e pool).
10. Patrimônio de cartas e tokens entra no inventário como qualquer carta.
11. Não há CRUD de item na v1; excluir local com cartas pede confirmação e
    remove em cascata; reenriquecimento é uma ação global.
12. Importar em um local nunca toca nos descendentes; contagens somam
    descendentes.
13. Canonicalização de nomes como descrita em 7.5 (faces duplas, acentos,
    sufixos de exportador).
14. Cor exibida/filtrada usa Scryfall quando disponível, CSV como fallback;
    filtro de cor é "contém".
15. O exemplo real de export fica versionado em
    `docs/samples/delver-lens-ligamagic-sample.csv` e serve de fixture.
16. O CSV de cada local é gerado no próprio Delver Lens, exportando apenas o
    conteúdo daquele local.
17. Scryfall é consultado carta a carta, em segundo plano, com cache; a
    importação não espera o enriquecimento terminar.
18. Básicos e tokens ficam fora da want por padrão, com opção de incluir.
19. Com 5k–20k cartas, a interface do inventário usa paginação/virtualização;
    os arquivos JSON permanecem viáveis.
20. A adição manual usa a busca do Scryfall (autocomplete + escolha da
    impressão); a API do Moxfield fica fora da v1.
21. Itens manuais são editáveis e excluíveis; itens importados não são — a
    reimportação do local é a forma de alterá-los.
22. Reimportar um local apaga também os itens manuais daquele local.
23. Imagens vêm do CDN do Scryfall por link (`thumb` na tabela/want, `grid` no
    detalhe); não são baixadas, e há placeholder quando faltam.
24. O detalhe exibe edição, número, raridade e CMC junto da imagem.
25. Podem existir várias wish lists nomeadas; elas ficam separadas da want
    geral.
26. Deck pode ser criado/editado manualmente com busca no Scryfall; colar
    texto continua disponível e substitui a lista inteira.
27. Itens de wish list não têm pool e contam sempre, inclusive básicos/tokens.

## 12. Critérios de sucesso (v1)

- Subir o app com `docker compose up` e ter os dados persistindo entre reinícios.
- Importar o export de um local do Delver Lens em menos de um minuto (itens
  brutos disponíveis; enriquecimento segue em segundo plano).
- Criar um deck colando uma lista do Moxfield e ver as faltas sem editar nada.
- Criar um deck manualmente, adicionando/alterando/removendo cartas pela busca,
  e ver a want atualizar.
- Manter duas wish lists nomeadas e ver tenho/falta em cada uma sem que elas
  entrem na want geral.
- Dois decks exclusivos disputando a mesma carta geram "tenho 1 de 2" na want
  geral; dois decks compartilhados geram "tenho 1 de 1".
- Encontrar uma carta no inventário por busca, filtrando por cor/edição e
  ordenando por CMC, com a coleção na escala de milhares de cartas.
- Navegar por caixa/pasta e ver a contagem de cartas em cada local.
- Adicionar uma carta manualmente pela busca do Scryfall (impressão,
  quantidade e local), editá-la e excluí-la.
- Ver a miniatura da carta no inventário e na want, e a imagem maior no
  detalhe, com placeholder quando não houver imagem.
- Básicos e tokens ausentes não aparecem na want até serem incluídos pela opção.

## 13. Evolução prevista (fora da v1)

- Preço e custo estimado da want list (LigaMagic/Scryfall).
- Armazenamento local opcional de imagens para uso offline.
- Colar texto em wish lists e importar deck por arquivo/URL.
- Troca da persistência JSON por SQLite mantendo a API.
- Alocação de cópias e prioridade entre decks exclusivos.
