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
const locationId = ref("");
const color = ref("");
const setCode = ref("");
const minQty = ref("");
const maxQty = ref("");
const minCmc = ref("");
const maxCmc = ref("");
const sort = ref("name");
const dir = ref<"asc" | "desc">("asc");

const selected = ref<InventoryItem | null>(null);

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
      locationId: locationId.value || undefined,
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
    error.value = "selecione uma pasta";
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

watch([locationId, color, setCode, minQty, maxQty, minCmc, maxCmc], () => {
  void load();
});
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <p class="text-sm font-medium text-green-700">Coleção</p>
        <h2 class="text-3xl font-bold tracking-tight text-slate-900">Inventário</h2>
        <p class="mt-1 text-sm text-slate-500">{{ totalCards }} cartas · {{ distinctNames }} nomes distintos <span v-if="total !== rows.length">(mostrando {{ rows.length }} de {{ total }})</span></p>
      </div>
      <div class="flex items-center gap-3">
        <RouterLink to="/locations" class="text-sm font-medium text-green-700 hover:text-green-800">Ver pastas →</RouterLink>
        <UButton color="primary" @click="showAdd = !showAdd">+ Adicionar manual</UButton>
      </div>
    </div>

    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
      {{ error }} <button class="ml-2 underline" @click="load">tentar de novo</button>
    </div>
    <div v-if="message" class="rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">{{ message }}</div>

    <UCard v-if="showAdd">
      <template #header>
        <h3 class="text-base font-semibold text-slate-900">Adicionar item manual</h3>
      </template>
      <div class="space-y-4">
        <div class="grid gap-3 sm:grid-cols-4">
          <label class="flex flex-col text-sm text-slate-700">Pasta
            <select v-model="addLocationId" class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
              <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
            </select>
          </label>
          <label class="flex flex-col text-sm text-slate-700">Qtd
            <UInput data-testid="add-qty" type="number" :min="1" v-model.number="addQty" class="mt-1 w-full" />
          </label>
          <label class="flex flex-col text-sm text-slate-700">Condição
            <UInput data-testid="add-condition" v-model="addCondition" placeholder="NM" class="mt-1 w-full" />
          </label>
          <label class="flex flex-col text-sm text-slate-700">Idioma
            <UInput data-testid="add-language" v-model="addLanguage" placeholder="EN" class="mt-1 w-full" />
          </label>
        </div>
        <div class="flex flex-wrap items-end gap-3">
          <label class="flex min-w-[260px] flex-1 flex-col text-sm text-slate-700">Buscar carta (Scryfall)
            <UInput v-model="searchQ" data-testid="manual-search" placeholder="nome..." class="mt-1 w-full" />
          </label>
          <UButton color="neutral" variant="soft" @click="doSearchCards">Buscar</UButton>
        </div>
        <ul v-if="searchResults.length" class="divide-y divide-slate-100 rounded-xl border border-slate-200">
          <li v-for="c in searchResults" :key="c.id + c.collectorNumber" class="flex items-center gap-3 px-3 py-2">
            <CardThumb :src="c.imageThumb" :alt="c.name" :size="36" />
            <span class="flex-1 text-sm text-slate-700">{{ c.name }} · {{ c.set.toUpperCase() }} #{{ c.collectorNumber }}</span>
            <UButton size="xs" color="primary" @click="addManual(c)">Adicionar</UButton>
          </li>
        </ul>
      </div>
    </UCard>

    <UCard>
      <div class="flex flex-wrap gap-3">
        <UInput data-testid="filter-q" v-model="q" @input="onSearchInput" placeholder="Buscar nome..." class="w-56" />
        <select data-testid="filter-location" v-model="locationId" class="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-700">
          <option value="">Pasta (todas)</option>
          <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
        </select>
        <select data-testid="filter-color" v-model="color" class="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-700">
          <option value="">Cor (todas)</option>
          <option value="W">W</option><option value="U">U</option><option value="B">B</option>
          <option value="R">R</option><option value="G">G</option><option value="C">Incolor</option><option value="L">Terreno</option>
        </select>
        <UInput data-testid="filter-set" v-model="setCode" placeholder="Set (ex: lea)" class="w-28" />
        <UInput data-testid="filter-minqty" v-model="minQty" placeholder="Qtd min" class="w-24" />
        <UInput data-testid="filter-maxqty" v-model="maxQty" placeholder="Qtd max" class="w-24" />
        <UInput data-testid="filter-mincmc" v-model="minCmc" placeholder="CMC min" class="w-24" />
        <UInput data-testid="filter-maxcmc" v-model="maxCmc" placeholder="CMC max" class="w-24" />
      </div>

      <div class="mt-4 overflow-x-auto">
        <div v-if="loading" class="py-8 text-sm text-slate-500">Carregando...</div>
        <table v-else class="min-w-full text-sm">
          <thead>
            <tr class="border-b border-slate-200 text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
              <th class="px-3 py-3">Img</th>
              <th data-testid="sort-name" class="cursor-pointer px-3 py-3 select-none" @click="toggleSort('name')">Nome (EN){{ sortMark('name') }}</th>
              <th data-testid="sort-color" class="cursor-pointer px-3 py-3 select-none" @click="toggleSort('color')">Cor{{ sortMark('color') }}</th>
              <th data-testid="sort-set" class="cursor-pointer px-3 py-3 select-none" @click="toggleSort('set')">Edição{{ sortMark('set') }}</th>
              <th data-testid="sort-quantity" class="cursor-pointer px-3 py-3 select-none" @click="toggleSort('quantity')">Qtd{{ sortMark('quantity') }}</th>
              <th data-testid="sort-cmc" class="cursor-pointer px-3 py-3 select-none" @click="toggleSort('cmc')">CMC{{ sortMark('cmc') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="it in rows" :key="it.id" @click="selected = it" class="cursor-pointer hover:bg-slate-50">
              <td class="px-3 py-2"><CardThumb :src="it.imageSmall" :alt="it.nameEn" /></td>
              <td class="px-3 py-2 font-medium text-slate-900">{{ it.nameEn }}</td>
              <td class="px-3 py-2 text-slate-600">{{ (it.colors && it.colors.length ? it.colors.join('') : it.color) || '-' }}</td>
              <td class="px-3 py-2"><span class="inline-flex rounded-full bg-slate-100 px-2 py-0.5 text-xs font-semibold text-slate-600">{{ it.setCode?.toUpperCase() }}</span></td>
              <td class="px-3 py-2 text-slate-700">{{ it.quantity }}</td>
              <td class="px-3 py-2 text-slate-600">{{ it.cmc ?? '-' }}</td>
            </tr>
            <tr v-if="rows.length === 0">
              <td colspan="6" class="px-3 py-8 text-center text-slate-500">Nenhuma carta encontrada.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </UCard>

    <div v-if="selected" class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4" @click.self="selected = null">
      <div class="max-h-[90vh] w-full max-w-4xl overflow-auto rounded-2xl bg-white p-6 shadow-xl">
        <div class="flex flex-col gap-6 md:flex-row">
          <img v-if="selected.imageNormal" :src="selected.imageNormal" :alt="selected.nameEn" class="w-64 rounded-xl bg-slate-100" />
          <div v-else class="flex h-96 w-64 items-center justify-center rounded-xl bg-slate-100 text-sm text-slate-500">sem imagem</div>
          <div class="min-w-0 flex-1 space-y-3">
            <h3 class="text-2xl font-bold text-slate-900">{{ selected.nameEn }}</h3>
            <div class="grid gap-2 text-sm text-slate-700 sm:grid-cols-2">
              <p><span class="text-slate-500">Edição:</span> {{ selected.setCode?.toUpperCase() }} #{{ selected.collectorNumber }}</p>
              <p><span class="text-slate-500">Raridade:</span> {{ selected.rarity || '-' }}</p>
              <p><span class="text-slate-500">CMC:</span> {{ selected.cmc ?? '-' }}</p>
              <p><span class="text-slate-500">Cores:</span> {{ (selected.colors && selected.colors.length ? selected.colors.join(', ') : selected.color) || '-' }}</p>
              <p class="sm:col-span-2"><span class="text-slate-500">Tipo:</span> {{ selected.typeLine || '-' }}</p>
              <p><span class="text-slate-500">Manual:</span> {{ selected.manual ? 'sim' : 'não (importado)' }}</p>
            </div>

            <template v-if="selected.manual">
              <div class="grid gap-3 pt-2 sm:grid-cols-2">
                <label class="text-sm text-slate-700">Qtd <input type="number" min="1" v-model.number="selected.quantity" class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" /></label>
                <label class="text-sm text-slate-700">Pasta
                  <select v-model="selected.locationId" class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
                    <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
                  </select>
                </label>
                <label class="text-sm text-slate-700">Condição <input v-model="selected.condition" class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" /></label>
                <label class="text-sm text-slate-700">Idioma <input v-model="selected.language" class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" /></label>
              </div>
              <div class="flex gap-3 pt-2">
                <UButton color="primary" @click="saveItem(selected)">Salvar</UButton>
                <UButton color="error" variant="soft" @click="removeItem(selected)">Excluir</UButton>
              </div>
            </template>
            <div class="pt-2"><UButton color="neutral" variant="ghost" @click="selected = null">Fechar</UButton></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
