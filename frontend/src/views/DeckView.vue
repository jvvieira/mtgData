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

const editName = ref("");
const editPool = ref<"exclusive" | "shared">("exclusive");
const pasteText = ref("");

const searchQ = ref("");
const results = ref<ScryfallCard[]>([]);
const addSection = ref("mainboard");
const addQuantity = ref(1);

const SECTIONS = ["commandante", "mainboard", "sideboard"];

const grouped = computed(() => {
  const map = new Map<string, DeckCard[]>();
  for (const c of deck.value?.cards || []) {
    const key = c.section || "mainboard";
    if (!map.has(key)) map.set(key, []);
    map.get(key)!.push(c);
  }
  const keys = [...map.keys()].sort((a, b) => {
    const ia = SECTIONS.indexOf(a);
    const ib = SECTIONS.indexOf(b);
    if (ia >= 0 && ib >= 0) return ia - ib;
    if (ia >= 0) return -1;
    if (ib >= 0) return 1;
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

      <UCard v-for="group in grouped" :key="group.key">
        <template #header>
          <h3 class="text-base font-semibold capitalize text-slate-900">{{ group.key }} <span class="text-sm font-normal text-slate-500">({{ group.cards.length }})</span></h3>
        </template>
        <div class="overflow-x-auto">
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
      </UCard>

      <DeckWantPanel :deck-id="deckId" />
    </template>
  </div>
</template>
