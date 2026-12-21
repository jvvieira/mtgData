<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { api, type WantRow } from "../api/client";
import WantRowTable from "../components/WantRowTable.vue";

const props = defineProps<{ deckId: string }>();

const rows = ref<WantRow[]>([]);
const loading = ref(false);
const error = ref("");
const includeBasics = ref(false);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    rows.value = (await api.getDeckWant(props.deckId, includeBasics.value)).rows;
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar want do deck";
  } finally {
    loading.value = false;
  }
}

watch(includeBasics, () => {
  void load();
});

onMounted(load);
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
    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{{ error }}</div>
    <div v-if="loading" class="py-6 text-sm text-slate-500">Carregando...</div>
    <WantRowTable v-else :rows="rows" />
  </UCard>
</template>
