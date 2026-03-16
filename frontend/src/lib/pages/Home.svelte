<script lang="ts">
  import { onMount } from "svelte";
  import TweetCard from "../components/tweet/tweet-card.svelte";
  import TweetForm from "../components/tweet/tweet-form.svelte";
  import { isAuth } from "../utils/auth";
  import api from "../utils/axios";
  import type { ThreadData } from "../../interfaces/thread";
  import { authStore } from "../stores/authStore";
  import Modal from "../components/ui/modal.svelte";
  import { getToastState } from "../context/toast-state.svelte";
  import axios from "axios";

  isAuth();
  const toastState = getToastState();

  type Tab = "foryou" | "following";

  let tweets = $state<ThreadData[]>([]);
  let activeTab = $state<Tab>("foryou");
  let replyingToThread = $state<ThreadData | null>(null);
  let tweetModalOpen = $derived(replyingToThread !== null);

  let totalPage = $state<number>(0);
  let currentPage = $state<number>(1);
  const limit = 15;
  let isLoading = $state<boolean>(true);

  let throttleTimeout: ReturnType<typeof setTimeout> | null = null;
  const throttleDelay = 500;

  function resetFeedState() {
    tweets = [];
    totalPage = 0;
    currentPage = 1;
    isLoading = true;
  }

  function switchTab(newTab: Tab) {
    if (newTab === activeTab) return;

    activeTab = newTab;
    resetFeedState();
    loadTweets(1);
  }

  async function loadTweets(pageToLoad: number) {
    isLoading = true;

    const endpoint = activeTab === "foryou" ? "/thread" : "/thread/following";

    try {
      const res = await api.get(endpoint, {
        params: { page: pageToLoad, limit },
      });
      const newTweets = res.data.data.rows as ThreadData[];
      const fetchedTotalPage = res.data.data.totalPages as number;

      if (newTweets?.length > 0) {
        const existingIds = new Set(tweets.map((t) => t.id));
        const uniqueNewTweets = newTweets.filter((t) => !existingIds.has(t.id));
        tweets = [...tweets, ...uniqueNewTweets];
      }

      totalPage = fetchedTotalPage;
      currentPage = pageToLoad;
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          type: "error",
          message: error.response?.data.error || "An error occurred",
        });
      }
    } finally {
      isLoading = false;
    }
  }

  const handleScroll = () => {
    if (throttleTimeout) return;
    throttleTimeout = setTimeout(() => {
      throttleTimeout = null;

      if (isLoading || currentPage >= totalPage) return;

      const offset = 200;
      const nearBottom =
        window.innerHeight + window.scrollY >=
        document.documentElement.scrollHeight - offset;

      if (nearBottom) {
        loadTweets(currentPage + 1);
      }
    }, throttleDelay);
  };

  onMount(() => {
    loadTweets(1);

    window.addEventListener("scroll", handleScroll, { passive: true });

    const eventSource = new EventSource(
      `http://localhost:8080/sse/timeline?id=${authStore.getUserId()}`,
    );
    eventSource.onmessage = (event) => {
      const newTweet: ThreadData = JSON.parse(event.data);
      if (
        activeTab === "foryou" &&
        newTweet &&
        !tweets.some((tweet) => tweet.id === newTweet.id)
      ) {
        tweets = [newTweet, ...tweets];
      }
    };

    return () => {
      window.removeEventListener("scroll", handleScroll);
      eventSource.close();
      if (throttleTimeout) clearTimeout(throttleTimeout);
    };
  });
</script>

<div class="page-container">
  <header class="tabs-container">
    <button
      type="button"
      class="tab-button"
      class:active={activeTab === "foryou"}
      onclick={() => switchTab("foryou")}
    >
      For you
    </button>
    <button
      type="button"
      class="tab-button"
      class:active={activeTab === "following"}
      onclick={() => switchTab("following")}
    >
      Following
    </button>
  </header>

  <main>
    <TweetForm />

    {#if isLoading && tweets.length === 0}
      {#each [1, 2, 3, 4] as i (i)}
        <div class="skeleton-tweet">
          <div class="avatar"></div>
          <div class="text-lines">
            <div class="line short"></div>
            <div class="line medium"></div>
            <div class="line long"></div>
          </div>
        </div>
      {/each}
    {/if}

    {#if tweets.length === 0 && !isLoading}
      <p class="empty-message">No tweets found.</p>
    {/if}

    {#each tweets as tweet (tweet.id)}
      <TweetCard {tweet} bind:replyingToThread />
    {/each}

    {#if isLoading && tweets.length > 0}
      {#each [1, 2] as i (i)}
        <div class="skeleton-tweet">
          <div class="avatar"></div>
          <div class="text-lines">
            <div class="line short"></div>
            <div class="line medium"></div>
            <div class="line long"></div>
          </div>
        </div>
      {/each}
    {/if}

    <Modal
      bind:showModal={tweetModalOpen}
      onclose={() => (replyingToThread = null)}
    >
      <TweetForm {replyingToThread} />
    </Modal>
  </main>
</div>

<style>
  .page-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    background-color: var(--black);
    min-height: 100vh;
    width: 100%;
  }

  .tabs-container {
    position: sticky;
    top: 0;
    width: 100%;
    display: flex;
    backdrop-filter: blur(8px);
    border-bottom: 1px solid var(--border-color);
    z-index: 10;
    background-color: var(--black);
  }

  .tab-button {
    flex: 1;
    padding: 1rem 0;
    background: none;
    border: none;
    color: var(--placeholder-color);
    font-size: 1rem;
    font-weight: bold;
    cursor: pointer;
    transition: background-color 0.2s;
    position: relative;
  }

  .tab-button:hover {
    background-color: var(--black-hover);
  }

  .tab-button.active {
    color: var(--white);
  }

  .tab-button.active::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 60px;
    height: 4px;
    background-color: var(--primary-blue);
    border-radius: 2px;
  }

  main {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: fit-content;
  }

  .empty-message {
    text-align: center;
    padding: 3rem 1rem;
    color: var(--placeholder-color);
  }

  .skeleton-tweet {
    display: flex;
    gap: 1rem;
    width: 100%;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .avatar,
  .line {
    background: linear-gradient(
      90deg,
      var(--border-color) 25%,
      #4a4a4a 50%,
      var(--border-color) 75%
    );
    background-size: 200% 100%;
    animation: pulse 1.5s infinite ease-in-out;
  }

  .avatar {
    width: 48px;
    height: 48px;
    min-width: 48px;
    border-radius: 50%;
  }

  .text-lines {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    padding-top: 0.25rem;
  }

  .line {
    height: 12px;
    border-radius: 4px;
  }
  .line.short {
    width: 30%;
  }
  .line.medium {
    width: 100%;
  }
  .line.long {
    width: 80%;
  }

  @keyframes pulse {
    0% {
      background-position: 200% 0;
    }
    100% {
      background-position: -200% 0;
    }
  }
</style>
