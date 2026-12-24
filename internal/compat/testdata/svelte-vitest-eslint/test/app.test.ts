import { render } from "svelte/server";
import { expect, it } from "vitest";
import App from "../src/App.svelte";
import { bump } from "../src/clicks.svelte.ts";

it("renders the clicks", () => {
  bump();
  expect(render(App).body).toContain("1 clicks");
});
