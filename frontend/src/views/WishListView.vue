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
        <p class="text-sm font-medium text-green-700">Want Lists</p>
        <h2 class="text-3xl font-bold tracking-tight text-slate-900">{{ list?.name || "Want list" }}</h2>
      </div>
      <RouterLink to="/wishlists" class="text-sm font-medium text-green-700 hover:text-green-800">← Voltar para Want Lists</RouterLink>
    </div>

    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{{ error }}</div>
    <div v-if="message" class="rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">{{ message }}</div>
    <div v-if="loading" class="py-8 text-sm text-slate-500">Carregando...</div>

    <template v-else-if="list">
      <UCard>
        <template #header><h3 class="text-base font-semibold text-slate-900">Adicionar carta</h3></template>
        <div class="flex flex-wrap items-end gap-3">
          <label class="min-w-[240px] flex-1 text-sm text-slate-700">Buscar (Scryfall)
            <input v-model="searchQ" data-testid="wish-search" placeholder="nome..." class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
          </label>
          <UButton color="neutral" variant="soft" data-testid="wish-search-btn" @click="search">Buscar</UButton>
          <label class="text-sm text-slate-700">Qtd
            <input type="number" min="1" v-model.number="addQty" class="mt-1 w-24 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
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

      <div class="flex flex-wrap items-center gap-3">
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
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm text-slate-700">Ordenar
          <select v-model="sortBy" data-testid="sort-by" class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
            <option value="name">Nome</option>
            <option value="cmc">CMC</option>
          </select>
        </label>
      </div>

      <UCard v-for="(group, gi) in grouped" :key="group.key || 'all-'+gi">
        <template #header>
          <h3 class="text-base font-semibold text-slate-900">{{ group.key || 'Cartas' }} <span class="text-sm font-normal text-slate-500">({{ group.cards.length }})</span></h3>
        </template>
        <div v-if="viewMode === 'list'" class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
                <th class="px-3 py-3">Img</th>
                <th class="px-3 py-3">Nome</th>
                <th class="px-3 py-3">Qtd</th>
                <th class="px-3 py-3">Progresso</th>
                <th class="px-3 py-3"></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="c in group.cards" :key="c.id">
                <td class="px-3 py-2"><CardThumb :src="c.imageSmall || wantFor(c.nameKey)?.imageSmall" :alt="c.nameEn" :size="32" /></td>
                <td class="px-3 py-2 font-medium text-slate-900">{{ c.nameEn }}</td>
                <td class="px-3 py-2">
                  <input type="number" min="1" :value="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c.id, Number(($event.target as HTMLInputElement).value))" class="w-24 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
                </td>
                <td class="px-3 py-2 text-slate-600">
                  <template v-if="wantFor(c.nameKey)">
                    tenho {{ wantFor(c.nameKey)!.owned }} de {{ wantFor(c.nameKey)!.needed }}
                    <span v-if="wantFor(c.nameKey)!.missing > 0" class="text-red-700">(faltam {{ wantFor(c.nameKey)!.missing }})</span>
                    <span v-else class="text-green-700">(complete)</span>
                  </template>
                  <span v-else class="text-slate-400">-</span>
                </td>
                <td class="px-3 py-2">
                  <UButton size="xs" color="error" variant="ghost" @click="removeCard(c.id, c.nameEn)">Remover</UButton>
                </td>
              </tr>
              <tr v-if="group.cards.length === 0">
                <td colspan="5" class="px-3 py-8 text-center text-sm text-slate-500">Nenhuma carta ainda.</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="grid gap-4" :class="gridCols === 5 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-5' : gridCols === 4 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4' : 'grid-cols-2 sm:grid-cols-3'">
          <div v-for="c in group.cards" :key="c.id" class="rounded-xl border border-slate-200 bg-white p-2 shadow-sm">
            <div class="aspect-[63/88] overflow-hidden rounded-lg bg-slate-100">
              <img v-if="c.imageSmall || wantFor(c.nameKey)?.imageSmall" :src="c.imageSmall || wantFor(c.nameKey)?.imageSmall" :alt="c.nameEn" loading="lazy" class="h-full w-full object-cover" />
              <div v-else class="flex h-full items-center justify-center px-2 text-center text-xs text-slate-500">sem imagem</div>
            </div>
            <div class="mt-2 min-h-[2.5rem] text-sm font-medium leading-tight text-slate-900">{{ c.nameEn }}</div>
            <div class="mt-2 flex items-center gap-2">
              <label class="text-xs text-slate-500">Qtd</label>
              <input type="number" min="1" :value="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c.id, Number(($event.target as HTMLInputElement).value))" class="w-full rounded-lg border border-slate-300 px-2 py-1 text-sm" />
            </div>
            <div class="mt-2 text-xs text-slate-600">
              <template v-if="wantFor(c.nameKey)">
                {{ wantFor(c.nameKey)!.owned }}/{{ wantFor(c.nameKey)!.needed }}
                <span v-if="wantFor(c.nameKey)!.missing > 0" class="text-red-700"> (faltam {{ wantFor(c.nameKey)!.missing }})</span>
                <span v-else class="text-green-700"> (complete)</span>
              </template>
              <span v-else class="text-slate-400">-</span>
            </div>
            <div class="mt-2">
              <UButton size="xs" color="error" variant="ghost" block @click="removeCard(c.id, c.nameEn)">Remover</UButton>
            </div>
          </div>
          <div v-if="group.cards.length === 0" class="col-span-full px-3 py-8 text-center text-sm text-slate-500">Nenhuma carta ainda.</div>
        </div>
      </UCard>
    </template>
  </div>
</template>
