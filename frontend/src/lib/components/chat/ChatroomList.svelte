<script lang="ts">
  import type { Chatroom } from "../../../interfaces/chatroom";
  import {
    Check,
    MessageCirclePlus,
    MessageSquare,
    PlusCircle,
    Search,
    Trash2,
    X,
  } from "lucide-svelte";
  import Modal from "../ui/modal.svelte";
  import axios from "axios";
  import api from "../../utils/axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import { onMount } from "svelte";
  import { Link, navigate } from "svelte-routing";
  import debounce from "../../utils/debounce";

  let searchTerm = $state("");
  const toast = getToastState();

  let chatrooms = $state<Chatroom[]>([]);
  let filteredChatrooms = $derived(chatrooms);

  let showAdd = $state(false);
  let inputs = $state([{ id: crypto.randomUUID(), value: "" }]);
  let errorMessage = $state("");
  let groupName = $state("");
  let hoveredRoomId = $state<string | null>(null);

  function addInput() {
    inputs = [...inputs, { id: crypto.randomUUID(), value: "" }];
    errorMessage = "";
  }

  function removeInput(idToRemove: string) {
    if (inputs.length > 1) {
      inputs = inputs.filter((input) => input.id !== idToRemove);
      errorMessage = "";
    }
  }

  function updateInputValue(id: string, newValue: string) {
    const inputIndex = inputs.findIndex((input) => input.id === id);
    if (inputIndex !== -1) {
      inputs[inputIndex].value = newValue;
    }
  }

  async function handleMessageSubmit() {
    const allEmpty = inputs.every((input) => input.value.trim() === "");

    if (inputs.length === 0) {
      errorMessage = "Error: No input fields present.";
      return;
    }

    if (allEmpty) {
      errorMessage = "Please fill in at least one input field.";
      return;
    }

    if (inputs.length > 1 && groupName.trim() === "") {
      errorMessage = "Please provide a group name.";
      return;
    }

    const values = inputs.map((input) => input.value);

    try {
      const res = await api.post("/chatroom", {
        participants: values,
        name: groupName,
      });
      if (res.status === 200) {
        await fetchChatrooms();
        showAdd = false;
        inputs = [{ id: crypto.randomUUID(), value: "" }];
        toast.add({
          title: "Success",
          message: "Chatroom created!",
          type: "success",
        });
        errorMessage = "";
      } else {
        errorMessage = `Error: ${res.data.message || "Failed to create chatroom"}`;
        toast.add({
          title: "Error",
          message: errorMessage,
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        errorMessage = `Error: ${error.response?.data.message || error.message}`;
        toast.add({
          title: "Error",
          message: errorMessage,
          type: "error",
        });
      } else {
        errorMessage = `Error: ${error}`;
      }
    }
  }

  async function fetchChatrooms() {
    try {
      const res = await api.get("/chatroom");
      if (res.status === 200) {
        if (res.data.data != null) {
          chatrooms = res.data.data;
        }
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data.message || error.message,
          type: "error",
        });
      }
    }
  }

  async function handleSearch(): Promise<void> {
    if (searchTerm.trim() === "") {
      filteredChatrooms = chatrooms;
    } else {
      try {
        const res = await api.get(`/message/search?query=${searchTerm}`);
        if (res.status === 200) {
          filteredChatrooms = res.data.data;
        } else {
          toast.add({
            title: "Error",
            message: "Failed to fetch search results.",
            type: "error",
          });
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toast.add({
            title: "Error",
            message: error.response?.data.message || error.message,
            type: "error",
          });
        } else {
          toast.add({
            title: "Error",
            message: "An unexpected error occurred.",
            type: "error",
          });
        }
      }
    }
  }

  const debouncedHandleSearch = debounce(handleSearch, 300);

  async function handleRemoveChatroom(id: string) {
    try {
      const res = await api.delete(`/history/${id}`);
      if (res.status === 200) {
        chatrooms = chatrooms.filter((room) => room.id !== id);
        toast.add({
          title: "Success",
          message: "Chatroom removed!",
          type: "success",
        });
        navigate("/message");
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data.message || error.message,
          type: "error",
        });
      }
    }
  }

  onMount(() => {
    fetchChatrooms();
  });
</script>

<div class="chatroom-list-container">
  <div class="list-header">
    <h3>Messages</h3>
    <button
      type="button"
      class="add-chatroom"
      onclick={() => {
        showAdd = !showAdd;
      }}
    >
      <MessageCirclePlus color="var(--white)" />
    </button>
  </div>
  <div class="search-bar">
    <Search size={18} color="var(--placeholder-color)" />
    <input
      type="text"
      bind:value={searchTerm}
      oninput={debouncedHandleSearch}
      placeholder="Search chatrooms..."
    />
  </div>
  <ul>
    {#each filteredChatrooms as room (room.id)}
      <Link
        to={`/message/${room.id}`}
        class="chatroom-link"
        aria-label={`Open chatroom ${room.name}`}
        onmouseover={() => (hoveredRoomId = room.id)}
        onmouseleave={() => (hoveredRoomId = null)}
      >
        <div class="icon-wrapper">
          {#if room.picture}
            <img class="room-picture" src={room.picture} alt="" />
          {:else}
            <MessageSquare size={20} strokeWidth={2} />
          {/if}
        </div>
        <span class="room-name">{room.name}</span>
        {#if room.unread && room.unread > 0}
          <span class="unread-badge">{room.unread}</span>
        {/if}
        {#if hoveredRoomId === room.id}
          <div class="hover-icon">
            <button
              type="button"
              class="close-chat-button"
              onclick={(e) => {
                e.preventDefault();
                e.stopPropagation();
                handleRemoveChatroom(room.id);
              }}><X size={14} /></button
            >
          </div>
        {/if}
      </Link>
    {/each}
    {#if filteredChatrooms.length === 0 && searchTerm}
      <li class="no-results">No chatrooms found.</li>
    {/if}
    {#if chatrooms.length === 0 && !searchTerm}
      <li class="no-results">No chatrooms available. Create one!</li>
    {/if}
  </ul>
</div>

<Modal bind:showModal={showAdd}>
  <div class="dynamic-form-container">
    <h2>New Message</h2>

    {#each inputs as input (input.id)}
      <div class="input-row">
        <input
          type="text"
          placeholder="Username (ex. JohnDoe)"
          value={input.value}
          oninput={(e) =>
            updateInputValue(input.id, (e.target as HTMLInputElement).value)}
        />
        <button
          type="button"
          class="remove-btn"
          onclick={() => removeInput(input.id)}
          disabled={inputs.length <= 1}
          title={inputs.length <= 1
            ? "Cannot remove the last input"
            : "Remove input"}
        >
          <Trash2 size={18} />
        </button>
      </div>
    {/each}

    {#if inputs.length > 1}
      <div class="input-row">
        <input type="text" placeholder="Group Name" bind:value={groupName} />
      </div>
    {/if}

    <div class="actions">
      <button type="button" class="add-btn" onclick={addInput}>
        <PlusCircle size={18} />
      </button>
      <button type="button" class="get-btn" onclick={handleMessageSubmit}>
        <Check size={18} />
      </button>
    </div>

    {#if errorMessage}
      <p class="error-message">{errorMessage}</p>
    {/if}
  </div>
</Modal>

<style>
  .chatroom-list-container {
    width: 280px;
    min-width: 240px;
    height: 100%;
    background-color: var(--black);
    border-right: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    color: var(--light);
    overflow-y: auto;
  }

  button {
    padding: 9px 15px;
    border: none;
    border-radius: 5px;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 0.95rem;
    font-weight: 500;
    transition:
      background-color 0.2s ease-in-out,
      color 0.2s ease-in-out;
    justify-content: center;
  }

  button :global(svg) {
    stroke-width: 2px;
  }

  .list-header {
    display: flex;
    flex-direction: row;
    justify-content: space-between;
    align-items: center;
    padding: 15px 20px;
    border-bottom: 1px solid var(--border-color);
  }
  .list-header h3 {
    margin: 0;
    font-size: 1.1em;
    font-weight: 600;
  }
  .add-chatroom {
    background: transparent;
    border: none;
    cursor: pointer;
    color: var(--placeholder-color);
    font-size: 1.2em;
    transition: color 0.2s;
    padding: 0.2rem;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .add-chatroom:hover {
    background-color: var(--dark);
  }

  .search-bar {
    display: flex;
    align-items: center;
    padding: 10px 15px;
    background-color: var(--dark);
    margin: 10px;
    border-radius: 20px;
  }
  .search-bar input {
    flex-grow: 1;
    background: transparent;
    border: none;
    color: var(--white);
    margin-left: 8px;
    font-size: 0.9em;
  }
  .search-bar input:focus {
    outline: none;
  }
  .search-bar input::placeholder {
    color: var(--placeholder-color);
  }

  ul {
    list-style: none;
    padding: 0;
    margin: 0;
    flex-grow: 1;
    overflow-y: auto;
  }

  .icon-wrapper {
    margin-right: 12px;
    display: flex;
    align-items: center;
    flex-shrink: 0;
  }
  .icon-wrapper :global(svg) {
    color: var(--placeholder-color);
  }

  .room-name {
    flex-grow: 1;
    font-size: 0.95em;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .unread-badge {
    background-color: var(--error-red);
    color: var(--white);
    font-size: 0.75em;
    padding: 2px 6px;
    border-radius: 10px;
    font-weight: bold;
    margin-left: 8px;
    flex-shrink: 0;
  }

  .no-results {
    padding: 12px 20px;
    color: var(--placeholder-color);
    font-style: italic;
    cursor: default;
  }
  .no-results:hover {
    background-color: transparent;
  }

  .room-picture {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
  }

  .dynamic-form-container {
    background-color: var(--black);
    color: var(--white);
    padding: 25px;
    border-radius: 8px;
    max-width: 400px;
    margin: auto;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.2);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
      Helvetica, Arial, sans-serif;
  }

  h2 {
    color: var(--primary-blue);
    margin-top: 0;
    margin-bottom: 20px;
    text-align: center;
    font-weight: 600;
  }

  .input-row {
    display: flex;
    align-items: center;
    margin-bottom: 12px;
  }

  .input-row input[type="text"] {
    flex-grow: 1;
    padding: 10px 12px;
    background-color: var(--dark);
    color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 5px;
    margin-right: 10px;
    font-size: 1rem;
    transition: border-color 0.2s ease-in-out;
  }

  .input-row input[type="text"]::placeholder {
    color: var(--placeholder-color);
  }

  .input-row input[type="text"]:focus {
    outline: none;
    border-color: var(--primary-blue);
    box-shadow: 0 0 0 2px var(--primary-blue-disabled);
  }

  .remove-btn {
    background-color: var(--error-red);
    color: var(--white);
    min-width: auto;
    padding: 9px;
  }
  .remove-btn:hover:not(:disabled) {
    background-color: #e63946;
  }
  .remove-btn :global(svg) {
    stroke: var(--white);
  }

  .actions {
    margin-top: 25px;
    display: flex;
    gap: 12px;
    flex-wrap: wrap;
    justify-content: flex-end;
  }

  .add-btn,
  .get-btn {
    background-color: var(--primary-blue);
    color: var(--white);
  }
  .add-btn:hover:not(:disabled),
  .get-btn:hover:not(:disabled) {
    background-color: var(--primary-blue-hover);
  }
  .add-btn :global(svg),
  .get-btn :global(svg) {
    stroke: var(--white);
  }

  button:disabled {
    background-color: var(--primary-blue-disabled);
    color: var(--placeholder-color);
    cursor: not-allowed;
  }
  button:disabled :global(svg) {
    stroke: var(--placeholder-color);
  }
  .remove-btn:disabled {
    background-color: var(--media-remove-bg);
  }
  .remove-btn:disabled :global(svg) {
    stroke: var(--placeholder-color);
  }

  .error-message {
    color: var(--error-red);
    margin-top: 15px;
    padding: 10px;
    background-color: rgba(255, 77, 79, 0.1);
    border: 1px solid var(--error-red);
    border-radius: 5px;
    font-size: 0.9rem;
    text-align: center;
  }

  .output-display {
    margin-top: 20px;
    padding: 12px;
    background-color: var(--media-background);
    border: 1px solid var(--border-color);
    border-radius: 5px;
    white-space: pre-wrap;
    word-break: break-all;
    font-size: 0.9rem;
    color: var(--light);
    max-height: 200px;
    overflow-y: auto;
  }

  .close-chat-button {
    background: transparent;
    color: var(--white);
    padding: 0.5rem;
    border-radius: 100%;
  }

  .close-chat-button:hover {
    background-color: red;
  }
</style>
