<script setup lang="ts">
import { computed } from "vue";
import type { WantRow } from "../api/client";
import CardThumb from "./CardThumb.vue";

const props = defineProps<{ rows: WantRow[] }>();

const visible = computed(() => props.rows || []);
</script>

<template>
  <div>
    <table class="table">
      <thead>
        <tr><th>Img</th><th>Nome</th><th>Progresso</th><th>Falta</th><th>Usada em</th></tr>
      </thead>
      <tbody>
        <tr v-for="r in visible" :key="r.nameKey" :data-testid="'want-' + r.nameKey">
          <td><CardThumb :src="r.imageSmall" :alt="r.nameEn" :size="32" /></td>
          <td>
            {{ r.nameEn }}
            <span v-if="r.isBasicOrToken" class="tag">básico/token</span>
          </td>
          <td>tenho {{ r.owned }} de {{ r.needed }}</td>
          <td>
            <span v-if="r.missing > 0" class="missing">faltam {{ r.missing }}</span>
            <span v-else class="ok">complete</span>
          </td>
          <td class="decks">
            <span v-for="d in r.decks || []" :key="d.id" class="tag">{{ d.name }} ({{ d.pool }})</span>
            <span v-if="!r.decks || r.decks.length === 0" class="muted">-</span>
          </td>
        </tr>
        <tr v-if="visible.length === 0"><td colspan="5" class="muted">Nada para mostrar.</td></tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.table { width: 100%; border-collapse: collapse; background: #fff; }
.table th, .table td { padding: 6px 8px; border-bottom: 1px solid #e5e5e5; text-align: left; vertical-align: middle; }
.tag { font-size: 11px; background: #eef; border-radius: 10px; padding: 1px 8px; margin-left: 4px; }
.decks .tag { margin-right: 4px; }
.muted { color: #666; font-size: 12px; }
.missing { color: #8a1c1c; font-weight: 600; }
.ok { color: #1f5c37; }
</style>
