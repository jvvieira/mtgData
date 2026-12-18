import { mount } from "@vue/test-utils";
import { describe, expect, it } from "vitest";
import CardThumb from "./CardThumb.vue";

describe("CardThumb", () => {
  it("shows placeholder when image fails to load", async () => {
    const w = mount(CardThumb, { props: { src: "https://img/s.jpg", alt: "Card" } });
    expect(w.find("img").exists()).toBe(true);
    await w.find("img").trigger("error");
    expect(w.find("img").exists()).toBe(false);
    expect(w.text().toLowerCase()).toContain("sem imagem");
  });
});
