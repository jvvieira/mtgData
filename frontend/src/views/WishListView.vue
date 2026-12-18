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
  <div>
    <p><a href="/wishlists">← Wish lists</a></p>
    <h2>{{ list?.name || "Wish list" }}</h2>

    <div v-if="error" class="banner error">{{ error }}</div>
    <div v-if="message" class="banner ok">{{ message }}</div>
    <div v-if="loading">Carregando...</div>

    <template v-else-if="list">
      <section class="panel">
        <h3>Adicionar carta</h3>
        <div class="form">
          <label>Buscar (Scryfall) <input v-model="searchQ" data-testid="wish-search" placeholder="nome..." /></label>
          <button data-testid="wish-search-btn" @click="search">Buscar</button>
          <label>Qtd <input type="number" min="1" v-model.number="addQty" style="width:70px" /></label>
        </div>
        <ul v-if="results.length" class="results">
          <li v-for="(c, i) in results" :key="c.id + c.set + c.collectorNumber" class="result-row">
            <CardThumb :src="c.imageThumb" :alt="c.name" :size="32" />
            <span class="grow">{{ c.name }} · {{ c.set.toUpperCase() }} #{{ c.collectorNumber }}</span>
            <button :data-testid="'add-result-' + i" @click="addCard(c)">Adicionar</button>
          </li>
        </ul>
      </section>

      <section class="panel">
        <h3>Cartas</h3>
        <table class="table">
          <thead><tr><th>Img</th><th>Nome</th><th>Qtd</th><th>Progresso</th><th></th></tr></thead>
          <tbody>
            <tr v-for="c in list.cards" :key="c.id">
              <td><CardThumb :src="c.imageSmall || wantFor(c.nameKey)?.imageSmall" :alt="c.nameEn" :size="32" /></td>
              <td>{{ c.nameEn }}</td>
              <td><input type="number" min="1" :value="c.quantity" :data-testid="'qty-' + c.id" @change="patchQty(c.id, Number(($event.target as HTMLInputElement).value))" style="width:70px" /></td>
              <td>
                <template v-if="wantFor(c.nameKey)">
                  tenho {{ wantFor(c.nameKey)!.owned }} de {{ wantFor(c.nameKey)!.needed }}
                  <span v-if="wantFor(c.nameKey)!.missing > 0" class="missing">(faltam {{ wantFor(c.nameKey)!.missing }})</span>
                  <span v-else class="ok">(complete)</span>
                </template>
                <span v-else class="muted">-</span>
              </td>
              <td><button class="danger" @click="removeCard(c.id, c.nameEn)">Remover</button></td>
            </tr>
            <tr v-if="list.cards.length === 0"><td colspan="5" class="muted">Nenhuma carta ainda.</td></tr>
          </tbody>
        </table>
      </section>
    </template>
  </div>
</template>

<style scoped>
.panel { background: #fff; border: 1px solid #ddd; border-radius: 6px; padding: 12px; margin-top: 12px; }
.form { display: flex; gap: 8px; flex-wrap: wrap; align-items: end; margin-bottom: 8px; }
.form label { display: flex; flex-direction: column; gap: 2px; font-size: 12px; }
.results { list-style: none; padding: 0; margin: 8px 0; }
.result-row { display: flex; gap: 8px; align-items: center; padding: 6px 0; border-bottom: 1px solid #eee; }
.grow { flex: 1; }
.table { width: 100%; border-collapse: collapse; }
.table th, .table td { padding: 6px 8px; border-bottom: 1px solid #e5e5e5; text-align: left; vertical-align: middle; }
.muted { color: #666; font-size: 12px; }
.missing { color: #8a1c1c; }
.ok { color: #1f5c37; }
.banner { padding: 8px 12px; border-radius: 4px; margin: 8px 0; }
.banner.error { background:#fde8e8; color:#8a1c1c; }
.banner.ok { background:#e7f5ec; color:#1f5c37; }
.danger { color: #8a1c1c; }
</style>
