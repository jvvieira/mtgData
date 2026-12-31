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
      <RouterLink to="/" class="mb-3 inline-flex items-center gap-1.5 text-sm font-medium text-[#2f7a52] transition-colors hover:text-[#225f41]">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M19 12H5m6-5-5 5 5 5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>
        Voltar para Inventário
      </RouterLink>
      <h1 class="page-title">Pastas</h1>
      <p class="page-subtitle">Organize a coleção em pastas/caixas. Cada pasta é independente (sem subpastas).</p>
    </div>

    <div v-if="error" class="status-error">{{ error }}</div>
    <div v-if="message" class="status-success">{{ message }}</div>

    <div class="grid gap-6 xl:grid-cols-[minmax(0,0.95fr)_minmax(0,1.05fr)]">
      <UCard class="overflow-hidden" :ui="{ body: 'p-5', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
        <template #header>
          <div class="flex items-center justify-between gap-3">
            <div>
              <h2 class="text-base font-semibold text-[#1f2d28]">Pastas</h2>
              <p class="mt-0.5 text-sm text-[#6a7872]">Selecione uma pasta para renomear ou importar.</p>
            </div>
            <span class="text-xs font-medium text-[#6f7d77]">{{ flat.length }}</span>
          </div>
        </template>

        <div v-if="loading" class="flex items-center gap-3 py-8 text-sm text-[#6a7872]">
          <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-[#c9d8d1]" style="border-top-color:#2f7a52"></span>
          Carregando pastas...
        </div>
        <ul v-else class="space-y-2">
          <li v-for="l in flat" :key="l.id">
            <button
              class="flex w-full items-center justify-between gap-4 rounded-xl border px-4 py-3 text-left transition-all"
              :class="selectedId === l.id
                ? 'border-[#9fc3ae] bg-[#f2f8f5] shadow-[inset_0_0_0_1px_rgba(47,122,82,0.12)]'
                : 'border-[#dce6e1] bg-white hover:border-[#bfd4c8] hover:bg-[#f9fbfa]'"
              :data-testid="'select-' + l.id"
              @click="select(l.id)"
            >
              <div class="min-w-0">
                <span class="block truncate font-medium text-[#1f2d28]">{{ l.name }}</span>
                <span class="mt-0.5 block text-xs text-[#70807a]">{{ l.type || 'pasta' }}</span>
              </div>
              <span class="shrink-0 rounded-full bg-[#eef3f1] px-2.5 py-1 text-xs font-semibold tabular-nums text-[#55645e]">
                {{ l.totalCount ?? l.directCount ?? 0 }} cartas
              </span>
            </button>
          </li>
          <li v-if="flat.length === 0" class="rounded-xl border border-dashed border-[#d7e3dd] bg-[#f8faf9] px-5 py-10 text-center">
            <p class="text-sm font-medium text-[#3f4d48]">Nenhuma pasta ainda</p>
            <p class="mt-1 text-sm text-[#72807a]">Crie uma pasta para começar a organizar sua coleção.</p>
          </li>
        </ul>

        <div class="mt-6 border-t border-[#e8edeb] pt-5">
          <h3 class="text-sm font-semibold text-[#24322d]">Nova pasta</h3>
          <div class="mt-3 flex flex-wrap items-end gap-3">
            <label class="field-label min-w-[180px] flex-1">Nome
              <input v-model="newName" placeholder="Ex.: Box Commander" data-testid="new-name" class="field-input" />
            </label>
            <label class="field-label w-[140px]">Tipo
              <select v-model="newType" class="field-input">
                <option value="box">Box</option>
                <option value="binder">Binder</option>
                <option value="outro">Outro</option>
              </select>
            </label>
            <UButton color="primary" class="!rounded-[10px]" @click="create" data-testid="create-location">Criar</UButton>
          </div>
        </div>
      </UCard>

      <UCard class="overflow-hidden" :ui="{ body: 'p-5', header: 'px-5 py-4 border-b border-[#e7ece9] bg-[#fafcfb]' }">
        <template #header>
          <div>
            <h2 class="text-base font-semibold text-[#1f2d28]">Detalhes e importação</h2>
            <p class="mt-0.5 text-sm text-[#6a7872]">Gerencie a pasta selecionada e importe um CSV do Delver Lens.</p>
          </div>
        </template>

        <div v-if="!selectedId" class="rounded-xl border border-dashed border-[#d7e3dd] bg-[#f8faf9] px-5 py-12 text-center">
          <p class="text-sm font-medium text-[#3f4d48]">Selecione uma pasta</p>
          <p class="mt-1 text-sm text-[#72807a]">Os detalhes e a importação aparecem aqui.</p>
        </div>

        <template v-else>
          <div class="rounded-xl border border-[#e7ece9] bg-[#fafcfb] p-4">
            <p class="meta-label">Pasta selecionada</p>
            <p class="mt-1 text-lg font-semibold tracking-[-0.01em] text-[#1f2d28]">{{ byId.get(selectedId)?.name }}</p>
          </div>

          <div class="mt-5 flex flex-wrap items-end gap-3">
            <label class="field-label min-w-[200px] flex-1">Nome da pasta
              <input v-model="renameName" placeholder="Nome" data-testid="rename-name" class="field-input" />
            </label>
            <UButton color="neutral" variant="soft" class="!rounded-[10px]" @click="renameSelected">Renomear</UButton>
            <UButton color="error" variant="soft" class="!rounded-[10px]" @click="removeSelected">Excluir (cascata)</UButton>
          </div>

          <div class="mt-6 border-t border-[#e8edeb] pt-5">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h3 class="text-sm font-semibold text-[#24322d]">Importar CSV (Delver Lens)</h3>
                <p class="mt-1 text-sm text-[#6a7872]">Substitui a coleção apenas desta pasta. Outros locais não são afetados.</p>
              </div>
            </div>

            <div class="mt-4 rounded-xl border border-[#dce6e1] bg-white p-4">
              <label class="field-label">Arquivo CSV
                <input type="file" accept=".csv,text/csv" data-testid="import-file" @change="onFileChange" class="block w-full text-sm text-[#52625c] file:mr-3 file:rounded-lg file:border file:border-[#cfdad4] file:bg-[#f6f9f7] file:px-3 file:py-2 file:text-sm file:font-medium file:text-[#34423d] hover:file:bg-[#eef4f1]" />
              </label>
              <div class="mt-4 flex items-center gap-3">
                <UButton :disabled="importing || !importFile" data-testid="import-submit" color="primary" class="!rounded-[10px]" @click="doImport">
                  {{ importing ? 'Importando...' : 'Importar CSV' }}
                </UButton>
                <span v-if="importFile" class="text-xs text-[#6f7d77] truncate">{{ importFile.name }}</span>
              </div>
            </div>

            <div v-if="importResult" class="mt-4 rounded-xl border border-[#d7e5dd] bg-[#f6faf8] p-4 text-sm text-[#3f5a4d]" data-testid="import-result">
              <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
                <p><strong class="font-semibold text-[#1f4a36]">{{ importResult.imported }}</strong> cartas importadas</p>
                <p class="text-[#5f726a]">{{ importResult.pending }} pendentes de enriquecimento</p>
              </div>
              <div v-if="importResult.warnings.length" class="mt-3 rounded-lg border border-[#efe3c8] bg-[#fffaf0] p-3">
                <p class="font-medium text-[#7a6532]">Avisos</p>
                <ul class="mt-2 list-disc space-y-1 pl-5 text-[#7a6532]">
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
