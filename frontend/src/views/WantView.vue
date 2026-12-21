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
        <p class="text-sm font-medium text-green-700">Want Lists</p>
        <h2 class="text-3xl font-bold tracking-tight text-slate-900">Want automática</h2>
        <p class="mt-1 text-sm text-slate-500">Cartas que seus decks pedem e o quanto você já tem na coleção.</p>
      </div>
      <RouterLink to="/wishlists" class="text-sm font-medium text-green-700 hover:text-green-800">← Voltar para Want Lists</RouterLink>
    </div>

    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
      {{ error }} <button class="ml-2 underline" @click="load">tentar de novo</button>
    </div>

    <UCard>
      <div class="flex flex-wrap gap-6">
        <label class="flex items-center gap-2 text-sm text-slate-700">
          <input type="checkbox" data-testid="include-basics" v-model="includeBasics" class="h-4 w-4 rounded border-slate-300 text-green-600" />
          incluir básicos/tokens
        </label>
        <label class="flex items-center gap-2 text-sm text-slate-700">
          <input type="checkbox" data-testid="only-missing" v-model="onlyMissing" class="h-4 w-4 rounded border-slate-300 text-green-600" />
          somente faltantes
        </label>
      </div>

      <div class="mt-4">
        <div v-if="loading" class="py-8 text-sm text-slate-500">Carregando...</div>
        <WantRowTable v-else :rows="visible" />
      </div>
    </UCard>
  </div>
</template>
