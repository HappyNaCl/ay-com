<script lang="ts">
  import { getToastState } from "../context/toast-state.svelte";
  import { isAuth } from "../utils/auth";
  import { onMount } from "svelte";
  import api from "../utils/axios";
  import axios from "axios";
  import ExploreSearch from "../components/explore/explore-search.svelte";
  import TweetCard from "../components/tweet/tweet-card.svelte";
  import type { ThreadData } from "../../interfaces/thread";

  isAuth();

  const toastState = getToastState();
  type Props = {
    tag: string;
  };

  let { tag = $bindable() }: Props = $props();
  let threads = $state<ThreadData[]>([]);

  async function fetchThreads() {
    try {
      const res = await api.get(`/thread/tags/${tag}`);
      if (res.status === 200) {
        // Handle the response data
        threads = res.data.data;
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

  onMount(() => {
    fetchThreads();
  });
</script>

<main>
  <ExploreSearch />
  <div class="tab-content-area">
    {#each threads as thread (thread.id)}
      <TweetCard tweet={thread} />
    {/each}
  </div>
</main>

<style>
</style>
