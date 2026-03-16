<script lang="ts">
  import { ArrowLeft } from "lucide-svelte";
  import { Link } from "svelte-routing";
  import { isAuth } from "../utils/auth";
  import axios from "axios";
  import { getToastState } from "../context/toast-state.svelte";
  import api from "../utils/axios";
  import Skeleton from "../components/ui/skeleton.svelte";
  import LikeNotification from "../layout/like-notification.svelte";
  import FollowNotification from "../layout/follow-notification.svelte";
  import RepostNotification from "../layout/repost-notification.svelte";
  import MentionNotification from "../layout/mention-notification.svelte";

  isAuth();

  type Props = {
    id: string;
  };

  let { id }: Props = $props();

  async function fetchUserNotifications() {
    try {
      const res = await api.get(`/notification/${id}`);
      if (res.status === 200) {
        return res.data.data;
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message: error.message,
          type: "error",
        });
      }
    }
  }

  const tabs = ["All", "Mentions"] as const;
  type Tab = (typeof tabs)[number];

  const toastState = getToastState();

  let selectedTab = $state<Tab>(tabs[0]);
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
    <span>Notification</span>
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
    {#if selectedTab === "All"}
      {#await fetchUserNotifications()}
        {#each [1, 2, 3, 4]}
          <Skeleton />
        {/each}
      {:then notifs}
        {#each notifs as notif (notif.notificationId)}
          {#if notif.notificationType === "Like"}
            <LikeNotification
              notificationId={notif.notificationId}
              authorUsername={notif.authorUsername}
              authorName={notif.authorName}
              authorAvatar={notif.authorAvatar}
              authorId={notif.authorId}
              notificationType={notif.notificationType}
              threadId={notif.threadId}
            />
          {:else if notif.notificationType === "Follow"}
            <!-- else if content here -->
            <FollowNotification
              notificationId={notif.notificationId}
              authorUsername={notif.authorUsername}
              authorName={notif.authorName}
              authorAvatar={notif.authorAvatar}
              authorId={notif.authorId}
              notificationType={notif.notificationType}
              threadId={notif.threadId}
            />
          {:else if notif.notificationType === "Mention"}
            <MentionNotification
              notificationId={notif.notificationId}
              authorUsername={notif.authorUsername}
              authorName={notif.authorName}
              authorAvatar={notif.authorAvatar}
              authorId={notif.authorId}
              notificationType={notif.notificationType}
              threadId={notif.threadId}
            />
          {:else if notif.notificationType === "Repost"}
            <RepostNotification
              notificationId={notif.notificationId}
              authorUsername={notif.authorUsername}
              authorName={notif.authorName}
              authorAvatar={notif.authorAvatar}
              authorId={notif.authorId}
              notificationType={notif.notificationType}
              threadId={notif.threadId}
            />
          {:else}
            <!-- else content here -->
            <span>fuck</span>
          {/if}
        {/each}
      {:catch error}
        <p>{error.message}</p>
      {/await}
    {:else if selectedTab === "Mentions"}
      <!-- {#await fetchUserReplies()}
        {#each [1, 2, 3, 4]}
          <Skeleton />
        {/each}
      {:then threads}
        {#each threads as thread (thread.id)}
          <TweetCard tweet={thread} />
        {/each}
      {:catch error}
        <p>{error.message}</p>
      {/await} -->
      <span>hee</span>
    {:else}
      <p>Content not available.</p>
    {/if}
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
    z-index: 10;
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
    background-color: var(
      --black-hover
    ); /* Adjusted hover for black background */
    color: var(--light);
  }

  .tab-item.active {
    color: var(--light);
    font-weight: bold;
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
  }
</style>
