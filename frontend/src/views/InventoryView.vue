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
const selectedFaceIndex = ref(0);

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
      const ca = a.cmc ?? 999;
      const cb = b.cmc ?? 999;
      if (ca !== cb) return ca - cb;
      return (a.nameEn || "").localeCompare(b.nameEn || "");
    }
    if (sortBy.value === "collector") {
      const sc = (a.setCode || "").localeCompare(b.setCode || "");
      if (sc !== 0) return sc;
      const cc = compareCollector(a.collectorNumber, b.collectorNumber);
      if (cc !== 0) return cc;
      return (a.nameEn || "").localeCompare(b.nameEn || "");
    }
    // name (default): preserve API order when API is already sorting by a header field
    // other than name/cmc/collector to avoid overriding intentional server sort.
    if (sort.value !== "name" && sort.value !== "cmc" && sort.value !== "collector") {
      return 0;
    }
    return (a.nameEn || "").localeCompare(b.nameEn || "");
  });
});
function locationName(id: string) {
  return locations.value.find((l) => l.id === id)?.name || "—";
}

const selectedFaces = computed(() => {
  const faces = selected.value?.faceImages || [];
  return faces.length > 1 ? faces : [];
});

watch(selected, () => {
  selectedFaceIndex.value = 0;
});

const selectedImage = computed(() => {
  if (selectedFaces.value.length > 1) return selectedFaces.value[selectedFaceIndex.value] || selected.value?.imageNormal || selected.value?.imageSmall || "";
  return selected.value?.imageNormal || selected.value?.imageSmall || "";
});

function flipSelectedFace() {
  if (selectedFaces.value.length < 2) return;
  selectedFaceIndex.value = (selectedFaceIndex.value + 1) % selectedFaces.value.length;
}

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
  if (col === "name" || col === "cmc" || col === "collector") {
    sortBy.value = col;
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

watch(sortBy, (v) => {
  // "Ordenar" controla ordenação no servidor para que a paginação respeite a ordem escolhida.
  sort.value = v;
  dir.value = "asc";
  resetPage();
  void load();
});
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-5">
      <div class="min-w-0">
        <h1 class="page-title">Inventário</h1>
        <div class="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-[#64726c]">
          <span class="inline-flex items-center gap-1.5">
            <span class="font-semibold text-[#2a6d4d]">{{ totalCards }}</span> cartas
          </span>
          <span class="text-[#c5cfca]" aria-hidden="true">•</span>
          <span class="inline-flex items-center gap-1.5">
            <span class="font-semibold text-[#3f4d48]">{{ distinctNames }}</span> nomes distintos
          </span>
          <span v-if="total !== rows.length" class="text-[#7a8782]">(mostrando {{ rows.length }} de {{ total }})</span>
        </div>
      </div>
      <div class="flex items-center gap-3">
        <RouterLink to="/locations" class="inline-flex items-center gap-1.5 text-sm font-medium text-[#2f7a52] transition-colors hover:text-[#225f41]">
          Ver pastas
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M5 12h14m-6-5 5 5-5 5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>
        </RouterLink>
        <UButton color="primary" class="!rounded-[10px] !font-semibold" @click="showAdd = !showAdd">+ Adicionar manual</UButton>
      </div>
    </div>

    <div v-if="error" class="status-error flex flex-wrap items-center gap-2">
      <span>{{ error }}</span>
      <button class="font-medium underline underline-offset-2 hover:no-underline" @click="load">Tentar de novo</button>
    </div>
    <div v-if="message" class="status-success">{{ message }}</div>

    <UCard v-if="showAdd" class="overflow-hidden" :ui="{ body: 'p-0', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
      <template #header>
        <div class="flex items-center justify-between gap-3">
          <div>
            <h2 class="text-base font-semibold text-[#1f2d28]">Adicionar item manual</h2>
            <p class="mt-0.5 text-sm text-[#6a7872]">Busque uma carta no Scryfall e adicione à sua pasta.</p>
          </div>
        </div>
      </template>
      <div class="space-y-5 p-5">
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <label class="field-label">Pasta
            <select v-model="addLocationId" class="field-input">
              <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
            </select>
          </label>
          <label class="field-label">Quantidade
            <UInput data-testid="add-qty" type="number" :min="1" v-model.number="addQty" class="w-full" />
          </label>
          <label class="field-label">Condição
            <UInput data-testid="add-condition" v-model="addCondition" placeholder="NM" class="w-full" />
          </label>
          <label class="field-label">Idioma
            <UInput data-testid="add-language" v-model="addLanguage" placeholder="EN" class="w-full" />
          </label>
        </div>
        <div class="flex flex-wrap items-end gap-3 border-t border-[#edf1ee] pt-4">
          <label class="field-label min-w-[260px] flex-1">Buscar carta (Scryfall)
            <UInput v-model="searchQ" data-testid="manual-search" placeholder="Nome da carta..." class="w-full" />
          </label>
          <UButton color="neutral" variant="soft" class="!rounded-[10px]" @click="doSearchCards">Buscar</UButton>
        </div>
        <ul v-if="searchResults.length" class="divide-y divide-[#ebefed] overflow-hidden rounded-xl border border-[#dce6e1] bg-white">
          <li v-for="c in searchResults" :key="c.id + c.collectorNumber" class="flex items-center gap-3 px-4 py-3 transition-colors hover:bg-[#f8faf9]">
            <CardThumb :src="c.imageThumb" :alt="c.name" :size="38" />
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-medium text-[#22312c]">{{ c.name }}</p>
              <p class="text-xs text-[#6f7d77]">{{ c.set.toUpperCase() }} #{{ c.collectorNumber }}</p>
            </div>
            <UButton size="xs" color="primary" class="!rounded-lg" @click="addManual(c)">Adicionar</UButton>
          </li>
        </ul>
      </div>
    </UCard>

    <UCard class="overflow-hidden" :ui="{ body: 'p-0' }">
      <div class="border-b border-[#e6ece9] bg-[#fbfcfb] p-4 sm:p-5">
        <div class="flex flex-wrap items-center gap-3">
          <div class="min-w-[240px] flex-1 sm:max-w-xs">
            <UInput data-testid="filter-q" v-model="q" @input="onSearchInput" placeholder="Buscar nome..." class="w-full" icon="i-lucide-search" />
          </div>
          <select data-testid="filter-location" v-model="locationId" class="field-input !w-auto min-w-[160px]">
            <option value="">Pasta (todas)</option>
            <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
          </select>
          <select data-testid="filter-color" v-model="color" class="field-input !w-auto min-w-[130px]">
            <option value="">Cor (todas)</option>
            <option value="W">Branca (W)</option><option value="U">Azul (U)</option><option value="B">Preta (B)</option>
            <option value="R">Vermelha (R)</option><option value="G">Verde (G)</option><option value="C">Incolor</option><option value="L">Terreno</option>
          </select>
          <UInput data-testid="filter-set" v-model="setCode" placeholder="Set (ex: lea)" class="w-28" />
          <UInput data-testid="filter-minqty" v-model="minQty" placeholder="Qtd mín." class="w-24" />
          <UInput data-testid="filter-maxqty" v-model="maxQty" placeholder="Qtd máx." class="w-24" />
          <UInput data-testid="filter-mincmc" v-model="minCmc" placeholder="CMC mín." class="w-24" />
          <UInput data-testid="filter-maxcmc" v-model="maxCmc" placeholder="CMC máx." class="w-24" />
        </div>

        <div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-3 border-t border-[#e8edeb] pt-4">
          <div class="flex items-center gap-2">
            <span class="text-xs font-semibold uppercase tracking-[0.05em] text-[#6a7872]">Exibição</span>
            <div class="inline-flex rounded-lg border border-[#d7e2dc] bg-white p-0.5 shadow-[0_1px_1px_rgba(28,35,32,0.03)]">
              <button type="button" data-testid="view-list" class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors" :class="viewMode === 'list' ? 'bg-[#2f7a52] text-white shadow-sm' : 'text-[#5c6a65] hover:bg-[#f5f8f6] hover:text-[#24312d]'" @click="viewMode = 'list'">Lista</button>
              <button type="button" data-testid="view-grid" class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors" :class="viewMode === 'grid' ? 'bg-[#2f7a52] text-white shadow-sm' : 'text-[#5c6a65] hover:bg-[#f5f8f6] hover:text-[#24312d]'" @click="viewMode = 'grid'">Cards</button>
            </div>
          </div>
          <label v-if="viewMode === 'grid'" class="flex items-center gap-2 text-sm text-[#55635e]">
            <span class="text-xs font-semibold uppercase tracking-[0.05em] text-[#6a7872]">Por linha</span>
            <select v-model.number="gridCols" data-testid="grid-cols" class="field-input !w-auto !py-1.5">
              <option :value="3">3</option>
              <option :value="4">4</option>
              <option :value="5">5</option>
            </select>
          </label>
          <label class="flex items-center gap-2 text-sm text-[#55635e]">
            <span class="text-xs font-semibold uppercase tracking-[0.05em] text-[#6a7872]">Agrupar</span>
            <select v-model="groupBy" data-testid="group-by" class="field-input !w-auto !py-1.5">
              <option value="none">Nenhum</option>
              <option value="color">Cor</option>
              <option value="type">Tipo</option>
              <option value="cmc">CMC</option>
              <option value="set">Edição</option>
            </select>
          </label>
          <label class="flex items-center gap-2 text-sm text-[#55635e]">
            <span class="text-xs font-semibold uppercase tracking-[0.05em] text-[#6a7872]">Ordenar</span>
            <select v-model="sortBy" data-testid="sort-by" class="field-input !w-auto !py-1.5">
              <option value="name">Nome</option>
              <option value="cmc">CMC</option>
              <option value="collector">Número da carta</option>
            </select>
          </label>
        </div>
      </div>

      <div class="p-0">
        <div v-if="loading" class="flex items-center justify-center gap-3 px-6 py-16 text-sm text-[#6a7872]">
          <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-[#c9d8d1] border-top-[#2f7a52]" style="border-top-color:#2f7a52"></span>
          Carregando inventário...
        </div>
        <template v-else>
          <div v-for="(group, gi) in grouped" :key="group.key || 'all-'+gi" class="border-b border-[#edf1ee] last:border-b-0">
            <div v-if="group.key" class="flex items-center gap-3 bg-[#f8faf9] px-5 py-2.5">
              <h3 class="text-sm font-semibold text-[#31403b]">{{ group.key }}</h3>
              <span class="rounded-full bg-[#edf2ef] px-2 py-0.5 text-[11px] font-medium text-[#66756f]">{{ group.cards.length }}</span>
            </div>

            <div v-if="viewMode === 'list'" class="table-wrap">
              <table class="data-table">
                <thead>
                  <tr>
                    <th class="!w-[72px]">Carta</th>
                    <th data-testid="sort-name" class="cursor-pointer select-none transition-colors hover:text-[#2f7a52]" @click="toggleSort('name')">Nome (EN){{ sortMark('name') }}</th>
                    <th data-testid="sort-color" class="cursor-pointer select-none transition-colors hover:text-[#2f7a52]" @click="toggleSort('color')">Cor{{ sortMark('color') }}</th>
                    <th data-testid="sort-set" class="cursor-pointer select-none transition-colors hover:text-[#2f7a52]" @click="toggleSort('set')">Edição{{ sortMark('set') }}</th>
                    <th class="!w-[72px] text-right">Nº</th>
                    <th>Pasta</th>
                    <th data-testid="sort-quantity" class="cursor-pointer select-none text-right transition-colors hover:text-[#2f7a52]" @click="toggleSort('quantity')">Qtd{{ sortMark('quantity') }}</th>
                    <th data-testid="sort-cmc" class="cursor-pointer select-none text-right transition-colors hover:text-[#2f7a52]" @click="toggleSort('cmc')">CMC{{ sortMark('cmc') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="it in group.cards" :key="it.id" @click="selected = it" class="cursor-pointer" tabindex="0" @keydown.enter="selected = it">
                    <td class="!py-2">
                      <CardThumb :src="it.imageSmall" :alt="it.nameEn" />
                    </td>
                    <td class="font-medium !text-[#1f2d28]">
                      <div class="max-w-[360px] truncate">{{ it.nameEn }}</div>
                    </td>
                    <td class="!text-[#5d6c66] tabular-nums">{{ (it.colors && it.colors.length ? it.colors.join('') : it.color) || '—' }}</td>
                    <td>
                      <span class="pill pill-neutral">{{ it.setCode?.toUpperCase() || '—' }}</span>
                    </td>
                    <td class="text-right tabular-nums !text-[#5d6c66]">{{ it.collectorNumber || '—' }}</td>
                    <td class="!text-[#52625c]">
                      <span class="block max-w-[180px] truncate" :title="locationName(it.locationId)">{{ locationName(it.locationId) }}</span>
                    </td>
                    <td class="text-right font-medium tabular-nums !text-[#2a3834]">{{ it.quantity }}</td>
                    <td class="text-right tabular-nums !text-[#5d6c66]">{{ it.cmc ?? '—' }}</td>
                  </tr>
                  <tr v-if="group.cards.length === 0">
                    <td colspan="8" class="px-6 py-14 text-center">
                      <p class="text-sm font-medium text-[#3f4d48]">Nenhuma carta encontrada</p>
                      <p class="mt-1 text-sm text-[#72807a]">Ajuste os filtros ou adicione cartas manualmente.</p>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div v-else class="p-4 sm:p-5">
              <div class="grid gap-4" :class="gridCols === 5 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5' : gridCols === 4 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4' : 'grid-cols-2 sm:grid-cols-3'">
                <button v-for="it in group.cards" :key="it.id" type="button" class="group rounded-xl border border-[#dce6e1] bg-white p-2.5 text-left shadow-[0_1px_2px_rgba(28,35,32,0.04)] transition-all hover:-translate-y-0.5 hover:border-[#9fc3ae] hover:shadow-[0_8px_20px_rgba(40,70,55,0.08)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#7fb394]" @click="selected = it">
                  <div class="aspect-[63/88] overflow-hidden rounded-lg bg-[#eef2f0] ring-1 ring-[#e3e8e6]">
                    <img v-if="it.imageSmall || it.imageNormal" :src="it.imageSmall || it.imageNormal" :alt="it.nameEn" loading="lazy" class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-[1.02]" />
                    <div v-else class="flex h-full items-center justify-center px-3 text-center text-xs text-[#73817b]">sem imagem</div>
                  </div>
                  <div class="mt-2.5 min-h-[2.5rem] text-sm font-medium leading-snug text-[#1f2d28]">{{ it.nameEn }}</div>
                  <div class="mt-1.5 flex items-center justify-between gap-2 text-xs">
                    <span class="pill pill-neutral">{{ it.setCode?.toUpperCase() || '—' }} <span v-if="it.collectorNumber" class="opacity-70">#{{ it.collectorNumber }}</span></span>
                    <span class="font-medium tabular-nums text-[#55645e]">Qtd {{ it.quantity }}</span>
                  </div>
                  <div class="mt-1.5 text-[11px] text-[#6d7b75]">{{ locationName(it.locationId) }}</div>
                  <div class="mt-0.5 text-[11px] text-[#6d7b75]">CMC {{ it.cmc ?? '—' }} · {{ (it.colors && it.colors.length ? it.colors.join('') : it.color) || '—' }}</div>
                </button>
              </div>
              <div v-if="group.cards.length === 0" class="px-6 py-14 text-center">
                <p class="text-sm font-medium text-[#3f4d48]">Nenhuma carta encontrada</p>
                <p class="mt-1 text-sm text-[#72807a]">Ajuste os filtros ou adicione cartas manualmente.</p>
              </div>
            </div>
          </div>
        </template>
      </div>

      <div v-if="total > 0" class="flex flex-wrap items-center justify-between gap-4 border-t border-[#e3e9e6] bg-[#fbfcfb] px-5 py-4 text-sm text-[#5e6d67]" data-testid="pagination">
        <div class="flex flex-wrap items-center gap-3">
          <span>Mostrando <span class="font-medium text-[#34423d]">{{ pageStart }}–{{ pageEnd }}</span> de <span class="font-medium text-[#34423d]">{{ total }}</span></span>
          <label class="flex items-center gap-2">
            <span class="text-[#6f7d77]">por página</span>
            <select v-model.number="pageSize" data-testid="page-size" class="field-input !w-auto !px-2 !py-1.5" @change="changePageSize">
              <option v-for="size in PAGE_SIZES" :key="size" :value="size">{{ size }}</option>
            </select>
          </label>
        </div>
        <div class="flex items-center gap-2">
          <UButton color="neutral" variant="soft" size="sm" class="!rounded-lg" data-testid="page-prev" :disabled="page <= 1" @click="goToPage(page - 1)">Anterior</UButton>
          <span class="min-w-[110px] text-center text-sm text-[#55645e]" data-testid="page-indicator">Página <span class="font-medium text-[#2f3d39]">{{ page }}</span> de {{ totalPages }}</span>
          <UButton color="neutral" variant="soft" size="sm" class="!rounded-lg" data-testid="page-next" :disabled="page >= totalPages" @click="goToPage(page + 1)">Próxima</UButton>
        </div>
      </div>
    </UCard>

    <div v-if="selected" class="fixed inset-0 z-50 flex items-center justify-center bg-[#1a2521]/45 p-4 backdrop-blur-[2px]" @click.self="selected = null">
      <div class="max-h-[90vh] w-full max-w-4xl overflow-auto rounded-2xl border border-[#dbe5e0] bg-white shadow-[0_20px_60px_rgba(20,30,26,0.22)]">
        <div class="flex items-start justify-between gap-4 border-b border-[#e7ece9] px-6 py-4">
          <div>
            <p class="text-xs font-semibold uppercase tracking-[0.06em] text-[#6b7973]">Detalhes da carta</p>
            <h3 class="mt-1 text-2xl font-bold tracking-[-0.02em] text-[#1c2a26]">{{ selected.nameEn }}</h3>
          </div>
          <button class="btn-ghost !px-2.5 !py-2" @click="selected = null" aria-label="Fechar detalhes">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/></svg>
          </button>
        </div>

        <div class="grid gap-6 p-6 md:grid-cols-[280px_minmax(0,1fr)]">
          <div class="mx-auto w-full max-w-[280px]">
            <div class="overflow-hidden rounded-xl bg-[#eef2f0] ring-1 ring-[#dfe7e3] shadow-[0_8px_24px_rgba(25,35,30,0.10)]">
              <img v-if="selectedImage" :src="selectedImage" :alt="selected.nameEn" class="block w-full" />
              <div v-else class="flex aspect-[63/88] items-center justify-center px-6 text-center text-sm text-[#6f7d77]">Sem imagem disponível</div>
            </div>
            <div v-if="selectedFaces.length > 1" class="mt-3 flex items-center justify-center gap-3">
              <UButton color="neutral" variant="soft" size="sm" class="!rounded-lg" data-testid="flip-card-face" @click="flipSelectedFace">Virar carta</UButton>
              <span class="text-xs text-[#6a7872]">Lado {{ selectedFaceIndex + 1 }} / {{ selectedFaces.length }}</span>
            </div>
          </div>

          <div class="min-w-0 space-y-5">
            <div class="grid gap-x-6 gap-y-4 rounded-xl border border-[#e7ece9] bg-[#fafcfb] p-4 sm:grid-cols-2">
              <div>
                <p class="meta-label">Edição</p>
                <p class="mt-1 text-sm text-[#2b3834]">{{ selected.setCode?.toUpperCase() }} <span class="text-[#70807a]">#{{ selected.collectorNumber }}</span></p>
              </div>
              <div>
                <p class="meta-label">Raridade</p>
                <p class="mt-1 text-sm text-[#2b3834]">{{ selected.rarity || '—' }}</p>
              </div>
              <div>
                <p class="meta-label">CMC</p>
                <p class="mt-1 text-sm tabular-nums text-[#2b3834]">{{ selected.cmc ?? '—' }}</p>
              </div>
              <div>
                <p class="meta-label">Cores</p>
                <p class="mt-1 text-sm text-[#2b3834]">{{ (selected.colors && selected.colors.length ? selected.colors.join(', ') : selected.color) || '—' }}</p>
              </div>
              <div class="sm:col-span-2">
                <p class="meta-label">Tipo</p>
                <p class="mt-1 text-sm leading-relaxed text-[#2b3834]">{{ selected.typeLine || '—' }}</p>
              </div>
              <div>
                <p class="meta-label">Origem</p>
                <p class="mt-1">
                  <span class="pill" :class="selected.manual ? 'pill-brand' : 'pill-neutral'">{{ selected.manual ? 'Manual' : 'Importado' }}</span>
                </p>
              </div>
            </div>

            <template v-if="selected.manual">
              <div class="space-y-4 border-t border-[#e7ece9] pt-5">
                <p class="text-sm font-semibold text-[#24322d]">Editar item</p>
                <div class="grid gap-4 sm:grid-cols-2">
                  <label class="field-label">Quantidade
                    <input type="number" min="1" v-model.number="selected.quantity" class="field-input" />
                  </label>
                  <label class="field-label">Pasta
                    <select v-model="selected.locationId" class="field-input">
                      <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
                    </select>
                  </label>
                  <label class="field-label">Condição
                    <input v-model="selected.condition" class="field-input" placeholder="NM, LP..." />
                  </label>
                  <label class="field-label">Idioma
                    <input v-model="selected.language" class="field-input" placeholder="EN, PT..." />
                  </label>
                </div>
                <div class="flex flex-wrap items-center gap-3 pt-1">
                  <UButton color="primary" class="!rounded-[10px]" @click="saveItem(selected)">Salvar alterações</UButton>
                  <UButton color="error" variant="soft" class="!rounded-[10px]" @click="removeItem(selected)">Excluir item</UButton>
                </div>
              </div>
            </template>
            <p v-else class="text-sm text-[#6a7872]">Itens importados não podem ser editados por aqui.</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
