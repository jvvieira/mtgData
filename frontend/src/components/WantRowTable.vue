<script setup lang="ts">
import { computed } from "vue";
import type { WantRow } from "../api/client";
import CardThumb from "./CardThumb.vue";

const props = defineProps<{ rows: WantRow[]; selectable?: boolean; selectedKeys?: string[] }>();
const emit = defineEmits<{ (e: "toggle", key: string, checked: boolean): void }>();

const visible = computed(() => props.rows || []);
function isSelected(key: string) {
  return (props.selectedKeys || []).includes(key);
}
</script>

<template>
  <div class="table-wrap">
    <table class="data-table">
      <thead>
        <tr>
          <th v-if="selectable" class="!w-12">Sel.</th>
          <th class="!w-[72px]">Carta</th>
          <th>Nome</th>
          <th>Progresso</th>
          <th>Falta</th>
          <th>Usada em</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="r in visible" :key="r.nameKey" :data-testid="'want-' + r.nameKey">
          <td v-if="selectable">
            <input
              type="checkbox"
              class="h-4 w-4 rounded border-[#bfcfca] text-[#2f7a52] focus:ring-[#7fb394]"
              :disabled="r.missing <= 0"
              :checked="isSelected(r.nameKey)"
              @change="emit('toggle', r.nameKey, ($event.target as HTMLInputElement).checked)"
            />
          </td>
          <td class="!py-2"><CardThumb :src="r.imageSmall" :alt="r.nameEn" :size="36" /></td>
          <td class="font-medium !text-[#1f2d28]">
            <div class="flex flex-wrap items-center gap-2">
              <span>{{ r.nameEn }}</span>
              <span v-if="r.isBasicOrToken" class="pill pill-neutral">básico/token</span>
            </div>
          </td>
          <td class="tabular-nums !text-[#55645e]">tenho {{ r.owned }} de {{ r.needed }}</td>
          <td>
            <span v-if="r.missing > 0" class="pill pill-danger">faltam {{ r.missing }}</span>
            <span v-else class="pill pill-success">completa</span>
          </td>
          <td>
            <div class="flex flex-wrap gap-1.5">
              <span v-for="d in r.decks || []" :key="d.id" class="pill pill-neutral">{{ d.name }} <span class="ml-0.5 opacity-70">({{ d.pool }})</span></span>
              <span v-if="!r.decks || r.decks.length === 0" class="text-xs text-[#8a9691]">—</span>
            </div>
          </td>
        </tr>
        <tr v-if="visible.length === 0">
          <td :colspan="selectable ? 6 : 5" class="px-6 py-14 text-center">
            <p class="text-sm font-medium text-[#3f4d48]">Nada para mostrar</p>
            <p class="mt-1 text-sm text-[#72807a]">Quando houver cartas nesta lista, elas aparecem aqui.</p>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
