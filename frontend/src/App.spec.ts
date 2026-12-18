import { mount } from "@vue/test-utils";
import { describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import App from "./App.vue";

const routes = [
  { path: "/", component: { template: "<div>home</div>" } },
  { path: "/locations", component: { template: "<div>loc</div>" } },
  { path: "/decks", component: { template: "<div>decks</div>" } },
  { path: "/want", component: { template: "<div>want</div>" } },
  { path: "/wishlists", component: { template: "<div>wish</div>" } },
];

describe("App", () => {
  it("renders the main nav", async () => {
    const router = createRouter({ history: createMemoryHistory(), routes });
    router.push("/");
    await router.isReady();
    const wrapper = mount(App, { global: { plugins: [router] } });
    const text = wrapper.text();
    expect(text).toContain("mtgData");
    expect(text).toContain("Inventário");
    expect(text).toContain("Locais");
    expect(text).toContain("Decks");
    expect(text).toContain("Want list");
    expect(text).toContain("Wish lists");
  });
});
