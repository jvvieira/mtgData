import { mount, flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import InventoryView from "./InventoryView.vue";

const listInventory = vi.fn();
const searchCards = vi.fn();
const addItem = vi.fn();
const patchItem = vi.fn();
const deleteItem = vi.fn();
const listLocations = vi.fn();

vi.mock("../api/client", () => ({
  api: {
    listInventory: (...args: any[]) => listInventory(...args),
    searchCards: (...args: any[]) => searchCards(...args),
    addItem: (...args: any[]) => addItem(...args),
    patchItem: (...args: any[]) => patchItem(...args),
    deleteItem: (...args: any[]) => deleteItem(...args),
    listLocations: (...args: any[]) => listLocations(...args),
  },
}));

const sample = {
  items: [
    {
      id: "i1",
      locationId: "l1",
      nameEn: "Architects of Will",
      setCode: "arb",
      collectorNumber: "17",
      quantity: 2,
      color: "M",
      colors: ["U", "B", "R"],
      cmc: 4,
      rarity: "common",
      imageSmall: "https://img/s.jpg",
      imageNormal: "https://img/n.jpg",
      enriched: true,
      manual: false,
      nameKey: "architects of will",
    },
  ],
  total: 1,
  totalCards: 2,
  distinctNames: 1,
};

describe("InventoryView", () => {
  beforeEach(() => {
    listInventory.mockReset();
    searchCards.mockReset();
    addItem.mockReset();
    patchItem.mockReset();
    deleteItem.mockReset();
    listLocations.mockReset();
    listInventory.mockResolvedValue(sample);
    listLocations.mockResolvedValue([{ id: "l1", name: "Box A", type: "box", order: 0 }]);
    searchCards.mockResolvedValue({ cards: [] });
  });

  it("renders items with thumbnails and calls API with filters", async () => {
    const w = mount(InventoryView);
    await flushPromises();
    expect(listInventory).toHaveBeenCalled();
    expect(w.text()).toContain("Architects of Will");
    expect(w.text()).toContain("2"); // qty / summary contains
    expect(w.text()).toContain("1"); // distinct/total
    const img = w.find("img");
    expect(img.exists()).toBe(true);
    expect(img.attributes("src")).toBe("https://img/s.jpg");
  });

  it("sends q, location, color, set, qty and cmc params when filters change", async () => {
    vi.useFakeTimers();
    const w = mount(InventoryView);
    await flushPromises();
    listInventory.mockClear();
    listInventory.mockResolvedValue(sample);

    await w.find('input[data-testid="filter-q"]').setValue("will");
    await w.find('[data-testid="filter-location"]').setValue("l1");
    await w.find('[data-testid="filter-color"]').setValue("B");
    await w.find('[data-testid="filter-set"]').setValue("arb");
    await w.find('[data-testid="filter-minqty"]').setValue("1");
    await w.find('[data-testid="filter-maxqty"]').setValue("4");
    await w.find('[data-testid="filter-mincmc"]').setValue("2");
    await w.find('[data-testid="filter-maxcmc"]').setValue("5");
    vi.advanceTimersByTime(300);
    await flushPromises();

    const calls = listInventory.mock.calls.map((c) => c[0]);
    const last = calls[calls.length - 1];
    expect(last.q).toBe("will");
    expect(last.locationId).toBe("l1");
    expect(last.color).toBe("B");
    expect(last.set).toBe("arb");
    expect(String(last.minQty)).toBe("1");
    expect(String(last.maxQty)).toBe("4");
    expect(String(last.minCmc)).toBe("2");
    expect(String(last.maxCmc)).toBe("5");
    expect(String(last.pageSize)).toBe("100");
    vi.useRealTimers();
  });

  it("toggles sort direction on header click", async () => {
    const w = mount(InventoryView);
    await flushPromises();
    listInventory.mockClear();
    listInventory.mockResolvedValue(sample);

    // initial sort is name asc; clicking name toggles to desc
    await w.find('[data-testid="sort-name"]').trigger("click");
    await flushPromises();
    let last = listInventory.mock.calls[listInventory.mock.calls.length - 1][0];
    expect(last.sort).toBe("name");
    expect(last.dir).toBe("desc");

    await w.find('[data-testid="sort-name"]').trigger("click");
    await flushPromises();
    last = listInventory.mock.calls[listInventory.mock.calls.length - 1][0];
    expect(last.sort).toBe("name");
    expect(last.dir).toBe("asc");
  });

  it("stretches manual-add inputs to their label columns", async () => {
    const w = mount(InventoryView);
    await flushPromises();
    const toggle = w.findAll("button").find((b) => b.text().includes("Adicionar manual"));
    expect(toggle).toBeTruthy();
    await toggle!.trigger("click");

    for (const testId of ["add-qty", "add-condition", "add-language", "manual-search"]) {
      const input = w.find(`[data-testid="${testId}"]`);
      expect(input.exists()).toBe(true);
      expect(input.element.parentElement?.className || "").toContain("w-full");
    }
  });
});
