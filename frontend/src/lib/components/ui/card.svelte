<script lang="ts">
  import type { Snippet } from "svelte";

  type Props = {
    width?: number;
    height?: number;
    children: Snippet;
  };

  let { width = 24, height = 48, children }: Props = $props();
</script>

<div
  class="card"
  style="
    height: {height}rem;
    width: {width}rem;
  "
>
  {@render children()}
</div>

<style>
  .card {
    background-color: var(--dark);
    border-radius: 8px;
    border: 1px solid #e0e0e0;
    padding: 16px;
    margin: 16px;
    min-width: fit-content;
    min-height: fit-content;
    box-shadow: 5px 10px 20px rgba(0, 0, 0, 0.1);
    position: relative;
  }
</style>
