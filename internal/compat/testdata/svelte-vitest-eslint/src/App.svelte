<script lang="ts">
  import { bump, clicks } from "./clicks.svelte.ts";
  import Counter, { label } from "./lib/Counter.svelte";
</script>

<main class="wide">
  <Counter onclick={bump}>{label(clicks.count)}</Counter>
</main>

<style>
  .wide {
    width: 100%;
  }
</style>
