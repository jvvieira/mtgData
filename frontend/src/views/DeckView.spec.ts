import { mount, flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import DeckView from "./DeckView.vue";

const getDeck = vi.fn();
const updateDeck = vi.fn();
const addDeckCard = vi.fn();
const patchDeckCard = vi.fn();
const deleteDeckCard = vi.fn();
const searchCards = vi.fn();
const getDeckWant = vi.fn();

vi.mock("../api/client", () => ({
  api: {
    getDeck: (...args: any[]) => getDeck(...args),
    updateDeck: (...args: any[]) => updateDeck(...args),
    addDeckCard: (...args: any[]) => addDeckCard(...args),
    patchDeckCard: (...args: any[]) => patchDeckCard(...args),
    deleteDeckCard: (...args: any[]) => deleteDeckCard(...args),
    searchCards: (...args: any[]) => searchCards(...args),
    getDeckWant: (...args: any[]) => getDeckWant(...args),
  },
}));

vi.mock("vue-router", () => ({
  useRoute: () => ({ params: { id: "d1" } }),
  RouterLink: { template: "<a><slot /></a>" },
}));

const deck = {
  id: "d1",
  name: "Elfos",
  pool: "exclusive",
  createdAt: "2026-01-01",
  cards: [
    { id: "c1", nameEn: "Llanowar Elves", nameKey: "llanowar elves", quantity: 4, section: "mainboard" },
  ],
};

describe("DeckView", () => {
  beforeEach(() => {
    vi.stubGlobal("confirm", () => true);
    getDeck.mockReset();
    updateDeck.mockReset();
    addDeckCard.mockReset();
    patchDeckCard.mockReset();
    deleteDeckCard.mockReset();
    searchCards.mockReset();
    getDeckWant.mockReset();
    getDeckWant.mockResolvedValue({ rows: [] });
    getDeck.mockResolvedValue(deck);
    addDeckCard.mockResolvedValue({ id: "c2", nameEn: "Forest", nameKey: "forest", quantity: 1, section: "mainboard" });
    patchDeckCard.mockResolvedValue({ ...deck.cards[0], quantity: 3 });
    deleteDeckCard.mockResolvedValue(undefined);
    searchCards.mockResolvedValue({ cards: [{ id: "s1", name: "Forest", set: "lea", collectorNumber: "288", cmc: 0, colors: [], rarity: "common", typeLine: "Basic Land — Forest", imageThumb: "", imageGrid: "" }] });
  });

  it("adds a card through search and patches quantity", async () => {
    const w = mount(DeckView);
    await flushPromises();
    expect(getDeck).toHaveBeenCalledWith("d1");
    expect(w.text()).toContain("Llanowar Elves");

    await w.find('[data-testid="card-search"]').setValue("Forest");
    await w.find('[data-testid="card-search-btn"]').trigger("click");
    await flushPromises();
    expect(searchCards).toHaveBeenCalledWith("Forest");
    await w.find('[data-testid="add-result-0"]').trigger("click");
    await flushPromises();
    expect(addDeckCard).toHaveBeenCalled();
    expect(addDeckCard.mock.calls[0][0]).toBe("d1");
    expect(addDeckCard.mock.calls[0][1].nameEn).toBe("Forest");

    const qty = w.find('[data-testid="qty-c1"]');
    await qty.setValue("3");
    await qty.trigger("change");
    await flushPromises();
    expect(patchDeckCard).toHaveBeenCalledWith("d1", "c1", { quantity: 3 });
  });

  it("removes a card from the deck", async () => {
    const w = mount(DeckView);
    await flushPromises();
    await w.find('[data-testid="remove-c1"]').trigger("click");
    await flushPromises();
    expect(deleteDeckCard).toHaveBeenCalledWith("d1", "c1");
  });
});
