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

  it("groups by set and sorts by collector number within set", async () => {
    listInventory.mockResolvedValue({
      items: [
        { id: "i1", locationId: "l1", nameEn: "Card B", setCode: "mh2", collectorNumber: "10", quantity: 1, color: "R", colors: ["R"], cmc: 2, imageSmall: "", enriched: true, manual: false, nameKey: "card b" },
        { id: "i2", locationId: "l1", nameEn: "Card A", setCode: "mh2", collectorNumber: "2", quantity: 1, color: "R", colors: ["R"], cmc: 2, imageSmall: "", enriched: true, manual: false, nameKey: "card a" },
        { id: "i3", locationId: "l1", nameEn: "Card C", setCode: "lea", collectorNumber: "1", quantity: 1, color: "U", colors: ["U"], cmc: 1, imageSmall: "", enriched: true, manual: false, nameKey: "card c" },
      ],
      total: 3, totalCards: 3, distinctNames: 3,
    });
    const w = mount(InventoryView);
    await flushPromises();

    await w.find('[data-testid="group-by"]').setValue("set");
    await w.find('[data-testid="sort-by"]').setValue("collector");
    await flushPromises();

    const text = w.text();
    expect(text).toContain("LEA");
    expect(text).toContain("MH2");
    // within MH2, collector 2 comes before 10 (numeric, not lexicographic)
    expect(text.indexOf("Card A")).toBeLessThan(text.indexOf("Card B"));
  });

  it("paginates results and resets to page 1 when filters change", async () => {
    listInventory.mockResolvedValue({ ...sample, total: 250 });
    const w = mount(InventoryView);
    await flushPromises();
    expect(w.find('[data-testid="page-indicator"]').text()).toContain("Página 1 de 3");
    expect(w.find('[data-testid="page-prev"]').attributes("disabled")).toBeDefined();

    await w.find('[data-testid="page-next"]').trigger("click");
    await flushPromises();
    let last = listInventory.mock.calls[listInventory.mock.calls.length - 1][0];
    expect(last.page).toBe(2);
    expect(last.pageSize).toBe(100);
    expect(w.find('[data-testid="page-indicator"]').text()).toContain("Página 2 de 3");

    expect(w.find('[data-testid="page-size"]').findAll("option").map((o) => o.attributes("value"))).toEqual(["9", "12", "20", "50", "100", "200"]);

    await w.find('[data-testid="page-size"]').setValue("50");
    await flushPromises();
    last = listInventory.mock.calls[listInventory.mock.calls.length - 1][0];
    expect(last.page).toBe(1);
    expect(last.pageSize).toBe(50);
    expect(w.find('[data-testid="page-indicator"]').text()).toContain("Página 1 de 5");

    await w.find('[data-testid="page-next"]').trigger("click");
    await flushPromises();
    expect(listInventory.mock.calls[listInventory.mock.calls.length - 1][0].page).toBe(2);
    vi.useFakeTimers();
    await w.find('[data-testid="filter-q"]').setValue("will");
    vi.advanceTimersByTime(300);
    await flushPromises();
    vi.useRealTimers();
    expect(listInventory.mock.calls[listInventory.mock.calls.length - 1][0].page).toBe(1);
  });

  it("allows showing 4 cards per row in grid view", async () => {
    const w = mount(InventoryView);
    await flushPromises();
    await w.find('[data-testid="view-grid"]').trigger("click");
    await w.find('[data-testid="grid-cols"]').setValue("4");
    await flushPromises();
    const grid = w.find(".grid.gap-4");
    expect(grid.classes().join(" ")).toContain("lg:grid-cols-4");
    expect(grid.classes().join(" ")).not.toContain("lg:grid-cols-5");
  });

  it("flips double-faced card images using saved faceImages without extra requests", async () => {
    const fetchSpy = vi.spyOn(globalThis, "fetch");
    listInventory.mockResolvedValue({
      items: [{
        id: "dfc1", locationId: "l1", nameEn: "Cecil, Dark Knight // Cecil, Redeemed Paladin",
        setCode: "fin", collectorNumber: "91", quantity: 1, color: "B", colors: ["B"], cmc: 1,
        imageSmall: "https://img/s-front.jpg", imageNormal: "https://img/n-front.jpg",
        faceImages: ["https://img/n-front.jpg", "https://img/n-back.jpg"],
        enriched: true, manual: false, nameKey: "cecil",
      }],
      total: 1, totalCards: 1, distinctNames: 1,
    });
    const w = mount(InventoryView);
    await flushPromises();

    await w.find("tbody tr").trigger("click");
    await flushPromises();

    const modalImg = () => w.find(".fixed.inset-0 img");
    expect(modalImg().attributes("src")).toBe("https://img/n-front.jpg");
    const flip = w.find('[data-testid="flip-card-face"]');
    expect(flip.exists()).toBe(true);
    expect(flip.text()).toContain("Virar carta");
    expect(w.text()).toContain("Lado 1 / 2");

    await flip.trigger("click");
    expect(modalImg().attributes("src")).toBe("https://img/n-back.jpg");
    expect(w.text()).toContain("Lado 2 / 2");

    await flip.trigger("click");
    expect(modalImg().attributes("src")).toBe("https://img/n-front.jpg");

    expect(fetchSpy.mock.calls.every(([url]) => String(url).startsWith("/api/"))).toBe(true);
    fetchSpy.mockRestore();
  });
});
