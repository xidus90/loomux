import { mount } from "@vue/test-utils";
import { expect, it } from "vitest";
import App from "@/App.vue";

it("counts from the start it was given", async () => {
  const app = mount(App);
  await app.get(".counter").trigger("click");
  expect(app.get(".counter").text()).toBe("3");
  expect(app.get("p").text()).toBe("3 in CounterCard");
});
