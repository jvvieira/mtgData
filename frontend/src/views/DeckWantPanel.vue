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

const missingRows = computed(() => rows.value.filter((r) => r.missing > 0));
const visibleRows = computed(() => missingRows.value);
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
  selectedKeys.value = missingRows.value.map((r) => r.nameKey);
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

onMounted(async () => {
  await Promise.all([loadLocations(), load()]);
});
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h3 class="text-base font-semibold text-slate-900">Want do deck</h3>
        <label class="flex items-center gap-2 text-sm text-slate-700">
          <input type="checkbox" v-model="includeBasics" class="h-4 w-4 rounded border-slate-300 text-green-600" />
          incluir básicos/tokens
        </label>
      </div>
    </template>
    <div v-if="error" class="mb-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{{ error }}</div>
    <div v-if="message" class="mb-3 rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">{{ message }}</div>

    <div class="mb-3 flex flex-wrap items-end gap-3">
      <label class="text-sm text-slate-700">Adicionar selecionadas à pasta
        <select v-model="targetLocationId" data-testid="want-target-location" class="mt-1 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
          <option v-for="l in sortedLocations" :key="l.id" :value="l.id">{{ l.name }}</option>
        </select>
      </label>
      <UButton color="primary" size="sm" data-testid="want-add-to-folder" :disabled="!targetLocationId || selectedKeys.length === 0 || adding" @click="addSelectedToFolder">
        {{ adding ? "Adicionando..." : `Adicionar à pasta (${selectedKeys.length})` }}
      </UButton>
      <UButton color="neutral" variant="ghost" size="sm" @click="selectAllMissing">Selecionar faltantes</UButton>
      <UButton color="neutral" variant="ghost" size="sm" @click="clearSelection">Limpar</UButton>
    </div>

    <div v-if="loading" class="py-6 text-sm text-slate-500">Carregando...</div>
    <div v-else-if="visibleRows.length === 0" class="py-6 text-sm text-slate-500">Nenhuma carta faltando (todas completas).</div>
    <WantRowTable v-else :rows="visibleRows" :selected-keys="selectedKeys" selectable @toggle="toggle" />
  </UCard>
</template>
