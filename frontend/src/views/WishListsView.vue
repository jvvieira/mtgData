<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { api, type WishList } from "../api/client";

const lists = ref<WishList[]>([]);
const loading = ref(false);
const error = ref("");
const message = ref("");
const newName = ref("");

const autoMissing = ref<number | null>(null);
const autoLoading = ref(false);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    lists.value = await api.listWishLists();
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar want lists";
  } finally {
    loading.value = false;
  }
}

async function loadAuto() {
  autoLoading.value = true;
  try {
    const res = await api.getGeneralWant(false);
    autoMissing.value = res.rows.filter((r) => r.missing > 0).length;
  } catch {
    autoMissing.value = null;
  } finally {
    autoLoading.value = false;
  }
}

async function create() {
  if (!newName.value.trim()) return;
  try {
    await api.createWishList({ name: newName.value.trim() });
    message.value = `Want list "${newName.value.trim()}" criada`;
    newName.value = "";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao criar want list";
  }
}

async function rename(id: string, current: string) {
  const name = prompt("Novo nome:", current);
  if (!name || !name.trim() || name.trim() === current) return;
  try {
    await api.renameWishList(id, { name: name.trim() });
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao renomear";
  }
}

async function remove(id: string, name: string) {
  if (!confirm(`Excluir a want list "${name}"?`)) return;
  try {
    await api.deleteWishList(id);
    message.value = `Want list "${name}" excluída`;
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao excluir";
  }
}

const sortedLists = computed(() => lists.value);

onMounted(async () => {
  await Promise.all([load(), loadAuto()]);
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <p class="text-sm font-medium text-green-700">Coleção</p>
      <h2 class="text-3xl font-bold tracking-tight text-slate-900">Want Lists</h2>
      <p class="mt-1 text-sm text-slate-500">A want automática dos decks e suas listas nomeadas em um só lugar.</p>
    </div>

    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{{ error }}</div>
    <div v-if="message" class="rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">{{ message }}</div>

    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <RouterLink to="/want" class="group block rounded-2xl border border-green-200 bg-white p-5 shadow-sm transition hover:border-green-300 hover:shadow-md" data-testid="auto-want-card">
        <div class="flex items-start justify-between gap-3">
          <div>
            <div class="inline-flex items-center rounded-full bg-green-50 px-2.5 py-1 text-xs font-semibold text-green-700">Automática</div>
            <h3 class="mt-3 text-lg font-semibold text-slate-900 group-hover:text-green-700">Want automática</h3>
            <p class="mt-1 text-sm text-slate-500">Cartas que faltam para seus decks.</p>
          </div>
          <div class="text-right">
            <div class="text-2xl font-bold text-slate-900">{{ autoLoading ? '…' : (autoMissing ?? '—') }}</div>
            <div class="text-xs text-slate-500">faltando</div>
          </div>
        </div>
      </RouterLink>

      <div v-for="l in sortedLists" :key="l.id" class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <RouterLink :to="`/wishlists/${l.id}`" class="group block">
          <div class="flex items-start justify-between gap-3">
            <div>
              <div class="inline-flex items-center rounded-full bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-600">Lista</div>
              <h3 class="mt-3 text-lg font-semibold text-slate-900 group-hover:text-green-700">{{ l.name }}</h3>
              <p class="mt-1 text-sm text-slate-500">Wish list nomeada</p>
            </div>
            <div class="text-right">
              <div class="text-2xl font-bold text-slate-900">{{ l.cards?.length ?? 0 }}</div>
              <div class="text-xs text-slate-500">cartas</div>
            </div>
          </div>
        </RouterLink>
        <div class="mt-4 flex gap-2 border-t border-slate-100 pt-3">
          <button class="text-sm font-medium text-slate-600 hover:text-slate-900" @click="rename(l.id, l.name)">Renomear</button>
          <button class="text-sm font-medium text-red-600 hover:text-red-700" @click="remove(l.id, l.name)">Excluir</button>
        </div>
      </div>
    </div>

    <UCard>
      <template #header><h3 class="text-base font-semibold text-slate-900">Nova want list</h3></template>
      <div class="flex flex-wrap items-center gap-3">
        <input v-model="newName" data-testid="new-wishlist-name" placeholder="Nome (ex: Pauper)" class="min-w-[220px] flex-1 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
        <UButton color="primary" data-testid="create-wishlist" @click="create">Criar</UButton>
      </div>
      <p v-if="!loading && sortedLists.length === 0" class="mt-3 text-sm text-slate-500">Nenhuma want list nomeada ainda. A automática acima já considera seus decks.</p>
    </UCard>
  </div>
</template>
