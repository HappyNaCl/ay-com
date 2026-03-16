<script lang="ts">
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";

  type Props = {
    targetId: string | undefined;
    closeModal: () => void;
  };
  let reportReason = $state<string>("");
  const isFormValid = $derived(reportReason.trim() !== "");
  const toast = getToastState();

  async function handleSubmit() {
    if (!isFormValid) return;

    try {
      const formData = new FormData();
      formData.append("reason", reportReason.trim());
      formData.append("targetId", targetId || "");

      const res = await api.post("/report", formData);
      if (res.status === 200) {
        toast.add({
          type: "success",
          title: "Report Submitted",
          message: "Thank you for your report. We will review it shortly.",
        });
        closeModal();
      } else {
        toast.add({
          type: "error",
          title: "Report Submission Failed",
          message:
            "There was an issue submitting your report. Please try again.",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        const message = error.response?.data?.error || "An error occurred";
        toast.add({
          type: "error",
          title: "Report Submission Failed",
          message,
        });
      } else {
        toast.add({
          type: "error",
          title: "Report Submission Failed",
          message: "An unexpected error occurred. Please try again later.",
        });
      }
    }
  }

  let { closeModal, targetId }: Props = $props();
</script>

<header class="modal-header">
  <h2>Report Post</h2>
</header>

<form
  class="report-form"
  onsubmit={(e) => {
    e.preventDefault();
    handleSubmit();
  }}
>
  <div class="form-group">
    <label for="report-reason"
      >Please explain why you are reporting this content.</label
    >
    <p class="form-description">
      Your report is anonymous. Providing details helps us take action faster.
    </p>
    <textarea
      id="report-reason"
      rows="5"
      placeholder="Explain what happened and why this content is problematic..."
      bind:value={reportReason}
    ></textarea>
  </div>

  <footer class="modal-footer">
    <button type="submit" class="submit-btn" disabled={!isFormValid}>
      Submit Report
    </button>
  </footer>
</form>

<style>
  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-header h2 {
    font-size: 1.25rem;
    font-weight: 700;
    margin: 0;
    color: var(--light);
  }

  .report-form {
    display: flex;
    flex-direction: column;
    width: 100%;
    overflow-y: auto;
  }

  .form-group {
    margin-bottom: 1rem;
  }

  .form-group label {
    display: block;
    font-weight: 600;
    margin-bottom: 0.5rem;
    color: var(--light);
    font-size: 1.1rem;
  }

  .form-description {
    font-size: 0.9rem;
    color: var(--placeholder-color);
    margin-top: 0;
    margin-bottom: 1rem;
  }

  textarea {
    width: 100%;
    background-color: transparent;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 0.8rem 1rem;
    color: var(--white);
    font-size: 1rem;
    font-family: inherit;
    transition:
      border-color 0.2s ease,
      box-shadow 0.2s ease;
    box-sizing: border-box;
    resize: vertical;
    min-height: 120px;
  }

  textarea::placeholder {
    color: var(--placeholder-color);
  }

  textarea:focus {
    outline: none;
    border-color: var(--primary-blue);
    box-shadow: 0 0 0 1px var(--primary-blue);
  }

  .modal-footer {
    margin-top: 1rem;
  }

  .submit-btn {
    width: 100%;
    padding: 1rem 0;
    border: none;
    border-radius: 9999px;
    background-color: var(--primary-blue);
    color: var(--white);
    font-size: 1.1rem;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s ease;
  }

  .submit-btn:hover:not(:disabled) {
    background-color: var(--primary-blue-hover);
  }

  .submit-btn:disabled {
    background-color: var(--primary-blue-disabled);
    color: var(--placeholder-color);
    cursor: not-allowed;
  }
</style>
