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
  <div>
    <h2>Want geral</h2>
    <p class="muted">Cartas que seus decks pedem e o quanto você já tem na coleção.</p>

    <div v-if="error" class="banner error">{{ error }} <button @click="load">tentar de novo</button></div>

    <div class="filters">
      <label>
        <input type="checkbox" data-testid="include-basics" v-model="includeBasics" />
        incluir básicos/tokens
      </label>
      <label>
        <input type="checkbox" data-testid="only-missing" v-model="onlyMissing" />
        somente faltantes
      </label>
    </div>

    <div v-if="loading">Carregando...</div>
    <WantRowTable v-else :rows="visible" />
  </div>
</template>

<style scoped>
.muted { color: #666; font-size: 12px; }
.filters { display: flex; gap: 16px; margin: 12px 0; }
.filters label { display: flex; align-items: center; gap: 6px; font-size: 13px; }
.banner { padding: 8px 12px; border-radius: 4px; margin: 8px 0; }
.banner.error { background:#fde8e8; color:#8a1c1c; }
</style>
