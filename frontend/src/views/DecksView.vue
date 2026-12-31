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
      <h1 class="page-title">Decks</h1>
      <p class="page-subtitle">Gerencie seus decks e acompanhe o que falta para montá-los.</p>
    </div>

    <div v-if="error" class="status-error">{{ error }}</div>
    <div v-if="message" class="status-success">{{ message }}</div>

    <div class="grid gap-6 xl:grid-cols-[minmax(0,1.1fr)_minmax(0,0.9fr)]">
      <UCard class="overflow-hidden" :ui="{ body: 'p-0', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
        <template #header>
          <div class="flex items-center justify-between gap-3">
            <h2 class="text-base font-semibold text-[#1f2d28]">Meus decks</h2>
            <span class="text-xs font-medium text-[#6f7d77]">{{ decks.length }} {{ decks.length === 1 ? 'deck' : 'decks' }}</span>
          </div>
        </template>
        <div v-if="loading" class="px-5 py-10 text-sm text-[#6a7872]">Carregando decks...</div>
        <ul v-else class="divide-y divide-[#ebefed]">
          <li v-for="d in decks" :key="d.id" class="flex flex-wrap items-center gap-3 px-5 py-4 transition-colors hover:bg-[#f8faf9]">
            <div class="min-w-[180px] flex-1">
              <RouterLink :to="`/decks/${d.id}`" class="font-semibold text-[#1f2d28] transition-colors hover:text-[#2a6d4d]">{{ d.name }}</RouterLink>
              <p class="mt-0.5 text-xs text-[#6f7d77]">{{ d.cards.length }} cartas</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <span class="pill pill-neutral">{{ d.pool === 'exclusive' ? 'Exclusivo' : 'Compartilhado' }}</span>
              <span v-if="d.format" class="pill pill-brand">{{ formatLabel(d.format) }}</span>
            </div>
            <UButton size="xs" color="error" variant="ghost" class="!rounded-lg" :data-testid="'delete-deck-' + d.id" @click="remove(d.id, d.name)">Excluir</UButton>
          </li>
          <li v-if="decks.length === 0" class="px-5 py-14 text-center">
            <p class="text-sm font-medium text-[#3f4d48]">Nenhum deck ainda</p>
            <p class="mt-1 text-sm text-[#72807a]">Crie seu primeiro deck no formulário ao lado.</p>
          </li>
        </ul>
      </UCard>

      <UCard class="overflow-hidden" :ui="{ body: 'p-5 space-y-5', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
        <template #header>
          <div>
            <h2 class="text-base font-semibold text-[#1f2d28]">Novo deck</h2>
            <p class="mt-0.5 text-sm text-[#6a7872]">Crie um deck vazio ou cole uma lista pronta.</p>
          </div>
        </template>
        <div class="space-y-4">
          <div class="grid gap-4 sm:grid-cols-2">
            <label class="field-label sm:col-span-2">Nome
              <input v-model="newName" data-testid="new-name" placeholder="Nome do deck" class="field-input" />
            </label>
            <label class="field-label">Formato
              <select v-model="newFormat" data-testid="new-format" class="field-input">
                <option value="">Selecione...</option>
                <option v-for="f in FORMATS" :key="f.value" :value="f.value">{{ f.label }}</option>
              </select>
            </label>
            <label class="field-label">Pool
              <select v-model="newPool" data-testid="new-pool" class="field-input">
                <option value="exclusive">Exclusivo</option>
                <option value="shared">Compartilhado</option>
              </select>
            </label>
          </div>
          <label class="field-label">Colar decklist (opcional)
            <textarea v-model="newText" data-testid="new-text" rows="8" placeholder="4 Lightning Bolt&#10;20 Mountain" class="field-input min-h-[180px] font-mono text-[13px] leading-relaxed"></textarea>
          </label>
          <p class="rounded-xl border border-[#efe3c8] bg-[#fffaf0] px-3.5 py-3 text-xs leading-relaxed text-[#7a6532]">
            <span class="font-semibold">Atenção:</span> ao colar texto, a lista inteira do deck será substituída pelas linhas coladas.
          </p>
          <div class="pt-1">
            <UButton color="primary" class="!rounded-[10px] !font-semibold" data-testid="create-deck" @click="create">Criar deck</UButton>
          </div>
        </div>
      </UCard>
    </div>
  </div>
</template>
