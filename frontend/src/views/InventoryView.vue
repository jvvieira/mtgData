<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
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
const page = ref(1);
const pageSize = ref(100);
const PAGE_SIZES = [9, 12, 20, 50, 100, 200];

const selected = ref<InventoryItem | null>(null);

const showAdd = ref(false);
const addLocationId = ref("");
const searchQ = ref("");
const searchResults = ref<ScryfallCard[]>([]);
const addQty = ref(1);
const addCondition = ref("");
const addLanguage = ref("");
const message = ref("");
const viewMode = ref<"list" | "grid">("list");
const gridCols = ref<3 | 4 | 5>(3);
const groupBy = ref<"none" | "color" | "type" | "cmc" | "set">("none");
const sortBy = ref<"name" | "cmc" | "collector">("name");

function colorGroup(c: { colors?: string[]; typeLine?: string; color?: string }) {
  const tl = (c.typeLine || "").toLowerCase();
  if (tl.includes("land") || c.color === "L") return "Land";
  const colors = c.colors && c.colors.length ? c.colors : (c.color && c.color !== "M" && c.color !== "C" && c.color !== "L" ? [c.color] : []);
  if (c.color === "C" || colors.length === 0) return c.color === "C" ? "Incolor" : (c.color === "M" ? "Multicolor" : "Incolor");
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
  return `CMC ${Math.floor(Number(c.cmc))}`;
}
function compareCollector(a?: string, b?: string) {
  const parse = (v?: string) => {
    const s = (v || "").trim();
    const m = s.match(/^(\d+)(.*)$/);
    return { n: m ? parseInt(m[1], 10) : Number.MAX_SAFE_INTEGER, sfx: (m ? m[2] : s).toLowerCase(), raw: s.toLowerCase() };
  };
  const pa = parse(a);
  const pb = parse(b);
  if (pa.n !== pb.n) return pa.n - pb.n;
  if (pa.sfx !== pb.sfx) return pa.sfx.localeCompare(pb.sfx);
  return pa.raw.localeCompare(pb.raw);
}
const sortedRows = computed(() => {
  const cards = [...rows.value];
  return cards.sort((a, b) => {
    if (sortBy.value === "cmc") {
      const ca = a.cmc ?? 999; const cb = b.cmc ?? 999;
      if (ca !== cb) return ca - cb;
    }
    if (sortBy.value === "collector") {
      const sc = (a.setCode || "").localeCompare(b.setCode || "");
      if (sc !== 0) return sc;
      const cc = compareCollector(a.collectorNumber, b.collectorNumber);
      if (cc !== 0) return cc;
    }
    return (a.nameEn || "").localeCompare(b.nameEn || "");
  });
});
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)));
const pageStart = computed(() => (total.value === 0 ? 0 : (page.value - 1) * pageSize.value + 1));
const pageEnd = computed(() => Math.min(total.value, page.value * pageSize.value));

const grouped = computed(() => {
  const cards = sortedRows.value;
  if (groupBy.value === "none") return [{ key: "", cards }];
  const map = new Map<string, InventoryItem[]>();
  for (const c of cards) {
    let key = "";
    if (groupBy.value === "color") key = colorGroup(c);
    else if (groupBy.value === "type") key = typeGroup(c);
    else if (groupBy.value === "cmc") key = cmcGroup(c);
    else if (groupBy.value === "set") key = (c.setCode || "—").toUpperCase();
    if (!map.has(key)) map.set(key, []);
    map.get(key)!.push(c);
  }
  const keys = [...map.keys()].sort((a,b) => {
    if (groupBy.value === "cmc") {
      const na = a === "CMC ?" ? 999 : Number(a.replace("CMC ",""));
      const nb = b === "CMC ?" ? 999 : Number(b.replace("CMC ",""));
      return na-nb;
    }
    return a.localeCompare(b);
  });
  return keys.map((key) => ({ key, cards: map.get(key)! }));
});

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
      page: page.value,
      pageSize: pageSize.value,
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

function resetPage() {
  page.value = 1;
}

function onSearchInput() {
  resetPage();
  window.clearTimeout(debounceTimer);
  debounceTimer = window.setTimeout(() => {
    void load();
  }, 250);
}

function toggleSort(col: string) {
  resetPage();
  if (sort.value === col) {
    dir.value = dir.value === "asc" ? "desc" : "asc";
  } else {
    sort.value = col;
    dir.value = "asc";
  }
  void load();
}

function goToPage(n: number) {
  if (n < 1 || n > totalPages.value || n === page.value) return;
  page.value = n;
  void load();
}

function changePageSize() {
  resetPage();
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
      scryfallId: card.id,
      oracleId: card.oracleId,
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
  resetPage();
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

      <div class="mt-4 flex flex-wrap items-center gap-3">
        <span class="text-sm font-medium text-slate-700">Exibição:</span>
        <div class="inline-flex rounded-lg border border-slate-200 bg-white p-1">
          <button type="button" data-testid="view-list" class="rounded-md px-3 py-1.5 text-sm" :class="viewMode === 'list' ? 'bg-green-700 text-white' : 'text-slate-600 hover:bg-slate-50'" @click="viewMode = 'list'">Lista</button>
          <button type="button" data-testid="view-grid" class="rounded-md px-3 py-1.5 text-sm" :class="viewMode === 'grid' ? 'bg-green-700 text-white' : 'text-slate-600 hover:bg-slate-50'" @click="viewMode = 'grid'">Cards</button>
        </div>
        <label v-if="viewMode === 'grid'" class="flex items-center gap-2 text-sm text-slate-700">Por linha
          <select v-model.number="gridCols" data-testid="grid-cols" class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
            <option :value="3">3</option>
            <option :value="4">4</option>
            <option :value="5">5</option>
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm text-slate-700">Agrupar
          <select v-model="groupBy" data-testid="group-by" class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
            <option value="none">Nenhum</option>
            <option value="color">Cor</option>
            <option value="type">Tipo</option>
            <option value="cmc">CMC</option>
            <option value="set">Edição</option>
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm text-slate-700">Ordenar
          <select v-model="sortBy" data-testid="sort-by" class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
            <option value="name">Nome</option>
            <option value="cmc">CMC</option>
            <option value="collector">Número da carta</option>
          </select>
        </label>
      </div>

      <div class="mt-4">
        <div v-if="loading" class="py-8 text-sm text-slate-500">Carregando...</div>
        <template v-else>
          <div v-for="(group, gi) in grouped" :key="group.key || 'all-'+gi" class="mb-6 last:mb-0">
            <h4 v-if="group.key" class="mb-2 text-sm font-semibold text-slate-700">{{ group.key }} <span class="font-normal text-slate-500">({{ group.cards.length }})</span></h4>
            <div v-if="viewMode === 'list'" class="overflow-x-auto">
              <table class="min-w-full text-sm">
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
                  <tr v-for="it in group.cards" :key="it.id" @click="selected = it" class="cursor-pointer hover:bg-slate-50">
                    <td class="px-3 py-2"><CardThumb :src="it.imageSmall" :alt="it.nameEn" /></td>
                    <td class="px-3 py-2 font-medium text-slate-900">{{ it.nameEn }}</td>
                    <td class="px-3 py-2 text-slate-600">{{ (it.colors && it.colors.length ? it.colors.join('') : it.color) || '-' }}</td>
                    <td class="px-3 py-2"><span class="inline-flex rounded-full bg-slate-100 px-2 py-0.5 text-xs font-semibold text-slate-600">{{ it.setCode?.toUpperCase() }}</span></td>
                    <td class="px-3 py-2 text-slate-700">{{ it.quantity }}</td>
                    <td class="px-3 py-2 text-slate-600">{{ it.cmc ?? '-' }}</td>
                  </tr>
                  <tr v-if="group.cards.length === 0">
                    <td colspan="6" class="px-3 py-8 text-center text-slate-500">Nenhuma carta encontrada.</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-else class="grid gap-4" :class="gridCols === 5 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-5' : gridCols === 4 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4' : 'grid-cols-2 sm:grid-cols-3'">
              <button v-for="it in group.cards" :key="it.id" type="button" class="rounded-xl border border-slate-200 bg-white p-2 text-left shadow-sm hover:border-green-300" @click="selected = it">
                <div class="aspect-[63/88] overflow-hidden rounded-lg bg-slate-100">
                  <img v-if="it.imageSmall || it.imageNormal" :src="it.imageSmall || it.imageNormal" :alt="it.nameEn" loading="lazy" class="h-full w-full object-cover" />
                  <div v-else class="flex h-full items-center justify-center px-2 text-center text-xs text-slate-500">sem imagem</div>
                </div>
                <div class="mt-2 min-h-[2.5rem] text-sm font-medium leading-tight text-slate-900">{{ it.nameEn }}</div>
                <div class="mt-1 flex items-center justify-between gap-2 text-xs text-slate-600">
                  <span class="inline-flex rounded-full bg-slate-100 px-2 py-0.5 font-semibold text-slate-600">{{ it.setCode?.toUpperCase() }}</span>
                  <span>Qtd {{ it.quantity }}</span>
                </div>
                <div class="mt-1 text-xs text-slate-500">CMC {{ it.cmc ?? '-' }} · {{ (it.colors && it.colors.length ? it.colors.join('') : it.color) || '-' }}</div>
              </button>
              <div v-if="group.cards.length === 0" class="col-span-full px-3 py-8 text-center text-sm text-slate-500">Nenhuma carta encontrada.</div>
            </div>
          </div>
        </template>
      </div>

      <div v-if="total > 0" class="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-4 text-sm text-slate-600" data-testid="pagination">
        <div class="flex items-center gap-2">
          <span>Mostrando {{ pageStart }}–{{ pageEnd }} de {{ total }}</span>
          <label class="flex items-center gap-1">por página
            <select v-model.number="pageSize" data-testid="page-size" class="rounded-lg border border-slate-300 bg-white px-2 py-1 text-sm" @change="changePageSize">
              <option v-for="size in PAGE_SIZES" :key="size" :value="size">{{ size }}</option>
            </select>
          </label>
        </div>
        <div class="flex items-center gap-2">
          <UButton color="neutral" variant="soft" size="xs" data-testid="page-prev" :disabled="page <= 1" @click="goToPage(page - 1)">Anterior</UButton>
          <span data-testid="page-indicator">Página {{ page }} de {{ totalPages }}</span>
          <UButton color="neutral" variant="soft" size="xs" data-testid="page-next" :disabled="page >= totalPages" @click="goToPage(page + 1)">Próxima</UButton>
        </div>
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
