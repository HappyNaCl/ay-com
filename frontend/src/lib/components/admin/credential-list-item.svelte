<script lang="ts">
  import { CheckCircle, Slash } from "lucide-svelte";
  import type { Credential } from "../../../interfaces/credential";
  import { getToastState } from "../../context/toast-state.svelte";
  import axios from "axios";

  type Props = {
    onBan: () => void;
    onUnban: () => void;
    credential: Credential;
  };

  const toast = getToastState();
  let { credential, onBan, onUnban }: Props = $props();

  async function Ban() {
    try {
      const formData = new FormData();
      formData.append("email", credential.email);
      const res = await axios.post("/auth/ban", formData);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: `Credential ${credential.email} has been banned successfully.`,
        });
        onBan();
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message: `Failed to ban credential: ${error.response?.data?.message || error.message}`,
        });
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: `Failed to ban credential: ${error instanceof Error ? error.message : "Unknown error"}`,
        });
      }
    }
  }

  async function Unban() {
    try {
      const formData = new FormData();
      formData.append("email", credential.email);
      const res = await axios.post("/auth/unban", formData);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: `Credential ${credential.email} has been unbanned successfully.`,
        });
        onUnban();
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message: `Failed to unban credential: ${error.response?.data?.message || error.message}`,
        });
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: `Failed to unban credential: ${error instanceof Error ? error.message : "Unknown error"}`,
        });
      }
    }
  }
</script>

<div class="item-container" class:banned={credential.is_banned}>
  <span class="email-text">{credential.email}</span>

  <div class="status-wrapper">
    <div class="status-indicator"></div>
    <span class="status-text">
      {credential.is_banned ? "Banned" : "Active"}
    </span>
  </div>

  <div class="actions-wrapper">
    {#if !credential.is_banned}
      <button type="button" class="action-btn ban-btn" onclick={Ban}>
        <Slash size={16} />
        <span>Ban</span>
      </button>
    {:else}
      <button type="button" class="action-btn unban-btn" onclick={Unban}>
        <CheckCircle size={16} />
        <span>Unban</span>
      </button>
    {/if}
  </div>
</div>

<style>
  .item-container {
    width: 100%;
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.75rem 1rem;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    transition:
      background-color 0.2s ease,
      border-color 0.2s ease;
    background-color: #e6ffed;
  }

  .item-container:hover {
    background-color: #d4f5dc;
  }

  .item-container.banned {
    background-color: #ffe6e6;
    border-left-color: #ff4d4d;
  }

  .item-container.banned:hover {
    background-color: #fbdada;
  }

  .email-text {
    color: #0a0a0a;
    font-weight: 500;
    font-size: 0.95rem;
  }

  .status-wrapper {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .status-indicator {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background-color: #28a745;
  }

  .banned .status-indicator {
    background-color: #ff4d4d;
  }

  .status-text {
    font-size: 0.9rem;
    font-weight: 600;
    color: #28a745;
  }

  .banned .status-text {
    color: #ff4d4d;
  }

  .actions-wrapper {
    flex-shrink: 0;
    margin-left: 1rem;
  }

  .action-btn {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    font-size: 0.875rem;
    font-weight: 600;
    border-radius: 6px;
    border: 1px solid transparent;
    cursor: pointer;
    transition: all 0.2s ease;
  }

  .ban-btn {
    background-color: #ffe6e6;
    color: #ff4d4d;
    border-color: #ff4d4d;
  }

  .ban-btn:hover {
    background-color: #ff4d4d;
    color: var(--white);
  }

  .unban-btn {
    background-color: #e6ffed;
    color: #28a745;
    border-color: #28a745;
  }

  .unban-btn:hover {
    background-color: #28a745;
    color: var(--white);
  }
</style>
