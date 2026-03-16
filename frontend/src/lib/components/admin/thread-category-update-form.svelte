<script lang="ts">
  import { Check, X } from "lucide-svelte";
  import type { ThreadCategory } from "../../../interfaces/category";
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";

  type Props = {
    category: ThreadCategory;
    onCancel: () => void;
  };

  const toast = getToastState();

  let { category = $bindable(), onCancel }: Props = $props();

  async function handleSave() {
    const formData = new FormData();
    formData.append("category", category.category.trim());

    try {
      const res = await api.put(`/thread/category/${category.id}`, {
        category: category.category.trim(),
      });
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: `Category "${category.category}" updated successfully.`,
        });
        onCancel();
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
  }
</script>

<form
  class="update-form"
  onsubmit={(e) => {
    e.preventDefault();
    handleSave();
  }}
>
  <div class="form-header">
    <h3 class="title">Update Category</h3>
    <p class="subtitle">Editing "{category.category}"</p>
  </div>

  <div class="form-group">
    <label for="category-name-{category.id}">Category Name</label>
    <input
      id="category-name-{category.id}"
      type="text"
      placeholder="Enter new category name"
      bind:value={category.category}
      required
    />
  </div>

  <footer class="form-actions">
    <button type="button" class="btn btn-cancel" onclick={onCancel}>
      <X size={18} />
      <span>Cancel</span>
    </button>
    <button
      type="submit"
      class="btn btn-save"
      disabled={category.category.trim() === ""}
    >
      <Check size={18} />
      <span>Save</span>
    </button>
  </footer>
</form>

<style>
  .update-form {
    border-radius: 12px;
    padding: 1.5rem;
    width: 100%;
    max-width: 600px;
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    font-family: system-ui, sans-serif;
  }

  .form-header {
    line-height: 1.3;
  }

  .title {
    color: var(--light);
    font-size: 1.25rem;
    font-weight: 700;
    margin: 0;
  }

  .subtitle {
    color: var(--placeholder-color);
    font-size: 0.9rem;
    margin: 0.25rem 0 0 0;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  label {
    font-weight: 600;
    font-size: 0.9rem;
    color: var(--white);
  }

  input {
    background-color: var(--black);
    color: var(--light);
    border: 1px solid var(--border-color);
    border-radius: 6px;
    padding: 0.75rem;
    font-size: 1rem;
    transition: border-color 0.2s;
  }

  input:focus {
    outline: none;
    border-color: var(--primary-blue);
  }

  input::placeholder {
    color: var(--placeholder-color);
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.75rem;
    margin-top: 0.5rem;
  }

  .btn {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.6rem 1.2rem;
    border-radius: 999px;
    font-weight: 700;
    cursor: pointer;
    border: 1px solid transparent;
    transition:
      background-color 0.2s,
      opacity 0.2s;
  }

  .btn-cancel {
    background-color: transparent;
    color: var(--light);
    border-color: var(--border-color);
  }

  .btn-cancel:hover {
    background-color: var(--black-hover);
  }

  .btn-save {
    background-color: var(--primary-blue);
    color: var(--white);
  }

  .btn-save:hover {
    background-color: var(--primary-blue-hover);
  }

  .btn:disabled {
    background-color: var(--primary-blue-disabled);
    color: var(--placeholder-color);
    cursor: not-allowed;
  }
</style>
