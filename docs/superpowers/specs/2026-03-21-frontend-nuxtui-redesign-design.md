# Frontend Nuxt UI Redesign

## Goal
Modernize the mtgData frontend with Nuxt UI (Vue/Vite mode) using the SaaS template look: soft slate/green palette, rounded components, cleaner layout.

## Constraints / Decisions
- Keep stack as Vue 3 + Vite (no migration to Nuxt). Integrate `@nuxt/ui` v4 via Vite plugin + `@nuxt/ui/vue-plugin`.
- Apply visual refresh to all screens: Inventory, Pastas (Locations), Decks, Deck detail, Want Lists hub, Want auto detail, Wish list detail.
- Keep existing API contracts and backend behavior; only add a small `locationId` filter to inventory query (backend+frontend) to support the new folder filter.
- Preserve existing route paths where practical to avoid breakage; adjust labels/navigation.

## Navigation / IA
- Header: left = placeholder logo (rounded green square with "M") + "mtgData" name; right = menu.
- Menu items (only these, in order): `Inventário` (`/`), `Decks` (`/decks`), `Want Lists` (`/wishlists`).
- "Locais" removed from menu and renamed to **Pastas** in UI. Pastas page remains at `/locations`.
- Inventory page includes a visible link/button to Pastas.

## Want Lists (hub)
- `/wishlists` becomes the hub page "Want Lists".
- Shows cards: one per list with name + card count.
- **Automática** card is always first/top. It represents deck-driven general want.
  - Quantity shown as number of missing cards (`rows where missing > 0`), labeled clearly (e.g. "X faltando").
  - Clicking opens `/want` (existing auto want detail view).
- Named wish list cards show name + `cards.length` count; click opens `/wishlists/:id`.
- Create/rename/delete wish lists remain available on this hub.

## Inventory
- Add a "Pasta" filter (location selector) in filters; filters by `locationId` (exact match).
- Keep existing filters/sort/manual add/edit/delete behaviors.
- Show link to Pastas near top.

## Pastas
- Pastas are flat (no subpastas). UI should not create/nest subpastas; parent selection removed/simplified.

## Visual system
- Nuxt UI theme colors: primary `green`, neutral `slate`.
- Use Nuxt UI components where straightforward: `UApp`, `UButton`, `UInput`, `USelect`, `UCard`, `UBadge`, `UCheckbox`, `UTable` or styled table, `UAlert`/banners, `UContainer` patterns.
- Rounded corners, soft borders, white cards on slate-50 background, SaaS-like header.
- Portuguese labels preserved.

## Backend change (small)
- `GET /api/inventory` accepts optional `locationId` query param; inventory query filters by exact `locationId`. Add/adjust tests.

## Decisions confirmed
- Pasta filter is exact `locationId` match (no subpastas).
- Automática "X faltando" uses same basis as `/want` default (`includeBasics=false`), counting rows with `missing > 0`.

## Testing
- Update frontend unit tests to match new structure/labels/routes.
- Run frontend tests and build; run backend tests for inventory filter change.

## Out of scope
- Nuxt migration, SSR, auth, new domain features beyond folder filter + navigation/visual refresh.
