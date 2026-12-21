<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { api, type Location } from "../api/client";

const locations = ref<Location[]>([]);
const loading = ref(false);
const error = ref("");
const message = ref("");

const newName = ref("");
const newType = ref("box");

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
    error.value = e?.message || "erro ao carregar pastas";
  } finally {
    loading.value = false;
  }
}

const byId = computed(() => {
  const m = new Map<string, Location>();
  for (const l of locations.value) m.set(l.id, l);
  return m;
});

const flat = computed(() => [...locations.value].sort((a, b) => (a.order - b.order) || a.name.localeCompare(b.name)));

function select(id: string) {
  selectedId.value = id;
  const loc = byId.value.get(id);
  renameName.value = loc?.name || "";
  importResult.value = null;
}

async function create() {
  if (!newName.value.trim()) return;
  try {
    await api.createLocation({ name: newName.value.trim(), type: newType.value });
    newName.value = "";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao criar pasta";
  }
}

async function renameSelected() {
  if (!selectedId.value || !renameName.value.trim()) return;
  try {
    await api.updateLocation(selectedId.value, { name: renameName.value.trim() });
    message.value = "Pasta renomeada";
    await load();
  } catch (e: any) {
    error.value = e?.message || "erro ao renomear";
  }
}

async function removeSelected() {
  if (!selectedId.value) return;
  const loc = byId.value.get(selectedId.value);
  if (!loc) return;
  if (!confirm(`Excluir "${loc.name}" e seus itens? (cascata)`)) return;
  try {
    await api.deleteLocation(selectedId.value, true);
    selectedId.value = "";
    importResult.value = null;
    message.value = "Pasta excluída";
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
    error.value = "Selecione uma pasta e um arquivo CSV";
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
  <div class="space-y-6">
    <div>
      <RouterLink to="/" class="mb-2 inline-block text-sm font-medium text-green-700 hover:text-green-800">← Voltar para Inventário</RouterLink>
      <p class="text-sm font-medium text-green-700">Coleção</p>
      <h2 class="text-3xl font-bold tracking-tight text-slate-900">Pastas</h2>
      <p class="mt-1 text-sm text-slate-500">Organize a coleção em pastas/caixas. Cada pasta é independente (sem subpastas).</p>
    </div>

    <div v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{{ error }}</div>
    <div v-if="message" class="rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">{{ message }}</div>

    <div class="grid gap-6 lg:grid-cols-2">
      <UCard>
        <template #header><h3 class="text-base font-semibold text-slate-900">Pastas</h3></template>
        <div v-if="loading" class="text-sm text-slate-500">Carregando...</div>
        <ul v-else class="space-y-2">
          <li v-for="l in flat" :key="l.id">
            <button class="flex w-full items-center justify-between rounded-xl border px-4 py-3 text-left transition" :class="selectedId === l.id ? 'border-green-300 bg-green-50' : 'border-slate-200 bg-white hover:bg-slate-50'" :data-testid="'select-' + l.id" @click="select(l.id)">
              <span class="font-medium text-slate-900">{{ l.name }}</span>
              <span class="text-xs text-slate-500">{{ l.totalCount ?? l.directCount ?? 0 }} cartas</span>
            </button>
          </li>
          <li v-if="flat.length === 0" class="text-sm text-slate-500">Nenhuma pasta ainda.</li>
        </ul>

        <div class="mt-6 border-t border-slate-100 pt-4">
          <h4 class="mb-3 text-sm font-semibold text-slate-900">Nova pasta</h4>
          <div class="flex flex-wrap gap-3">
            <input v-model="newName" placeholder="Nome" data-testid="new-name" class="min-w-[180px] flex-1 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
            <select v-model="newType" class="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
              <option value="box">Box</option>
              <option value="binder">Binder</option>
              <option value="outro">Outro</option>
            </select>
            <UButton color="primary" @click="create" data-testid="create-location">Criar</UButton>
          </div>
        </div>
      </UCard>

      <UCard>
        <template #header><h3 class="text-base font-semibold text-slate-900">Detalhe / Importar</h3></template>
        <div v-if="!selectedId" class="text-sm text-slate-500">Selecione uma pasta.</div>
        <template v-else>
          <p class="mb-4 text-sm text-slate-700"><span class="text-slate-500">Selecionada:</span> <strong class="text-slate-900">{{ byId.get(selectedId)?.name }}</strong></p>
          <div class="flex flex-wrap gap-3">
            <input v-model="renameName" placeholder="Nome" data-testid="rename-name" class="min-w-[180px] flex-1 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
            <UButton color="neutral" variant="soft" @click="renameSelected">Renomear</UButton>
            <UButton color="error" variant="soft" @click="removeSelected">Excluir (cascata)</UButton>
          </div>

          <div class="mt-6 border-t border-slate-100 pt-4">
            <h4 class="text-sm font-semibold text-slate-900">Importar CSV (Delver Lens)</h4>
            <p class="mt-1 text-sm text-slate-500">Substitui a coleção apenas desta pasta.</p>
            <div class="mt-3 flex flex-wrap items-center gap-3">
              <input type="file" accept=".csv,text/csv" data-testid="import-file" @change="onFileChange" class="text-sm text-slate-700" />
              <UButton :disabled="importing || !importFile" data-testid="import-submit" color="primary" @click="doImport">
                {{ importing ? 'Importando...' : 'Importar' }}
              </UButton>
            </div>
            <div v-if="importResult" class="mt-4 rounded-xl bg-slate-50 p-4 text-sm text-slate-700" data-testid="import-result">
              <p><strong class="text-slate-900">{{ importResult.imported }}</strong> cartas importadas ({{ importResult.pending }} pendentes de enriquecimento).</p>
              <div v-if="importResult.warnings.length" class="mt-2">
                <p class="font-medium text-amber-800">Avisos:</p>
                <ul class="mt-1 list-disc pl-5 text-amber-800">
                  <li v-for="(w, i) in importResult.warnings" :key="i">{{ w }}</li>
                </ul>
              </div>
            </div>
          </div>
        </template>
      </UCard>
    </div>
  </div>
</template>
