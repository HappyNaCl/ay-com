<script lang="ts">
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";
  import type { PremiumRequest } from "../../../interfaces/premium-request";
  import { onMount } from "svelte";
  import PremiumRequestListItem from "./premium-request-list-item.svelte";

  const toast = getToastState();
  let requests = $state<PremiumRequest[]>([]);
  let isLoading = $state(true);
  let errorMessage = $state<string | null>(null);

  async function fetchRequests() {
    isLoading = true;
    try {
      const res = await api.get("/premium");
      if (res.status === 200 && res.data.data) {
        requests = res.data.data as PremiumRequest[];
      } else {
        errorMessage = "Failed to fetch premium requests.";
        toast.add({
          title: "Error",
          message: "Failed to fetch premium requests.",
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message:
            error.response?.data?.message || "An unknown error occurred.",
          type: "error",
        });
      } else {
        toast.add({
          title: "Error",
          message: "An unknown error occurred.",
          type: "error",
        });
      }
    } finally {
      isLoading = false;
    }
  }

  onMount(() => {
    fetchRequests();
  });
</script>

<div class="credential-list">
  {#if isLoading}
    <div class="status-message">Loading reports...</div>
  {:else if errorMessage}
    <div class="status-message error">{errorMessage}</div>
  {:else if requests.length === 0}
    <div class="status-message">No reports yet.</div>
  {:else}
    <div class="list-wrapper">
      {#each requests as request (request.id)}
        <PremiumRequestListItem
          {request}
          onApprove={() => (request.status = "approved")}
          onReject={() => (request.status = "rejected")}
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
    display: grid;
    grid-template-columns: repeat(2, 1fr); /* Two equal columns */
    gap: 1rem; /* Optional spacing between columns */
  }

  @media (max-width: 768px) {
    .list-wrapper {
      grid-template-columns: 1fr;
    }
  }
</style>
