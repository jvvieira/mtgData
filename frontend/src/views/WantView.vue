<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { api, type WantRow } from "../api/client";
import WantRowTable from "../components/WantRowTable.vue";

const rows = ref<WantRow[]>([]);
const loading = ref(false);
const error = ref("");
const includeBasics = ref(false);
const onlyMissing = ref(false);

const visible = computed(() =>
  onlyMissing.value ? rows.value.filter((r) => r.missing > 0) : rows.value,
);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    rows.value = (await api.getGeneralWant(includeBasics.value)).rows;
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar want";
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
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 class="page-title">Want automática</h1>
        <p class="page-subtitle">Cartas que seus decks pedem e o quanto você já tem na coleção.</p>
      </div>
      <RouterLink to="/wishlists" class="inline-flex items-center gap-1.5 text-sm font-medium text-[#2f7a52] transition-colors hover:text-[#225f41]">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M19 12H5m6-5-5 5 5 5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>
        Voltar para Want Lists
      </RouterLink>
    </div>

    <div v-if="error" class="status-error flex flex-wrap items-center gap-2">
      <span>{{ error }}</span>
      <button class="font-medium underline underline-offset-2 hover:no-underline" @click="load">Tentar de novo</button>
    </div>

    <UCard class="overflow-hidden" :ui="{ body: 'p-0' }">
      <div class="flex flex-wrap items-center gap-x-6 gap-y-3 border-b border-[#e6ece9] bg-[#fbfcfb] px-5 py-4">
        <label class="flex items-center gap-2.5 text-sm text-[#41524c]">
          <input type="checkbox" data-testid="include-basics" v-model="includeBasics" class="h-4 w-4 rounded border-[#bfcfca] text-[#2f7a52] focus:ring-[#7fb394]" />
          Incluir básicos/tokens
        </label>
        <label class="flex items-center gap-2.5 text-sm text-[#41524c]">
          <input type="checkbox" data-testid="only-missing" v-model="onlyMissing" class="h-4 w-4 rounded border-[#bfcfca] text-[#2f7a52] focus:ring-[#7fb394]" />
          Somente faltantes
        </label>
        <div class="ml-auto text-sm text-[#6a7872]">
          <span class="font-medium tabular-nums text-[#3f4d48]">{{ visible.length }}</span> itens
        </div>
      </div>

      <div class="p-0">
        <div v-if="loading" class="flex items-center justify-center gap-3 px-6 py-16 text-sm text-[#6a7872]">
          <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-[#c9d8d1]" style="border-top-color:#2f7a52"></span>
          Carregando want list...
        </div>
        <WantRowTable v-else :rows="visible" />
      </div>
    </UCard>
  </div>
</template>
