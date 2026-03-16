<script lang="ts">
  import { ArrowLeft } from "lucide-svelte";
  import { Link } from "svelte-routing";
  import SearchBar from "../components/ui/search-bar.svelte";
  import { getToastState } from "../context/toast-state.svelte";
  import axios from "axios";
  import api from "../utils/axios";
  import Skeleton from "../components/ui/skeleton.svelte";
  import TweetCard from "../components/tweet/tweet-card.svelte";
  import type { ThreadData } from "../../interfaces/thread";
  import { onMount } from "svelte";

  let query = $state("");

  const toast = getToastState();
  let thread = $state<ThreadData[]>([]);
  let shownThreads = $state<ThreadData[]>([]);
  let loading = $state(true);

  async function fetchBookmarks() {
    try {
      const res = await api.get("/thread/bookmarks");
      if (res.status === 200) {
        thread = res.data.data;
        shownThreads = thread;
        loading = false;
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.message,
          type: "error",
        });
      }
    }
  }

  function handleSearch(query: string) {
    if (query.trim()) {
      shownThreads = thread.filter((t) =>
        t.content.toLowerCase().includes(query.toLowerCase()),
      );
    } else {
      shownThreads = thread;
    }
  }

  onMount(() => {
    fetchBookmarks();
  });
</script>

<main>
  <div class="top-part">
    <Link to="/home">
      <ArrowLeft
        fill="var(--white)"
        stroke="var(--white)"
        color="var(--white)"
      />
    </Link>
    <span>Bookmarks</span>
  </div>
  <div>
    <div class="bookmark-container">
      <SearchBar
        bind:value={query}
        onSearch={handleSearch}
        onClear={() => {
          shownThreads = thread;
          query = "";
        }}
      />
    </div>
    <div class="bookmark-container">
      {#if loading}
        {#each [1, 2, 3, 4] as i (i)}
          <Skeleton />
        {/each}
      {:else}
        {#each shownThreads as thread (thread.id)}
          <TweetCard tweet={thread} />
        {/each}
      {/if}
    </div>
  </div>
</main>

<style>
  .top-part {
    display: flex;
    flex-direction: row;
    justify-content: start;
    align-items: center;
    padding: 12px 16px;
    font-size: 1.25rem;
    font-weight: 600;
    color: var(--white);
    gap: 1.5rem;
    border-bottom: 1px solid var(--border-color, #333);
    position: sticky;
    top: 0;
    background-color: var(--black, #000);
  }

  .bookmark-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 1rem 0;
    gap: 1rem;
  }
</style>
