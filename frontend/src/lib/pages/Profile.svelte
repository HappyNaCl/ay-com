<script lang="ts">
  import { ArrowLeft } from "lucide-svelte";
  import ProfileCard from "../components/ui/profile-card.svelte";
  import { authStore } from "../stores/authStore";
  import { Link } from "svelte-routing";
  import { getToastState } from "../context/toast-state.svelte";
  import axios from "axios";
  import api from "../utils/axios";
  import Skeleton from "../components/ui/skeleton.svelte";
  import TweetCard from "../components/tweet/tweet-card.svelte";
  import { isAuth } from "../utils/auth";

  isAuth();

  type Props = {
    id: string;
  };

  let { id }: Props = $props();

  const tabs = ["Posts", "Replies", "Likes", "Media"] as const;
  type Tab = (typeof tabs)[number];

  const toastState = getToastState();

  let selectedTab = $state<Tab>(tabs[0]);
  let isOwnProfile = $derived(authStore.getUserId() === id);
  let username = $state<string | undefined>("");
  $effect(() => {
    if (!isOwnProfile && selectedTab === "Likes") {
      selectedTab = tabs[0];
    }
  });

  async function fetchUserThreads() {
    try {
      const res = await api.get(`/thread/user/${id}`);
      if (res.status === 200) {
        return res.data.data;
      }
      return [];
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

  async function fetchLikedThreads() {
    try {
      const res = await api.get(`/thread/liked-by/${id}`);
      return res.data.data;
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

  async function fetchUserReplies() {
    try {
      const res = await api.get(`/thread/replied-by/${id}`);
      if (res.status === 200) {
        return res.data.data;
      }
      return [];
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

  async function fetchUserMedia(userId: string) {
    try {
      const res = await api.get(`/thread/user-media/${userId}`);
      if (res.status === 200) {
        return res.data.data;
      }
      return [];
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
    <span>Profile</span>
  </div>
  <ProfileCard {id} bind:username />

  <nav class="tab-navigation">
    {#each tabs as tab (tab)}
      {#if isOwnProfile || tab !== "Likes"}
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
      {/if}
    {/each}
  </nav>

  <div class="tab-content-area">
    {#if isOwnProfile || selectedTab !== "Likes"}
      {#if selectedTab === "Posts"}
        {#await fetchUserThreads()}
          {#each [1, 2, 3, 4]}
            <Skeleton />
          {/each}
        {:then threads}
          {#each threads as thread (thread.id)}
            <TweetCard
              tweet={thread}
              isProfile={true}
              onPinned={() => {
                toastState.add({
                  title: "Pinned",
                  message: "Thread pinned successfully",
                  type: "success",
                });
                thread.isPinned = true;
              }}
              onUnpinned={() => {
                toastState.add({
                  title: "Unpinned",
                  message: "Thread unpinned successfully",
                  type: "success",
                });
                thread.isPinned = false;
              }}
              onDeleted={() => {
                threads.remove(thread);
              }}
            />
          {/each}
        {:catch error}
          <p>{error.message}</p>
        {/await}
      {:else if selectedTab === "Replies"}
        {#await fetchUserReplies()}
          {#each [1, 2, 3, 4]}
            <Skeleton />
          {/each}
        {:then threads}
          {#each threads as thread (thread.id)}
            <TweetCard
              tweet={thread}
              isProfile={true}
              onPinned={() => {
                toastState.add({
                  title: "Pinned",
                  message: "Thread pinned successfully",
                  type: "success",
                });
                thread.isPinned = true;
              }}
              onUnpinned={() => {
                toastState.add({
                  title: "Unpinned",
                  message: "Thread unpinned successfully",
                  type: "success",
                });
                thread.isPinned = false;
              }}
              onDeleted={() => {
                toastState.add({
                  title: "Success",
                  message: "Thread deleted successfully",
                  type: "success",
                });
                threads.remove(thread);
              }}
            />
          {/each}
        {:catch error}
          <p>{error.message}</p>
        {/await}
      {:else if selectedTab === "Likes"}
        {#await fetchLikedThreads()}
          {#each [1, 2, 3, 4]}
            <Skeleton />
          {/each}
        {:then threads}
          {#each threads as thread (thread.id)}
            <TweetCard tweet={thread} />
          {/each}
        {:catch error}
          <p>{error.message}</p>
        {/await}
      {:else if selectedTab === "Media"}
        {#await fetchUserMedia(id)}
          {#each [1, 2, 3, 4]}
            <Skeleton />
          {/each}
        {:then media}
          {#if media.length > 0}
            <div class="image-grid-container">
              {#each media as image (image.id)}
                <Link to={`/${username}/status/${image.thread_id}`}>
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
                </Link>
              {/each}
            </div>
          {:else}
            <p>No images to display.</p>
          {/if}
        {:catch error}
          <p>{error.message}</p>
        {/await}
      {/if}
    {:else}
      <p>Content not available.</p>
    {/if}
  </div>
</main>

<style>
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

  .active-indicator {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 4px;
    width: auto;
    min-width: 56px;
    max-width: 90%;
    margin: 0 auto;
    background-color: var(--primary-blue);
    border-radius: 100%;
  }

  .tab-item:focus-visible {
    box-shadow: 0 0 0 2px var(--primary-blue-disabled);
    z-index: 1;
  }

  .tab-content-area {
    color: var(--light);
    background-color: var(--black);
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
    z-index: 100;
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
