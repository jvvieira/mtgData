<script setup lang="ts">
import { onMounted, ref } from "vue";
import { api, type Deck } from "../api/client";

const decks = ref<Deck[]>([]);
const loading = ref(false);
const error = ref("");
const message = ref("");

const newName = ref("");
const newPool = ref<"exclusive" | "shared">("exclusive");
const newFormat = ref("");
const newText = ref("");

const FORMATS = [
  { value: "commander", label: "Commander" },
  { value: "standard", label: "Standard" },
  { value: "modern", label: "Modern" },
  { value: "pioneer", label: "Pioneer" },
  { value: "pauper", label: "Pauper" },
  { value: "legacy", label: "Legacy" },
  { value: "vintage", label: "Vintage" },
  { value: "brawl", label: "Brawl" },
  { value: "other", label: "Outro" },
];
const formatLabel = (v?: string) => FORMATS.find((f) => f.value === v)?.label || v || "";

async function load() {
  loading.value = true;
  error.value = "";
  try {
    decks.value = await api.listDecks();
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar decks";
  } finally {
    loading.value = false;
  }
}

async function create() {
  if (!newName.value.trim()) return;
  try {
    await api.createDeck({
      name: newName.value.trim(),
      pool: newPool.value,
      format: newFormat.value || undefined,
      text: newText.value || undefined,
    });
    message.value = `Deck "${newName.value.trim()}" criado`;
    newName.value = "";
    newPool.value = "exclusive";
    newFormat.value = "";
    newText.value = "";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao criar deck";
  }
}

async function remove(id: string, name: string) {
  if (!confirm(`Excluir o deck "${name}"?`)) return;
  try {
    await api.deleteDeck(id);
    message.value = `Deck "${name}" excluído`;
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao excluir deck";
  }
}

onMounted(load);
</script>

<template>
  <div class="space-y-6">
    <div>
      <p class="text-sm font-medium text-green-700">Coleção</p>
      <h2 class="text-3xl font-bold tracking-tight text-slate-900">Decks</h2>
      <p class="mt-1 text-sm text-slate-500">Gerencie seus decks e a want gerada por eles.</p>
    </div>

    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{{ error }}</div>
    <div v-if="message" class="rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">{{ message }}</div>

    <div class="grid gap-6 lg:grid-cols-2">
      <UCard>
        <template #header><h3 class="text-base font-semibold text-slate-900">Meus decks</h3></template>
        <div v-if="loading" class="text-sm text-slate-500">Carregando...</div>
        <ul v-else class="divide-y divide-slate-100">
          <li v-for="d in decks" :key="d.id" class="flex flex-wrap items-center gap-3 py-3">
            <RouterLink :to="`/decks/${d.id}`" class="min-w-[140px] flex-1 font-semibold text-slate-900 hover:text-green-700">{{ d.name }}</RouterLink>
            <span class="inline-flex rounded-full bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-600">{{ d.pool === 'exclusive' ? 'exclusivo' : 'compartilhado' }}</span>
            <span v-if="d.format" class="inline-flex rounded-full bg-green-50 px-2.5 py-1 text-xs font-semibold text-green-700">{{ formatLabel(d.format) }}</span>
            <span class="text-xs text-slate-500">{{ d.cards.length }} cartas</span>
            <UButton size="xs" color="error" variant="ghost" :data-testid="'delete-deck-' + d.id" @click="remove(d.id, d.name)">Excluir</UButton>
          </li>
          <li v-if="decks.length === 0" class="py-3 text-sm text-slate-500">Nenhum deck ainda.</li>
        </ul>
      </UCard>

      <UCard>
        <template #header><h3 class="text-base font-semibold text-slate-900">Novo deck</h3></template>
        <div class="space-y-4">
          <div class="grid gap-3 sm:grid-cols-[1fr_220px_220px]">
            <label class="text-sm text-slate-700">Nome
              <input v-model="newName" data-testid="new-name" placeholder="Nome do deck" class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
            </label>
            <label class="text-sm text-slate-700">Formato
              <select v-model="newFormat" data-testid="new-format" class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
                <option value="">Selecione...</option>
                <option v-for="f in FORMATS" :key="f.value" :value="f.value">{{ f.label }}</option>
              </select>
            </label>
            <label class="text-sm text-slate-700">Pool
              <select v-model="newPool" data-testid="new-pool" class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
                <option value="exclusive">Exclusivo</option>
                <option value="shared">Compartilhado</option>
              </select>
            </label>
          </div>
          <label class="block text-sm text-slate-700">Colar decklist (opcional)
            <textarea v-model="newText" data-testid="new-text" rows="8" placeholder="4 Lightning Bolt&#10;20 Mountain" class="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-sm"></textarea>
          </label>
          <p class="rounded-xl bg-amber-50 px-3 py-2 text-xs text-amber-800">Ao colar texto, a lista inteira do deck é substituída pelas linhas coladas.</p>
          <UButton color="primary" data-testid="create-deck" @click="create">Criar deck</UButton>
        </div>
      </UCard>
    </div>
  </div>
</template>
