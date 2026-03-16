<script lang="ts">
  import type { ThreadData } from "../../interfaces/thread";
  import api from "../utils/axios";
  import TweetCard from "../components/tweet/tweet-card.svelte";
  import { Link } from "svelte-routing";
  import { ArrowLeft } from "lucide-svelte";
  import TweetForm from "../components/tweet/tweet-form.svelte";
  import { isAuth } from "../utils/auth";

  isAuth();

  type Props = {
    id: string;
  };

  let thread = $state<ThreadData | null>(null);
  let replies = $state<ThreadData[]>([]);
  let loading = $state(true);
  let error = $state<Error | null>(null);

  async function fetchThreadData(fetchId: string | undefined) {
    if (!fetchId) {
      thread = null;
      replies = [];
      loading = false;
      error = new Error("Invalid Thread ID");
      return;
    }

    loading = true;
    error = null;
    thread = null;
    replies = [];

    try {
      const res = await api.get(`/thread/${fetchId}`);
      if (res.data?.data?.thread) {
        thread = res.data.data.thread;
        replies = res.data.data.replies || [];
      } else {
        throw new Error("Invalid data structure received from API");
      }
    } catch (err) {
      error =
        err instanceof Error ? err : new Error("An unknown error occurred");
      thread = null;
      replies = [];
    } finally {
      loading = false;
    }
  }

  let { id }: Props = $props();

  $effect(() => {
    fetchThreadData(id);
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
    <span>Post</span>
  </div>

  {#if loading}
    <div class="flex">
      <div class="avatar"></div>
      <div class="text-lines">
        <div class="line short"></div>
        <div class="line medium"></div>
        <div class="line long"></div>
      </div>
    </div>
  {:else if error}
    <p class="error-message">Error loading thread: {error.message}</p>
  {:else if thread}
    <TweetCard tweet={thread} />
    <TweetForm bind:replyingToThread={thread} showReplyThread={false} />
    {#each replies as reply (reply.id)}
      <TweetCard tweet={reply} />
    {/each}
    {#if replies.length === 0}
      <div class="no-tweets">
        <span class="discover-more">Discover More</span>
        <p class="source">Sourced from across X</p>
      </div>
    {/if}
  {:else}
    <p class="info-message">Thread not found or ID was invalid.</p>
  {/if}
</main>

<style>
  .flex {
    display: flex;
    gap: 1rem;
    width: 95%;
    padding: 4px 16px 12px 16px;
  }

  .avatar,
  .line {
    background-color: #e0e0e0;
    border-radius: 4px;
    animation: pulse 1.5s cubic-bezier(0.4, 0, 0.6, 1) infinite;
  }

  @keyframes pulse {
    0%,
    100% {
      opacity: 1;
    }
    50% {
      opacity: 0.5;
    }
  }

  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  .text-lines {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 0.75rem;
  }

  .line {
    height: 10px;
  }

  .line.short {
    width: 30%;
    height: 12px;
  }

  .line.medium {
    width: 100%;
  }

  .line.long {
    width: 80%;
  }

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
    z-index: 10;
  }

  .discover-more {
    font-size: 2.5rem;
    font-weight: 600;
    color: var(--white);
  }
  .source {
    font-size: 1.2rem;
    font-weight: 400;
    color: var(--grey-light, #888);
  }
  .no-tweets {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    padding: 3rem 1rem;
    gap: 0.5rem;
    border-top: 1px solid var(--border-color, #333);
    margin-top: 1rem;
  }

  .error-message,
  .info-message {
    padding: 2rem;
    text-align: center;
    color: var(--danger-red, #f87171);
    font-weight: 500;
  }
  .info-message {
    color: var(--grey-light, #888);
  }
</style>
