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
      <h1 class="page-title">Want Lists</h1>
      <p class="page-subtitle">Acompanhe o que falta para seus decks e organize listas de compra nomeadas.</p>
    </div>

    <div v-if="error" class="status-error">{{ error }}</div>
    <div v-if="message" class="status-success">{{ message }}</div>

    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <RouterLink to="/want" class="group block rounded-2xl border border-[#cfe2d7] bg-[linear-gradient(180deg,#ffffff_0%,#f6fbf8_100%)] p-5 shadow-[0_1px_2px_rgba(28,35,32,0.04)] transition-all hover:-translate-y-0.5 hover:border-[#9fc3ae] hover:shadow-[0_10px_24px_rgba(40,70,55,0.08)]" data-testid="auto-want-card">
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0">
            <div class="inline-flex items-center gap-1.5 rounded-full bg-[#e8f3ec] px-2.5 py-1 text-[11px] font-semibold text-[#266248]">
              <span class="h-1.5 w-1.5 rounded-full bg-[#3a8a5f]"></span>
              Automática
            </div>
            <h2 class="mt-4 text-lg font-semibold tracking-[-0.01em] text-[#1f2d28] transition-colors group-hover:text-[#266248]">Want automática</h2>
            <p class="mt-1.5 text-sm leading-relaxed text-[#68766f]">Cartas que faltam para completar seus decks.</p>
          </div>
          <div class="shrink-0 text-right">
            <div class="text-3xl font-bold tracking-[-0.02em] tabular-nums text-[#1f2d28]">{{ autoLoading ? '…' : (autoMissing ?? '—') }}</div>
            <div class="mt-1 text-xs font-medium text-[#6f7d77]">faltando</div>
          </div>
        </div>
        <div class="mt-5 flex items-center text-sm font-medium text-[#2f7a52]">
          Abrir lista
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="ml-1.5 transition-transform group-hover:translate-x-0.5" aria-hidden="true"><path d="M5 12h14m-6-5 5 5-5 5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>
        </div>
      </RouterLink>

      <div v-for="l in sortedLists" :key="l.id" class="rounded-2xl border border-[#dce6e1] bg-white p-5 shadow-[0_1px_2px_rgba(28,35,32,0.04)] transition-shadow hover:shadow-[0_8px_20px_rgba(40,70,55,0.06)]">
        <RouterLink :to="`/wishlists/${l.id}`" class="group block">
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <div class="inline-flex items-center rounded-full bg-[#f0f4f2] px-2.5 py-1 text-[11px] font-semibold text-[#5d6c66]">Lista</div>
              <h2 class="mt-4 truncate text-lg font-semibold tracking-[-0.01em] text-[#1f2d28] transition-colors group-hover:text-[#266248]">{{ l.name }}</h2>
              <p class="mt-1.5 text-sm text-[#68766f]">Wish list nomeada</p>
            </div>
            <div class="shrink-0 text-right">
              <div class="text-3xl font-bold tracking-[-0.02em] tabular-nums text-[#1f2d28]">{{ l.cards?.length ?? 0 }}</div>
              <div class="mt-1 text-xs font-medium text-[#6f7d77]">cartas</div>
            </div>
          </div>
        </RouterLink>
        <div class="mt-5 flex items-center gap-2 border-t border-[#edf1ee] pt-3">
          <button class="btn-ghost !px-2 !py-1.5" @click="rename(l.id, l.name)">Renomear</button>
          <button class="btn-danger-ghost !px-2 !py-1.5" @click="remove(l.id, l.name)">Excluir</button>
        </div>
      </div>
    </div>

    <UCard class="overflow-hidden" :ui="{ body: 'p-5', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
      <template #header>
        <div>
          <h2 class="text-base font-semibold text-[#1f2d28]">Nova want list</h2>
          <p class="mt-0.5 text-sm text-[#6a7872]">Crie uma lista para compras, trocas ou um formato específico.</p>
        </div>
      </template>
      <div class="flex flex-wrap items-end gap-3">
        <label class="field-label min-w-[240px] flex-1">Nome da lista
          <input v-model="newName" data-testid="new-wishlist-name" placeholder="Ex.: Pauper, Trocas, Upgrade Commander" class="field-input" />
        </label>
        <UButton color="primary" class="!rounded-[10px] !font-semibold" data-testid="create-wishlist" @click="create">Criar lista</UButton>
      </div>
      <p v-if="!loading && sortedLists.length === 0" class="mt-4 text-sm text-[#72807a]">Nenhuma want list nomeada ainda. A automática acima já considera seus decks.</p>
    </UCard>
  </div>
</template>
