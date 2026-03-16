<script lang="ts">
  import type { Chatroom } from "../../../interfaces/chatroom";
  import ChatMessage from "./ChatMessage.svelte";
  import { MessageCircle, Send } from "lucide-svelte";
  import api from "../../utils/axios";
  import axios from "axios";
  import type { Message } from "../../../interfaces/message";
  import { authStore } from "../../stores/authStore";

  let newMessageText = $state("");
  let messagesContainer: HTMLDivElement | undefined = $state();

  type Props = {
    id: string;
  };
  let { id }: Props = $props();

  let chatroom = $state<Chatroom | undefined>(undefined);
  let isLoading = $state(true);
  let errorMessage = $state<string | null>(null);

  const ws = new WebSocket(
    `${import.meta.env.VITE_WS_URL}/chatroom?username=${authStore.getUsername()}`,
  );

  ws.onmessage = (event: MessageEvent) => {
    const data = JSON.parse(event.data);
    if (data.type === "chat") {
      const message: Message = data;
      if (chatroom && chatroom.id === message.roomId) {
        chatroom.chats = [...chatroom.chats, message];
        if (messagesContainer) {
          messagesContainer.scrollTop = messagesContainer.scrollHeight;
        }
      }
    }
  };

  $effect(() => {
    const currentId = id;
    if (currentId) {
      isLoading = true;
      errorMessage = null;
      chatroom = undefined;

      const fetchChatroomDetails = async () => {
        try {
          if (currentId !== id) return;

          const res = await api.get(`/chatroom/${currentId}`);
          if (res.status === 200) {
            if (currentId === id) {
              chatroom = res.data.data.chatroom;
              isLoading = false;
              if (chatroom && chatroom?.chats === undefined) {
                chatroom.chats = [];
              }
            }
          } else {
            throw new Error(`Server responded with status ${res.status}`);
          }
        } catch (e) {
          if (currentId === id) {
            if (axios.isAxiosError(e)) {
              errorMessage =
                e.response?.data?.message ||
                e.message ||
                "Failed to load chatroom.";
            }
          }
        } finally {
          if (currentId === id) {
            isLoading = false;
          }
        }
      };

      fetchChatroomDetails();
    } else {
      chatroom = undefined;
      isLoading = false;
      errorMessage = null;
    }
  });

  async function handleSubmit() {
    if (!chatroom || !newMessageText.trim()) return;
    const message = JSON.stringify({
      type: "chat",
      roomId: chatroom.id,
      username: authStore.getUsername(),
      content: newMessageText,
      createdAt: new Date().getTime(),
    });

    ws.send(message);

    newMessageText = "";
  }

  $effect(() => {
    if (messagesContainer && chatroom?.chats.length) {
      requestAnimationFrame(() => {
        messagesContainer!.scrollTop = messagesContainer!.scrollHeight;
      });
    }
  });
</script>

{#if isLoading === true}
  <div class="chatroom-view-status">
    <p>Loading chatroom...</p>
  </div>
{:else if errorMessage}
  <div class="chatroom-view-status error">
    <p>{errorMessage}</p>
    <p>Please try selecting another chatroom or refresh the page.</p>
  </div>
{:else if chatroom}
  <div class="chatroom-view">
    <header class="chatroom-header">
      {#if chatroom.picture}
        <img
          src={chatroom.picture}
          alt="{chatroom.name} picture"
          class="chatroom-avatar"
        />
      {:else}
        <MessageCircle size={24} strokeWidth={2} />
      {/if}
      <h2>{chatroom.name}</h2>
    </header>

    <div class="messages-area" bind:this={messagesContainer}>
      {#if chatroom.chats.length === 0}
        <p class="no-messages">No messages yet. Start the conversation!</p>
      {:else}
        {#each chatroom.chats as message (message.id)}
          <ChatMessage {message} />
        {/each}
      {/if}
    </div>

    <form
      class="message-input-area"
      onsubmit={(e) => {
        e.preventDefault();
        handleSubmit();
      }}
    >
      <input
        type="text"
        bind:value={newMessageText}
        placeholder="Type a message..."
        aria-label="Message input"
        disabled={!chatroom}
      />
      <button
        type="submit"
        aria-label="Send message"
        disabled={!newMessageText.trim() || !chatroom}
      >
        <Send size={20} />
      </button>
    </form>
  </div>
{:else}
  <div class="no-chatroom-selected">
    <p>
      Select a chatroom to start messaging or the selected chatroom could not be
      found.
    </p>
  </div>
{/if}

<style>
  .chatroom-view {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    background-color: var(--dark);
    height: 100%;
    overflow: hidden;
  }

  .chatroom-header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 15px 20px;
    background-color: var(--dark);
    border-bottom: 1px solid var(--border-color);
    color: var(--light);
    flex-shrink: 0;
  }
  .chatroom-header h2 {
    margin: 0;
    font-size: 1.2em;
    font-weight: 600;
  }
  .chatroom-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    object-fit: cover;
  }

  .messages-area {
    flex-grow: 1;
    padding: 20px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .no-messages {
    text-align: center;
    color: var(--placeholder-color);
    margin-top: auto;
    margin-bottom: auto;
    font-style: italic;
  }

  .message-input-area {
    display: flex;
    padding: 10px 15px;
    border-top: 1px solid var(--border-color);
    background-color: var(--dark);
    flex-shrink: 0;
  }
  .message-input-area input {
    flex-grow: 1;
    padding: 10px 15px;
    border: 1px solid var(--border-color);
    background-color: var(--black);
    color: var(--light);
    border-radius: 20px;
    margin-right: 10px;
    font-size: 0.95em;
  }
  .message-input-area input::placeholder {
    color: var(--placeholder-color);
  }
  .message-input-area input:focus {
    outline: none;
    border-color: var(--primary-blue);
  }

  .message-input-area button {
    background-color: var(--primary-blue);
    color: var(--white);
    border: none;
    padding: 0;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s;
    flex-shrink: 0;
  }
  .message-input-area button:hover:not(:disabled) {
    background-color: var(--primary-blue-hover);
  }
  .message-input-area button:disabled {
    background-color: var(--primary-blue-disabled);
    cursor: not-allowed;
    opacity: 0.7;
  }
  .message-input-area button :global(svg) {
    stroke-width: 2px;
  }

  .no-chatroom-selected,
  .chatroom-view-status {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    color: var(--placeholder-color);
    font-size: 1.1em;
    height: 100%;
    padding: 20px;
    background-color: var(--dark);
  }
  .chatroom-view-status.error p:first-child {
    color: var(--error-red);
    font-weight: bold;
  }
  .chatroom-view-status.error p {
    margin-bottom: 0.5em;
  }
</style>
