<script lang="ts">
  import {
    MessageCircle,
    Repeat,
    Heart,
    PlayCircle,
    Bookmark,
    Check,
    EllipsisVertical,
    Trash2,
    Pin,
    Share,
  } from "lucide-svelte";
  import type { ComponentProps } from "svelte";
  import type { ThreadData } from "../../../interfaces/thread";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";
  import axios from "axios";
  import { Link } from "svelte-routing";
  import { authStore } from "../../stores/authStore";

  type Props = {
    tweet: ThreadData;
    replyingToThread?: ThreadData | null;
    isProfile?: boolean;
    onPinned?: () => void;
    onDeleted?: () => void;
    onUnpinned?: () => void;
  };

  let {
    tweet,
    replyingToThread = $bindable(),
    isProfile = false,
    onPinned = $bindable(),
    onDeleted = $bindable(),
    onUnpinned = $bindable(),
  }: Props = $props();

  let isMyTweet = $derived(authStore.getUserId() === tweet.author.id);

  let isLiked = $state(tweet.isInitiallyLiked);
  let likeCount = $state(tweet.likeCount);

  let isBookmarked = $state(tweet.isInitiallyBookmarked);

  const replyCount = $state(0);

  let isReposted = $state(tweet.isInitiallyReposted);
  let repostCount = $state(tweet.repostCount);

  let mediaItems = $derived(tweet.media?.slice(0, 4) ?? []);

  const toastState = getToastState();

  let lastLikeRequestTime = $state(0);
  let lastBookmarkRequestTime = $state(0);

  async function toggleLike(e: MouseEvent) {
    e.stopPropagation();
    const now = Date.now();
    if (now - lastLikeRequestTime < 1000) return;

    lastLikeRequestTime = now;

    if (isLiked) {
      try {
        const res = await api.delete(`/thread/${tweet.id}/like`);
        if (res.status === 200) {
          isLiked = false;
          likeCount = res.data.data;
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message: error.response?.data.message,
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred.",
          });
        }
      }
    } else {
      try {
        const res = await api.post(`/thread/${tweet.id}/like`);
        if (res.status === 200) {
          isLiked = true;
          likeCount = res.data.data;
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message: error.response?.data.message,
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred.",
          });
        }
      }
    }
  }

  async function toggleBookmark(e: MouseEvent) {
    e.stopPropagation();
    const now = Date.now();
    if (now - lastBookmarkRequestTime < 1000) return;

    lastBookmarkRequestTime = now;

    if (isBookmarked) {
      try {
        const res = await api.delete(`/thread/${tweet.id}/bookmark`);
        if (res.status === 200) {
          isBookmarked = false;
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message: error.response?.data.message,
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred.",
          });
        }
      }
    } else {
      try {
        const res = await api.post(`/thread/${tweet.id}/bookmark`);
        if (res.status === 200) {
          isBookmarked = true;
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message: error.response?.data.message,
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred.",
          });
        }
      }
    }
  }

  async function toggleRepost(e: MouseEvent) {
    e.stopPropagation();
    if (isReposted) {
      try {
        const res = await api.delete(`/thread/${tweet.id}/repost`);
        if (res.status === 200) {
          isReposted = false;
          repostCount = res.data.data;
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message: error.response?.data.message,
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred.",
          });
        }
      }
    } else {
      try {
        const res = await api.post(`/thread/${tweet.id}/repost`);
        if (res.status === 200) {
          isReposted = true;
          repostCount = res.data.data;
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message: error.response?.data.message,
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred.",
          });
        }
      }
    }
  }

  function reply(event: MouseEvent) {
    event.stopPropagation();
    replyingToThread = tweet;
  }

  const iconProps: ComponentProps<Heart> = {
    size: 18,
    strokeWidth: 2,
  };

  let mediaGridClass = $derived(
    mediaItems.length === 0
      ? ""
      : `media-grid media-count-${mediaItems.length}`,
  );

  function getTimeFromNow(unixTime: number): string {
    const inputTime = unixTime < 1e12 ? unixTime * 1000 : unixTime;
    const now = Date.now();
    const diff = now - inputTime;

    if (diff <= 0) return "now";

    const seconds = Math.floor(diff / 1000);
    const minutes = Math.floor(seconds / 60);
    const hours = Math.floor(minutes / 60);
    const days = Math.floor(hours / 24);

    if (days >= 365) {
      return new Date(inputTime).toLocaleDateString("en-US", {
        month: "short",
        day: "numeric",
        year: "numeric",
      });
    }

    if (days >= 7) {
      return new Date(inputTime).toLocaleDateString("en-US", {
        month: "short",
        day: "numeric",
      });
    }

    if (days > 0) return `${days}d`;
    if (hours > 0) return `${hours}h`;
    if (minutes > 0) return `${minutes}m`;
    return `${seconds}s`;
  }

  const segments = tweet.content.split(/(\s+)/).map((segment) => {
    return {
      isMention: /^@\w+/.test(segment),
      isHashtag: /^#\w+/.test(segment),
      text: segment,
    };
  });

  async function handlePinButtonClick() {
    if (tweet.isPinned) {
      try {
        const res = await api.delete(`/thread/${tweet.id}/pin`);
        if (res.status === 200) {
          onUnpinned?.();
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message: error.response?.data.message,
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred.",
          });
        }
      }
    } else {
      try {
        const res = await api.post(`/thread/${tweet.id}/pin`);
        if (res.status === 200) {
          onPinned?.();
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message: error.response?.data.message,
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred.",
          });
        }
      }
    }
  }

  async function handleDeleteButtonClick() {
    try {
      const res = await api.delete(`/thread/${tweet.id}`);
      if (res.status === 200) {
        onDeleted?.();
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          type: "error",
          message: error.response?.data.message,
        });
      } else {
        toastState.add({
          title: "Error",
          type: "error",
          message: "An unexpected error occurred while deleting the tweet.",
        });
      }
    }
  }
</script>

<div class="tweet-container">
  <div class="tweet-meta">
    {#if tweet.isPinned && isProfile}
      <Pin size={16} /> Pinned
    {/if}
  </div>
  <div class="tweet-card">
    <div class="avatar-column">
      <img
        src={tweet.author.avatar_url}
        alt={`${tweet.author.name}'s avatar`}
        class="avatar"
        loading="lazy"
      />
    </div>

    <div class="content-column">
      <div class="tweet-header">
        <Link to={`/profile/${tweet.author.id}`}
          ><span class="author-name">{tweet.author.name}</span></Link
        >
        <Link to={`/profile/${tweet.author.id}`}
          ><span class="author-handle">@{tweet.author.username}</span></Link
        >
        {#if tweet.author.is_verified}
          <span class="verified-badge">
            <Check size="12" color="white" />
          </span>
        {/if}
        <span class="dot" aria-hidden="true">·</span>
        <span class="timestamp">{getTimeFromNow(tweet.createdAt)}</span>
        <button
          type="button"
          class="popover-button"
          popovertarget={`tweet-options-${tweet.id}`}
          id="tweet-options-button"
        >
          <EllipsisVertical size={16} />
        </button>
        <div
          class="tweet-options"
          id={`tweet-options-${tweet.id}`}
          popover="auto"
          {...{ anchor: "tweet-options-button" }}
        >
          {#if isMyTweet}
            <button
              class="delete-button"
              type="button"
              onclick={handleDeleteButtonClick}
              ><Trash2 /> Delete thread
            </button>
            <button
              class="pin-button"
              type="button"
              onclick={handlePinButtonClick}
            >
              <Pin />
              {#if tweet.isPinned}
                Unpin thread
              {:else}
                Pin thread
              {/if}
            </button>
          {/if}
          <button class="pin-button" type="button"
            ><Share /> Share thread</button
          >
        </div>
      </div>
      <Link
        to={`${tweet.author.username}/status/${tweet.id}`}
        class="tweet-link"
      >
        {#if tweet.content}
          <div class="tweet-content">
            <p>
              {#each segments as segment, i (i)}
                {#if segment.isHashtag}
                  <span class="rich-text">{segment.text}</span>
                {:else if segment.isMention}
                  <span class="rich-text">{segment.text}</span>
                {:else}
                  {segment.text}
                {/if}
              {/each}
            </p>
          </div>
        {/if}

        {#if mediaItems.length > 0}
          <div
            class={mediaGridClass}
            role="group"
            aria-label="Tweet media attachments"
          >
            {#each tweet.media as media, i (media)}
              <div class={`media-item media-item-${i}`}>
                {#if media.media_type === "image"}
                  <img src={media.url} alt={media.id} loading="lazy" />
                {:else if media.media_type === "video"}
                  <div class="video-container">
                    <img
                      src={media.url}
                      alt={media.id}
                      loading="lazy"
                      class="video-thumbnail"
                    />
                    <div class="video-overlay">
                      <PlayCircle size={48} color="rgba(255, 255, 255, 0.8)" />
                    </div>
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </Link>
      <div class="tweet-actions">
        <button
          type="button"
          class="action-button reply"
          aria-label="Reply"
          onclick={reply}
        >
          <span class="icon-wrapper"><MessageCircle {...iconProps} /></span>
          {#if replyCount > 0}<span class="count">{replyCount}</span>{/if}
        </button>
        <button
          type="button"
          class="action-button retweet"
          aria-label="Retweet"
          class:retweeted={isReposted}
          onclick={toggleRepost}
        >
          <span class="icon-wrapper"
            ><Repeat
              {...iconProps}
              fill={isReposted ? "currentColor" : "none"}
            /></span
          >
          {#if repostCount > 0}<span class="count">{repostCount}</span>{/if}
        </button>
        <button
          type="button"
          class="action-button like"
          class:liked={isLiked}
          aria-pressed={isLiked}
          aria-label={isLiked ? "Unlike" : "Like"}
          onclick={toggleLike}
        >
          <span class="icon-wrapper"
            ><Heart
              {...iconProps}
              fill={isLiked ? "currentColor" : "none"}
            /></span
          >
          {#if likeCount > 0}<span class="count">{likeCount}</span>{/if}
        </button>
        <button
          type="button"
          class="action-button bookmark"
          class:bookmarked={isBookmarked}
          aria-label="Bookmark"
          onclick={toggleBookmark}
        >
          <span class="icon-wrapper"
            ><Bookmark
              {...iconProps}
              fill={isBookmarked ? "currentColor" : "none"}
            /></span
          >
        </button>
      </div>
    </div>
  </div>
</div>

<style>
  :root {
    --avatar-size: 48px;
    --avatar-margin: 12px;
    --card-padding-v: 4px;
    --card-padding-h: 16px;
    --font-size-main: 15px;
    --font-size-meta: 15px;
    --font-size-actions: 13px;
    --icon-size: 18px;
    --border-color: #2f3336;
    --text-primary: #e7e9ea;
    --text-secondary: #71767b;
    --background-color: #000;
    --hover-blue: rgba(29, 155, 240, 0.1);
    --hover-green: rgba(0, 186, 124, 0.1);
    --hover-pink: rgba(249, 24, 128, 0.1);
    --color-blue: #1d9bf0;
    --color-green: #00ba7c;
    --color-pink: #f91880;

    --media-border-radius: 16px;
    --media-gap: 2px;
  }

  .tweet-container {
    display: flex;
    flex-direction: column;
    padding: 12px 16px 12px 16px;
    gap: 8px;
    width: 100%;
    max-width: 1000px;
    margin: 0 auto;
    height: fit-content;
    box-sizing: border-box;
    border-bottom: 1px solid var(--border-color);
  }

  .tweet-meta {
    font-size: 14px;
    color: var(--text-secondary);
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .tweet-card {
    display: flex;
    width: 100%;
    font-family:
      system-ui,
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      Ubuntu,
      "Helvetica Neue",
      sans-serif;
    color: var(--white);
    box-sizing: border-box;
    height: fit-content;
  }

  .tweet-container:hover {
    background-color: var(--white-hover);
  }

  .avatar-column {
    flex-shrink: 0;
    margin-right: var(--avatar-margin);
    height: var(--avatar-size);
  }
  .avatar,
  .avatar-placeholder {
    width: var(--avatar-size);
    height: var(--avatar-size);
    border-radius: 50%;
    object-fit: cover;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: #1a1a1a;
    overflow: hidden;
  }
  .content-column {
    flex-grow: 1;
    overflow: hidden;
  }

  .tweet-options:popover-open {
    inset: anchor(self-start);
    margin-top: 8px;
    background: var(--black);
    padding: 8px 0;
    border-radius: 16px;
    border: none;
    box-shadow:
      0 0 8px 2px rgba(29, 155, 240, 0.6),
      0 8px 24px rgba(0, 0, 0, 0.12),
      0 0 0 1px rgba(0, 0, 0, 0.05);
    min-width: 180px;
    color: var(--white);
    animation: fadeIn 0.15s ease forwards;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .delete-button {
    background: transparent;
    border: none;
    cursor: pointer;
    padding: 6px 20px;
    border-radius: 6px;
    transition: background-color 0.2s ease;
    display: inline-flex;
    align-items: center;
    justify-content: space-between;
    color: #e0245e;
  }

  .delete-button:hover {
    background-color: rgba(224, 36, 94, 0.1);
  }

  .pin-button {
    background: transparent;
    border: none;
    cursor: pointer;
    padding: 6px 20px;
    border-radius: 6px;
    transition: background-color 0.2s ease;
    display: inline-flex;
    align-items: center;
    justify-content: space-between;
    color: #1da1f2;
  }
  .pin-button:hover {
    background-color: rgba(29, 161, 242, 0.1);
  }

  .tweet-header {
    display: flex;
    align-items: baseline;
    gap: 4px;
    font-size: var(--font-size-meta);
    line-height: 1.3;
    margin-bottom: 2px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .author-name {
    font-weight: 700;
    color: var(--light);
    cursor: pointer;
    transition: text-decoration 0.2s;
    flex-shrink: 0;
    text-overflow: ellipsis;
    overflow: hidden;
    white-space: nowrap;
    max-width: 40%;
    text-decoration: none;
  }
  .author-name:hover {
    text-decoration: underline;
  }
  .author-handle {
    color: var(--text-secondary);
    font-weight: 400;
    overflow: hidden;
    text-overflow: ellipsis;
    flex-shrink: 1;
    cursor: pointer;
    transition: text-decoration 0.2s;
  }
  .author-handle:hover {
    text-decoration: underline;
  }
  .timestamp,
  .dot {
    color: var(--text-secondary);
    font-weight: 400;
    flex-shrink: 0;
  }
  .popover-button {
    margin-left: auto;
    background-color: transparent;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .tweet-content {
    font-size: var(--font-size-main);
    line-height: 1.4;
    color: var(--white);
    word-wrap: break-word;
    white-space: pre-wrap;
    margin-bottom: 12px;
    text-align: justify;
  }
  .tweet-content p {
    margin: 0;
  }

  .media-grid {
    display: grid;
    gap: var(--media-gap);
    border-radius: var(--media-border-radius);
    overflow: hidden;
    margin-top: 8px;
    margin-bottom: 12px;
    border: 1px solid var(--border-color);
    aspect-ratio: 16 / 9;
    background-color: var(--black);
  }

  .media-item {
    position: relative;
    overflow: hidden;
    cursor: pointer;
    background-color: #111;
  }

  .media-item img,
  .media-item .video-container {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center;
    transition: transform 0.3s ease;
  }
  .media-item:hover img,
  .media-item:hover .video-container img {
    transform: scale(1.03);
  }

  .video-container {
    position: relative;
  }

  .video-overlay {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: rgba(0, 0, 0, 0.3);
    pointer-events: none;
  }

  .media-count-1 {
    grid-template-columns: 1fr;
    grid-template-rows: 1fr;
    aspect-ratio: auto;
  }

  .media-count-1 .media-item {
    aspect-ratio: 16 / 9;
  }
  .media-count-1 .media-item img,
  .media-count-1 .media-item .video-container {
    height: auto;
    position: relative;
  }

  .media-count-2 {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: 1fr;
    aspect-ratio: 16 / 9;
  }

  .media-count-3 {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: 1fr 1fr;
    height: auto;
    max-height: 20rem;
    aspect-ratio: auto;
    grid-template-areas:
      "a b"
      "a c";
  }
  .media-count-3 .media-item-0 {
    grid-row: 1 / 3;
    grid-column: 1 / 2;
    grid-area: a;
  }
  .media-count-3 .media-item-1 {
    grid-row: 1 / 2;
    grid-column: 2 / 3;
    grid-area: b;
  }
  .media-count-3 .media-item-2 {
    grid-row: 2 / 3;
    grid-column: 2 / 3;
    grid-area: c;
  }
  .media-count-4 {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: 1fr 1fr;
    aspect-ratio: 1 / 1;
  }

  .tweet-actions {
    display: flex;
    justify-content: space-between;
    max-width: 425px;
    margin-top: 12px;
    color: var(--text-secondary);
  }
  .action-button {
    display: flex;
    align-items: center;
    gap: 5px;
    background: none;
    border: none;
    padding: 5px;
    margin: -5px;
    cursor: pointer;
    color: inherit;
    transition: color 0.2s;
    font-size: var(--font-size-actions);
    border-radius: 999px;
    outline: none;
  }
  .action-button:focus-visible {
    box-shadow:
      0 0 0 2px var(--background-color),
      0 0 0 4px var(--color-blue);
  }
  .action-button .icon-wrapper {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: calc(var(--icon-size) + 4px);
    height: calc(var(--icon-size) + 4px);
  }
  .action-button.reply:hover {
    color: var(--color-blue);
    background-color: var(--hover-blue);
  }
  .action-button.retweet:hover {
    color: var(--color-green);
    background-color: var(--hover-green);
  }
  .action-button.like:hover {
    color: var(--color-pink);
    background-color: var(--hover-pink);
  }
  .action-button.bookmark:hover {
    color: var(--color-blue);
    background-color: var(--hover-blue);
  }
  .action-button.like.liked {
    color: var(--color-pink);
    font-weight: 600;
  }
  .action-button.bookmark.bookmarked {
    color: var(--color-blue);
    font-weight: 600;
  }
  .action-button.retweet.retweeted {
    color: var(--color-green);
    font-weight: 600;
  }

  @media (max-width: 480px) {
    :root {
      --avatar-size: 40px;
      --avatar-margin: 8px;
      --card-padding-v: 10px;
      --card-padding-h: 12px;
      --font-size-main: 14px;
      --font-size-meta: 14px;
      --font-size-actions: 12px;
      --icon-size: 16px;

      --media-border-radius: 12px;
    }

    .tweet-header {
      gap: 3px;
    }
    .tweet-actions {
      max-width: 100%;
    }
    .action-button {
      gap: 3px;
    }
  }

  .rich-text {
    color: #1da1f2;
    font-weight: bold;
  }
</style>
