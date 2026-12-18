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
  <section class="panel">
    <div class="head">
      <h3>Want do deck</h3>
      <label><input type="checkbox" v-model="includeBasics" /> incluir básicos/tokens</label>
    </div>
    <div v-if="error" class="banner error">{{ error }}</div>
    <div v-if="loading">Carregando...</div>
    <WantRowTable v-else :rows="rows" />
  </section>
</template>

<style scoped>
.panel { background: #fff; border: 1px solid #ddd; border-radius: 6px; padding: 12px; margin-top: 16px; }
.head { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.head h3 { margin: 0 0 8px; }
.head label { display: flex; align-items: center; gap: 6px; font-size: 12px; }
.banner { padding: 8px 12px; border-radius: 4px; margin: 8px 0; }
.banner.error { background:#fde8e8; color:#8a1c1c; }
</style>
