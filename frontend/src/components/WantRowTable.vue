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
  <div class="overflow-x-auto">
    <table class="min-w-full text-sm">
      <thead>
        <tr class="border-b border-slate-200 text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
          <th v-if="selectable" class="px-3 py-3">Sel.</th>
          <th class="px-3 py-3">Img</th>
          <th class="px-3 py-3">Nome</th>
          <th class="px-3 py-3">Progresso</th>
          <th class="px-3 py-3">Falta</th>
          <th class="px-3 py-3">Usada em</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-slate-100">
        <tr v-for="r in visible" :key="r.nameKey" :data-testid="'want-' + r.nameKey">
          <td v-if="selectable" class="px-3 py-2">
            <input
              type="checkbox"
              class="h-4 w-4 rounded border-slate-300 text-green-600"
              :disabled="r.missing <= 0"
              :checked="isSelected(r.nameKey)"
              @change="emit('toggle', r.nameKey, ($event.target as HTMLInputElement).checked)"
            />
          </td>
          <td class="px-3 py-2"><CardThumb :src="r.imageSmall" :alt="r.nameEn" :size="32" /></td>
          <td class="px-3 py-2 font-medium text-slate-900">
            {{ r.nameEn }}
            <span v-if="r.isBasicOrToken" class="ml-1 inline-flex rounded-full bg-slate-100 px-2 py-0.5 text-xs text-slate-500">básico/token</span>
          </td>
          <td class="px-3 py-2 text-slate-600">tenho {{ r.owned }} de {{ r.needed }}</td>
          <td class="px-3 py-2">
            <span v-if="r.missing > 0" class="inline-flex rounded-full bg-red-50 px-2 py-1 text-xs font-semibold text-red-700">faltam {{ r.missing }}</span>
            <span v-else class="inline-flex rounded-full bg-green-50 px-2 py-1 text-xs font-semibold text-green-700">complete</span>
          </td>
          <td class="px-3 py-2">
            <div class="flex flex-wrap gap-1">
              <span v-for="d in r.decks || []" :key="d.id" class="inline-flex rounded-full bg-slate-100 px-2 py-0.5 text-xs text-slate-600">{{ d.name }} ({{ d.pool }})</span>
              <span v-if="!r.decks || r.decks.length === 0" class="text-xs text-slate-400">-</span>
            </div>
          </td>
        </tr>
        <tr v-if="visible.length === 0">
          <td :colspan="selectable ? 6 : 5" class="px-3 py-8 text-center text-sm text-slate-500">Nada para mostrar.</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
