<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { api, type Location } from "../api/client";

type Node = Location & { children: Node[] };

const locations = ref<Location[]>([]);
const loading = ref(false);
const error = ref("");
const message = ref("");

const newName = ref("");
const newType = ref("box");
const newParentId = ref("");

const selectedId = ref("");
const renameName = ref("");

const importFile = ref<File | null>(null);
const importResult = ref<{ imported: number; warnings: string[]; pending: number } | null>(null);
const importing = ref(false);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    locations.value = await api.listLocations();
    if (!selectedId.value && locations.value[0]) select(locations.value[0].id);
  } catch (e: any) {
    error.value = e?.message || "erro ao carregar locais";
  } finally {
    loading.value = false;
  }
}

const byId = computed(() => {
  const m = new Map<string, Location>();
  for (const l of locations.value) m.set(l.id, l);
  return m;
});

const roots = computed<Node[]>(() => {
  const nodes = new Map<string, Node>();
  for (const l of locations.value) nodes.set(l.id, { ...l, children: [] });
  const out: Node[] = [];
  for (const n of nodes.values()) {
    if (n.parentId && nodes.has(n.parentId)) nodes.get(n.parentId)!.children.push(n);
    else out.push(n);
  }
  const sort = (arr: Node[]) => {
    arr.sort((a, b) => (a.order - b.order) || a.name.localeCompare(b.name));
    for (const c of arr) sort(c.children);
  };
  sort(out);
  return out;
});

function select(id: string) {
  selectedId.value = id;
  const loc = byId.value.get(id);
  renameName.value = loc?.name || "";
  importResult.value = null;
}

async function create() {
  if (!newName.value.trim()) return;
  try {
    await api.createLocation({ name: newName.value.trim(), type: newType.value, parentId: newParentId.value || undefined });
    newName.value = "";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao criar local";
  }
}

async function renameSelected() {
  if (!selectedId.value || !renameName.value.trim()) return;
  try {
    await api.updateLocation(selectedId.value, { name: renameName.value.trim() });
    message.value = "Local renomeado";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao renomear";
  }
}

async function removeSelected() {
  if (!selectedId.value) return;
  const loc = byId.value.get(selectedId.value);
  if (!loc) return;
  const ok = confirm(`Excluir "${loc.name}" e seus descendentes/itens? (cascata)`);
  if (!ok) return;
  try {
    await api.deleteLocation(selectedId.value, true);
    selectedId.value = "";
    importResult.value = null;
    message.value = "Local excluído";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao excluir";
  }
}

function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement;
  importFile.value = input.files && input.files[0] ? input.files[0] : null;
}

async function doImport() {
  if (!selectedId.value || !importFile.value) {
    error.value = "Selecione um local e um arquivo CSV";
    return;
  }
  importing.value = true;
  error.value = "";
  try {
    importResult.value = await api.importCollection(selectedId.value, importFile.value);
    message.value = `Importadas ${importResult.value.imported} cartas`;
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao importar";
  } finally {
    importing.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div>
    <h2>Locais</h2>
    <p class="muted">Organize a coleção em caixas/pastas. A contagem inclui descendentes.</p>

    <div v-if="error" class="banner error">{{ error }}</div>
    <div v-if="message" class="banner ok">{{ message }}</div>

    <div class="layout">
      <section class="panel">
        <h3>Árvore</h3>
        <div v-if="loading">Carregando...</div>
        <ul v-else class="tree">
          <template v-for="n in roots" :key="n.id">
            <li>
              <button class="node" :class="{ sel: selectedId === n.id }" :data-testid="'select-' + n.id" @click="select(n.id)">
                <span class="name">{{ n.name }}</span>
                <span class="count">{{ n.totalCount }} cartas</span>
              </button>
              <ul v-if="n.children.length" class="tree child">
                <li v-for="c in n.children" :key="c.id">
                  <button class="node" :class="{ sel: selectedId === c.id }" :data-testid="'select-' + c.id" @click="select(c.id)">
                    <span class="name">{{ c.name }}</span>
                    <span class="count">{{ c.totalCount }} cartas</span>
                  </button>
                  <ul v-if="c.children.length" class="tree child">
                    <li v-for="g in c.children" :key="g.id">
                      <button class="node" :class="{ sel: selectedId === g.id }" :data-testid="'select-' + g.id" @click="select(g.id)">
                        <span class="name">{{ g.name }}</span>
                        <span class="count">{{ g.totalCount }} cartas</span>
                      </button>
                    </li>
                  </ul>
                </li>
              </ul>
            </li>
          </template>
          <li v-if="roots.length === 0" class="muted">Nenhum local ainda.</li>
        </ul>

        <h4>Novo local</h4>
        <div class="form">
          <input v-model="newName" placeholder="Nome" data-testid="new-name" />
          <select v-model="newType">
            <option value="box">Box</option>
            <option value="binder">Pasta</option>
            <option value="outro">Outro</option>
          </select>
          <select v-model="newParentId">
            <option value="">(raiz)</option>
            <option v-for="l in locations" :key="l.id" :value="l.id">{{ l.name }}</option>
          </select>
          <button @click="create" data-testid="create-location">Criar</button>
        </div>
      </section>

      <section class="panel">
        <h3>Detalhe / Importar</h3>
        <div v-if="!selectedId" class="muted">Selecione um local.</div>
        <template v-else>
          <p><strong>Selecionado:</strong> {{ byId.get(selectedId)?.name }}</p>
          <div class="form">
            <input v-model="renameName" placeholder="Nome" data-testid="rename-name" />
            <button @click="renameSelected">Renomear</button>
            <button class="danger" @click="removeSelected">Excluir (cascata)</button>
          </div>

          <h4>Importar CSV (Delver Lens)</h4>
          <p class="muted">Substitui a coleção apenas deste local.</p>
          <div class="form">
            <input type="file" accept=".csv,text/csv" data-testid="import-file" @change="onFileChange" />
            <button :disabled="importing || !importFile" data-testid="import-submit" @click="doImport">
              {{ importing ? 'Importando...' : 'Importar' }}
            </button>
          </div>
          <div v-if="importResult" class="import-result" data-testid="import-result">
            <p><strong>{{ importResult.imported }}</strong> cartas importadas ({{ importResult.pending }} pendentes de enriquecimento).</p>
            <div v-if="importResult.warnings.length">
              <p><strong>Avisos:</strong></p>
              <ul>
                <li v-for="(w, i) in importResult.warnings" :key="i">{{ w }}</li>
              </ul>
            </div>
          </div>
        </template>
      </section>
    </div>
  </div>
</template>

<style scoped>
.muted { color: #666; }
.layout { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; align-items: start; }
@media (max-width: 900px) { .layout { grid-template-columns: 1fr; } }
.panel { background: #fff; border: 1px solid #ddd; border-radius: 6px; padding: 12px; }
.tree { list-style: none; padding-left: 0; margin: 0; }
.tree.child { padding-left: 18px; margin-top: 4px; }
.node { width: 100%; display: flex; justify-content: space-between; gap: 8px; padding: 6px 8px; border: 1px solid #e5e5e5; border-radius: 4px; background: #fafafa; cursor: pointer; margin-bottom: 4px; text-align: left; }
.node.sel { border-color: #2e6b4f; background: #eef7f2; }
.count { color: #666; font-size: 12px; white-space: nowrap; }
.form { display: flex; gap: 8px; flex-wrap: wrap; margin: 8px 0; align-items: center; }
.banner { padding: 8px 12px; border-radius: 4px; margin: 8px 0; }
.banner.error { background:#fde8e8; color:#8a1c1c; }
.banner.ok { background:#e7f5ec; color:#1f5c37; }
.danger { color: #8a1c1c; }
.import-result { margin-top: 8px; padding: 8px; background: #f7f7f7; border-radius: 4px; }
</style>
