<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { api, type ScryfallCard, type WantRow, type WishList } from "../api/client";
import CardThumb from "../components/CardThumb.vue";

const route = useRoute();
const id = String(route.params.id);

const list = ref<WishList | null>(null);
const wantRows = ref<WantRow[]>([]);
const loading = ref(false);
const error = ref("");
const message = ref("");

const searchQ = ref("");
const results = ref<ScryfallCard[]>([]);
const addQty = ref(1);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const [l, w] = await Promise.all([api.getWishList(id), api.getWishWant(id)]);
    list.value = l;
    wantRows.value = w.rows;
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar wish list";
  } finally {
    loading.value = false;
  }
}

function wantFor(key: string) {
  return wantRows.value.find((r) => r.nameKey === key);
}

async function search() {
  if (!searchQ.value.trim()) {
    results.value = [];
    return;
  }
  try {
    results.value = (await api.searchCards(searchQ.value.trim())).cards.slice(0, 10);
  } catch (e: any) {
    error.value = e?.message || "erro na busca";
  }
}

async function addCard(card: ScryfallCard) {
  try {
    await api.addWishCard(id, { nameEn: card.name, quantity: addQty.value || 1 });
    message.value = `${card.name} adicionada`;
    searchQ.value = "";
    results.value = [];
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao adicionar";
  }
}

async function patchQty(cardId: string, quantity: number) {
  try {
    await api.patchWishCard(id, cardId, { quantity });
  } catch (e: any) {
    error.value = e?.message || "erro ao alterar quantidade";
  }
}

async function removeCard(cardId: string, name: string) {
  if (!confirm(`Remover ${name}?`)) return;
  try {
    await api.deleteWishCard(id, cardId);
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao remover";
  }
}

onMounted(load);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="text-sm font-medium text-green-700">Want Lists</p>
        <h2 class="text-3xl font-bold tracking-tight text-slate-900">{{ list?.name || "Want list" }}</h2>
      </div>
      <RouterLink to="/wishlists" class="text-sm font-medium text-green-700 hover:text-green-800">← Voltar para Want Lists</RouterLink>
    </div>

    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{{ error }}</div>
    <div v-if="message" class="rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">{{ message }}</div>
    <div v-if="loading" class="py-8 text-sm text-slate-500">Carregando...</div>

    <template v-else-if="list">
      <UCard>
        <template #header><h3 class="text-base font-semibold text-slate-900">Adicionar carta</h3></template>
        <div class="flex flex-wrap items-end gap-3">
          <label class="min-w-[240px] flex-1 text-sm text-slate-700">Buscar (Scryfall)
            <input v-model="searchQ" data-testid="wish-search" placeholder="nome..." class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
          </label>
          <UButton color="neutral" variant="soft" data-testid="wish-search-btn" @click="search">Buscar</UButton>
          <label class="text-sm text-slate-700">Qtd
            <input type="number" min="1" v-model.number="addQty" class="mt-1 w-24 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
          </label>
        </div>
        <ul v-if="results.length" class="mt-3 divide-y divide-slate-100 rounded-xl border border-slate-200">
          <li v-for="(c, i) in results" :key="c.id + c.set + c.collectorNumber" class="flex items-center gap-3 px-3 py-2">
            <CardThumb :src="c.imageThumb" :alt="c.name" :size="32" />
            <span class="flex-1 text-sm text-slate-700">{{ c.name }} · {{ c.set.toUpperCase() }} #{{ c.collectorNumber }}</span>
            <UButton size="xs" color="primary" :data-testid="'add-result-' + i" @click="addCard(c)">Adicionar</UButton>
          </li>
        </ul>
      </UCard>

      <UCard>
        <template #header><h3 class="text-base font-semibold text-slate-900">Cartas</h3></template>
        <div class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
                <th class="px-3 py-3">Img</th>
                <th class="px-3 py-3">Nome</th>
                <th class="px-3 py-3">Qtd</th>
                <th class="px-3 py-3">Progresso</th>
                <th class="px-3 py-3"></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="c in list.cards" :key="c.id">
                <td class="px-3 py-2"><CardThumb :src="c.imageSmall || wantFor(c.nameKey)?.imageSmall" :alt="c.nameEn" :size="32" /></td>
                <td class="px-3 py-2 font-medium text-slate-900">{{ c.nameEn }}</td>
                <td class="px-3 py-2">
                  <input type="number" min="1" :value="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c.id, Number(($event.target as HTMLInputElement).value))" class="w-24 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
                </td>
                <td class="px-3 py-2 text-slate-600">
                  <template v-if="wantFor(c.nameKey)">
                    tenho {{ wantFor(c.nameKey)!.owned }} de {{ wantFor(c.nameKey)!.needed }}
                    <span v-if="wantFor(c.nameKey)!.missing > 0" class="text-red-700">(faltam {{ wantFor(c.nameKey)!.missing }})</span>
                    <span v-else class="text-green-700">(complete)</span>
                  </template>
                  <span v-else class="text-slate-400">-</span>
                </td>
                <td class="px-3 py-2">
                  <UButton size="xs" color="error" variant="ghost" @click="removeCard(c.id, c.nameEn)">Remover</UButton>
                </td>
              </tr>
              <tr v-if="list.cards.length === 0">
                <td colspan="5" class="px-3 py-8 text-center text-sm text-slate-500">Nenhuma carta ainda.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </UCard>
    </template>
  </div>
</template>
