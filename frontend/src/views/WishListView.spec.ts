import { mount, flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import WishListView from "./WishListView.vue";

const getWishList = vi.fn();
const getWishWant = vi.fn();
const addWishCard = vi.fn();
const patchWishCard = vi.fn();
const deleteWishCard = vi.fn();
const searchCards = vi.fn();
const renameWishList = vi.fn();

vi.mock("../api/client", () => ({
  api: {
    getWishList: (...args: any[]) => getWishList(...args),
    getWishWant: (...args: any[]) => getWishWant(...args),
    addWishCard: (...args: any[]) => addWishCard(...args),
    patchWishCard: (...args: any[]) => patchWishCard(...args),
    deleteWishCard: (...args: any[]) => deleteWishCard(...args),
    searchCards: (...args: any[]) => searchCards(...args),
    renameWishList: (...args: any[]) => renameWishList(...args),
  },
}));

vi.mock("vue-router", () => ({
  useRoute: () => ({ params: { id: "w1" } }),
  RouterLink: { template: "<a><slot /></a>" },
}));

describe("WishListView", () => {
  beforeEach(() => {
    vi.stubGlobal("confirm", () => true);
    getWishList.mockReset();
    getWishWant.mockReset();
    addWishCard.mockReset();
    patchWishCard.mockReset();
    deleteWishCard.mockReset();
    searchCards.mockReset();
    renameWishList.mockReset();
    getWishList.mockResolvedValue({
      id: "w1", name: "Pauper", createdAt: "2026-01-01",
      cards: [{ id: "c1", nameEn: "Counterspell", nameKey: "counterspell", quantity: 2, imageSmall: "https://img/s.jpg" }],
    });
    getWishWant.mockResolvedValue({
      rows: [{ nameKey: "counterspell", nameEn: "Counterspell", needed: 2, owned: 1, missing: 1, isBasicOrToken: false, imageSmall: "https://img/s.jpg" }],
    });
    addWishCard.mockResolvedValue({ id: "c2", nameEn: "Brainstorm", nameKey: "brainstorm", quantity: 1 });
    patchWishCard.mockResolvedValue({ id: "c1", nameEn: "Counterspell", nameKey: "counterspell", quantity: 3 });
    deleteWishCard.mockResolvedValue(undefined);
    searchCards.mockResolvedValue({ cards: [{ id: "print-1", oracleId: "oracle-1", name: "Brainstorm", set: "dom", collectorNumber: "160", cmc: 1, colors: ["U"], rarity: "common", typeLine: "Instant", imageThumb: "", imageGrid: "" }] });
  });

  it("shows tenho 1 de 2 in the wish view", async () => {
    const w = mount(WishListView);
    await flushPromises();
    expect(getWishList).toHaveBeenCalledWith("w1");
    expect(getWishWant).toHaveBeenCalledWith("w1");
    expect(w.text()).toContain("Counterspell");
    expect(w.text()).toContain("tenho 1 de 2");
  });

  it("adds a card through search", async () => {
    const w = mount(WishListView);
    await flushPromises();
    await w.find('[data-testid="wish-search"]').setValue("Brainstorm");
    await w.find('[data-testid="wish-search-btn"]').trigger("click");
    await flushPromises();
    await w.find('[data-testid="add-result-0"]').trigger("click");
    await flushPromises();
    expect(addWishCard).toHaveBeenCalledWith("w1", { nameEn: "Brainstorm", quantity: 1, imageSmall: "", cmc: 1, colors: ["U"], typeLine: "Instant", scryfallId: "print-1", oracleId: "oracle-1", setCode: "dom", collectorNumber: "160" });
  });
});
