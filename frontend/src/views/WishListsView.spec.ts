import { mount, flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import WishListsView from "./WishListsView.vue";

const listWishLists = vi.fn();
const createWishList = vi.fn();
const renameWishList = vi.fn();
const deleteWishList = vi.fn();

vi.mock("../api/client", () => ({
  api: {
    listWishLists: (...args: any[]) => listWishLists(...args),
    createWishList: (...args: any[]) => createWishList(...args),
    renameWishList: (...args: any[]) => renameWishList(...args),
    deleteWishList: (...args: any[]) => deleteWishList(...args),
  },
}));

describe("WishListsView", () => {
  beforeEach(() => {
    vi.stubGlobal("confirm", () => true);
    listWishLists.mockReset();
    createWishList.mockReset();
    renameWishList.mockReset();
    deleteWishList.mockReset();
    listWishLists.mockResolvedValue([
      { id: "w1", name: "Pauper", createdAt: "2026-01-01", cards: [] },
      { id: "w2", name: "Commander", createdAt: "2026-01-02", cards: [] },
    ]);
    createWishList.mockResolvedValue({ id: "w3", name: "Modern", createdAt: "2026-01-03", cards: [] });
  });

  it("lists multiple named wish lists and creates one", async () => {
    const w = mount(WishListsView, { global: { stubs: { RouterLink: { template: "<a><slot /></a>" } } } });
    await flushPromises();
    expect(listWishLists).toHaveBeenCalled();
    expect(w.text()).toContain("Pauper");
    expect(w.text()).toContain("Commander");

    await w.find('[data-testid="new-wishlist-name"]').setValue("Modern");
    await w.find('[data-testid="create-wishlist"]').trigger("click");
    await flushPromises();
    expect(createWishList).toHaveBeenCalledWith({ name: "Modern" });
  });
});
