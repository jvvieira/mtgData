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

  it("filters missing cards by primary type and set code", async () => {
    getDeckWant.mockResolvedValue({
      rows: [
        { nameKey: "forest", nameEn: "Forest", needed: 10, owned: 2, missing: 8, typeLine: "Basic Land — Forest", setCode: "neo", isBasicOrToken: true },
        { nameKey: "throne", nameEn: "Throne of Eldraine", needed: 1, owned: 0, missing: 1, typeLine: "Legendary Artifact Land", setCode: "eld", isBasicOrToken: false },
        { nameKey: "monolith", nameEn: "Boros Signet", needed: 1, owned: 0, missing: 1, typeLine: "Artifact", setCode: "eld", isBasicOrToken: false },
        { nameKey: "construct", nameEn: "Etched Champion", needed: 1, owned: 0, missing: 1, typeLine: "Artifact Creature — Construct", setCode: "mbs", isBasicOrToken: false },
        { nameKey: "bolt", nameEn: "Lightning Bolt", needed: 4, owned: 0, missing: 4, typeLine: "Instant", setCode: "m11", isBasicOrToken: false },
      ],
    });

    const w = mount(DeckWantPanel, { props: { deckId: "d1" } });
    await flushPromises();

    const typeSelect = w.get('[data-testid="want-filter-type"]');
    const typeLabels = typeSelect.findAll("option").map((o) => o.text());
    expect(typeLabels).toEqual(["Todos os tipos", "Artifact", "Creature", "Instant", "Land"]);

    await typeSelect.setValue("Land");
    expect(w.findAll('tbody tr[data-testid]').map((r) => r.text())).toHaveLength(2);
    expect(w.text()).toContain("Forest");
    expect(w.text()).toContain("Throne of Eldraine");
    expect(w.text()).not.toContain("Etched Champion");

    await w.get('[data-testid="want-filter-set"]').setValue("eld");
    expect(w.text()).not.toContain("Forest");
    expect(w.text()).toContain("Throne of Eldraine");

    await w.get('[data-testid="want-clear-filters"]').trigger("click");
    expect((typeSelect.element as HTMLSelectElement).value).toBe("");
    expect(w.text()).toContain("Lightning Bolt");
  });

  it("selects only missing cards that match the active filters", async () => {
    getDeckWant.mockResolvedValue({
      rows: [
        { nameKey: "forest", nameEn: "Forest", needed: 5, owned: 0, missing: 5, typeLine: "Land", setCode: "neo", isBasicOrToken: false },
        { nameKey: "bolt", nameEn: "Lightning Bolt", needed: 4, owned: 0, missing: 4, typeLine: "Instant", setCode: "m11", isBasicOrToken: false },
      ],
    });

    const w = mount(DeckWantPanel, { props: { deckId: "d1" } });
    await flushPromises();

    await w.get('[data-testid="want-filter-type"]').setValue("Land");
    const buttons = w.findAll("button").filter((b) => b.text() === "Selecionar faltantes");
    await buttons[0].trigger("click");

    expect(w.get('[data-testid="want-add-to-folder"]').text()).toContain("(1)");
  });
});
