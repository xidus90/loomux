<script module lang="ts">
  export function label(n: number): string {
    return `${n}`;
  }
</script>

<script lang="ts">
  import type { Snippet } from "svelte";

  let { value = $bindable(0), row, ...rest }: { value?: number; row?: Snippet<[number]>; onclick?: () => void } = $props();
  let doubled = $derived(value * 2);

  $effect(() => {
    label(doubled);
  });
</script>

<button {...rest}>{@render row?.(doubled)}</button>
