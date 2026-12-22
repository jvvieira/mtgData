import { mount, flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import LocationsView from "./LocationsView.vue";

const listLocations = vi.fn();
const createLocation = vi.fn();
const updateLocation = vi.fn();
const deleteLocation = vi.fn();
const importCollection = vi.fn();

vi.mock("../api/client", () => ({
  api: {
    listLocations: (...args: any[]) => listLocations(...args),
    createLocation: (...args: any[]) => createLocation(...args),
    updateLocation: (...args: any[]) => updateLocation(...args),
    deleteLocation: (...args: any[]) => deleteLocation(...args),
    importCollection: (...args: any[]) => importCollection(...args),
  },
}));

const tree = [
  { id: "root", name: "Coleção", type: "outro", order: 0, directCount: 0, totalCount: 3 },
  { id: "box1", name: "Box A", type: "box", parentId: "root", order: 1, directCount: 2, totalCount: 2 },
  { id: "box2", name: "Box B", type: "box", parentId: "root", order: 2, directCount: 1, totalCount: 1 },
];

describe("LocationsView", () => {
  beforeEach(() => {
    listLocations.mockReset();
    createLocation.mockReset();
    updateLocation.mockReset();
    deleteLocation.mockReset();
    importCollection.mockReset();
    listLocations.mockResolvedValue(tree);
    createLocation.mockResolvedValue({ id: "n1", name: "Nova", type: "box", order: 0 });
    importCollection.mockResolvedValue({ imported: 10, warnings: ["line 3: bad"], pending: 10 });
  });

  it("renders the folders list", async () => {
    const w = mount(LocationsView, { global: { stubs: { RouterLink: { template: "<a><slot /></a>" } } } });
    await flushPromises();
    expect(listLocations).toHaveBeenCalled();
    expect(w.text()).toContain("Coleção");
    expect(w.text()).toContain("Box A");
    expect(w.text()).toContain("Box B");
    // counts visible
    expect(w.text()).toContain("2");
  });

  it("imports a file into the selected location", async () => {
    const w = mount(LocationsView, { global: { stubs: { RouterLink: { template: "<a><slot /></a>" } } } });
    await flushPromises();

    await w.find('[data-testid="select-box1"]').trigger("click");
    const file = new File(["Name,Set code\nSol Ring,LEA"], "cards.csv", { type: "text/csv" });
    const input = w.find('input[data-testid="import-file"]');
    // simulate file selection
    Object.defineProperty(input.element, "files", { value: [file], configurable: true });
    await input.trigger("change");
    await w.find('[data-testid="import-submit"]').trigger("click");
    await flushPromises();

    expect(importCollection).toHaveBeenCalled();
    const [locId, f] = importCollection.mock.calls[0];
    expect(locId).toBe("box1");
    expect(f.name).toBe("cards.csv");
  });

  it("shows parsed warnings after import", async () => {
    const w = mount(LocationsView, { global: { stubs: { RouterLink: { template: "<a><slot /></a>" } } } });
    await flushPromises();
    await w.find('[data-testid="select-box1"]').trigger("click");
    const file = new File(["x"], "cards.csv", { type: "text/csv" });
    const input = w.find('input[data-testid="import-file"]');
    Object.defineProperty(input.element, "files", { value: [file], configurable: true });
    await input.trigger("change");
    await w.find('[data-testid="import-submit"]').trigger("click");
    await flushPromises();

    expect(w.text()).toContain("10");
    expect(w.text()).toContain("line 3: bad");
  });
});
