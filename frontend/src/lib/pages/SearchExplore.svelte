<script lang="ts">
  import { getToastState } from "../context/toast-state.svelte";
  import { isAuth } from "../utils/auth";
  import { onMount } from "svelte";
  import api from "../utils/axios";
  import axios from "axios";
  import type { Option } from "../../interfaces/options";
  import ExploreSearch from "../components/explore/explore-search.svelte";
  import TweetCard from "../components/tweet/tweet-card.svelte";
  import type { ThreadData, ThreadMedia } from "../../interfaces/thread";
  import ProfileList from "../components/explore/profile-list.svelte";
  import { useLocation } from "svelte-routing";
  import Skeleton from "../components/ui/skeleton.svelte";

  isAuth();
  const location = useLocation();
  let query = $derived(new URLSearchParams($location.search).get("query"));

  const tabs = ["Top", "Latest", "People", "Media", "Communities"] as const;
  type Tab = (typeof tabs)[number];

  const toastState = getToastState();

  let selectedTab = $state<Tab>(tabs[0]);

  onMount(() => {
    fetchCategories();
  });

  const peopleFilters = [
    { label: "Everyone", value: "everyone" },
    { label: "People you follow", value: "followers" },
    { label: "Verified Accounts", value: "verified" },
  ];
  type PeopleFilter = (typeof peopleFilters)[number];
  const selectedPeopleFilter = $state<PeopleFilter>(peopleFilters[0]);

  async function fetchThreads(query: string | null, sorted: boolean = false) {
    if (!query) {
      return;
    }
    try {
      const res = await api.get(
        `/thread/search?query=${query}&categories=${selectedCategory.join(",")}&sorted=${sorted}`,
      );
      if (res.status === 200) {
        // Handle the response data
        return res.data.data;
      } else {
        toastState.add({
          title: "Error",
          type: "error",
          message: "Failed to fetch threads.",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          type: "error",
          message:
            "Failed to fetch threads. " +
            (error.response?.data?.error || error.message),
        });
      } else {
        toastState.add({
          title: "Error",
          type: "error",
          message: "An unexpected error occurred while fetching threads.",
        });
      }
    }
  }

  async function fetchCategories() {
    try {
      const res = await api.get("/thread/category");
      if (res.status === 200 && res.data?.data) {
        categoryOptions.length = 0;
        res.data.data.forEach((category: { id: string; category: string }) => {
          categoryOptions.push({
            id: category.id,
            value: category.category,
          });
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          type: "error",
          message:
            "Failed to fetch categories. " +
            (error.response?.data?.error || error.message),
        });
      } else {
        toastState.add({
          title: "Error",
          type: "error",
          message: "An unexpected error occurred while fetching categories.",
        });
      }
    }
  }
  const categoryOptions = $state<Option[]>([]);
  let selectedCategory = $state<string[]>([]);

  async function fetchTopUsers(query: string | null, limit: number = -1) {
    if (!query) {
      return;
    }
    try {
      const res = await api.get(
        `/profile/search?query=${query}&limit=${limit}`,
      );
      if (res.status === 200) {
        return res.data.data;
      } else {
        toastState.add({
          title: "Error",
          message: "Failed to fetch profiles",
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message: error.response?.data?.message || error.message,
          type: "error",
        });
      }
    }
  }

  function checkFilter(thread: ThreadData) {
    switch (selectedPeopleFilter.value) {
      case "everyone":
        return true;
      case "followers":
      case "verified":
        return thread.author.is_verified;
      default:
        return false;
    }
  }

  let mediaLoading = $state<boolean>(true);
  let media = $state<ThreadMedia[]>([]);
  let totalPage = $state<number>(0);
  let currentPage = $state<number>(1);
  const mediaLimit = $state<number>(10);

  async function loadMedia(pageToLoad: number) {
    // if (selectedTab !== "Media") return;
    mediaLoading = true;

    try {
      const res = await api.get("/thread/search/media", {
        params: {
          page: pageToLoad,
          limit: mediaLimit,
          query: query,
        },
      });
      const newMedias = res.data.data.rows as ThreadMedia[];
      const fetchedTotalPage = res.data.data.totalPages as number;

      if (newMedias && newMedias.length > 0) {
        const existingIds = new Set(media.map((t) => t.id));
        const uniqueNewMedias = newMedias.filter((t) => !existingIds.has(t.id));
        media = [...media, ...uniqueNewMedias];
      }

      if (totalPage === 0 || totalPage !== fetchedTotalPage) {
        totalPage = fetchedTotalPage;
      }

      currentPage = pageToLoad;
    } catch (error) {
      if (axios.isAxiosError(error)) {
        const toastState = getToastState();
        toastState.add({
          title: "Error",
          type: "error",
          message: error.response?.data.message || "An error occurred",
        });
      }
    } finally {
      mediaLoading = false;
    }
  }

  let throttleTimeout: ReturnType<typeof setTimeout> | null = null;
  const handleScroll = () => {
    if (throttleTimeout) return;

    throttleTimeout = setTimeout(() => {
      throttleTimeout = null;

      if (mediaLoading || totalPage === 0) return;
      const offset = 200;
      const nearBottom =
        window.innerHeight + window.scrollY >=
        document.documentElement.scrollHeight - offset;

      if (nearBottom) {
        const nextPage = totalPage > 0 ? (currentPage % totalPage) + 1 : 1;
        loadMedia(nextPage);
      }
    }, 1000);
  };

  onMount(() => {
    loadMedia(1);

    window.addEventListener("scroll", handleScroll, { passive: true });

    return () => {
      window.removeEventListener("scroll", handleScroll);
      if (throttleTimeout) {
        clearTimeout(throttleTimeout);
      }
    };
  });
</script>

<main>
  <ExploreSearch />

  <div class="filter-panel">
    <div class="filter-section">
      <h2 class="filter-section-title" id="people-filter-title">
        Show posts from
      </h2>
      <div
        class="radio-group"
        role="radiogroup"
        aria-labelledby="people-filter-title"
      >
        {#each peopleFilters as filter, i (filter)}
          <label
            class="radio-option"
            class:selected={selectedPeopleFilter.value === filter.value}
            for={`people-filter-${i}`}
          >
            <input
              type="radio"
              id={`people-filter-${i}`}
              name="peopleFilter"
              value={filter.value}
              bind:group={selectedPeopleFilter.value}
            />
            <span>{filter.label}</span>
          </label>
        {/each}
      </div>
    </div>
    <div class="filter-section">
      <h2 class="filter-section-title" id="category-filter-title">
        Thread categories
      </h2>
      <div
        class="radio-group"
        role="radiogroup"
        aria-labelledby="category-filter-title"
      >
        {#each categoryOptions as category, i (category.id)}
          <label
            class="radio-option"
            class:selected={selectedCategory.includes(category.id)}
            for={`category-filter-${i}`}
          >
            <input
              type="checkbox"
              id={`category-filter-${i}`}
              name="categoryFilter"
              value={category.id}
              bind:group={selectedCategory}
              class="hidden-checkbox"
            />
            <span>{category.value}</span>
          </label>
        {/each}
      </div>
    </div>
  </div>

  <nav class="tab-navigation">
    {#each tabs as tab (tab)}
      <button
        type="button"
        class="tab-item"
        class:active={tab === selectedTab}
        onclick={() => (selectedTab = tab)}
        role="tab"
        aria-selected={tab === selectedTab}
      >
        <span class="tab-label">{tab}</span>
        {#if tab === selectedTab}
          <div class="active-indicator"></div>
        {/if}
      </button>
    {/each}
  </nav>
  <div class="tab-content-area">
    {#if selectedTab === "Top"}
      {#await fetchTopUsers(query, 4)}
        {#each [1, 2, 3, 4, 5, 6] as i (i)}
          <Skeleton />
        {/each}
      {:then profiles}
        {#if profiles.length > 0}
          <ProfileList {profiles} />
        {:else}
          <p class="no-suggestions-text">No new people to follow right now.</p>
        {/if}
      {:catch error}
        <p>{error}</p>
      {/await}
      {#await fetchThreads(query)}
        {#each [1, 2, 3, 4, 5, 6] as i (i)}
          <Skeleton />
        {/each}
      {:then threads}
        {#if threads.length > 0}
          {#each threads as thread (thread.id)}
            {#if checkFilter(thread)}
              <TweetCard tweet={thread} />
            {/if}
          {/each}
        {:else}
          <p class="no-suggestions-text">No new threads to show right now.</p>
        {/if}
      {:catch error}
        <p>{error}</p>
      {/await}
    {:else if selectedTab === "Latest"}
      {#await fetchThreads(query, true)}
        {#each [1, 2, 3, 4, 5, 6] as i (i)}
          <Skeleton />
        {/each}
      {:then threads}
        {#if threads.length > 0}
          {#each threads as thread (thread.id)}
            {#if checkFilter(thread)}
              <TweetCard tweet={thread} />
            {/if}
          {/each}
        {:else}
          <p class="no-suggestions-text">No new threads to show right now.</p>
        {/if}
      {:catch error}
        <p>{error}</p>
      {/await}
    {:else if selectedTab === "People"}
      {#await fetchTopUsers(query)}
        {#each [1, 2, 3, 4, 5, 6] as i (i)}
          <Skeleton />
        {/each}
      {:then profiles}
        {#if profiles.length > 0}
          <ProfileList {profiles} />
        {:else}
          <p class="no-suggestions-text">No new people to follow right now.</p>
        {/if}
      {:catch error}
        <p>{error}</p>
      {/await}
    {:else if selectedTab === "Media"}
      {#if media.length > 0}
        <div class="image-grid-container">
          {#each media as image (image.id)}
            <div class="grid-item">
              {#if image.media_type === "image"}
                <img class="grid-image" src={image.url} alt={image.id} />
              {:else}
                <video controls>
                  <track kind="captions" />
                  <source src={image.url} type="video/mp4" />
                </video>
              {/if}
            </div>
          {/each}
        </div>
      {:else}
        <p>No images to display.</p>
      {/if}
    {:else if selectedTab === "Communities"}
      <!-- Communities content here -->
    {:else}
      <!-- else content here -->
    {/if}
  </div>
</main>

<style>
  :root {
    --white: #ffffff;
    --black: #000000;
    --dark: #1a1a1a;
    --light: #e7e9ea;
    --border-color: #333333;
    --placeholder-color: #71767b;
    --black-hover: #181818;
    --primary-blue: #1d9bf0;
    --primary-blue-disabled: #0e4e78;
  }

  .tab-navigation {
    display: flex;
    border-bottom: 1px solid var(--border-color);
    background-color: var(--black);
  }

  .tab-item {
    flex-grow: 1;
    flex-basis: 0;
    padding: 0 16px;
    height: 53px;
    background-color: transparent;
    border: none;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    position: relative;
    color: var(--placeholder-color);
    font-size: 15px;
    font-weight: 500;
    transition: background-color 0.2s ease-in-out;
    outline: none;
  }

  .tab-item:hover {
    background-color: var(--black-hover);
    color: var(--light);
  }

  .tab-item.active {
    color: var(--light);
    font-weight: bold;
  }

  .active-indicator {
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 56px;
    height: 4px;
    background-color: var(--primary-blue);
    border-radius: 9999px;
  }

  .tab-label {
    padding: 16px 0;
    height: 100%;
    display: flex;
    align-items: center;
  }

  .tab-item:focus-visible {
    box-shadow: 0 0 0 2px var(--primary-blue-disabled);
    z-index: 1;
  }

  .tab-content-area {
    color: var(--light);
    background-color: var(--black);
    min-height: 200px;
  }

  .filter-panel {
    padding: 12px 16px;
    background-color: var(--black);
    border-bottom: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    gap: 16px;
    color: var(--light);
  }

  .filter-section {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .filter-section-title {
    font-size: 15px;
    font-weight: 600;
    color: var(--light);
    margin: 0;
  }

  .radio-group {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .radio-option {
    display: inline-flex;
    align-items: center;
    cursor: pointer;
    padding: 8px 16px;
    border-radius: 9999px;
    border: 1px solid var(--border-color);
    font-size: 14px;
    font-weight: 500;
    color: var(--placeholder-color);
    background-color: var(--dark);
    transition:
      background-color 0.2s,
      color 0.2s,
      border-color 0.2s;
    -webkit-tap-highlight-color: transparent;
  }

  .radio-option input[type="radio"] {
    opacity: 0;
    width: 0;
    height: 0;
    position: absolute;
  }

  .radio-option span {
    line-height: 1.2;
  }

  .radio-option:hover {
    background-color: var(--black-hover);
    border-color: var(--placeholder-color);
    color: var(--light);
  }

  .radio-option.selected {
    background-color: var(--primary-blue);
    color: var(--white);
    border-color: var(--primary-blue);
    font-weight: bold;
  }

  .hidden-checkbox {
    display: none;
  }

  .image-grid-container {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    width: 100%;
    box-sizing: border-box;
  }

  .grid-item {
    width: 100%;
    height: 200px;
    overflow: hidden;
    border-radius: 8px;
    background-color: #eee;
  }

  .grid-image {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center;
    border-radius: 8px;
    transition: transform 0.3s ease;
  }

  .grid-image:hover {
    transform: scale(1.03);
  }

  @media (max-width: 768px) {
    .image-grid-container {
      grid-template-columns: repeat(2, 1fr);
      gap: 0.75rem;
    }
  }

  @media (max-width: 480px) {
    .image-grid-container {
      grid-template-columns: 1fr;
      gap: 1rem;
    }
  }
</style>
