<script lang="ts">
  import { getToastState } from "../../context/toast-state.svelte";
  import Toast from "./toast.svelte";

  const toastState = getToastState();
</script>

<div class="toaster">
  {#each toastState.toasts as toast (toast.id)}
    <Toast {toast} />
  {/each}
</div>

<style>
  .toaster {
    position: absolute;
    right: 0.5rem;
    top: 0.5rem;
    display: flex;
    flex-direction: column;
    gap: 1.2em;
  }
</style>
