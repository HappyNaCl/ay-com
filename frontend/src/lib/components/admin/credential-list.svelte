<script lang="ts">
  import CredentialListItem from "./credential-list-item.svelte"; // Adjusted path
  import type { Credential } from "../../../interfaces/credential"; // Adjusted path
  import api from "../../utils/axios";
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import { onMount } from "svelte";

  const toast = getToastState();
  let credentials = $state<Credential[]>([]);
  let isLoading = $state(true);
  let errorMessage = $state<string | null>(null);

  async function fetchCredentials() {
    isLoading = true;
    errorMessage = null;
    try {
      const res = await api.get("/auth/credentials");
      if (res.status === 200) {
        credentials = res.data.data; // Assign the result to the reactive state variable
      }
    } catch (error) {
      errorMessage = "Failed to load credentials. Please try again.";
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error?.response?.data.error || "An unknown error occurred.",
          type: "error",
        });
      }
    } finally {
      isLoading = false;
    }
  }

  async function banUser(cred: Credential) {
    cred.is_banned = true;
  }

  async function unbanUser(cred: Credential) {
    cred.is_banned = false;
  }

  onMount(() => {
    fetchCredentials();
  });
</script>

<div class="credential-list">
  {#if isLoading}
    <div class="status-message">Loading credentials...</div>
  {:else if errorMessage}
    <div class="status-message error">{errorMessage}</div>
  {:else if credentials.length === 0}
    <div class="status-message">No user credentials found.</div>
  {:else}
    <div class="list-wrapper">
      {#each credentials as cred (cred.email)}
        <CredentialListItem
          credential={cred}
          onBan={() => banUser(cred)}
          onUnban={() => unbanUser(cred)}
        />
      {/each}
    </div>
  {/if}
</div>

<style>
  .credential-list {
    width: 100%;
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }
  .status-message {
    color: #71767b;
    text-align: center;
    padding: 3rem;
    border: 2px dashed #2f3336;
    border-radius: 8px;
  }
  .status-message.error {
    color: #ff4d4f;
    border-color: #ff4d4f;
  }
  .list-wrapper {
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 1rem;
  }
</style>
