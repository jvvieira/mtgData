<script setup lang="ts">
import { onMounted, ref } from "vue";
import { api, type WishList } from "../api/client";

const lists = ref<WishList[]>([]);
const loading = ref(false);
const error = ref("");
const message = ref("");
const newName = ref("");

async function load() {
  loading.value = true;
  error.value = "";
  try {
    lists.value = await api.listWishLists();
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar wish lists";
  } finally {
    loading.value = false;
  }
}

async function create() {
  if (!newName.value.trim()) return;
  try {
    await api.createWishList({ name: newName.value.trim() });
    message.value = `Wish list "${newName.value.trim()}" criada`;
    newName.value = "";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao criar wish list";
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
  if (!confirm(`Excluir a wish list "${name}"?`)) return;
  try {
    await api.deleteWishList(id);
    message.value = `Wish list "${name}" excluída`;
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao excluir";
  }
}

onMounted(load);
</script>

<template>
  <div>
    <h2>Wish lists</h2>
    <p class="muted">Listas nomeadas de cartas que você quer ter (não entram na want geral dos decks).</p>

    <div v-if="error" class="banner error">{{ error }}</div>
    <div v-if="message" class="banner ok">{{ message }}</div>

    <section class="panel">
      <h3>Nova wish list</h3>
      <div class="form">
        <input v-model="newName" data-testid="new-wishlist-name" placeholder="Nome (ex: Pauper)" />
        <button data-testid="create-wishlist" @click="create">Criar</button>
      </div>
    </section>

    <section class="panel">
      <h3>Minhas listas</h3>
      <div v-if="loading">Carregando...</div>
      <ul v-else class="list">
        <li v-for="l in lists" :key="l.id" class="row">
          <RouterLink :to="`/wishlists/${l.id}`" class="name">{{ l.name }}</RouterLink>
          <span class="muted">{{ l.cards?.length ?? 0 }} cartas</span>
          <button @click="rename(l.id, l.name)">Renomear</button>
          <button class="danger" @click="remove(l.id, l.name)">Excluir</button>
        </li>
        <li v-if="lists.length === 0" class="muted">Nenhuma wish list ainda.</li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.muted { color: #666; font-size: 12px; }
.panel { background: #fff; border: 1px solid #ddd; border-radius: 6px; padding: 12px; margin-top: 12px; }
.form { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
.list { list-style: none; padding: 0; margin: 0; }
.row { display: flex; gap: 8px; align-items: center; padding: 6px 0; border-bottom: 1px solid #eee; }
.name { flex: 1; font-weight: 600; }
.banner { padding: 8px 12px; border-radius: 4px; margin: 8px 0; }
.banner.error { background:#fde8e8; color:#8a1c1c; }
.banner.ok { background:#e7f5ec; color:#1f5c37; }
.danger { color: #8a1c1c; }
</style>
