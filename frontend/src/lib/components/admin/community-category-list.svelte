<script lang="ts">
  import axios from "axios";
  import type { CommunityCategory } from "../../../interfaces/category";
  import api from "../../utils/axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import { onMount } from "svelte";
  import Modal from "../ui/modal.svelte";
  import CommunityCategoryListItem from "./community-category-list-item.svelte";
  import CommunityCategoryUpdateForm from "./community-category-update-form.svelte";
  import CommunityCategoryCreateForm from "./community-category-create-form.svelte";

  const toast = getToastState();
  let isLoading = $state(true);
  let errorMessage = $state<string | null>(null);
  let categories = $state<CommunityCategory[]>([]);
  let currentCategory = $state<CommunityCategory | null>(null);
  let showEdit = $derived(currentCategory !== null);
  let showCreate = $state(false);

  async function fetchCategories() {
    isLoading = true;
    errorMessage = null;
    try {
      const res = await api.get("/community/category");
      if (res.status === 200) {
        categories = res.data.data || [];
      }
    } catch (error) {
      errorMessage = "Failed to load community categories. Please try again.";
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
    <div class="status-message">No category found.</div>
  {:else}
    <button type="button" class="btn" onclick={() => (showCreate = true)}
      >New</button
    >
    <div class="list-wrapper">
      {#each categories as cat (cat.id)}
        <CommunityCategoryListItem
          category={cat}
          onUpdateClick={() => {
            currentCategory = cat;
          }}
          onDeleteClick={() => {
            categories = categories.filter(
              (cat) => cat.id !== currentCategory?.id,
            );
          }}
        />
      {/each}
    </div>
  {/if}
</div>

<Modal bind:showModal={showEdit}>
  {#if currentCategory}
    <CommunityCategoryUpdateForm
      category={currentCategory}
      onCancel={() => {
        currentCategory = null;
      }}
    />
  {/if}
</Modal>

<Modal bind:showModal={showCreate}>
  <CommunityCategoryCreateForm />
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
