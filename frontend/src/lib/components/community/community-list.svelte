<script lang="ts">
  import axios from "axios";
  import type { Community } from "../../../interfaces/community";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";
  import { onMount } from "svelte";
  import CommunityListItem from "./community-list-item.svelte";
  import { Search } from "lucide-svelte";
  import debounce from "../../utils/debounce";
  import type { CommunityCategory } from "../../../interfaces/category";
  import { Link } from "svelte-routing";

  let isLoading = $state(true);
  let errorMessage = $state("");
  let communities = $state<Community[]>([]);
  let categories = $state<CommunityCategory[]>([]);
  let page = $state(1);
  let totalPage = $state(0);
  let searchQuery = $state("");
  let selectedCategory = $state<string | null>(null);

  let limit = $state(25);
  const toast = getToastState();

  async function fetchCommunity() {
    try {
      const res = await api.get("/community", {
        params: {
          limit: limit,
          page: page,
          query: searchQuery,
          category: selectedCategory || undefined,
        },
      });
      if (res.status === 200) {
        communities = res.data.data.communities || [];
        totalPage = res.data.data.totalPages || 0;
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data.error,
          type: "error",
        });
        errorMessage = error.response?.data.error;
      } else {
        toast.add({
          title: "Error",
          message: "An error occured",
          type: "error",
        });
      }
    } finally {
      isLoading = false;
    }
  }

  async function fetchCategory() {
    try {
      const res = await api.get("/community/category");
      if (res.status === 200) {
        categories = res.data.data || [];
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data.error,
          type: "error",
        });
        errorMessage = error.response?.data.error;
      } else {
        toast.add({
          title: "Error",
          message: "An error occured",
          type: "error",
        });
      }
    }
  }

  function handleCategoryClick(id: string) {
    selectedCategory = id;
    fetchCommunity();
  }

  function handlePageClick(num: number) {
    limit = num;
    fetchCommunity();
  }

  function goToPage(p: number) {
    if (p >= 1 && p <= totalPage) {
      page = p;
    }
    fetchCommunity();
  }

  const debouncedFetch = debounce(fetchCommunity, 500);

  onMount(() => {
    fetchCommunity();
    fetchCategory();
  });
</script>

<div class="community-grid-container">
  <div class="search-bar-wrapper">
    <Search class="search-icon" size={28} />
    <input
      type="search"
      class="search-input"
      placeholder="Search Communities"
      bind:value={searchQuery}
      onchange={debouncedFetch}
    />
    <Link class="create-button" to="/community/create">Create</Link>
  </div>

  {#if !isLoading && categories.length > 1}
    <div class="category-filters">
      {#each categories as category (category.id)}
        <button
          type="button"
          class="category-button"
          class:active={selectedCategory === category.id}
          onclick={() => handleCategoryClick(category.id)}
        >
          {category.name}
        </button>
      {/each}
    </div>
  {/if}

  <div class="category-filters">
    {#each [25, 30, 35] as num (num)}
      <button
        type="button"
        class="category-button"
        class:active={limit === num}
        onclick={() => handlePageClick(num)}
      >
        {num}
      </button>
    {/each}
  </div>

  {#if isLoading}
    <div class="status-message">Loading communities...</div>
  {:else if errorMessage}
    <div class="status-message error">{errorMessage}</div>
  {:else if communities.length === 0}
    <div class="status-message">No communities found.</div>
  {:else}
    <div class="grid-wrapper">
      {#each communities as community (community.id)}
        <CommunityListItem {community} />
      {/each}
    </div>

    {#if totalPage > 1}
      <nav class="pagination-controls" aria-label="Community list pagination">
        <button
          type="button"
          class="pagination-button"
          onclick={() => goToPage(page - 1)}
          disabled={page === 1}
        >
          ← Prev
        </button>

        <span class="page-info"> Page {page} of {totalPage} </span>

        <button
          type="button"
          class="pagination-button"
          onclick={() => goToPage(page + 1)}
          disabled={page === totalPage}
        >
          Next →
        </button>
      </nav>
    {/if}
  {/if}
</div>

<style>
  .community-grid-container {
    padding: 1rem;
  }

  .search-bar-wrapper {
    display: flex;
    flex-direction: row;
    align-items: center;
    justify-content: center;
    position: relative;
    margin-bottom: 2.5rem;
    margin-left: auto;
    margin-right: auto;
    gap: 1rem;
  }

  .search-input {
    width: 100%;
    background-color: var(--media-background);
    border: 1px solid var(--border-color);
    color: var(--white);
    border-radius: 9999px;
    padding: 0.75rem 1rem 0.75rem 1rem;
    font-size: 1rem;
    transition: border-color 0.2s;
  }

  .search-input:focus {
    outline: 2px solid var(--primary-blue);
    border-color: var(--primary-blue);
  }

  .search-input::placeholder {
    color: var(--placeholder-color);
  }

  .search-input::-webkit-search-cancel-button {
    -webkit-appearance: none;
    appearance: none;
  }

  .category-filters {
    display: flex;
    justify-content: center;
    flex-wrap: wrap;
    gap: 0.75rem;
    margin-bottom: 2.5rem;
  }

  .category-button {
    background-color: transparent;
    border: 1px solid var(--border-color);
    color: var(--placeholder-color);
    border-radius: 9999px;
    padding: 0.4rem 1rem;
    font-size: 0.9rem;
    font-weight: 500;
    cursor: pointer;
    text-transform: capitalize;
    transition: all 0.2s ease-in-out;
  }

  .category-button:hover {
    background-color: var(--media-background);
    color: var(--white);
    border-color: var(--primary-blue-hover);
  }

  .category-button.active {
    background-color: var(--primary-blue);
    color: var(--white);
    border-color: var(--primary-blue);
    font-weight: bold;
  }

  .status-message {
    color: var(--placeholder-color);
    text-align: center;
    padding: 4rem 1rem;
    font-size: 1.1rem;
  }

  .status-message.error {
    color: var(--error-red);
  }

  .grid-wrapper {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    gap: 1.5rem;
    margin-bottom: 2rem;
  }

  .grid-wrapper :global(.community-item) {
    margin: 0;
  }

  .pagination-controls {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 1rem;
    margin-top: 2.5rem;
  }

  .page-info {
    color: var(--placeholder-color);
    font-variant-numeric: tabular-nums;
  }

  .pagination-button {
    background-color: var(--primary-blue);
    color: var(--white);
    border: none;
    border-radius: 9999px;
    padding: 0.6rem 1.25rem;
    font-weight: bold;
    cursor: pointer;
    transition: background-color 0.2s ease-in-out;
  }

  .pagination-button:hover:not(:disabled) {
    background-color: var(--primary-blue-hover);
  }

  .pagination-button:disabled {
    background-color: var(--primary-blue-disabled);
    color: var(--placeholder-color);
    cursor: not-allowed;
  }
</style>
