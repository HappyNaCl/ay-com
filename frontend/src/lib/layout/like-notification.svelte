<script lang="ts">
  import { Heart } from "lucide-svelte";
  import type { Notification } from "../../interfaces/notification";
  import { Link } from "svelte-routing";

  let {
    authorName,
    authorAvatar,
    authorUsername,
    threadId,
    authorId,
  }: Notification = $props();
</script>

<div class="notification-item">
  <div class="icon-area like">
    <Heart size={24} color="var(--error-red)" fill="var(--error-red)" />
  </div>
  <div class="content-area">
    <Link
      to={`/${authorUsername}/status/${threadId}`}
      class="avatar-link"
      aria-label="{authorName}'s profile"
    >
      <img src={authorAvatar} alt="{authorName}'s avatar" class="avatar" />
    </Link>
    <p class="text">
      <Link to={`/profile/${authorId}`} class="author-link">
        <strong>{authorName}</strong>
      </Link>
      liked your post.
    </p>
  </div>
</div>

<style>
  .notification-item {
    display: flex;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    transition: background-color 0.2s ease-in-out;
    cursor: pointer;
  }
  .notification-item:hover {
    background-color: var(--black-hover);
  }
  .icon-area {
    flex-shrink: 0;
    width: 40px;
    margin-right: 12px;
    display: flex;
    justify-content: flex-end;
    align-items: flex-start;
    padding-top: 2px;
  }
  .content-area {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
  }

  .avatar {
    width: 4em;
    height: 4em;
    border-radius: 50%;
    object-fit: cover;
    background-color: var(--placeholder-color);
    vertical-align: middle;
  }
  .text {
    margin: 0;
    line-height: 1.4;
    color: var(--white);
  }
  .text strong {
    font-weight: bold;
  }
</style>
