<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { api, type ScryfallCard, type WantRow, type WishList } from "../api/client";
import CardThumb from "../components/CardThumb.vue";

const route = useRoute();
const id = String(route.params.id);

const list = ref<WishList | null>(null);
const wantRows = ref<WantRow[]>([]);
const loading = ref(false);
const error = ref("");
const message = ref("");

const searchQ = ref("");
const results = ref<ScryfallCard[]>([]);
const addQty = ref(1);
const viewMode = ref<"list" | "grid">("list");
const gridCols = ref<3 | 4 | 5>(3);
const groupBy = ref<"none" | "color" | "type" | "cmc">("none");
const sortBy = ref<"name" | "cmc">("name");

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const [l, w] = await Promise.all([api.getWishList(id), api.getWishWant(id)]);
    list.value = l;
    wantRows.value = w.rows;
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar wish list";
  } finally {
    loading.value = false;
  }
}

function wantFor(key: string) {
  return wantRows.value.find((r) => r.nameKey === key);
}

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
  return `CMC ${Math.floor(Number(c.cmc))}`;
}
const grouped = computed(() => {
  const cards = [...(list.value?.cards || [])].sort((a: any, b: any) => {
    if (sortBy.value === "cmc") {
      const ca = a.cmc ?? 999; const cb = b.cmc ?? 999;
      if (ca !== cb) return ca - cb;
    }
    return (a.nameEn || "").localeCompare(b.nameEn || "");
  });
  if (groupBy.value === "none") return [{ key: "", cards }];
  const map = new Map<string, any[]>();
  for (const c of cards as any[]) {
    let key = "";
    if (groupBy.value === "color") key = colorGroup(c);
    else if (groupBy.value === "type") key = typeGroup(c);
    else if (groupBy.value === "cmc") key = cmcGroup(c);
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
    await api.addWishCard(id, { scryfallId: card.id, oracleId: card.oracleId, nameEn: card.name, setCode: card.set, collectorNumber: card.collectorNumber, quantity: addQty.value || 1, imageSmall: card.imageThumb, cmc: card.cmc, colors: card.colors, typeLine: card.typeLine });
    message.value = `${card.name} adicionada`;
    searchQ.value = "";
    results.value = [];
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao adicionar";
  }
}

async function patchQty(cardId: string, quantity: number) {
  try {
    await api.patchWishCard(id, cardId, { quantity });
  } catch (e: any) {
    error.value = e?.message || "erro ao alterar quantidade";
  }
}

async function removeCard(cardId: string, name: string) {
  if (!confirm(`Remover ${name}?`)) return;
  try {
    await api.deleteWishCard(id, cardId);
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao remover";
  }
}

onMounted(load);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 class="page-title">{{ list?.name || "Want list" }}</h1>
      </div>
      <RouterLink to="/wishlists" class="inline-flex items-center gap-1.5 text-sm font-medium text-[#2f7a52] transition-colors hover:text-[#225f41]">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M19 12H5m6-5-5 5 5 5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>
        Voltar para Want Lists
      </RouterLink>
    </div>

    <div v-if="error" class="status-error">{{ error }}</div>
    <div v-if="message" class="status-success">{{ message }}</div>
    <div v-if="loading" class="flex items-center gap-3 px-1 py-10 text-sm text-[#6a7872]">
      <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-[#c9d8d1]" style="border-top-color:#2f7a52"></span>
      Carregando...
    </div>

    <template v-else-if="list">
      <UCard class="overflow-hidden" :ui="{ body: 'p-5', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
        <template #header>
          <div>
            <h2 class="text-base font-semibold text-[#1f2d28]">Adicionar carta</h2>
            <p class="mt-0.5 text-sm text-[#6a7872]">Busque no Scryfall e adicione à lista.</p>
          </div>
        </template>
        <div class="flex flex-wrap items-end gap-3">
          <label class="field-label min-w-[240px] flex-1">Buscar (Scryfall)
            <input v-model="searchQ" data-testid="wish-search" placeholder="Nome da carta..." class="field-input" />
          </label>
          <UButton color="neutral" variant="soft" class="!rounded-[10px]" data-testid="wish-search-btn" @click="search">Buscar</UButton>
          <label class="field-label w-28">Qtd
            <input type="number" min="1" v-model.number="addQty" class="field-input" />
          </label>
        </div>
        <ul v-if="results.length" class="mt-4 divide-y divide-[#ebefed] overflow-hidden rounded-xl border border-[#dce6e1] bg-white">
          <li v-for="(c, i) in results" :key="c.id + c.set + c.collectorNumber" class="flex items-center gap-3 px-4 py-3 transition-colors hover:bg-[#f8faf9]">
            <CardThumb :src="c.imageThumb" :alt="c.name" :size="36" />
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-medium text-[#22312c]">{{ c.name }}</p>
              <p class="text-xs text-[#6f7d77]">{{ c.set.toUpperCase() }} #{{ c.collectorNumber }}</p>
            </div>
            <UButton size="xs" color="primary" class="!rounded-lg" :data-testid="'add-result-' + i" @click="addCard(c)">Adicionar</UButton>
          </li>
        </ul>
      </UCard>

      <div class="flex flex-wrap items-center gap-x-4 gap-y-3 rounded-xl border border-[#dde7e2] bg-white/70 px-4 py-3">
        <span class="text-xs font-semibold uppercase tracking-[0.05em] text-[#6a7872]">Exibição</span>
        <div class="inline-flex rounded-lg border border-[#d7e2dc] bg-white p-0.5 shadow-[0_1px_1px_rgba(28,35,32,0.03)]">
          <button type="button" data-testid="view-list" class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors" :class="viewMode === 'list' ? 'bg-[#2f7a52] text-white shadow-sm' : 'text-[#5c6a65] hover:bg-[#f5f8f6] hover:text-[#24312d]'" @click="viewMode = 'list'">Lista</button>
          <button type="button" data-testid="view-grid" class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors" :class="viewMode === 'grid' ? 'bg-[#2f7a52] text-white shadow-sm' : 'text-[#5c6a65] hover:bg-[#f5f8f6] hover:text-[#24312d]'" @click="viewMode = 'grid'">Cards</button>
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
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm text-[#55635e]">
          <span class="text-xs font-semibold uppercase tracking-[0.05em] text-[#6a7872]">Ordenar</span>
          <select v-model="sortBy" data-testid="sort-by" class="field-input !w-auto !py-1.5">
            <option value="name">Nome</option>
            <option value="cmc">CMC</option>
          </select>
        </label>
      </div>

      <UCard v-for="(group, gi) in grouped" :key="group.key || 'all-'+gi" class="overflow-hidden" :ui="{ body: 'p-0', header: 'px-5 py-3.5 border-b border-[#e7ece9] bg-[#fafcfb]' }">
        <template #header>
          <div class="flex items-center gap-3">
            <h3 class="text-base font-semibold text-[#1f2d28]">{{ group.key || 'Cartas' }}</h3>
            <span class="rounded-full bg-[#edf2ef] px-2 py-0.5 text-[11px] font-medium text-[#66756f]">{{ group.cards.length }}</span>
          </div>
        </template>

        <div v-if="viewMode === 'list'" class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th class="!w-[72px]">Carta</th>
                <th>Nome</th>
                <th class="!w-[110px]">Qtd</th>
                <th>Progresso</th>
                <th class="!w-[110px]"></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="c in group.cards" :key="c.id">
                <td class="!py-2"><CardThumb :src="c.imageSmall || wantFor(c.nameKey)?.imageSmall" :alt="c.nameEn" :size="36" /></td>
                <td class="font-medium !text-[#1f2d28]">{{ c.nameEn }}</td>
                <td>
                  <input type="number" min="1" :value="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c.id, Number(($event.target as HTMLInputElement).value))" class="field-input !w-24 !py-1.5" />
                </td>
                <td class="!text-[#55645e]">
                  <template v-if="wantFor(c.nameKey)">
                    <span class="tabular-nums">tenho {{ wantFor(c.nameKey)!.owned }} de {{ wantFor(c.nameKey)!.needed }}</span>
                    <span v-if="wantFor(c.nameKey)!.missing > 0" class="ml-2 pill pill-danger">faltam {{ wantFor(c.nameKey)!.missing }}</span>
                    <span v-else class="ml-2 pill pill-success">complete</span>
                  </template>
                  <span v-else class="text-[#8a9691]">—</span>
                </td>
                <td class="text-right">
                  <button class="btn-danger-ghost" @click="removeCard(c.id, c.nameEn)">Remover</button>
                </td>
              </tr>
              <tr v-if="group.cards.length === 0">
                <td colspan="5" class="px-6 py-14 text-center">
                  <p class="text-sm font-medium text-[#3f4d48]">Nenhuma carta ainda</p>
                  <p class="mt-1 text-sm text-[#72807a]">Use a busca acima para adicionar cartas.</p>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-else class="p-4 sm:p-5">
          <div class="grid gap-4" :class="gridCols === 5 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5' : gridCols === 4 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4' : 'grid-cols-2 sm:grid-cols-3'">
            <div v-for="c in group.cards" :key="c.id" class="rounded-xl border border-[#dce6e1] bg-white p-2.5 shadow-[0_1px_2px_rgba(28,35,32,0.04)]">
              <div class="aspect-[63/88] overflow-hidden rounded-lg bg-[#eef2f0] ring-1 ring-[#e3e8e6]">
                <img v-if="c.imageSmall || wantFor(c.nameKey)?.imageSmall" :src="c.imageSmall || wantFor(c.nameKey)?.imageSmall" :alt="c.nameEn" loading="lazy" class="h-full w-full object-cover" />
                <div v-else class="flex h-full items-center justify-center px-3 text-center text-xs text-[#73817b]">sem imagem</div>
              </div>
              <div class="mt-2.5 min-h-[2.5rem] text-sm font-medium leading-snug text-[#1f2d28]">{{ c.nameEn }}</div>
              <div class="mt-2 flex items-center gap-2">
                <label class="text-[11px] font-medium uppercase tracking-[0.04em] text-[#6f7d77]">Qtd</label>
                <input type="number" min="1" :value="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c.id, Number(($event.target as HTMLInputElement).value))" class="field-input !w-full !px-2 !py-1.5" />
              </div>
              <div class="mt-2 text-xs text-[#5d6c66]">
                <template v-if="wantFor(c.nameKey)">
                  <span class="tabular-nums">{{ wantFor(c.nameKey)!.owned }}/{{ wantFor(c.nameKey)!.needed }}</span>
                  <span v-if="wantFor(c.nameKey)!.missing > 0" class="text-[#b33e3e]"> (faltam {{ wantFor(c.nameKey)!.missing }})</span>
                  <span v-else class="text-[#2a6d4d]"> (complete)</span>
                </template>
                <span v-else class="text-[#8a9691]">—</span>
              </div>
              <div class="mt-3">
                <button class="btn-danger-ghost w-full justify-center !border !border-[#ecdede] !bg-[#fffafa] hover:!bg-[#fbf1f1]" @click="removeCard(c.id, c.nameEn)">Remover</button>
              </div>
            </div>
          </div>
          <div v-if="group.cards.length === 0" class="px-6 py-14 text-center">
            <p class="text-sm font-medium text-[#3f4d48]">Nenhuma carta ainda</p>
            <p class="mt-1 text-sm text-[#72807a]">Use a busca acima para adicionar cartas.</p>
          </div>
        </div>
      </UCard>
    </template>
  </div>
</template>
