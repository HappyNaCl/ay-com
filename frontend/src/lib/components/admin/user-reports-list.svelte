<script lang="ts">
  import { onMount } from "svelte";
  import type { UserReport } from "../../../interfaces/user-report";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";
  import UserReportsListItem from "./user-reports-list-item.svelte";

  const toast = getToastState();
  let userReports = $state<UserReport[]>([]);
  let isLoading = $state(true);
  let errorMessage = $state<string | null>(null);

  async function fetchReports() {
    isLoading = true;
    errorMessage = null;
    try {
      const res = await api.get("/report");
      if (res.status === 200) {
        userReports = res.data.data;
      }
    } catch (error) {
      errorMessage = "Failed to load reports. Please try again.";
      toast.add({
        title: "Error",
        message:
          error instanceof Error ? error.message : "An unknown error occurred.",
        type: "error",
      });
    } finally {
      isLoading = false;
    }
  }

  onMount(() => {
    fetchReports();
  });
</script>

<div class="credential-list">
  {#if isLoading}
    <div class="status-message">Loading reports...</div>
  {:else if errorMessage}
    <div class="status-message error">{errorMessage}</div>
  {:else if userReports.length === 0}
    <div class="status-message">No reports yet.</div>
  {:else}
    <div class="list-wrapper">
      {#each userReports as report (report.id)}
        <UserReportsListItem
          {report}
          onApprove={() => (report.status = "approved")}
          onReject={() => (report.status = "rejected")}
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
