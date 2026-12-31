<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { api, type Location, type WantRow } from "../api/client";
import WantRowTable from "../components/WantRowTable.vue";

const props = defineProps<{ deckId: string }>();

const rows = ref<WantRow[]>([]);
const loading = ref(false);
const error = ref("");
const includeBasics = ref(false);
const locations = ref<Location[]>([]);
const selectedKeys = ref<string[]>([]);
const targetLocationId = ref("");
const adding = ref(false);
const message = ref("");
const typeFilter = ref("");
const setFilter = ref("");

function primaryType(typeLine?: string): string {
  const tl = (typeLine || "").toLowerCase();
  if (!tl) return "Sem tipo";
  const typePart = tl.split(/[—-]/)[0];
  const known = [
    { key: "creature", label: "Creature" },
    { key: "instant", label: "Instant" },
    { key: "sorcery", label: "Sorcery" },
    { key: "artifact", label: "Artifact" },
    { key: "enchantment", label: "Enchantment" },
    { key: "planeswalker", label: "Planeswalker" },
    { key: "land", label: "Land" },
    { key: "battle", label: "Battle" },
  ];
  let best: { pos: number; label: string } | null = null;
  for (const t of known) {
    const idx = typePart.indexOf(t.key);
    if (idx >= 0 && (!best || idx > best.pos)) best = { pos: idx, label: t.label };
  }
  return best ? best.label : "Outro";
}

const missingRows = computed(() => rows.value.filter((r) => r.missing > 0));
const visibleRows = computed(() =>
  missingRows.value.filter(
    (r) =>
      (!typeFilter.value || primaryType(r.typeLine) === typeFilter.value) &&
      (!setFilter.value || (r.setCode || "").toLowerCase() === setFilter.value),
  ),
);
const typeOptions = computed(() => {
  const set = new Set<string>();
  for (const r of missingRows.value) set.add(primaryType(r.typeLine));
  return [...set].sort((a, b) => a.localeCompare(b, "pt-BR"));
});
const setOptions = computed(() => {
  const set = new Set<string>();
  for (const r of missingRows.value) {
    const code = (r.setCode || "").trim().toLowerCase();
    if (code) set.add(code);
  }
  return [...set].sort((a, b) => a.localeCompare(b, "pt-BR"));
});
const sortedLocations = computed(() =>
  [...locations.value].sort((a, b) => a.name.localeCompare(b.name, "pt-BR", { sensitivity: "base" })),
);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    rows.value = (await api.getDeckWant(props.deckId, includeBasics.value)).rows;
    selectedKeys.value = selectedKeys.value.filter((k) => rows.value.some((r) => r.nameKey === k && r.missing > 0));
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar want do deck";
  } finally {
    loading.value = false;
  }
}

async function loadLocations() {
  try {
    locations.value = await api.listLocations();
    if (!targetLocationId.value && sortedLocations.value[0]) targetLocationId.value = sortedLocations.value[0].id;
  } catch {
    /* ignore */
  }
}

function toggle(key: string, checked: boolean) {
  if (checked) {
    if (!selectedKeys.value.includes(key)) selectedKeys.value = [...selectedKeys.value, key];
  } else {
    selectedKeys.value = selectedKeys.value.filter((k) => k !== key);
  }
}

function selectAllMissing() {
  const selected = new Set(selectedKeys.value);
  for (const r of visibleRows.value) selected.add(r.nameKey);
  selectedKeys.value = [...selected];
}
function clearSelection() {
  selectedKeys.value = [];
}

async function addSelectedToFolder() {
  if (!targetLocationId.value || selectedKeys.value.length === 0) return;
  adding.value = true;
  error.value = "";
  message.value = "";
  try {
    const selected = rows.value.filter((r) => selectedKeys.value.includes(r.nameKey) && r.missing > 0);
    let ok = 0;
    const failures: string[] = [];
    for (const r of selected) {
      try {
        const res = await api.searchCards(r.nameEn);
        const needle = r.nameEn.trim().toLowerCase();
        const card = res.cards.find((c) => c.name.trim().toLowerCase() === needle) || res.cards[0];
        if (!card) {
          failures.push(`${r.nameEn}: não encontrada no Scryfall`);
          continue;
        }
        await api.addItem(targetLocationId.value, {
          scryfallId: card.id,
          oracleId: card.oracleId,
          setCode: card.set,
          collectorNumber: card.collectorNumber,
          quantity: r.missing,
          condition: "NM",
          language: "EN",
        });
        ok++;
      } catch (e: any) {
        failures.push(`${r.nameEn}: ${e?.message || "erro"}`);
      }
    }
    message.value = ok > 0 ? `${ok} carta(s) adicionada(s) à pasta.` : "";
    if (failures.length) error.value = failures.slice(0, 3).join(" | ");
    selectedKeys.value = [];
    await load();
  } finally {
    adding.value = false;
  }
}

watch(includeBasics, () => {
  void load();
});

watch([typeFilter, setFilter], () => {
  const visibleKeys = new Set(visibleRows.value.map((r) => r.nameKey));
  selectedKeys.value = selectedKeys.value.filter((k) => visibleKeys.has(k));
});

onMounted(async () => {
  await Promise.all([loadLocations(), load()]);
});
</script>

<template>
  <UCard class="overflow-hidden" :ui="{ body: 'p-0', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h3 class="text-base font-semibold text-[#1f2d28]">Want do deck</h3>
          <p class="mt-0.5 text-sm text-[#6a7872]">Selecione faltantes e envie para uma pasta do inventário.</p>
        </div>
        <label class="flex items-center gap-2.5 text-sm text-[#41524c]">
          <input type="checkbox" v-model="includeBasics" class="h-4 w-4 rounded border-[#bfcfca] text-[#2f7a52] focus:ring-[#7fb394]" />
          Incluir básicos/tokens
        </label>
      </div>
    </template>

    <div class="space-y-4 p-5">
      <div v-if="error" class="status-error">{{ error }}</div>
      <div v-if="message" class="status-success">{{ message }}</div>

      <div class="flex flex-wrap items-end gap-3" data-testid="want-filters">
        <label class="field-label min-w-[200px]">Tipo
          <select v-model="typeFilter" data-testid="want-filter-type" class="field-input">
            <option value="">Todos os tipos</option>
            <option v-for="t in typeOptions" :key="t" :value="t">{{ t }}</option>
          </select>
        </label>
        <label class="field-label min-w-[200px]">Edição
          <select v-model="setFilter" data-testid="want-filter-set" class="field-input">
            <option value="">Todas as edições</option>
            <option v-for="s in setOptions" :key="s" :value="s">{{ s.toUpperCase() }}</option>
          </select>
        </label>
        <button
          v-if="typeFilter || setFilter"
          type="button"
          class="btn-ghost"
          data-testid="want-clear-filters"
          @click="typeFilter = ''; setFilter = ''"
        >
          Limpar filtros
        </button>
      </div>

      <div class="flex flex-wrap items-end gap-3 rounded-xl border border-[#e7ece9] bg-[#fafcfb] p-4">
        <label class="field-label min-w-[220px]">Adicionar selecionadas à pasta
          <select v-model="targetLocationId" data-testid="want-target-location" class="field-input">
            <option v-for="l in sortedLocations" :key="l.id" :value="l.id">{{ l.name }}</option>
          </select>
        </label>
        <UButton color="primary" size="sm" class="!rounded-[10px]" data-testid="want-add-to-folder" :disabled="!targetLocationId || selectedKeys.length === 0 || adding" @click="addSelectedToFolder">
          {{ adding ? "Adicionando..." : `Adicionar à pasta (${selectedKeys.length})` }}
        </UButton>
        <button type="button" class="btn-ghost" @click="selectAllMissing">Selecionar faltantes</button>
        <button type="button" class="btn-ghost" @click="clearSelection">Limpar seleção</button>
      </div>

      <div v-if="loading" class="flex items-center gap-3 px-1 py-8 text-sm text-[#6a7872]">
        <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-[#c9d8d1]" style="border-top-color:#2f7a52"></span>
        Carregando...
      </div>
      <div v-else-if="missingRows.length === 0" class="rounded-xl border border-[#e6ece9] bg-[#f8faf9] px-5 py-10 text-center">
        <p class="text-sm font-medium text-[#3f4d48]">Nenhuma carta faltando</p>
        <p class="mt-1 text-sm text-[#72807a]">Este deck está completo com base na sua coleção.</p>
      </div>
      <div v-else-if="visibleRows.length === 0" class="rounded-xl border border-[#e6ece9] bg-[#f8faf9] px-5 py-10 text-center">
        <p class="text-sm font-medium text-[#3f4d48]">Nenhum faltante com esses filtros</p>
        <p class="mt-1 text-sm text-[#72807a]">Tente outro tipo ou edição para ver outras cartas faltantes.</p>
      </div>
      <WantRowTable v-else :rows="visibleRows" :selected-keys="selectedKeys" selectable @toggle="toggle" />
    </div>
  </UCard>
</template>
