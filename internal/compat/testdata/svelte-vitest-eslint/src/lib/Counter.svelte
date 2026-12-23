<script module lang="ts">
  export function label(count: number): string {
    return `${count} clicks`;
  }
</script>

<script lang="ts">
  import type { Snippet } from "svelte";

  let { onclick, children }: { onclick: () => void; children: Snippet } = $props();
</script>

<button {onclick}>{@render children()}</button>
