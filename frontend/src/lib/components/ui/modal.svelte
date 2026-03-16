<script lang="ts">
  import type { Snippet } from "svelte";
  import Button from "./button.svelte";
  import { X } from "lucide-svelte";

  type Props = {
    showModal: boolean;
    header?: Snippet;
    children: Snippet;
    buttonPrompt?: string;
    onclose?: () => void;
    position?: "top" | "center" | "bottom";
    showCloseButton?: boolean;
  };

  let {
    showModal = $bindable(),
    header,
    children,
    buttonPrompt = "close",
    onclose,
    position = "center",
    showCloseButton = false,
  }: Props = $props();

  let dialog = $state<HTMLDialogElement>();

  $effect(() => {
    if (dialog && showModal) {
      dialog.showModal();
      dialog.scrollTop = 0;
    } else if (dialog && !showModal) {
      dialog.close();
    }
  });

  function closeModal() {
    dialog?.close();
    onclose?.();
  }
</script>

<dialog
  bind:this={dialog}
  class:pos-top={position === "top"}
  class:pos-center={position === "center"}
  class:pos-bottom={position === "bottom"}
  onclose={() => (showModal = false)}
  onclick={(e) => {
    if (e.target === dialog) dialog.close();
  }}
>
  <div class="modal-content">
    {#if header}
      {@render header()}
      <hr />
    {/if}

    {@render children()}

    {#if showCloseButton}
      <div class="modal-footer">
        <hr />
        <Button onClick={closeModal}>{buttonPrompt}</Button>
      </div>
    {/if}
  </div>

  <button type="button" class="modal-close-button" onclick={closeModal}>
    <X size={16} />
  </button>
</dialog>

<style>
  dialog {
    width: 32em;
    min-width: fit-content;
    height: 28em;
    min-height: 80vh;
    border: none;
    border-radius: 1rem;
    position: fixed;
    left: 50%;
    transform: translateX(-50%);
    background: var(--black);
    color: var(--dark);
    margin: 0;
    transition: all 0.3s ease;
  }

  dialog.pos-top {
    top: 5%;
  }

  dialog.pos-center {
    top: 50%;
    transform: translate(-50%, -50%);
  }

  dialog.pos-bottom {
    bottom: 5%;
  }

  dialog[open] {
    animation: slide-in 0.3s ease;
  }

  @keyframes slide-in {
    from {
      opacity: 0;
      transform: translate(-50%, -10%);
    }
    to {
      opacity: 1;
      transform: translate(-50%, 0%);
    }
  }

  dialog::backdrop {
    background: rgba(0, 0, 0, 0.6);
    animation: fade-in 0.2s ease;
  }

  @keyframes fade-in {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  .modal-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 1.5rem;
  }

  .modal-footer {
    margin-top: auto;
  }

  .modal-close-button {
    position: absolute;
    top: 0.6rem;
    right: 0.6rem;
    background: transparent;
    border: none;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0.3rem;
    border-radius: 100%;
    cursor: pointer;
    color: var(--white);
  }

  .modal-close-button:hover {
    background: var(--white);
    color: var(--dark);
  }
</style>
