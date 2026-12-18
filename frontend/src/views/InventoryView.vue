<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { api, type InventoryItem, type Location, type ScryfallCard } from "../api/client";
import CardThumb from "../components/CardThumb.vue";

const rows = ref<InventoryItem[]>([]);
const locations = ref<Location[]>([]);
const total = ref(0);
const totalCards = ref(0);
const distinctNames = ref(0);
const loading = ref(false);
const error = ref("");

const q = ref("");
const color = ref("");
const setCode = ref("");
const minQty = ref("");
const maxQty = ref("");
const minCmc = ref("");
const maxCmc = ref("");
const sort = ref("name");
const dir = ref<"asc" | "desc">("asc");

const selected = ref<InventoryItem | null>(null);

// manual add
const showAdd = ref(false);
const addLocationId = ref("");
const searchQ = ref("");
const searchResults = ref<ScryfallCard[]>([]);
const addQty = ref(1);
const addCondition = ref("");
const addLanguage = ref("");
const message = ref("");

let debounceTimer: number | undefined;

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const res = await api.listInventory({
      q: q.value || undefined,
      color: color.value || undefined,
      set: setCode.value || undefined,
      minQty: minQty.value || undefined,
      maxQty: maxQty.value || undefined,
      minCmc: minCmc.value || undefined,
      maxCmc: maxCmc.value || undefined,
      sort: sort.value,
      dir: dir.value,
      page: 1,
      pageSize: 100,
    });
    rows.value = res.items;
    total.value = res.total;
    totalCards.value = res.totalCards;
    distinctNames.value = res.distinctNames;
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar inventário";
  } finally {
    loading.value = false;
  }
}

async function loadLocations() {
  try {
    locations.value = await api.listLocations();
    if (!addLocationId.value && locations.value[0]) addLocationId.value = locations.value[0].id;
  } catch {
    /* ignore */
  }
}

function onSearchInput() {
  window.clearTimeout(debounceTimer);
  debounceTimer = window.setTimeout(() => {
    void load();
  }, 250);
}

function toggleSort(col: string) {
  if (sort.value === col) {
    dir.value = dir.value === "asc" ? "desc" : "asc";
  } else {
    sort.value = col;
    dir.value = "asc";
  }
  void load();
}

function sortMark(col: string) {
  if (sort.value !== col) return "";
  return dir.value === "asc" ? " ▲" : " ▼";
}

async function doSearchCards() {
  if (!searchQ.value.trim()) {
    searchResults.value = [];
    return;
  }
  try {
    const res = await api.searchCards(searchQ.value.trim());
    searchResults.value = res.cards.slice(0, 10);
  } catch (e: any) {
    error.value = e?.message || "erro na busca";
  }
}

async function addManual(card: ScryfallCard) {
  if (!addLocationId.value) {
    error.value = "selecione um local";
    return;
  }
  try {
    await api.addItem(addLocationId.value, {
      setCode: card.set,
      collectorNumber: card.collectorNumber,
      quantity: addQty.value || 1,
      condition: addCondition.value || undefined,
      language: addLanguage.value || undefined,
    });
    message.value = `Adicionado: ${card.name}`;
    searchResults.value = [];
    searchQ.value = "";
    showAdd.value = false;
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao adicionar";
  }
}

async function saveItem(it: InventoryItem) {
  try {
    await api.patchItem(it.id, { quantity: it.quantity, locationId: it.locationId, condition: it.condition, language: it.language });
    message.value = "Item atualizado";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao salvar";
  }
}

async function removeItem(it: InventoryItem) {
  if (!confirm(`Remover ${it.nameEn}?`)) return;
  try {
    await api.deleteItem(it.id);
    selected.value = null;
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao remover (itens importados não podem ser removidos)";
  }
}

onMounted(async () => {
  await Promise.all([loadLocations(), load()]);
});

watch([color, setCode, minQty, maxQty, minCmc, maxCmc], () => {
  void load();
});
</script>

<template>
  <div>
    <div class="header-row">
      <h2>Inventário</h2>
      <button @click="showAdd = !showAdd">+ Adicionar manual</button>
    </div>

    <p class="summary">{{ totalCards }} cartas · {{ distinctNames }} nomes distintos <span v-if="total !== rows.length">(mostrando {{ rows.length }} de {{ total }})</span></p>

    <div v-if="error" class="banner error">{{ error }} <button @click="load">tentar de novo</button></div>
    <div v-if="message" class="banner ok">{{ message }}</div>

    <div v-if="showAdd" class="panel">
      <h3>Adicionar item manual</h3>
      <div class="filters">
        <label>Local
          <select v-model="addLocationId">
            <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
          </select>
        </label>
        <label>Qtd <input type="number" min="1" v-model.number="addQty" style="width:70px" /></label>
        <label>Condição <input v-model="addCondition" placeholder="NM" style="width:80px" /></label>
        <label>Idioma <input v-model="addLanguage" placeholder="EN" style="width:70px" /></label>
      </div>
      <div class="filters">
        <label>Buscar carta (Scryfall)
          <input v-model="searchQ" data-testid="manual-search" placeholder="nome..." />
        </label>
        <button @click="doSearchCards">Buscar</button>
      </div>
      <ul v-if="searchResults.length" class="results">
        <li v-for="c in searchResults" :key="c.id + c.collectorNumber" class="result-row">
          <CardThumb :src="c.imageThumb" :alt="c.name" :size="36" />
          <span class="grow">{{ c.name }} · {{ c.set.toUpperCase() }} #{{ c.collectorNumber }}</span>
          <button @click="addManual(c)">Adicionar</button>
        </li>
      </ul>
    </div>

    <div class="filters">
      <input data-testid="filter-q" v-model="q" @input="onSearchInput" placeholder="Buscar nome..." />
      <select data-testid="filter-color" v-model="color">
        <option value="">Cor (todas)</option>
        <option value="W">W</option><option value="U">U</option><option value="B">B</option>
        <option value="R">R</option><option value="G">G</option><option value="C">Incolor</option><option value="L">Terreno</option>
      </select>
      <input data-testid="filter-set" v-model="setCode" placeholder="Set (ex: lea)" style="width:110px" />
      <input data-testid="filter-minqty" v-model="minQty" placeholder="Qtd min" style="width:80px" />
      <input data-testid="filter-maxqty" v-model="maxQty" placeholder="Qtd max" style="width:80px" />
      <input data-testid="filter-mincmc" v-model="minCmc" placeholder="CMC min" style="width:80px" />
      <input data-testid="filter-maxcmc" v-model="maxCmc" placeholder="CMC max" style="width:80px" />
    </div>

    <div v-if="loading">Carregando...</div>
    <table v-else class="table">
      <thead>
        <tr>
          <th>Img</th>
          <th data-testid="sort-name" class="sortable" @click="toggleSort('name')">Nome (EN){{ sortMark('name') }}</th>
          <th data-testid="sort-color" class="sortable" @click="toggleSort('color')">Cor{{ sortMark('color') }}</th>
          <th data-testid="sort-set" class="sortable" @click="toggleSort('set')">Edição{{ sortMark('set') }}</th>
          <th data-testid="sort-quantity" class="sortable" @click="toggleSort('quantity')">Qtd{{ sortMark('quantity') }}</th>
          <th data-testid="sort-cmc" class="sortable" @click="toggleSort('cmc')">CMC{{ sortMark('cmc') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="it in rows" :key="it.id" @click="selected = it" class="row">
          <td><CardThumb :src="it.imageSmall" :alt="it.nameEn" /></td>
          <td>{{ it.nameEn }}</td>
          <td>{{ (it.colors && it.colors.length ? it.colors.join('') : it.color) || '-' }}</td>
          <td>{{ it.setCode?.toUpperCase() }}</td>
          <td>{{ it.quantity }}</td>
          <td>{{ it.cmc ?? '-' }}</td>
        </tr>
        <tr v-if="rows.length === 0">
          <td colspan="6" class="empty">Nenhuma carta encontrada.</td>
        </tr>
      </tbody>
    </table>

    <div v-if="selected" class="modal" @click.self="selected = null">
      <div class="modal-card">
        <div class="modal-body">
          <img v-if="selected.imageNormal" :src="selected.imageNormal" :alt="selected.nameEn" class="big" />
          <div v-else class="big placeholder-big">sem imagem</div>
          <div class="details">
            <h3>{{ selected.nameEn }}</h3>
            <p><strong>Edição:</strong> {{ selected.setCode?.toUpperCase() }} #{{ selected.collectorNumber }}</p>
            <p><strong>Raridade:</strong> {{ selected.rarity || '-' }}</p>
            <p><strong>CMC:</strong> {{ selected.cmc ?? '-' }}</p>
            <p><strong>Cores:</strong> {{ (selected.colors && selected.colors.length ? selected.colors.join(', ') : selected.color) || '-' }}</p>
            <p><strong>Tipo:</strong> {{ selected.typeLine || '-' }}</p>
            <p><strong>Manual:</strong> {{ selected.manual ? 'sim' : 'não (importado)' }}</p>

            <template v-if="selected.manual">
              <label>Qtd <input type="number" min="1" v-model.number="selected.quantity" /></label>
              <label>Local
                <select v-model="selected.locationId">
                  <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
                </select>
              </label>
              <label>Condição <input v-model="selected.condition" /></label>
              <label>Idioma <input v-model="selected.language" /></label>
              <div class="actions">
                <button @click="saveItem(selected)">Salvar</button>
                <button class="danger" @click="removeItem(selected)">Excluir</button>
              </div>
            </template>
            <div class="actions"><button @click="selected = null">Fechar</button></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.header-row { display:flex; align-items:center; justify-content:space-between; gap:16px; }
.summary { color:#555; margin-top:4px; }
.filters { display:flex; gap:8px; flex-wrap:wrap; margin: 12px 0; align-items:end; }
.filters label { display:flex; flex-direction:column; font-size:12px; gap:2px; }
.table { width:100%; border-collapse: collapse; background:#fff; }
.table th, .table td { padding: 8px; border-bottom: 1px solid #e5e5e5; text-align:left; vertical-align: middle; }
.sortable { cursor:pointer; user-select:none; }
.row { cursor:pointer; }
.row:hover { background:#f3f7f4; }
.empty { color:#666; padding: 16px; }
.banner { padding: 8px 12px; border-radius: 4px; margin: 8px 0; }
.banner.error { background:#fde8e8; color:#8a1c1c; }
.banner.ok { background:#e7f5ec; color:#1f5c37; }
.panel { background:#fff; padding:12px; border:1px solid #ddd; border-radius:6px; margin: 12px 0; }
.results { list-style:none; padding:0; margin:8px 0; }
.result-row { display:flex; gap:8px; align-items:center; padding:6px 0; border-bottom:1px solid #eee; }
.grow { flex:1; }
.modal { position:fixed; inset:0; background:rgba(0,0,0,0.4); display:flex; align-items:center; justify-content:center; padding:16px; }
.modal-card { background:#fff; max-width:900px; width:100%; border-radius:8px; padding:16px; max-height:90vh; overflow:auto; }
.modal-body { display:flex; gap:16px; align-items:flex-start; flex-wrap:wrap; }
.big { width:260px; border-radius:8px; background:#ddd; }
.placeholder-big { height:360px; display:flex; align-items:center; justify-content:center; color:#555; }
.details { flex:1; min-width:240px; display:flex; flex-direction:column; gap:6px; }
.details label { display:flex; flex-direction:column; font-size:12px; gap:2px; max-width:220px; }
.actions { display:flex; gap:8px; margin-top:8px; }
.danger { color:#8a1c1c; }
</style>
