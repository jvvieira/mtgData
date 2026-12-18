<script setup lang="ts">
import { onMounted, ref } from "vue";
import { api, type Deck } from "../api/client";

const decks = ref<Deck[]>([]);
const loading = ref(false);
const error = ref("");
const message = ref("");

const newName = ref("");
const newPool = ref<"exclusive" | "shared">("exclusive");
const newText = ref("");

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
      text: newText.value || undefined,
    });
    message.value = `Deck "${newName.value.trim()}" criado`;
    newName.value = "";
    newPool.value = "exclusive";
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
  <div>
    <h2>Decks</h2>
    <div v-if="error" class="banner error">{{ error }}</div>
    <div v-if="message" class="banner ok">{{ message }}</div>

    <div class="layout">
      <section class="panel">
        <h3>Meus decks</h3>
        <div v-if="loading">Carregando...</div>
        <ul v-else class="deck-list">
          <li v-for="d in decks" :key="d.id" class="deck-row">
            <RouterLink :to="`/decks/${d.id}`" class="deck-name">{{ d.name }}</RouterLink>
            <span class="tag">{{ d.pool === 'exclusive' ? 'exclusivo' : 'compartilhado' }}</span>
            <span class="muted">{{ d.cards.length }} cartas</span>
            <button class="danger" :data-testid="'delete-deck-' + d.id" @click="remove(d.id, d.name)">Excluir</button>
          </li>
          <li v-if="decks.length === 0" class="muted">Nenhum deck ainda.</li>
        </ul>
      </section>

      <section class="panel">
        <h3>Novo deck</h3>
        <div class="form">
          <label>Nome <input v-model="newName" data-testid="new-name" placeholder="Nome do deck" /></label>
          <label>Pool
            <select v-model="newPool" data-testid="new-pool">
              <option value="exclusive">Exclusivo</option>
              <option value="shared">Compartilhado</option>
            </select>
          </label>
        </div>
        <label class="block">Colar decklist (opcional)
          <textarea v-model="newText" data-testid="new-text" rows="10" placeholder="4 Lightning Bolt&#10;20 Mountain"></textarea>
        </label>
        <p class="warn">Ao colar texto, a lista inteira do deck é substituída pelas linhas coladas.</p>
        <button data-testid="create-deck" @click="create">Criar deck</button>
      </section>
    </div>
  </div>
</template>

<style scoped>
.layout { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; align-items: start; }
@media (max-width: 900px) { .layout { grid-template-columns: 1fr; } }
.panel { background: #fff; border: 1px solid #ddd; border-radius: 6px; padding: 12px; }
.deck-list { list-style: none; padding: 0; margin: 0; }
.deck-row { display: flex; gap: 8px; align-items: center; padding: 6px 0; border-bottom: 1px solid #eee; }
.deck-name { flex: 1; font-weight: 600; }
.tag { font-size: 11px; background: #eef; border-radius: 10px; padding: 1px 8px; }
.muted { color: #666; font-size: 12px; }
.form { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 8px; }
.form label, .block { display: flex; flex-direction: column; gap: 2px; font-size: 12px; }
.block { margin-top: 8px; }
textarea { width: 100%; font-family: monospace; resize: vertical; }
.warn { color: #8a5a1c; background: #fff6e5; padding: 6px 8px; border-radius: 4px; font-size: 12px; }
.banner { padding: 8px 12px; border-radius: 4px; margin: 8px 0; }
.banner.error { background:#fde8e8; color:#8a1c1c; }
.banner.ok { background:#e7f5ec; color:#1f5c37; }
.danger { color: #8a1c1c; }
</style>
