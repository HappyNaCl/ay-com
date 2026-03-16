<script lang="ts">
  import { CheckCircle2, XCircle } from "lucide-svelte";
  import type { PremiumRequest } from "../../../interfaces/premium-request";
  import api from "../../utils/axios";
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";

  type Props = {
    request: PremiumRequest;
    onApprove: () => void;
    onReject: () => void;
  };

  let { request, onApprove, onReject }: Props = $props();
  const toast = getToastState();

  async function approveRequest() {
    try {
      const res = await api.post(`/premium/${request.id}/approve`);
      if (res.status === 200) {
        onApprove();
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message:
            error.response?.data?.message || "An unknown error occurred.",
        });
      }
    }
  }

  async function rejectRequest() {
    try {
      const res = await api.post(`/premium/${request.id}/reject`);
      if (res.status === 200) {
        onReject();
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message:
            error.response?.data?.message || "An unknown error occurred.",
        });
      }
    }
  }
</script>

<div class="card">
  <header class="card-header">
    <img
      class="avatar"
      src={request.photoUrl}
      alt="{request.username}'s avatar"
    />
    <div class="user-info">
      <h3 class="username">{request.username}</h3>
    </div>
  </header>

  <section class="card-body">
    <p class="reason-label">Reason for request:</p>
    <p class="reason-text">{request.reason}</p>
  </section>

  <footer class="card-footer">
    <div class="status-badge">
      <span>{request.status}</span>
    </div>

    {#if request.status === "pending"}
      <div class="actions">
        <button
          type="button"
          class="btn btn-reject"
          onclick={() => {
            rejectRequest();
            onReject();
          }}
          aria-label="Reject request"
        >
          <XCircle size={18} />
          <span>Reject</span>
        </button>
        <button
          type="button"
          class="btn btn-approve"
          onclick={() => {
            approveRequest();
            onApprove();
          }}
          aria-label="Approve request"
        >
          <CheckCircle2 size={18} />
          <span>Approve</span>
        </button>
      </div>
    {/if}
  </footer>
</div>

<style>
  .card {
    font-family:
      system-ui,
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      Oxygen,
      Ubuntu,
      Cantarell,
      "Open Sans",
      "Helvetica Neue",
      sans-serif;
    background-color: var(--dark);
    color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    padding: 1.25rem;
    max-width: 400px;
    display: flex;
    flex-direction: column;
    gap: 1rem;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
    transition: transform 0.2s ease-in-out;
  }

  .card:hover {
    transform: translateY(-2px);
  }

  .card-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--border-color);
  }

  .user-info {
    line-height: 1.3;
  }

  .username {
    font-size: 1.1rem;
    font-weight: 700;
    margin: 0;
  }

  .card-body {
    padding-left: 4px; /* Align with text from header */
  }

  .reason-label {
    font-size: 0.8rem;
    font-weight: 600;
    text-transform: uppercase;
    color: var(--placeholder-color);
    margin: 0 0 0.25rem 0;
  }

  .reason-text {
    color: var(--light);
    line-height: 1.5;
    margin: 0;
  }

  .card-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 0.5rem;
    flex-wrap: wrap;
    gap: 1rem;
  }

  .status-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.3rem 0.75rem;
    border-radius: 999px;
    font-size: 0.85rem;
    font-weight: 600;
    color: var(--white);
  }

  .actions {
    display: flex;
    gap: 0.5rem;
  }

  .btn {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    border-radius: 999px;
    font-weight: 700;
    cursor: pointer;
    border: 1px solid transparent;
    transition:
      background-color 0.2s,
      color 0.2s;
  }

  .btn-reject {
    background-color: transparent;
    color: var(--error-red);
    border-color: var(--error-red);
  }
  .btn-reject:hover {
    background-color: var(--error-red);
    color: var(--white);
  }

  .btn-approve {
    background-color: var(--primary-blue);
    color: var(--white);
  }
  .btn-approve:hover {
    background-color: var(--primary-blue-hover);
  }
</style>
