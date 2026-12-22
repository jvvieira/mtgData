# Frontend Nuxt UI Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Modernize mtgData frontend with Nuxt UI (Vue/Vite) SaaS look, reorganize nav (Inventário/Decks/Want Lists), rename Locais->Pastas (flat), add inventory Pasta filter, and make Want Lists a hub with Automática card.

**Architecture:** Keep Vue 3 + Vite SPA. Add `@nuxt/ui` v4 via Vite plugin + vue-plugin + Tailwind CSS; restyle views with Nuxt UI components. Small backend addition: `locationId` exact filter on `GET /api/inventory`.

**Tech Stack:** Vue 3, Vite 6, TypeScript, @nuxt/ui v4, Tailwind CSS, Vitest, Go backend.

**Spec:** `docs/superpowers/specs/2026-03-21-frontend-nuxtui-redesign-design.md`

## Global Constraints
- No Nuxt migration; Vue+Vite only.
- Primary `green`, neutral `slate`; rounded/soft SaaS look.
- Menu only: Inventário `/`, Decks `/decks`, Want Lists `/wishlists`.
- Pastas are flat (no subpastas). Pasta filter is exact `locationId`.
- Automática "X faltando" uses `getGeneralWant(false)` count of rows with `missing > 0`.
- Preserve Portuguese labels and existing route paths.

## Review Focus
- Inventory filter by Pasta returns only exact `locationId` items (no descendant logic).
- Automática card count excludes basics/tokens (matches `/want` default).
- Nuxt UI plugin/css wiring works in build and Vitest (auto-imports/types).
- Want Lists hub still allows create/rename/delete wish lists and links to `/want` and `/wishlists/:id`.
- Pastas UI has no parent/subpasta creation.

---

### Task 1: Backend - inventory locationId filter
**Files:** Modify `backend/internal/inventory/query.go`, `backend/internal/api/inventory.go`; Test `backend/internal/inventory/query_test.go`, `backend/internal/api/inventory_test.go`

- [ ] Add failing tests for exact `locationId` filter (query + API).
- [ ] Run targeted go tests (expect fail).
- [ ] Implement `LocationID` in Params/matches and parse `locationId` in handler.
- [ ] Run targeted go tests (expect pass). Commit.

### Task 2: Frontend - integrate Nuxt UI
**Files:** Modify `frontend/package.json`, `frontend/vite.config.ts`, `frontend/src/main.ts`, `frontend/src/App.vue`, `frontend/index.html`, `frontend/tsconfig.json`; Create `frontend/src/assets/css/main.css`; Modify `.gitignore`.

- [ ] Install deps (`@nuxt/ui`, `tailwindcss`).
- [ ] Wire Vite plugin, css import, vue plugin, `UApp`, `isolate`.
- [ ] Ensure tsconfig includes auto-import dts; gitignore generated dts.
- [ ] Build/test smoke. Commit.

### Task 3: App shell + routing labels
**Files:** Modify `frontend/src/App.vue`, `frontend/src/router.ts` (keep paths), possibly `frontend/src/App.spec.ts`.

- [ ] Implement header (logo M + mtgData left, menu right) with Nuxt UI styling; menu items only Inventário/Decks/Want Lists.
- [ ] Update tests. Commit.

### Task 4: Inventory view (Pasta filter + link + restyle)
**Files:** Modify `frontend/src/views/InventoryView.vue`, `frontend/src/api/client.ts`, `frontend/src/views/InventoryView.spec.ts`.

- [ ] Add locationId to API params; load locations; add Pasta select filter and "Pastas" link.
- [ ] Restyle with Nuxt UI components.
- [ ] Update tests. Commit.

### Task 5: Pastas (flat) restyle/rename
**Files:** Modify `frontend/src/views/LocationsView.vue`, `frontend/src/views/LocationsView.spec.ts`.

- [ ] Rename labels Locais->Pastas; remove parent selection and nested tree rendering (flat list).
- [ ] Restyle with Nuxt UI. Update tests. Commit.

### Task 6: Want Lists hub + Want/Wishlist detail restyle
**Files:** Modify `frontend/src/views/WishListsView.vue`, `frontend/src/views/WishListsView.spec.ts`, `frontend/src/views/WantView.vue`, `frontend/src/views/WantView.spec.ts`, `frontend/src/views/WishListView.vue`, `frontend/src/views/WishListView.spec.ts`, `frontend/src/components/WantRowTable.vue`.

- [ ] Build hub: Automática card first (missing count from getGeneralWant(false)), then wishlist cards; keep create/rename/delete.
- [ ] Restyle detail views/components. Update tests. Commit.

### Task 7: Decks + Deck detail restyle
**Files:** Modify `frontend/src/views/DecksView.vue`, `frontend/src/views/DecksView.spec.ts`, `frontend/src/views/DeckView.vue`, `frontend/src/views/DeckView.spec.ts`, `frontend/src/views/DeckWantPanel.vue`, `frontend/src/views/DeckWantPanel.spec.ts`, `frontend/src/components/CardThumb.vue`.

- [ ] Restyle with Nuxt UI, keep behaviors. Update tests. Commit.

### Task 8: Verify
- [ ] Run `go test ./...` in backend.
- [ ] Run `npm test` and `npm run build` in frontend.
- [ ] Fix regressions. Final commit if needed.
