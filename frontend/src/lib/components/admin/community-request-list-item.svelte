<script lang="ts">
  import axios from "axios";
  import type { CommunityRequest } from "../../../interfaces/community";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";

  type Props = {
    community: CommunityRequest;
    onApprove: () => void;
    onReject: () => void;
  };

  const toast = getToastState();
  let { community, onApprove, onReject }: Props = $props();

  async function handleAcceptClick(e: MouseEvent) {
    e.stopPropagation();
    try {
      const res = await api.post(`/community-request/${community.id}/approve`);
      if (res.status === 200) {
        onApprove();
        toast.add({
          title: "Success",
          type: "success",
          message: "Community request accepted successfully!",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message: error.response?.data?.error || "An unknown error occurred.",
        });
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: "An unknown error occurred.",
        });
      }
    }
  }

  async function handleRejectClick(e: MouseEvent) {
    e.stopPropagation();
    try {
      const res = await api.post(`/community-request/${community.id}/reject`);
      if (res.status === 200) {
        onReject();
        toast.add({
          title: "Success",
          type: "success",
          message: "Community request rejected successfully!",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message: error.response?.data?.error || "An unknown error occurred.",
        });
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: "An unknown error occurred.",
        });
      }
    }
  }
</script>

<article class="community-item">
  <div class="banner-container">
    <img
      src={community.banner_url}
      alt="{community.name} banner"
      class="banner-img"
    />
  </div>

  <div class="content-wrapper">
    <div class="logo-wrapper">
      <img
        src={community.logo_url}
        alt="{community.name} logo"
        class="logo-img"
      />
    </div>

    <header class="header">
      <h2 class="name">{community.name}</h2>
    </header>

    <main class="main-content">
      <span class="category">{community.category}</span>
      <p class="description">{community.description}</p>

      {#if community.status === "pending"}
        <div class="action-buttons">
          <button
            type="button"
            class="accept-button"
            onclick={handleAcceptClick}
          >
            Accept
          </button>
          <button
            type="button"
            class="reject-button"
            onclick={handleRejectClick}
          >
            Reject
          </button>
        </div>
      {:else}
        <span class="status"
          >Status: {community.status === "approved" ? "Approved" : "Rejected"}
        </span>
      {/if}
    </main>
  </div>
</article>

<style>
  .community-item {
    background-color: var(--dark);
    color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    overflow: hidden;
    margin: 1rem auto;
    font-family:
      "TwitterChirp",
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      Helvetica,
      Arial,
      sans-serif;
    width: 100%;
  }

  .community-item:hover {
    background-color: var(--black-hover);
  }

  .banner-container {
    width: 100%;
    height: 140px;
    background-color: var(--media-background);
    position: relative;
  }

  .banner-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .content-wrapper {
    padding: 1rem;
    position: relative;
  }

  .logo-wrapper {
    position: absolute;
    top: -48px;
    left: 1rem;
    z-index: 1;
    border: 4px solid var(--dark);
    border-radius: 9999px;
    background-color: var(--dark);
    width: 96px;
    height: 96px;
  }

  .logo-img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    background-color: var(--media-background);
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-left: 112px; /* leave room for the logo */
  }

  .name {
    font-size: 1.25rem;
    font-weight: 800;
    margin: 0;
    line-height: 1;
  }

  .main-content {
    margin-left: 112px; /* align with header */
    margin-top: 0.5rem;
  }

  .category {
    font-size: 0.95rem;
    color: var(--placeholder-color);
  }

  .description {
    margin-top: 0.75rem;
    line-height: 1.4;
    font-size: 0.95rem;
    text-align: justify;
  }
  .action-buttons {
    margin-top: 1rem;
    display: flex;
    gap: 0.75rem;
  }

  .accept-button,
  .reject-button {
    padding: 0.5rem 1rem;
    font-size: 0.9rem;
    border: none;
    border-radius: 6px;
    cursor: pointer;
    transition: background-color 0.2s ease;
  }

  .accept-button {
    background-color: #4caf50;
    color: white;
  }

  .accept-button:hover {
    background-color: #45a049;
  }

  .reject-button {
    background-color: #f44336;
    color: white;
  }

  .reject-button:hover {
    background-color: #d32f2f;
  }
</style>
