<script setup lang="ts">
import { useRoute } from "vue-router";

const route = useRoute();
const links = [
  { label: "Inventário", to: "/", icon: "layers" },
  { label: "Decks", to: "/decks", icon: "deck" },
  { label: "Want Lists", to: "/wishlists", icon: "list" },
];

function isActive(to: string) {
  if (to === "/") return route.path === "/";
  return route.path === to || route.path.startsWith(to + "/");
}
</script>

<template>
  <UApp>
    <div class="app-shell min-h-screen text-[15px]">
      <header class="app-header sticky top-0 z-40 border-b border-[#dbe6e0] bg-[rgba(251,252,250,0.92)] backdrop-blur-md">
        <div class="mx-auto flex max-w-[1400px] items-center justify-between gap-6 px-5 py-3 sm:px-8">
          <RouterLink to="/" class="group flex items-center gap-3 no-underline">
            <div class="brand-mark flex h-10 w-10 items-center justify-center rounded-xl text-[15px] font-bold text-white shadow-[0_1px_2px_rgba(20,50,35,0.18)]" aria-hidden="true">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="opacity-95">
                <path d="M7 7.5h4.5a3 3 0 1 1 0 6H9.5V17" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/>
                <path d="M12.5 7.5H16a2.5 2.5 0 1 1 0 5h-3.5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/>
              </svg>
            </div>
            <div class="min-w-0">
              <span class="block text-[1.05rem] font-bold tracking-[-0.02em] text-[#1c2a26]">mtgData</span>
              <span class="hidden text-[11px] font-medium tracking-[0.01em] text-[#6b7a74] sm:block">Coleção de Magic</span>
            </div>
          </RouterLink>

          <nav class="flex items-center gap-1 rounded-xl border border-[#dde7e2] bg-white/70 p-1 shadow-[0_1px_2px_rgba(28,35,32,0.03)]" aria-label="Navegação principal">
            <RouterLink
              v-for="l in links"
              :key="l.to"
              :to="l.to"
              class="nav-link inline-flex items-center gap-2 rounded-lg px-3.5 py-2 text-sm font-medium transition-all duration-150"
              :class="isActive(l.to)
                ? 'bg-[#eaf4ee] text-[#225f41] shadow-[inset_0_0_0_1px_rgba(47,122,82,0.16)]'
                : 'text-[#5a6963] hover:bg-[#f4f7f6] hover:text-[#22312c]'"
              :aria-current="isActive(l.to) ? 'page' : undefined"
            >
              <svg v-if="l.icon === 'layers'" width="15" height="15" viewBox="0 0 24 24" fill="none" aria-hidden="true" class="opacity-80">
                <path d="M12 4 4 8l8 4 8-4-8-4Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"/>
                <path d="m4 12 8 4 8-4M4 16l8 4 8-4" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
              <svg v-else-if="l.icon === 'deck'" width="15" height="15" viewBox="0 0 24 24" fill="none" aria-hidden="true" class="opacity-80">
                <path d="M7 6h8l2 2v10a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"/>
                <path d="M9 4h8l2 2" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/>
              </svg>
              <svg v-else width="15" height="15" viewBox="0 0 24 24" fill="none" aria-hidden="true" class="opacity-80">
                <path d="M8 6h12M8 12h12M8 18h12" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/>
                <circle cx="4" cy="6" r="1" fill="currentColor"/><circle cx="4" cy="12" r="1" fill="currentColor"/><circle cx="4" cy="18" r="1" fill="currentColor"/>
              </svg>
              <span>{{ l.label }}</span>
            </RouterLink>
          </nav>
        </div>
      </header>

      <main class="mx-auto max-w-[1400px] px-5 py-8 sm:px-8 sm:py-10">
        <RouterView />
      </main>
    </div>
  </UApp>
</template>

<style scoped>
.brand-mark {
  background: linear-gradient(180deg, #3a8a5e 0%, #2a6e4a 100%);
}
.nav-link:focus-visible,
.group:focus-visible {
  outline: 2px solid #6aa784;
  outline-offset: 2px;
}
</style>
