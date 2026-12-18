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
  <div>
    <p><a href="/decks">← Decks</a></p>
    <h2>{{ deck?.name || "Deck" }}</h2>
    <div v-if="error" class="banner error">{{ error }}</div>
    <div v-if="message" class="banner ok">{{ message }}</div>

    <div v-if="loading">Carregando...</div>
    <template v-else-if="deck">
      <div class="layout">
        <section class="panel">
          <h3>Detalhes</h3>
          <div class="form">
            <label>Nome <input v-model="editName" data-testid="edit-name" /></label>
            <label>Pool
              <select v-model="editPool" data-testid="edit-pool">
                <option value="exclusive">Exclusivo</option>
                <option value="shared">Compartilhado</option>
              </select>
            </label>
            <button data-testid="save-meta" @click="saveMeta">Salvar</button>
          </div>
          <label class="block">Colar decklist (substitui a lista inteira)
            <textarea v-model="pasteText" data-testid="paste-text" rows="5"></textarea>
          </label>
          <button data-testid="replace-text" @click="replaceText">Substituir lista</button>
        </section>

        <section class="panel">
          <h3>Adicionar carta</h3>
          <div class="form">
            <label>Buscar (Scryfall) <input v-model="searchQ" data-testid="card-search" placeholder="nome..." /></label>
            <button data-testid="card-search-btn" @click="search">Buscar</button>
          </div>
          <div class="form">
            <label>Seção
              <select v-model="addSection" data-testid="add-section">
                <option value="commandante">commandante</option>
                <option value="mainboard">mainboard</option>
                <option value="sideboard">sideboard</option>
              </select>
            </label>
            <label>Qtd <input type="number" min="1" v-model.number="addQuantity" style="width: 70px" /></label>
          </div>
          <ul v-if="results.length" class="results">
            <li v-for="(c, i) in results" :key="c.id + c.set + c.collectorNumber" class="result-row">
              <CardThumb :src="c.imageThumb" :alt="c.name" :size="32" />
              <span class="grow">{{ c.name }} · {{ c.set.toUpperCase() }} #{{ c.collectorNumber }}</span>
              <button :data-testid="'add-result-' + i" @click="addCard(c)">Adicionar</button>
            </li>
          </ul>
        </section>
      </div>

      <section v-for="group in grouped" :key="group.key" class="panel section">
        <h3>{{ group.key }} <span class="muted">({{ group.cards.length }})</span></h3>
        <table class="table">
          <thead><tr><th>Img</th><th>Nome</th><th>Qtd</th><th>Seção</th><th></th></tr></thead>
          <tbody>
            <tr v-for="c in group.cards" :key="c.id">
              <td><CardThumb :src="c.imageSmall" :alt="c.nameEn" :size="32" /></td>
              <td>{{ c.nameEn }}</td>
              <td><input type="number" min="1" v-model.number="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c)" style="width: 70px" /></td>
              <td>
                <select :value="c.section" :data-testid="'section-' + c.id" @change="changeSection(c, $event)">
                  <option value="commandante">commandante</option>
                  <option value="mainboard">mainboard</option>
                  <option value="sideboard">sideboard</option>
                </select>
              </td>
              <td><button class="danger" :data-testid="'remove-' + c.id" @click="removeCard(c)">Remover</button></td>
            </tr>
          </tbody>
        </table>
      </section>

      <DeckWantPanel :deck-id="deckId" />
    </template>
  </div>
</template>

<style scoped>
.layout { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; align-items: start; }
@media (max-width: 900px) { .layout { grid-template-columns: 1fr; } }
.panel { background: #fff; border: 1px solid #ddd; border-radius: 6px; padding: 12px; margin-top: 12px; }
.section { margin-top: 16px; }
.form { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 8px; align-items: end; }
.form label, .block { display: flex; flex-direction: column; gap: 2px; font-size: 12px; }
.block { margin-top: 8px; }
textarea { width: 100%; font-family: monospace; resize: vertical; }
.results { list-style: none; padding: 0; margin: 8px 0; }
.result-row { display: flex; gap: 8px; align-items: center; padding: 6px 0; border-bottom: 1px solid #eee; }
.grow { flex: 1; }
.table { width: 100%; border-collapse: collapse; }
.table th, .table td { padding: 6px; border-bottom: 1px solid #e5e5e5; text-align: left; }
.muted { color: #666; font-size: 12px; }
.banner { padding: 8px 12px; border-radius: 4px; margin: 8px 0; }
.banner.error { background:#fde8e8; color:#8a1c1c; }
.banner.ok { background:#e7f5ec; color:#1f5c37; }
.danger { color: #8a1c1c; }
</style>
