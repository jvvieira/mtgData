import { mount, flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import WantView from "./WantView.vue";

const getGeneralWant = vi.fn();

vi.mock("../api/client", () => ({
  api: {
    getGeneralWant: (...args: any[]) => getGeneralWant(...args),
  },
}));

const rows = [
  {
    nameKey: "llanowar elves",
    nameEn: "Llanowar Elves",
    needed: 2,
    owned: 1,
    missing: 1,
    imageSmall: "https://img/s.jpg",
    isBasicOrToken: false,
    decks: [
      { id: "d1", name: "Elfos", pool: "exclusive" },
      { id: "d2", name: "Burn", pool: "shared" },
    ],
  },
  {
    nameKey: "mountain",
    nameEn: "Mountain",
    needed: 4,
    owned: 4,
    missing: 0,
    isBasicOrToken: true,
    decks: [{ id: "d1", name: "Elfos", pool: "exclusive" }],
  },
];

describe("WantView", () => {
  beforeEach(() => {
    getGeneralWant.mockReset();
    getGeneralWant.mockResolvedValue({ rows });
  });

  it("shows tenho 1 de 2 and the using deck names", async () => {
    const w = mount(WantView);
    await flushPromises();
    expect(getGeneralWant).toHaveBeenCalledWith(false);
    expect(w.text()).toContain("Llanowar Elves");
    expect(w.text()).toContain("tenho 1 de 2");
    expect(w.text()).toContain("Elfos");
    expect(w.text()).toContain("Burn");
  });

  it("hides owned rows when only-missing is on", async () => {
    const w = mount(WantView);
    await flushPromises();
    expect(w.text()).toContain("Mountain");

    const toggle = w.find('input[data-testid="only-missing"]');
    await toggle.setValue(true);
    await flushPromises();

    expect(w.text()).not.toContain("Mountain");
    expect(w.text()).toContain("Llanowar Elves");
  });

  it("sends includeBasics=true when the toggle is on", async () => {
    const w = mount(WantView);
    await flushPromises();
    getGeneralWant.mockClear();

    const toggle = w.find('input[data-testid="include-basics"]');
    await toggle.setValue(true);
    await flushPromises();

    expect(getGeneralWant).toHaveBeenCalledWith(true);
  });
});
