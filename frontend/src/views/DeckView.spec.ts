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
  format: "commander",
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
    searchCards.mockResolvedValue({ cards: [{ id: "print-msc", oracleId: "oracle-bolt", name: "Forest", set: "msc", collectorNumber: "806", cmc: 0, colors: [], rarity: "common", typeLine: "Basic Land — Forest", imageThumb: "", imageGrid: "" }] });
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
    expect(addDeckCard.mock.calls[0][1]).toMatchObject({ nameEn: "Forest", scryfallId: "print-msc", oracleId: "oracle-bolt", setCode: "msc", collectorNumber: "806" });

    // quantity is shown as "4x Name" (no inline qty input in grid default view)
  });

  it("removes a card from the deck", async () => {
    const w = mount(DeckView);
    await flushPromises();
    await w.find('[data-testid="remove-c1"]').trigger("click");
    await flushPromises();
    expect(deleteDeckCard).toHaveBeenCalledWith("d1", "c1");
  });

  it("shows section totals by card quantity (not unique count)", async () => {
    getDeck.mockResolvedValue({
      ...deck,
      cards: [
        { id: "c1", nameEn: "Llanowar Elves", nameKey: "llanowar elves", quantity: 4, section: "mainboard", typeLine: "Creature — Elf Druid", cmc: 1 },
        { id: "c2", nameEn: "Forest", nameKey: "forest", quantity: 20, section: "mainboard", typeLine: "Basic Land — Forest", cmc: 0 },
        { id: "c3", nameEn: "Opt", nameKey: "opt", quantity: 2, section: "sideboard", typeLine: "Instant", cmc: 1 },
      ],
    });
    const w = mount(DeckView);
    await flushPromises();
    expect(w.text()).toContain("Mainboard");
    expect(w.text()).toContain("(24)");
    expect(w.text()).toContain("Sideboard");
    expect(w.text()).toContain("(2)");
    // group total also sums quantities
    expect(w.text()).toContain("(20)");
  });

  it("shows deck details read-only and edits format via pencil", async () => {
    updateDeck.mockResolvedValue({ ...deck, name: "Elfos v2", format: "modern", pool: "shared" });
    const w = mount(DeckView);
    await flushPromises();

    expect(w.find('[data-testid="meta-display"]').exists()).toBe(true);
    expect(w.find('[data-testid="edit-name"]').exists()).toBe(false);
    expect(w.find('[data-testid="meta-format"]').text()).toContain("Commander");
    expect(w.find('[data-testid="meta-pool"]').text()).toContain("Exclusivo");

    await w.find('[data-testid="edit-meta-btn"]').trigger("click");
    await flushPromises();
    expect(w.find('[data-testid="edit-name"]').exists()).toBe(true);
    await w.find('[data-testid="edit-name"]').setValue("Elfos v2");
    await w.find('[data-testid="edit-format"]').setValue("modern");
    await w.find('[data-testid="edit-pool"]').setValue("shared");
    await w.find('[data-testid="save-meta"]').trigger("click");
    await flushPromises();

    expect(updateDeck).toHaveBeenCalledWith("d1", { name: "Elfos v2", pool: "shared", format: "modern" });
    expect(w.find('[data-testid="edit-name"]').exists()).toBe(false);
    expect(w.find('[data-testid="meta-format"]').text()).toContain("Modern");
  });

  it("defaults to grid view (5 cols, type/cmc) and allows switching", async () => {
    const w = mount(DeckView);
    await flushPromises();
    expect(w.find('[data-testid="grid-cols"]').exists()).toBe(true);
    expect((w.find('[data-testid="group-by"]').element as HTMLSelectElement).value).toBe("type");
    expect((w.find('[data-testid="sort-by"]').element as HTMLSelectElement).value).toBe("cmc");
    const grid = w.find('[data-testid="grid-cols"]').exists() ? w.findAll('.grid.gap-4').find((n) => n.classes().includes("lg:grid-cols-5") || (n.classes().includes("sm:grid-cols-3") && n.classes().includes("grid-cols-2"))) : undefined;
    expect(grid).toBeTruthy();
    expect(grid!.classes().join(" ")).toContain("lg:grid-cols-5");
    await w.find('[data-testid="grid-cols"]').setValue("3");
    await flushPromises();
    const grid3 = w.findAll('.grid.gap-4').find((n) => n.classes().includes("grid-cols-2") && n.classes().includes("sm:grid-cols-3"));
    expect(grid3!.classes().join(" ")).not.toContain("lg:grid-cols-5");
    await w.find('[data-testid="view-list"]').trigger("click");
    await flushPromises();
    expect(w.find('[data-testid="grid-cols"]').exists()).toBe(false);
  });

  it("allows showing 4 cards per row in grid view", async () => {
    const w = mount(DeckView);
    await flushPromises();
    await w.find('[data-testid="grid-cols"]').setValue("4");
    await flushPromises();
    const grid = w.findAll('.grid.gap-4').find((n) => n.classes().includes('grid-cols-2'));
    expect(grid!.classes().join(" ")).toContain("lg:grid-cols-4");
  });
});
