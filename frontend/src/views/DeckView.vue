<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { api, type Deck, type DeckCard, type ScryfallCard } from "../api/client";
import CardThumb from "../components/CardThumb.vue";
import DeckWantPanel from "./DeckWantPanel.vue";

const route = useRoute();
const deckId = String(route.params.id);

const deck = ref<Deck | null>(null);
const loading = ref(false);
const error = ref("");
const message = ref("");
const enriching = ref(false);

const editName = ref("");
const editPool = ref<"exclusive" | "shared">("exclusive");
const pasteText = ref("");

const searchQ = ref("");
const results = ref<ScryfallCard[]>([]);
const addSection = ref("mainboard");
const addQuantity = ref(1);
const viewMode = ref<"list" | "grid">("list");
const gridCols = ref<3 | 5>(3);
const groupBy = ref<"section" | "color" | "type" | "cmc">("section");
const sortBy = ref<"name" | "cmc">("name");

const SECTIONS = ["commandante", "mainboard", "sideboard"];

function colorGroup(c: { colors?: string[]; typeLine?: string }) {
  const tl = (c.typeLine || "").toLowerCase();
  if (tl.includes("land")) return "Land";
  const colors = c.colors || [];
  if (colors.length === 0) return "Incolor";
  if (colors.length > 1) return "Multicolor";
  const map: Record<string, string> = { W: "Branco (W)", U: "Azul (U)", B: "Preto (B)", R: "Vermelho (R)", G: "Verde (G)" };
  return map[colors[0]] || colors[0];
}
function typeGroup(c: { typeLine?: string }) {
  const tl = (c.typeLine || "");
  const types = ["Creature", "Instant", "Sorcery", "Artifact", "Enchantment", "Planeswalker", "Land", "Battle"];
  for (const t of types) if (tl.includes(t)) return t;
  return tl ? "Outro" : "Sem tipo";
}
function cmcGroup(c: { cmc?: number | null }) {
  if (c.cmc === undefined || c.cmc === null || Number.isNaN(c.cmc as any)) return "CMC ?";
  const n = Math.floor(Number(c.cmc));
  return `CMC ${n}`;
}
function sortCards<T extends { nameEn?: string; name?: string; cmc?: number | null }>(cards: T[]): T[] {
  return [...cards].sort((a, b) => {
    if (sortBy.value === "cmc") {
      const ca = a.cmc ?? 999;
      const cb = b.cmc ?? 999;
      if (ca !== cb) return ca - cb;
    }
    const na = ((a as any).nameEn || (a as any).name || "").toLowerCase();
    const nb = ((b as any).nameEn || (b as any).name || "").toLowerCase();
    return na.localeCompare(nb);
  });
}

const grouped = computed(() => {
  const cards = sortCards(deck.value?.cards || []);
  const map = new Map<string, DeckCard[]>();
  for (const c of cards) {
    let key = c.section || "mainboard";
    if (groupBy.value === "color") key = colorGroup(c);
    else if (groupBy.value === "type") key = typeGroup(c);
    else if (groupBy.value === "cmc") key = cmcGroup(c);
    if (!map.has(key)) map.set(key, []);
    map.get(key)!.push(c);
  }
  const keys = [...map.keys()].sort((a, b) => {
    if (groupBy.value === "section") {
      const ia = SECTIONS.indexOf(a);
      const ib = SECTIONS.indexOf(b);
      if (ia >= 0 && ib >= 0) return ia - ib;
      if (ia >= 0) return -1;
      if (ib >= 0) return 1;
      return a.localeCompare(b);
    }
    if (groupBy.value === "cmc") {
      const na = a === "CMC ?" ? 999 : Number(a.replace("CMC ", ""));
      const nb = b === "CMC ?" ? 999 : Number(b.replace("CMC ", ""));
      return na - nb;
    }
    return a.localeCompare(b);
  });
  return keys.map((key) => ({ key, cards: map.get(key)! }));
});

async function load() {
  loading.value = true;
  error.value = "";
  try {
    deck.value = await api.getDeck(deckId);
    editName.value = deck.value.name;
    editPool.value = deck.value.pool;
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar deck";
  } finally {
    loading.value = false;
  }
}

async function saveMeta() {
  if (!deck.value || !editName.value.trim()) return;
  try {
    deck.value = await api.updateDeck(deckId, { name: editName.value.trim(), pool: editPool.value });
    message.value = "Deck atualizado";
  } catch (e: any) {
    error.value = e?.message || "erro ao salvar deck";
  }
}

async function replaceText() {
  try {
    deck.value = await api.updateDeck(deckId, { text: pasteText.value });
    pasteText.value = "";
    message.value = "Decklist substituída";
  } catch (e: any) {
    error.value = e?.message || "erro ao substituir decklist";
  }
}

async function search() {
  if (!searchQ.value.trim()) {
    results.value = [];
    return;
  }
  try {
    results.value = (await api.searchCards(searchQ.value.trim())).cards.slice(0, 10);
  } catch (e: any) {
    error.value = e?.message || "erro na busca";
  }
}

async function addCard(card: ScryfallCard) {
  try {
    await api.addDeckCard(deckId, {
      nameEn: card.name,
      quantity: addQuantity.value || 1,
      section: addSection.value,
      imageSmall: card.imageThumb,
      cmc: card.cmc,
      colors: card.colors,
      typeLine: card.typeLine,
    });
    message.value = `${card.name} adicionada`;
    results.value = [];
    searchQ.value = "";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao adicionar carta";
  }
}

async function patchQty(card: DeckCard) {
  try {
    await api.patchDeckCard(deckId, card.id, { quantity: card.quantity });
  } catch (e: any) {
    error.value = e?.message || "erro ao alterar quantidade";
  }
}

async function changeSection(card: DeckCard, event: Event) {
  const section = (event.target as HTMLSelectElement).value;
  try {
    await api.patchDeckCard(deckId, card.id, { section });
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao trocar seção";
  }
}

async function removeCard(card: DeckCard) {
  if (!confirm(`Remover ${card.nameEn} do deck?`)) return;
  try {
    await api.deleteDeckCard(deckId, card.id);
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao remover carta";
  }
}

async function enrichDeckImages() {
  enriching.value = true;
  error.value = "";
  try {
    const res = await api.runEnrichment();
    await load();
    message.value = `Enriquecimento concluído (deck: ${res.decks} cartas resolvidas).`;
  } catch (e: any) {
    error.value = e?.message || "erro ao enriquecer";
  } finally {
    enriching.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="text-sm font-medium text-green-700">Decks</p>
        <h2 class="text-3xl font-bold tracking-tight text-slate-900">{{ deck?.name || "Deck" }}</h2>
      </div>
      <RouterLink to="/decks" class="text-sm font-medium text-green-700 hover:text-green-800">← Decks</RouterLink>
    </div>

    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{{ error }}</div>
    <div v-if="message" class="rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">{{ message }}</div>

    <div v-if="loading" class="py-8 text-sm text-slate-500">Carregando...</div>
    <template v-else-if="deck">
      <div class="grid gap-6 lg:grid-cols-2">
        <UCard>
          <template #header><h3 class="text-base font-semibold text-slate-900">Detalhes</h3></template>
          <div class="flex flex-wrap gap-3">
            <label class="min-w-[180px] flex-1 text-sm text-slate-700">Nome
              <input v-model="editName" data-testid="edit-name" class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
            </label>
            <label class="text-sm text-slate-700">Pool
              <select v-model="editPool" data-testid="edit-pool" class="mt-1 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
                <option value="exclusive">Exclusivo</option>
                <option value="shared">Compartilhado</option>
              </select>
            </label>
          </div>
          <div class="mt-4">
            <UButton color="primary" data-testid="save-meta" @click="saveMeta">Salvar</UButton>
          </div>
          <div class="mt-5 border-t border-slate-100 pt-4">
            <label class="block text-sm text-slate-700">Colar decklist (substitui a lista inteira)
              <textarea v-model="pasteText" data-testid="paste-text" rows="5" class="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-sm"></textarea>
            </label>
            <div class="mt-3"><UButton color="neutral" variant="soft" data-testid="replace-text" @click="replaceText">Substituir lista</UButton></div>
          </div>
        </UCard>

        <UCard>
          <template #header><h3 class="text-base font-semibold text-slate-900">Adicionar carta</h3></template>
          <div class="flex flex-wrap items-end gap-3">
            <label class="min-w-[220px] flex-1 text-sm text-slate-700">Buscar (Scryfall)
              <input v-model="searchQ" data-testid="card-search" placeholder="nome..." class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
            </label>
            <UButton color="neutral" variant="soft" data-testid="card-search-btn" @click="search">Buscar</UButton>
          </div>
          <div class="mt-3 flex flex-wrap items-end gap-3">
            <label class="text-sm text-slate-700">Seção
              <select v-model="addSection" data-testid="add-section" class="mt-1 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
                <option value="commandante">commandante</option>
                <option value="mainboard">mainboard</option>
                <option value="sideboard">sideboard</option>
              </select>
            </label>
            <label class="text-sm text-slate-700">Qtd
              <input type="number" min="1" v-model.number="addQuantity" class="mt-1 w-24 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
            </label>
          </div>
          <ul v-if="results.length" class="mt-3 divide-y divide-slate-100 rounded-xl border border-slate-200">
            <li v-for="(c, i) in results" :key="c.id + c.set + c.collectorNumber" class="flex items-center gap-3 px-3 py-2">
              <CardThumb :src="c.imageThumb" :alt="c.name" :size="32" />
              <span class="flex-1 text-sm text-slate-700">{{ c.name }} · {{ c.set.toUpperCase() }} #{{ c.collectorNumber }}</span>
              <UButton size="xs" color="primary" :data-testid="'add-result-' + i" @click="addCard(c)">Adicionar</UButton>
            </li>
          </ul>
        </UCard>
      </div>

      <div class="flex flex-wrap items-center gap-3">
        <UButton color="neutral" variant="soft" size="sm" data-testid="enrich-deck" :loading="enriching" @click="enrichDeckImages">Atualizar imagens/dados</UButton>
        <span class="text-sm font-medium text-slate-700">Exibição:</span>
        <div class="inline-flex rounded-lg border border-slate-200 bg-white p-1">
          <button type="button" data-testid="view-list" class="rounded-md px-3 py-1.5 text-sm" :class="viewMode === 'list' ? 'bg-green-700 text-white' : 'text-slate-600 hover:bg-slate-50'" @click="viewMode = 'list'">Lista</button>
          <button type="button" data-testid="view-grid" class="rounded-md px-3 py-1.5 text-sm" :class="viewMode === 'grid' ? 'bg-green-700 text-white' : 'text-slate-600 hover:bg-slate-50'" @click="viewMode = 'grid'">Cards</button>
        </div>
        <label v-if="viewMode === 'grid'" class="flex items-center gap-2 text-sm text-slate-700">Por linha
          <select v-model.number="gridCols" data-testid="grid-cols" class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
            <option :value="3">3</option>
            <option :value="5">5</option>
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm text-slate-700">Agrupar
          <select v-model="groupBy" data-testid="group-by" class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
            <option value="section">Seção</option>
            <option value="color">Cor</option>
            <option value="type">Tipo</option>
            <option value="cmc">CMC</option>
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm text-slate-700">Ordenar
          <select v-model="sortBy" data-testid="sort-by" class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
            <option value="name">Nome</option>
            <option value="cmc">CMC</option>
          </select>
        </label>
      </div>

      <UCard v-for="group in grouped" :key="group.key">
        <template #header>
          <h3 class="text-base font-semibold capitalize text-slate-900">{{ group.key }} <span class="text-sm font-normal text-slate-500">({{ group.cards.length }})</span></h3>
        </template>
        <div v-if="viewMode === 'list'" class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
                <th class="px-3 py-3">Img</th>
                <th class="px-3 py-3">Nome</th>
                <th class="px-3 py-3">Qtd</th>
                <th class="px-3 py-3">Seção</th>
                <th class="px-3 py-3"></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="c in group.cards" :key="c.id">
                <td class="px-3 py-2"><CardThumb :src="c.imageSmall" :alt="c.nameEn" :size="32" /></td>
                <td class="px-3 py-2 font-medium text-slate-900">{{ c.nameEn }}</td>
                <td class="px-3 py-2">
                  <input type="number" min="1" v-model.number="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c)" class="w-24 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
                </td>
                <td class="px-3 py-2">
                  <select :value="c.section" :data-testid="'section-' + c.id" @change="changeSection(c, $event)" class="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
                    <option value="commandante">commandante</option>
                    <option value="mainboard">mainboard</option>
                    <option value="sideboard">sideboard</option>
                  </select>
                </td>
                <td class="px-3 py-2">
                  <UButton size="xs" color="error" variant="ghost" :data-testid="'remove-' + c.id" @click="removeCard(c)">Remover</UButton>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="grid gap-4" :class="gridCols === 5 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-5' : 'grid-cols-2 sm:grid-cols-3'">
          <div v-for="c in group.cards" :key="c.id" class="rounded-xl border border-slate-200 bg-white p-2 shadow-sm">
            <div class="aspect-[63/88] overflow-hidden rounded-lg bg-slate-100">
              <img v-if="c.imageSmall" :src="c.imageSmall" :alt="c.nameEn" loading="lazy" class="h-full w-full object-cover" />
              <div v-else class="flex h-full items-center justify-center px-2 text-center text-xs text-slate-500">sem imagem</div>
            </div>
            <div class="mt-2 min-h-[2.5rem] text-sm font-medium leading-tight text-slate-900">{{ c.nameEn }}</div>
            <div class="mt-2 flex items-center gap-2">
              <label class="text-xs text-slate-500">Qtd</label>
              <input type="number" min="1" v-model.number="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c)" class="w-full rounded-lg border border-slate-300 px-2 py-1 text-sm" />
            </div>
            <div class="mt-2">
              <select :value="c.section" :data-testid="'section-' + c.id" @change="changeSection(c, $event)" class="w-full rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs">
                <option value="commandante">commandante</option>
                <option value="mainboard">mainboard</option>
                <option value="sideboard">sideboard</option>
              </select>
            </div>
            <div class="mt-2">
              <UButton size="xs" color="error" variant="ghost" block :data-testid="'remove-' + c.id" @click="removeCard(c)">Remover</UButton>
            </div>
          </div>
        </div>
      </UCard>

      <DeckWantPanel :deck-id="deckId" />
    </template>
  </div>
</template>
