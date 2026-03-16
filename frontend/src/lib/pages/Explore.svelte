<script lang="ts">
  import { isAuth } from "../utils/auth";
  import api from "../utils/axios";
  import axios from "axios";
  import { onMount } from "svelte";
  import { getToastState } from "../context/toast-state.svelte";
  import type { Tags } from "../../interfaces/tags";
  import ExploreSearch from "../components/explore/explore-search.svelte";
  import { Link } from "svelte-routing";

  isAuth();

  onMount(() => {
    fetchTags();
  });

  const toast = getToastState();

  async function fetchTags() {
    try {
      const res = await api.get("/tags/top?limit=10");
      if (res.status === 200) {
        tags = res.data.data;
      } else {
        toast.add({
          title: "Error",
          message: "Failed to fetch trending tags",
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data?.message || error.message,
          type: "error",
        });
      }
    }
  }

  let tags = $state<Tags[]>([]);
</script>

<main>
  <ExploreSearch />
  <div class="tab-content-area">
    <span class="top-tags">Top Tags For Today</span>
    {#each tags as tag (tag.name)}
      <Link to={`/explore/tags/${tag.name}`} class="trend-item">
        <div class="trend-item">
          <div class="trend-title">#{tag.name}</div>
          <div class="trend-posts">
            {tag.count}
            {tag.count == 1 ? "post" : "posts"}
          </div>
        </div>
      </Link>
    {/each}
  </div>
</main>

<style>
  .top-tags {
    font-size: 1.25rem;
    font-weight: 700;
    color: var(--light);
  }

  .tab-content-area {
    color: var(--light);
    background-color: var(--black);
    min-height: 200px;
    padding: 1rem;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .trend-item {
    padding: 0.5rem 0;
    transition: background-color 0.2s;
    cursor: pointer;
    border-radius: 4px;
    color: var(--white);
  }

  .trend-item:hover {
    background-color: var(--dark);
  }

  .trend-title {
    font-weight: 600;
    font-size: 1.6rem;
    color: var(--light);
  }

  .trend-posts {
    font-size: 0.8125rem;
    color: var(--secondary-text);
  }
</style>
