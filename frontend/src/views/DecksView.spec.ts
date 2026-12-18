import { mount, flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import DecksView from "./DecksView.vue";

const listDecks = vi.fn();
const createDeck = vi.fn();
const deleteDeck = vi.fn();

vi.mock("../api/client", () => ({
  api: {
    listDecks: (...args: any[]) => listDecks(...args),
    createDeck: (...args: any[]) => createDeck(...args),
    deleteDeck: (...args: any[]) => deleteDeck(...args),
  },
}));

const decks = [
  { id: "d1", name: "Elfos", pool: "exclusive", createdAt: "2026-01-01", cards: [{ id: "c1", nameEn: "Llanowar Elves", nameKey: "llanowar elves", quantity: 4, section: "mainboard" }] },
];

describe("DecksView", () => {
  beforeEach(() => {
    vi.stubGlobal("confirm", () => true);
    listDecks.mockReset();
    createDeck.mockReset();
    deleteDeck.mockReset();
    listDecks.mockResolvedValue(decks);
    createDeck.mockResolvedValue({ id: "d2", name: "Burn", pool: "shared", createdAt: "2026-01-02", cards: [] });
  });

  it("renders decks and creates a deck from pasted text", async () => {
    const w = mount(DecksView, { global: { stubs: { RouterLink: { template: "<a><slot /></a>" } } } });
    await flushPromises();
    expect(listDecks).toHaveBeenCalled();
    expect(w.text()).toContain("Elfos");

    await w.find('[data-testid="new-name"]').setValue("Burn");
    await w.find('[data-testid="new-pool"]').setValue("shared");
    await w.find('[data-testid="new-text"]').setValue("4 Lightning Bolt\n20 Mountain");
    await w.find('[data-testid="create-deck"]').trigger("click");
    await flushPromises();

    expect(createDeck).toHaveBeenCalled();
    expect(createDeck.mock.calls[0][0]).toEqual({
      name: "Burn",
      pool: "shared",
      text: "4 Lightning Bolt\n20 Mountain",
    });
  });
});
