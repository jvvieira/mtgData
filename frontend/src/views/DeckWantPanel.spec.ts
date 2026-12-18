import { mount, flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import DeckWantPanel from "./DeckWantPanel.vue";

const getDeckWant = vi.fn();

vi.mock("../api/client", () => ({
  api: {
    getDeckWant: (...args: any[]) => getDeckWant(...args),
  },
}));

describe("DeckWantPanel", () => {
  beforeEach(() => {
    getDeckWant.mockReset();
    getDeckWant.mockResolvedValue({
      rows: [
        {
          nameKey: "llanowar elves",
          nameEn: "Llanowar Elves",
          needed: 2,
          owned: 1,
          missing: 1,
          isBasicOrToken: false,
          decks: [],
        },
      ],
    });
  });

  it("shows the deck want rows", async () => {
    const w = mount(DeckWantPanel, { props: { deckId: "d1" } });
    await flushPromises();
    expect(getDeckWant).toHaveBeenCalledWith("d1", false);
    expect(w.text()).toContain("Llanowar Elves");
    expect(w.text()).toContain("tenho 1 de 2");
    expect(w.text()).toContain("faltam 1");
  });
});
