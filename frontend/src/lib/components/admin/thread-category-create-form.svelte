<script lang="ts">
  import axios from "axios";
  import { PlusCircle } from "lucide-svelte";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";

  const toast = getToastState();

  let newName = $state("");

  let isInvalid = $derived(newName.trim() === "");

  async function handleSubmit() {
    if (isInvalid) return;

    const formData = new FormData();
    formData.append("category", newName.trim());

    try {
      const res = await api.post("/thread/category", formData);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: `Category "${newName}" created successfully.`,
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message: error.response?.data?.error || "An unknown error occurred.",
        });
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: "An unexpected error occurred.",
        });
      }
    }

    newName = "";
  }
</script>

<form
  class="create-form"
  onsubmit={(e) => {
    e.preventDefault();
    handleSubmit();
  }}
>
  <div class="form-content">
    <label for="new-category-name" class="visually-hidden"
      >New Category Name</label
    >
    <input
      id="new-category-name"
      type="text"
      placeholder="Add a new category..."
      bind:value={newName}
    />
    <button
      type="submit"
      class="btn btn-create"
      disabled={isInvalid}
      aria-label="Create category"
    >
      <PlusCircle size={22} />
    </button>
  </div>
</form>

<style>
  .create-form {
    background-color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    padding: 0.5rem;
    width: 100%;
    max-width: 600px;
  }

  .form-content {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  /* Hide label but keep it accessible for screen readers */
  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }

  input {
    flex-grow: 1;
    background-color: transparent;
    color: var(--dark);
    border: none;
    border-radius: 6px;
    padding: 0.75rem;
    font-size: 1rem;
  }

  .btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    border: none;
    background-color: transparent;
    cursor: pointer;
    transition: background-color 0.2s ease;
  }

  input:focus {
    outline: none;
    background-color: var(--media-background);
  }

  input::placeholder {
    color: var(--placeholder-color);
  }

  .btn {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 44px;
    height: 44px;
    border-radius: 50%;
    border: none;
    cursor: pointer;
    transition:
      background-color 0.2s,
      opacity 0.2s;
  }

  .btn-create {
    background-color: var(--primary-blue);
    color: var(--white);
  }

  .btn-create:hover {
    background-color: var(--primary-blue-hover);
  }

  .btn:disabled {
    background-color: var(--primary-blue-disabled);
    color: var(--placeholder-color);
    cursor: not-allowed;
  }
</style>
