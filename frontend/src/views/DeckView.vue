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
const cardErrors = ref<Record<string, string>>({});
const resolving = ref<Record<string, boolean>>({});

const editName = ref("");
const editPool = ref<"exclusive" | "shared">("exclusive");
const editFormat = ref("");
const pasteText = ref("");
const editingMeta = ref(false);

const searchQ = ref("");
const results = ref<ScryfallCard[]>([]);
const addSection = ref("mainboard");
const addQuantity = ref(1);
const viewMode = ref<"list" | "grid">("grid");
const gridCols = ref<3 | 4 | 5>(5);
const groupBy = ref<"type" | "color" | "cmc" | "name">("type");
const sortBy = ref<"name" | "cmc">("cmc");

const SECTIONS = ["commander", "mainboard", "sideboard"];
const SECTION_LABELS: Record<string, string> = { commander: "Commander", mainboard: "Mainboard", sideboard: "Sideboard" };
const FORMATS = [
  { value: "commander", label: "Commander" },
  { value: "standard", label: "Standard" },
  { value: "modern", label: "Modern" },
  { value: "pioneer", label: "Pioneer" },
  { value: "pauper", label: "Pauper" },
  { value: "legacy", label: "Legacy" },
  { value: "vintage", label: "Vintage" },
  { value: "brawl", label: "Brawl" },
  { value: "other", label: "Outro" },
];
const formatLabel = (v?: string) => FORMATS.find((f) => f.value === v)?.label || v || "—";
const poolLabel = (v?: string) => (v === "shared" ? "Compartilhado" : "Exclusivo");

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
  const tl = (c.typeLine || "").toLowerCase();
  if (!tl) return "Sem tipo";
  const typePart = tl.split(/[—-]/)[0];
  const types = ["creature", "instant", "sorcery", "artifact", "enchantment", "planeswalker", "land", "battle"];
  let best: { pos: number; label: string } | null = null;
  for (const t of types) {
    const idx = typePart.indexOf(t);
    if (idx >= 0 && (!best || idx > best.pos)) best = { pos: idx, label: t[0].toUpperCase() + t.slice(1) };
  }
  return best ? best.label : "Outro";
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

function groupKey(c: DeckCard) {
  if (groupBy.value === "color") return colorGroup(c);
  if (groupBy.value === "type") return typeGroup(c);
  if (groupBy.value === "cmc") return cmcGroup(c);
  return (c.nameEn || "")[0]?.toUpperCase() || "#";
}
function sortGroupKeys(keys: string[]) {
  return [...keys].sort((a, b) => {
    if (groupBy.value === "cmc") {
      const na = a === "CMC ?" ? 999 : Number(a.replace("CMC ", ""));
      const nb = b === "CMC ?" ? 999 : Number(b.replace("CMC ", ""));
      return na - nb;
    }
    return a.localeCompare(b);
  });
}

const sections = computed(() => {
  const cards = sortCards(deck.value?.cards || []);
  const bySection = new Map<string, DeckCard[]>();
  for (const c of cards) {
    const sec = c.section || "mainboard";
    if (!bySection.has(sec)) bySection.set(sec, []);
    bySection.get(sec)!.push(c);
  }
  const keys = [...bySection.keys()].sort((a, b) => {
    const ia = SECTIONS.indexOf(a);
    const ib = SECTIONS.indexOf(b);
    if (ia >= 0 && ib >= 0) return ia - ib;
    if (ia >= 0) return -1;
    if (ib >= 0) return 1;
    return a.localeCompare(b);
  });
  return keys.map((sec) => {
    const secCards = bySection.get(sec)!;
    const map = new Map<string, DeckCard[]>();
    for (const c of secCards) {
      const key = groupKey(c);
      if (!map.has(key)) map.set(key, []);
      map.get(key)!.push(c);
    }
    const gkeys = sortGroupKeys([...map.keys()]);
    const total = secCards.reduce((sum, c) => sum + (Number(c.quantity) || 0), 0);
    return {
      key: sec,
      label: SECTION_LABELS[sec] || sec,
      total,
      groups: gkeys.map((key) => {
        const cards = map.get(key)!;
        const groupTotal = cards.reduce((sum, c) => sum + (Number(c.quantity) || 0), 0);
        return { key, cards, total: groupTotal };
      }),
    };
  });
});

function syncMeta() {
  if (!deck.value) return;
  editName.value = deck.value.name;
  editPool.value = deck.value.pool;
  editFormat.value = deck.value.format || "";
}

async function load() {
  loading.value = true;
  error.value = "";
  try {
    deck.value = await api.getDeck(deckId);
    syncMeta();
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar deck";
  } finally {
    loading.value = false;
  }
}

function startEditMeta() {
  syncMeta();
  editingMeta.value = true;
}

function cancelEditMeta() {
  syncMeta();
  editingMeta.value = false;
}

async function saveMeta() {
  if (!deck.value || !editName.value.trim()) return;
  try {
    deck.value = await api.updateDeck(deckId, { name: editName.value.trim(), pool: editPool.value, format: editFormat.value || "" });
    message.value = "Deck atualizado";
    editingMeta.value = false;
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
      scryfallId: card.id,
      oracleId: card.oracleId,
      nameEn: card.name,
      setCode: card.set,
      collectorNumber: card.collectorNumber,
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

function missingDetails(c: DeckCard) {
  return !c.imageSmall || !c.typeLine || c.cmc === undefined || c.cmc === null;
}

function showCardError(c: DeckCard) {
  const msg = cardErrors.value[c.id] || "Sem detalhes/imagem (não resolvido no Scryfall).";
  window.alert(`${c.nameEn}: ${msg}`);
}

async function resolveCard(c: DeckCard) {
  resolving.value = { ...resolving.value, [c.id]: true };
  error.value = "";
  try {
    const updated = await api.resolveDeckCard(deckId, c.id);
    c.scryfallId = updated.scryfallId;
    c.oracleId = updated.oracleId;
    c.setCode = updated.setCode;
    c.collectorNumber = updated.collectorNumber;
    c.imageSmall = updated.imageSmall;
    c.cmc = updated.cmc;
    c.colors = updated.colors;
    c.typeLine = updated.typeLine;
    c.nameEn = updated.nameEn;
    c.nameKey = updated.nameKey;
    const next = { ...cardErrors.value };
    delete next[c.id];
    cardErrors.value = next;
    message.value = `${updated.nameEn} atualizada.`;
  } catch (e: any) {
    const msg = e?.message || "erro ao resolver carta";
    cardErrors.value = { ...cardErrors.value, [c.id]: msg };
    error.value = msg;
  } finally {
    resolving.value = { ...resolving.value, [c.id]: false };
  }
}

onMounted(load);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 class="page-title">{{ deck?.name || "Deck" }}</h1>
      </div>
      <RouterLink to="/decks" class="inline-flex items-center gap-1.5 text-sm font-medium text-[#2f7a52] transition-colors hover:text-[#225f41]">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M19 12H5m6-5-5 5 5 5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>
        Voltar para Decks
      </RouterLink>
    </div>

    <div v-if="error" class="status-error">{{ error }}</div>
    <div v-if="message" class="status-success">{{ message }}</div>

    <div v-if="loading" class="flex items-center gap-3 px-1 py-10 text-sm text-[#6a7872]">
      <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-[#c9d8d1]" style="border-top-color:#2f7a52"></span>
      Carregando...
    </div>
    <template v-else-if="deck">
      <div class="grid gap-6 xl:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)]">
        <UCard class="overflow-hidden" :ui="{ body: 'p-5', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
          <template #header>
            <div class="flex items-center justify-between gap-3">
              <div>
                <h2 class="text-base font-semibold text-[#1f2d28]">Detalhes do deck</h2>
                <p class="mt-0.5 text-sm text-[#6a7872]">Informações principais e substituição da lista.</p>
              </div>
              <UButton v-if="!editingMeta" color="neutral" variant="ghost" size="sm" icon="i-lucide-pencil" class="!rounded-lg" data-testid="edit-meta-btn" @click="startEditMeta">Editar</UButton>
            </div>
          </template>

          <div v-if="!editingMeta" class="grid gap-4 sm:grid-cols-3" data-testid="meta-display">
            <div class="rounded-xl border border-[#e7ece9] bg-[#fafcfb] p-4">
              <p class="meta-label">Nome</p>
              <p class="mt-1.5 text-sm font-medium text-[#1f2d28]" data-testid="meta-name">{{ deck.name }}</p>
            </div>
            <div class="rounded-xl border border-[#e7ece9] bg-[#fafcfb] p-4">
              <p class="meta-label">Formato</p>
              <p class="mt-1.5 text-sm font-medium text-[#1f2d28]" data-testid="meta-format">{{ formatLabel(deck.format) }}</p>
            </div>
            <div class="rounded-xl border border-[#e7ece9] bg-[#fafcfb] p-4">
              <p class="meta-label">Pool</p>
              <p class="mt-1.5 text-sm font-medium text-[#1f2d28]" data-testid="meta-pool">{{ poolLabel(deck.pool) }}</p>
            </div>
          </div>

          <div v-else class="space-y-5">
            <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-[minmax(0,1fr)_180px_180px]">
              <label class="field-label sm:col-span-2 lg:col-span-1">Nome
                <input v-model="editName" data-testid="edit-name" class="field-input" />
              </label>
              <label class="field-label">Formato
                <select v-model="editFormat" data-testid="edit-format" class="field-input">
                  <option value="">Selecione...</option>
                  <option v-for="f in FORMATS" :key="f.value" :value="f.value">{{ f.label }}</option>
                </select>
              </label>
              <label class="field-label">Pool
                <select v-model="editPool" data-testid="edit-pool" class="field-input">
                  <option value="exclusive">Exclusivo</option>
                  <option value="shared">Compartilhado</option>
                </select>
              </label>
            </div>
            <div class="flex flex-wrap gap-2">
              <UButton color="primary" class="!rounded-[10px]" data-testid="save-meta" @click="saveMeta">Salvar alterações</UButton>
              <UButton color="neutral" variant="ghost" class="!rounded-[10px]" data-testid="cancel-meta" @click="cancelEditMeta">Cancelar</UButton>
            </div>
            <div class="border-t border-[#e8edeb] pt-5">
              <label class="field-label">Colar decklist (substitui a lista inteira)
                <textarea v-model="pasteText" data-testid="paste-text" rows="6" class="field-input min-h-[160px] font-mono text-[13px] leading-relaxed" placeholder="4 Lightning Bolt&#10;20 Mountain"></textarea>
              </label>
              <p class="mt-2 text-xs leading-relaxed text-[#6f7d77]">Isso substitui todas as cartas atuais do deck pelo texto colado.</p>
              <div class="mt-3">
                <UButton color="neutral" variant="soft" class="!rounded-[10px]" data-testid="replace-text" @click="replaceText">Substituir lista</UButton>
              </div>
            </div>
          </div>
        </UCard>

        <UCard class="overflow-hidden" :ui="{ body: 'p-5', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
          <template #header>
            <div>
              <h2 class="text-base font-semibold text-[#1f2d28]">Adicionar carta</h2>
              <p class="mt-0.5 text-sm text-[#6a7872]">Busque no Scryfall e adicione à seção desejada.</p>
            </div>
          </template>
          <div class="flex flex-wrap items-end gap-3">
            <label class="field-label min-w-[220px] flex-1">Buscar (Scryfall)
              <input v-model="searchQ" data-testid="card-search" placeholder="Nome da carta..." class="field-input" />
            </label>
            <UButton color="neutral" variant="soft" class="!rounded-[10px]" data-testid="card-search-btn" @click="search">Buscar</UButton>
          </div>
          <div class="mt-4 grid gap-3 sm:grid-cols-[minmax(0,220px)_120px]">
            <label class="field-label">Seção
              <select v-model="addSection" data-testid="add-section" class="field-input">
                <option value="commander">Commander</option>
                <option value="mainboard">Mainboard</option>
                <option value="sideboard">Sideboard</option>
              </select>
            </label>
            <label class="field-label">Quantidade
              <input type="number" min="1" v-model.number="addQuantity" class="field-input" />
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
      </div>

      <div class="flex flex-wrap items-center gap-x-4 gap-y-3 rounded-xl border border-[#dde7e2] bg-white/70 px-4 py-3">
        <UButton color="neutral" variant="soft" size="sm" class="!rounded-[10px]" data-testid="enrich-deck" :loading="enriching" @click="enrichDeckImages">Atualizar imagens/dados</UButton>
        <div class="hidden h-5 w-px bg-[#dbe5e0] sm:block" aria-hidden="true"></div>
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
            <option value="type">Tipo</option>
            <option value="color">Cor</option>
            <option value="cmc">CMC</option>
            <option value="name">Nome</option>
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

      <UCard v-for="sec in sections" :key="sec.key" class="overflow-hidden" :ui="{ body: 'p-0', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
        <template #header>
          <div class="flex items-center gap-3">
            <h3 class="text-base font-semibold text-[#1f2d28]">{{ sec.label }}</h3>
            <span class="rounded-full bg-[#edf2ef] px-2.5 py-0.5 text-[11px] font-semibold tabular-nums text-[#5f6e68]">({{ sec.total }})</span>
          </div>
        </template>
        <div class="divide-y divide-[#edf1ee]">
          <div v-for="group in sec.groups" :key="group.key" class="p-4 sm:p-5">
            <div class="mb-3 flex items-center gap-2.5">
              <h4 class="text-sm font-semibold text-[#31403b]">{{ group.key }}</h4>
              <span class="text-xs tabular-nums text-[#72807a]">({{ group.total }})</span>
            </div>

            <div v-if="viewMode === 'list'" class="table-wrap rounded-xl border border-[#e6ece9]">
              <table class="data-table">
                <thead>
                  <tr>
                    <th class="!w-[72px]">Carta</th>
                    <th>Nome</th>
                    <th class="!w-[110px] text-right">Ações</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="c in group.cards" :key="c.id">
                    <td class="!py-2"><CardThumb :src="c.imageSmall" :alt="c.nameEn" :size="36" /></td>
                    <td class="font-medium !text-[#1f2d28]">
                      <span class="mr-1.5 inline-flex min-w-[1.75rem] items-center justify-center rounded-md bg-[#f0f4f2] px-1.5 py-0.5 text-xs font-semibold tabular-nums text-[#52625c]">{{ c.quantity }}x</span>
                      {{ c.nameEn }}
                      <span v-if="c.setCode" class="ml-1.5 text-xs font-medium uppercase tracking-[0.03em] text-[#7a8782]">{{ c.setCode }}</span>
                    </td>
                    <td class="text-right">
                      <button class="btn-danger-ghost" :data-testid="'remove-' + c.id" @click="removeCard(c)">Remover</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div v-else class="grid gap-4" :class="gridCols === 5 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-5' : gridCols === 4 ? 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4' : 'grid-cols-2 sm:grid-cols-3'">
              <div v-for="c in group.cards" :key="c.id" class="group rounded-xl border border-[#dce6e1] bg-white p-2.5 shadow-[0_1px_2px_rgba(28,35,32,0.04)] transition-shadow hover:shadow-[0_8px_20px_rgba(40,70,55,0.07)]">
                <div class="relative aspect-[63/88] overflow-hidden rounded-lg bg-[#eef2f0] ring-1 ring-[#e3e8e6]">
                  <img v-if="c.imageSmall" :src="c.imageSmall" :alt="c.nameEn" loading="lazy" class="h-full w-full object-cover" />
                  <div v-else class="flex h-full items-center justify-center px-3 text-center text-xs text-[#73817b]">sem imagem</div>
                  <div class="absolute right-1.5 top-1.5 flex items-center gap-1">
                    <button
                      v-if="missingDetails(c) || cardErrors[c.id]"
                      type="button"
                      :data-testid="'resolve-error-' + c.id"
                      class="inline-flex h-7 w-7 items-center justify-center rounded-full bg-white/95 text-[#c24545] shadow-[0_1px_3px_rgba(0,0,0,0.16)] ring-1 ring-[#ebd2d2] hover:bg-[#fbf2f2]"
                      :title="cardErrors[c.id] || 'Sem detalhes/imagem. Clique para ver o erro.'"
                      aria-label="Ver erro"
                      @click="showCardError(c)"
                    >
                      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4">
                        <path fill-rule="evenodd" d="M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Zm-8-5a.75.75 0 0 1 .75.75v4.5a.75.75 0 0 1-1.5 0v-4.5A.75.75 0 0 1 10 5Zm0 10a1 1 0 1 0 0-2 1 1 0 0 0 0 2Z" clip-rule="evenodd" />
                      </svg>
                    </button>
                    <button
                      v-if="missingDetails(c) || cardErrors[c.id]"
                      type="button"
                      :data-testid="'resolve-' + c.id"
                      class="inline-flex h-7 w-7 items-center justify-center rounded-full bg-white/95 text-[#5a6963] shadow-[0_1px_3px_rgba(0,0,0,0.16)] ring-1 ring-[#d8e3de] hover:text-[#2f7a52] disabled:opacity-50"
                      :title="resolving[c.id] ? 'Buscando...' : 'Buscar detalhes novamente'"
                      aria-label="Buscar detalhes novamente"
                      :disabled="!!resolving[c.id]"
                      @click="resolveCard(c)"
                    >
                      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4" :class="resolving[c.id] ? 'animate-spin' : ''">
                        <path fill-rule="evenodd" d="M15.312 11.424a5.5 5.5 0 0 1-9.201 2.466l-.312-.311h2.433a.75.75 0 0 0 0-1.5H4.598a.75.75 0 0 0-.75.75v3.634a.75.75 0 0 0 1.5 0v-1.834l.277.277a7 7 0 0 0 11.712-3.138.75.75 0 0 0-1.449-.39l.424.046ZM10 3a6.97 6.97 0 0 0-4.95 2.05l-.277.277V3.493a.75.75 0 0 0-1.5 0v3.634c0 .414.336.75.75.75h3.634a.75.75 0 0 0 0-1.5H5.224l.312-.311A5.5 5.5 0 0 1 14.737 8.53a.75.75 0 1 0 1.45-.388A7.001 7.001 0 0 0 10 3Z" clip-rule="evenodd" />
                      </svg>
                    </button>
                    <button
                      type="button"
                      :data-testid="'remove-' + c.id"
                      class="inline-flex h-7 w-7 items-center justify-center rounded-full bg-white/95 text-[#66756f] shadow-[0_1px_3px_rgba(0,0,0,0.16)] ring-1 ring-[#d8e3de] hover:text-[#c24545]"
                      title="Remover"
                      aria-label="Remover"
                      @click="removeCard(c)"
                    >
                      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4">
                        <path fill-rule="evenodd" d="M8.75 1A2.75 2.75 0 0 0 6 3.75v.443c-.795.077-1.584.176-2.365.298a.75.75 0 1 0 .23 1.482l.149-.022 1.005 11.36A2.75 2.75 0 0 0 7.758 19.75h4.484a2.75 2.75 0 0 0 2.739-2.439l1.005-11.36.149.022a.75.75 0 0 0 .23-1.482A41.03 41.03 0 0 0 14 4.193V3.75A2.75 2.75 0 0 0 11.25 1h-2.5ZM10 4c.84 0 1.673.025 2.5.075V3.75c0-.69-.56-1.25-1.25-1.25h-2.5c-.69 0-1.25.56-1.25 1.25v.325C8.327 4.025 9.16 4 10 4ZM8.58 7.72a.75.75 0 0 0-1.5.06l.3 7.5a.75.75 0 1 0 1.5-.06l-.3-7.5Zm4.34.06a.75.75 0 1 0-1.5-.06l-.3 7.5a.75.75 0 1 0 1.5.06l.3-7.5Z" clip-rule="evenodd" />
                      </svg>
                    </button>
                  </div>
                </div>
                <div class="mt-2.5 text-sm font-medium leading-snug text-[#1f2d28]">
                  <span class="mr-1 inline-flex min-w-[1.6rem] items-center justify-center rounded-md bg-[#f0f4f2] px-1.5 py-0.5 text-[11px] font-semibold tabular-nums text-[#52625c]">{{ c.quantity }}x</span>
                  {{ c.nameEn }}
                  <span v-if="c.setCode" class="ml-1 text-[11px] font-medium uppercase tracking-[0.03em] text-[#7a8782]">{{ c.setCode }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </UCard>

      <DeckWantPanel :deck-id="deckId" />
    </template>
  </div>
</template>
