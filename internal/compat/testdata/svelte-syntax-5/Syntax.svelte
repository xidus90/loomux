<script lang="ts">
  import Child, { label } from "./Child.svelte";

  let count = $state(0);
  let items = $state.raw([1, 2, 3]);

  function bump(): void {
    count += 1;
  }

  function read(): number {
    return count;
  }

  function write(n: number): void {
    count = n;
  }

  function outline(node: HTMLElement): void {
    node.title = "outlined";
  }
</script>

{#snippet item<T extends number>(value: T)}
  <li class="entry">{label(value)}</li>
{/snippet}

<div
  // a comment between attributes
  class={["box", { wide: count > 1 }]}
  {@attach outline}
>
  <Child bind:value={read, write} onclick={bump} row={item} />
  <input bind:value={() => read(), (n) => write(n)} />
</div>

{#each { length: 2 }, i}
  <p class="line">{i}</p>
{/each}

{#each items as n (n)}
  {const twice = $derived(n * 2)}
  {let shown = $state(true)}
  {@render item(twice)}
  <button onclick={() => (shown = !shown)} class:on={shown}>{shown}</button>
{/each}

<style>
  .entry {
    color: red;
  }
  .line {
    color: blue;
  }
  .on {
    color: green;
  }
</style>
