export type InventoryItem = {
  id: string;
  scryfallId?: string;
  oracleId?: string;
  locationId: string;
  nameEn: string;
  namePt?: string;
  setCode: string;
  setNameEn?: string;
  setNamePt?: string;
  collectorNumber: string;
  quantity: number;
  condition?: string;
  language?: string;
  rarity?: string;
  color?: string;
  colors?: string[];
  cmc?: number | null;
  extras?: string;
  comment?: string;
  imageSmall?: string;
  imageNormal?: string;
  faceImages?: string[];
  enriched: boolean;
  manual: boolean;
  nameKey: string;
  typeLine?: string;
};

export type Location = {
  id: string;
  name: string;
  type: string;
  parentId?: string;
  order: number;
  directCount?: number;
  totalCount?: number;
};

export type DeckCard = {
  id: string;
  scryfallId?: string;
  oracleId?: string;
  nameEn: string;
  nameKey: string;
  setCode?: string;
  collectorNumber?: string;
  quantity: number;
  section: string;
  imageSmall?: string;
  cmc?: number | null;
  colors?: string[];
  typeLine?: string;
};

export type Deck = {
  id: string;
  name: string;
  pool: "exclusive" | "shared";
  format?: string;
  createdAt: string;
  cards: DeckCard[];
};

export type WishCard = { id: string; scryfallId?: string; oracleId?: string; nameEn: string; nameKey: string; setCode?: string; collectorNumber?: string; quantity: number; imageSmall?: string; cmc?: number | null; colors?: string[]; typeLine?: string };
export type WishList = { id: string; name: string; createdAt: string; cards: WishCard[] };
export type WantDeckRef = { id: string; name: string; pool: string };
export type WantRow = {
  nameKey: string;
  nameEn: string;
  needed: number;
  owned: number;
  missing: number;
  imageSmall?: string;
  typeLine?: string;
  setCode?: string;
  isBasicOrToken: boolean;
  decks?: WantDeckRef[];
};
export type ScryfallCard = {
  id: string; oracleId: string; name: string; set: string; collectorNumber: string; cmc: number; colors: string[];
  rarity: string; typeLine: string; imageThumb: string; imageGrid: string;
};

export type InventoryResponse = { items: InventoryItem[]; total: number; totalCards: number; distinctNames: number };
export type ImportResponse = { imported: number; warnings: string[]; pending: number };

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    headers: { "Content-Type": "application/json", ...(init?.headers || {}) },
    ...init,
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || res.statusText);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

function qs(params: Record<string, string | number | undefined | null>): string {
  const s = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === "") continue;
    s.set(k, String(v));
  }
  const str = s.toString();
  return str ? `?${str}` : "";
}

export const api = {
  listInventory(params: Record<string, string | number | undefined | null> = {}) {
    return request<InventoryResponse>(`/api/inventory${qs(params)}`);
  },
  listLocations() { return request<Location[]>("/api/locations"); },
  createLocation(body: { name: string; type?: string; parentId?: string }) {
    return request<Location>("/api/locations", { method: "POST", body: JSON.stringify(body) });
  },
  updateLocation(id: string, body: { name?: string; type?: string; parentId?: string; order?: number }) {
    return request<Location>(`/api/locations/${id}`, { method: "PATCH", body: JSON.stringify(body) });
  },
  deleteLocation(id: string, cascade = false) {
    return request<void>(`/api/locations/${id}${qs({ cascade: cascade ? "true" : undefined })}`, { method: "DELETE" });
  },
  async importCollection(locationId: string, file: File) {
    const fd = new FormData();
    fd.append("file", file);
    const res = await fetch(`/api/locations/${encodeURIComponent(locationId)}/import`, { method: "POST", body: fd });
    if (!res.ok) throw new Error(await res.text());
    return (await res.json()) as ImportResponse;
  },
  listDecks() { return request<Deck[]>("/api/decks"); },
  createDeck(body: { name: string; pool: "exclusive" | "shared"; format?: string; text?: string }) {
    return request<Deck>("/api/decks", { method: "POST", body: JSON.stringify(body) });
  },
  getDeck(id: string) { return request<Deck>(`/api/decks/${id}`); },
  updateDeck(id: string, body: { name?: string; pool?: "exclusive" | "shared"; format?: string; text?: string }) {
    return request<Deck>(`/api/decks/${id}`, { method: "PATCH", body: JSON.stringify(body) });
  },
  deleteDeck(id: string) { return request<void>(`/api/decks/${id}`, { method: "DELETE" }); },
  addDeckCard(deckId: string, body: { scryfallId?: string; oracleId?: string; nameEn: string; setCode?: string; collectorNumber?: string; quantity: number; section?: string; imageSmall?: string; cmc?: number | null; colors?: string[]; typeLine?: string }) {
    return request<DeckCard>(`/api/decks/${deckId}/cards`, { method: "POST", body: JSON.stringify(body) });
  },
  patchDeckCard(deckId: string, cardId: string, body: { quantity?: number; section?: string }) {
    return request<DeckCard>(`/api/decks/${deckId}/cards/${cardId}`, { method: "PATCH", body: JSON.stringify(body) });
  },
  resolveDeckCard(deckId: string, cardId: string) {
    return request<DeckCard>(`/api/decks/${deckId}/cards/${cardId}/resolve`, { method: "POST" });
  },
  deleteDeckCard(deckId: string, cardId: string) {
    return request<void>(`/api/decks/${deckId}/cards/${cardId}`, { method: "DELETE" });
  },
  getDeckWant(id: string, includeBasics = false) {
    return request<{ rows: WantRow[] }>(`/api/decks/${id}/want${qs({ includeBasics: includeBasics ? "true" : undefined })}`);
  },
  getGeneralWant(includeBasics = false) {
    return request<{ rows: WantRow[] }>(`/api/want${qs({ includeBasics: includeBasics ? "true" : undefined })}`);
  },
  listWishLists() { return request<WishList[]>("/api/wishlists"); },
  getWishList(id: string) { return request<WishList>(`/api/wishlists/${id}`); },
  createWishList(body: { name: string }) { return request<WishList>("/api/wishlists", { method: "POST", body: JSON.stringify(body) }); },
  renameWishList(id: string, body: { name: string }) { return request<WishList>(`/api/wishlists/${id}`, { method: "PATCH", body: JSON.stringify(body) }); },
  deleteWishList(id: string) { return request<void>(`/api/wishlists/${id}`, { method: "DELETE" }); },
  addWishCard(id: string, body: { scryfallId?: string; oracleId?: string; nameEn: string; setCode?: string; collectorNumber?: string; quantity: number; imageSmall?: string; cmc?: number | null; colors?: string[]; typeLine?: string }) {
    return request<WishCard>(`/api/wishlists/${id}/cards`, { method: "POST", body: JSON.stringify(body) });
  },
  patchWishCard(listId: string, cardId: string, body: { quantity?: number }) {
    return request<WishCard>(`/api/wishlists/${listId}/cards/${cardId}`, { method: "PATCH", body: JSON.stringify(body) });
  },
  deleteWishCard(listId: string, cardId: string) {
    return request<void>(`/api/wishlists/${listId}/cards/${cardId}`, { method: "DELETE" });
  },
  getWishWant(id: string) { return request<{ rows: WantRow[] }>(`/api/wishlists/${id}/want`); },
  searchCards(q: string) { return request<{ cards: ScryfallCard[] }>(`/api/cards/search${qs({ q })}`); },
  addItem(locationId: string, body: { scryfallId?: string; oracleId?: string; setCode: string; collectorNumber: string; quantity: number; condition?: string; language?: string }) {
    return request<InventoryItem>(`/api/locations/${locationId}/items`, { method: "POST", body: JSON.stringify(body) });
  },
  patchItem(id: string, body: { quantity?: number; locationId?: string; condition?: string; language?: string }) {
    return request<InventoryItem>(`/api/items/${id}`, { method: "PATCH", body: JSON.stringify(body) });
  },
  deleteItem(id: string) { return request<void>(`/api/items/${id}`, { method: "DELETE" }); },
  runEnrichment() { return request<{ inventory: { enriched: number; remaining: number }; decks: number; wishLists: number }>("/api/enrichment", { method: "POST" }); },
};
