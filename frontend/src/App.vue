<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";

const route = useRoute();
const links = [
  { label: "Inventário", to: "/" },
  { label: "Decks", to: "/decks" },
  { label: "Want Lists", to: "/wishlists" },
];

function isActive(to: string) {
  if (to === "/") return route.path === "/";
  return route.path === to || route.path.startsWith(to + "/");
}
</script>

<template>
  <UApp>
    <div class="min-h-screen bg-slate-50 text-slate-900">
      <header class="border-b border-slate-200 bg-white/90 backdrop-blur">
        <div class="mx-auto flex max-w-7xl items-center justify-between gap-4 px-6 py-4">
          <RouterLink to="/" class="flex items-center gap-3 no-underline">
            <div class="flex h-9 w-9 items-center justify-center rounded-xl bg-green-600 text-sm font-extrabold text-white shadow-sm">M</div>
            <span class="text-lg font-bold tracking-tight text-slate-900">mtgData</span>
          </RouterLink>
          <nav class="flex items-center gap-1">
            <RouterLink
              v-for="l in links"
              :key="l.to"
              :to="l.to"
              class="rounded-lg px-3 py-2 text-sm font-medium transition-colors"
              :class="isActive(l.to) ? 'bg-green-50 text-green-700' : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'"
            >
              {{ l.label }}
            </RouterLink>
          </nav>
        </div>
      </header>
      <main class="mx-auto max-w-7xl px-6 py-8">
        <RouterView />
      </main>
    </div>
  </UApp>
</template>
