<script lang="ts">
  import type { Snippet } from "svelte";

  type Props = {
    children: Snippet;
    onClick?: () => void;
    type?: "button" | "submit" | "reset";
    className?: string;
  };

  let { onClick, children, type = "button", className }: Props = $props();
</script>

<button class={className} {type} onclick={onClick}>{@render children()}</button>

<style>
  button {
    background-color: var(--white);
    color: var(--dark);
    padding: 0.35rem 1.5rem;
    font-size: 1.2em;
    border-radius: 4px;
    border: none;
    transition: all;
    transition-duration: 200ms;
    cursor: pointer;
  }

  button:hover {
    background-color: var(--black);
    color: var(--light);
  }
</style>
