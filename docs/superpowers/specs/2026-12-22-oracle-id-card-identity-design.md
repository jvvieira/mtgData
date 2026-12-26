# Card Identity: Printing ID + Oracle ID for Want Matching

## Goal

Persist Scryfall's card `id` (the printing UUID) on inventory and deck entries so the user knows **exactly which edition/version** is owned or listed, while using `oracle_id` **only** to match owned cards against needed cards in the automatic want list. Owning a card in any edition satisfies the want for that card.

## Behavior

- Every card entry added to inventory, a deck, or a wish list from Scryfall stores the Scryfall printing `id` (`scryfallId`) together with its set code and collector number, so the exact printing is preserved.
- Each entry also stores the `oracle_id` (`oracleId`) obtained from the same Scryfall card. This field exists solely as the internal matching key for want lists; it does not replace the printing identity or printing-specific fields.
- Want calculations (deck want, general automatic want, named wish list want) join owned cards against needed cards by `oracleId` when both sides have it. Owning one copy in **any** edition reduces the missing count for that card in every deck and wish list that needs it. Name-based matching is used only for records without `oracleId`.
- Resolution of missing card details (image, CMC, colors, type line) uses the printing `id` (or `set` + `collectorNumber`) when present, falling back to name lookup, and backfills both `scryfallId` and `oracleId` on legacy records.
- Existing records without `scryfallId`/`oracleId` keep working via the existing normalized name key (`nameKey`) until backfilled by the per-card resolve action or batch enrichment/refresh action.
- Display name, `nameKey`, and printing fields remain stored for display, sorting, and CSV import compatibility; CSV imports resolve `scryfallId`/`oracleId` via Scryfall when available.

## Scope boundaries

- `scryfallId` identifies a printing; `oracleId` is used exclusively for want matching, not as a user-facing catalog identity.
- No new user-facing card catalog screen or card-management UI is introduced by this change.
- Existing routes, CSV column layout, and frontend view modes remain unchanged.

## Acceptance criteria

- Adding a card to inventory or a deck stores its Scryfall printing `id` (plus set/collector number) and `oracleId`.
- The stored printing `id` corresponds to the exact edition shown for the card in inventory and in the deck.
- If inventory holds 1x card with `oracleId X` in edition A and a deck needs 2x with `oracleId X` in edition B, deck want reports `owned = 1`, `missing = 1`.
- Want rows for cards with different `oracleId`s are never merged just because their names normalize to the same key.
- Per-card resolve and batch enrichment backfill `scryfallId` and `oracleId` on legacy records that lack them.
