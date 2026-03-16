<script lang="ts">
  import axios from "axios";
  import type { ThreadCategory } from "../../../interfaces/category";
  import api from "../../utils/axios";
  import ThreadCategoryListItem from "./thread-category-list-item.svelte";
  import { getToastState } from "../../context/toast-state.svelte";
  import { onMount } from "svelte";
  import Modal from "../ui/modal.svelte";
  import ThreadCategoryUpdateForm from "./thread-category-update-form.svelte";
  import ThreadCategoryCreateForm from "./thread-category-create-form.svelte";

  const toast = getToastState();
  let isLoading = $state(true);
  let errorMessage = $state<string | null>(null);
  let categories = $state<ThreadCategory[]>([]);
  let currentCategory = $state<ThreadCategory | null>(null);
  let showEdit = $derived(currentCategory !== null);
  let showCreate = $state(false);

  async function fetchCategories() {
    isLoading = true;
    errorMessage = null;
    try {
      const res = await api.get("/thread/category");
      if (res.status === 200) {
        categories = res.data.data;
      }
    } catch (error) {
      errorMessage = "Failed to load thread categories. Please try again.";
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error?.response?.data.error || "An unknown error occurred.",
          type: "error",
        });
      }
    } finally {
      isLoading = false;
    }
  }

  onMount(() => {
    fetchCategories();
  });
</script>

<div class="credential-list">
  {#if isLoading}
    <div class="status-message">Loading credentials...</div>
  {:else if errorMessage}
    <div class="status-message error">{errorMessage}</div>
  {:else if categories.length === 0}
    <div class="status-message">No user credentials found.</div>
  {:else}
    <button type="button" class="btn" onclick={() => (showCreate = true)}
      >New</button
    >
    <div class="list-wrapper">
      {#each categories as cat (cat.id)}
        <ThreadCategoryListItem
          category={cat}
          onUpdateClick={() => (currentCategory = cat)}
          onDeleteClick={() =>
            (categories = categories.filter(
              (cat) => cat.id !== currentCategory?.id,
            ))}
        />
      {/each}
    </div>
  {/if}
</div>

<Modal bind:showModal={showEdit}>
  {#if currentCategory}
    <ThreadCategoryUpdateForm
      category={currentCategory}
      onCancel={() => {
        currentCategory = null;
      }}
    />
  {/if}
</Modal>

<Modal bind:showModal={showCreate}>
  <ThreadCategoryCreateForm />
</Modal>

<style>
  .credential-list {
    width: 100%;
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }
  .btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: 12px;
    border: none;
    background-color: var(--light);
    color: var(--dark);
    padding: 0.25rem 1rem;
    cursor: pointer;
    transition: background-color 0.2s ease;
  }
  .btn:hover {
    background-color: var(--white);
  }
  .status-message {
    color: #71767b;
    text-align: center;
    padding: 3rem;
    border: 2px dashed #2f3336;
    border-radius: 8px;
  }
  .status-message.error {
    color: #ff4d4f;
    border-color: #ff4d4f;
  }
  .list-wrapper {
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 1rem;
  }
</style>
