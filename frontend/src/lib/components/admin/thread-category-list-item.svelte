<script lang="ts">
  import { Pencil, Trash2 } from "lucide-svelte";
  import type { ThreadCategory } from "../../../interfaces/category";
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";

  type Props = {
    category: ThreadCategory;
    onUpdateClick: () => void;
    onDeleteClick: () => void;
  };

  const toast = getToastState();
  let { category, onUpdateClick, onDeleteClick }: Props = $props();

  async function handleUpdate() {
    onUpdateClick();
  }

  async function handleDelete() {
    try {
      const res = await api.delete(`/thread/category/${category.id}`);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: `Category "${category.category}" deleted successfully.`,
        });
        onDeleteClick();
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

<div class="list-item" role="listitem">
  <span class="item-name">{category.category}</span>

  <div class="actions">
    <button
      type="button"
      class="btn btn-update"
      onclick={handleUpdate}
      title="Update {category.category}"
      aria-label="Update {category.category}"
    >
      <Pencil size={18} />
    </button>
    <button
      type="button"
      class="btn btn-delete"
      onclick={handleDelete}
      title="Delete {category.category}"
      aria-label="Delete {category.category}"
    >
      <Trash2 size={18} />
    </button>
  </div>
</div>

<style>
  .list-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    width: 100%;
    max-width: 600px;
    padding: 0.75rem 1.25rem;
    background-color: var(--dark);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    color: var(--light);
    transition: background-color 0.2s ease-in-out;
  }

  .list-item:hover {
    background-color: var(--media-background);
    color: white;
  }

  .item-name {
    font-size: 1rem;
    font-weight: 500;
    flex-grow: 1; /* Allows the name to take up available space */
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis; /* Prevents long names from breaking layout */
  }

  .actions {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-shrink: 0; /* Prevents buttons from shrinking */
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

  .btn:hover {
    background-color: var(--black-hover);
  }

  .btn-update {
    color: var(--primary-blue);
  }

  .btn-delete {
    color: var(--error-red);
  }
</style>
