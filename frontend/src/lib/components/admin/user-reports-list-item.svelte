<script lang="ts">
  import { Check, X, Flag } from "lucide-svelte";
  import type { UserReport } from "../../../interfaces/user-report";
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";

  type Props = {
    report: UserReport;
    onApprove?: () => void;
    onReject?: () => void;
  };

  const toast = getToastState();

  let { report, onApprove, onReject }: Props = $props();

  async function approveReport() {
    try {
      const formData = new FormData();
      formData.append("reporterId", report.reporterId);
      formData.append("reportedId", report.userId);
      formData.append("reason", report.reason);

      const res = await api.post(`/report/${report.id}/approve`, formData);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: `Report ${report.id} has been approved successfully.`,
        });
        onApprove?.();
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

  async function rejectReport() {
    try {
      const res = await api.post(`/report/${report.id}/reject`);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: `Report ${report.id} has been rejected successfully.`,
        });
        onReject?.();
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

<div class="report-card">
  <header class="card-header">
    <Flag size={24} />
    <h2>User Report</h2>
  </header>

  <div class="card-body">
    <div class="info-row">
      <strong>Report ID:</strong>
      <span>{report.id}</span>
    </div>
    <div class="info-row">
      <strong>Reporter:</strong>
      <span>{report.reporterUsername}</span>
    </div>
    <div class="info-row">
      <strong>Reported User:</strong>
      <span>{report.userUsername}</span>
    </div>
    <div class="info-row">
      <strong>Status:</strong>
      <span class="status status-{report.status}">
        {report.status}
      </span>
    </div>
    <div class="info-row reason">
      <strong>Reason:</strong>
      <p>{report.reason}</p>
    </div>
  </div>

  <div class="card-actions">
    {#if report.status === "pending"}
      <button type="button" class="btn approve-btn" onclick={approveReport}>
        <Check size={18} />
        <span>Approve</span>
      </button>
      <button type="button" class="btn reject-btn" onclick={rejectReport}>
        <X size={18} />
        <span>Reject</span>
      </button>
    {/if}
  </div>
</div>

<style>
  .report-card {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
      Helvetica, Arial, sans-serif;
    background-color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    box-shadow:
      0 4px 6px -1px rgba(0, 0, 0, 0.1),
      0 2px 4px -2px rgba(0, 0, 0, 0.1);
    margin: 2rem auto;
    padding: 1.5rem;
    min-width: 200px;
    width: 25rem;
  }

  .card-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding-bottom: 1rem;
    border-bottom: 1px solid var(--border-color);
    color: var(--dark);
  }

  .card-header h2 {
    margin: 0;
    font-size: 1.25rem;
    font-weight: 600;
  }

  .card-body {
    padding-top: 1rem;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .info-row {
    display: grid;
    grid-template-columns: 140px 1fr;
    align-items: center;
    font-size: 0.95rem;
  }

  .info-row strong {
    font-weight: 500;
    color: var(--placeholder-color);
  }

  .info-row span {
    color: var(--dark);
  }

  .info-row.reason {
    grid-template-columns: 1fr;
    align-items: flex-start;
    gap: 0.5rem;
  }

  .reason p {
    background-color: var(--light);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 0.75rem;
    margin: 0;
    width: 100%;
    box-sizing: border-box;
    line-height: 1.6;
    color: var(--dark);
  }

  .status {
    padding: 0.25rem 0.75rem;
    border-radius: 9999px;
    font-size: 0.8rem;
    font-weight: 600;
    text-transform: capitalize;
    color: var(--white);
    justify-self: start;
  }

  .status-pending {
    background-color: var(--pending-orange);
  }

  .status-approved {
    background-color: var(--primary-blue);
  }

  .status-rejected {
    background-color: var(--error-red);
  }

  .card-actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.75rem;
    padding-top: 1.5rem;
    margin-top: 1rem;
    border-top: 1px solid var(--border-color);
  }

  .btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 8px;
    font-size: 0.9rem;
    font-weight: 600;
    cursor: pointer;
    transition:
      background-color 0.2s ease-in-out,
      transform 0.1s ease-in-out;
    color: var(--white);
  }

  .btn:active {
    transform: scale(0.98);
  }

  .approve-btn {
    background-color: var(--primary-blue);
  }

  .approve-btn:hover {
    background-color: var(--primary-blue-hover);
  }

  .reject-btn {
    background-color: var(--error-red);
  }

  .reject-btn:hover {
    filter: brightness(0.9);
  }
</style>
