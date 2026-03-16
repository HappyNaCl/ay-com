<script lang="ts">
  import { slide } from "svelte/transition";
  import type { Toast } from "../../../interfaces/toast";
  import { getToastState } from "../../context/toast-state.svelte";
  import { CircleCheck, CircleX } from "lucide-svelte";

  type Props = {
    toast: Toast;
  };

  let { toast }: Props = $props();
  const toastState = getToastState();
</script>

<div
  class="toast"
  transition:slide={{ axis: "y" }}
  class:toast-success={toast.type === "success"}
  class:toast-error={toast.type === "error"}
  class:toast-notification={toast.type === "notification"}
>
  {#if toast.type === "success"}
    <CircleCheck size={32} />
  {:else if toast.type === "error"}
    <CircleX size={32} />
  {/if}
  <div class="toast-body">
    <span class="toast-title">{toast.title}</span>
    <span class="toast-message">{toast.message}</span>
  </div>
  <div>
    <button
      type="button"
      class="toast-close"
      onclick={() => toastState.remove(toast.id)}>X</button
    >
  </div>
</div>

<style>
  button {
    background-color: transparent;
    border: none;
    color: var(--white);
    padding: 0.25rem 0.5rem;
    border-radius: 25px;
    transition: all;
    transition-duration: 200ms;
  }

  button:hover {
    cursor: pointer;
    background-color: rgba(0, 0, 0, 0.4);
  }

  .toast {
    position: relative;
    display: flex;
    flex-direction: row;
    min-height: 4rem;
    height: fit-content;
    min-width: 18rem;
    width: fit-content;
    padding: 0.2rem 1rem;
    border-radius: 0.75rem;
    align-items: center;
    z-index: 1000;
  }

  .toast-body {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
    justify-content: center;
    padding: 0 1.2rem;
  }

  .toast-success {
    background-color: #67ae6e;
    color: var(--white);
  }

  .toast-error {
    background-color: red;
    color: var(--white);
  }

  .toast-notification {
    background-color: #12b0d8;
    color: var(--white);
  }

  .toast-title {
    font-size: 1.35rem;
    font-weight: 500;
    line-height: 1.25rem;
  }

  .toast-message {
    font-size: 0.9rem;
    font-weight: 400;
    line-height: 1.15rem;
  }

  .toast-close {
    position: absolute;
    right: 0.5rem;
    top: 0.5rem;
    size: 1.25rem;
    aspect-ratio: 1/1;
  }
</style>
