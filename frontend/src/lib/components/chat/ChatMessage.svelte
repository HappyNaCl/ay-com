<script lang="ts">
  import type { Message } from "../../../interfaces/message";
  import { User } from "lucide-svelte";
  import { authStore } from "../../stores/authStore";

  let { message } = $props<{ message: Message }>();

  const formattedTimestamp = $derived(
    new Date(message.createdAt * 1000).toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
    }),
  );
</script>

<div
  class="message-item"
  class:sent={message.username === authStore.getUsername()}
  class:received={message.username !== authStore.getUsername()}
>
  {#if message.username !== authStore.getUsername()}
    <div class="avatar">
      <User size={24} color="var(--placeholder-color)" />
    </div>
  {/if}
  <div class="message-content">
    {#if message.username !== authStore.getUsername()}
      <div class="sender-name">{message.username}</div>
    {/if}
    <div class="text-bubble">{message.content}</div>
    <div class="timestamp">{formattedTimestamp}</div>
  </div>
</div>

<style>
  .message-item {
    display: flex;
    margin-bottom: 12px;
    max-width: 75%;
    gap: 8px;
  }
  .message-item.sent {
    margin-left: auto;
    flex-direction: row-reverse;
  }
  .message-item.received {
    margin-right: auto;
  }

  .avatar {
    width: 30px;
    height: 30px;
    border-radius: 50%;
    background-color: var(--media-background);
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    margin-top: 15px;
  }
  .sent .avatar {
    display: none;
  }

  .message-content {
    display: flex;
    flex-direction: column;
  }
  .sent .message-content {
    align-items: flex-end;
  }
  .received .message-content {
    align-items: flex-start;
  }

  .sender-name {
    font-size: 0.8em;
    color: var(--white);
    margin-bottom: 2px;
    margin-left: 8px;
  }
  .sent .sender-name {
    display: none;
  }

  .text-bubble {
    padding: 8px 12px;
    border-radius: 18px;
    line-height: 1.4;
    font-size: 0.95em;
    word-wrap: break-word;
  }
  .sent .text-bubble {
    background-color: var(--primary-blue);
    color: whitesmoke;
    border-bottom-right-radius: 4px;
  }
  .received .text-bubble {
    background-color: var(--black);
    color: var(--light);
    border-bottom-left-radius: 4px;
  }

  .timestamp {
    font-size: 0.75em;
    color: var(--placeholder-color);
    margin-top: 4px;
  }
  .sent .timestamp {
    margin-right: 8px;
  }
  .received .timestamp {
    margin-left: 8px;
  }
</style>
