<script lang="ts">
  import { onMount } from "svelte";
  import type { MiniProfile } from "../../../interfaces/mini-profile";
  import LogoutButton from "../ui/logout-button.svelte";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";
  import axios from "axios";
  import { Check } from "lucide-svelte";

  const toastState = getToastState();

  let buttonEl: HTMLButtonElement;

  let profile = $state<MiniProfile>();

  onMount(async () => {
    try {
      const res = await api.get("/user/mini-profile");
      if (res.status === 200) {
        profile = res.data.data;
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          type: "error",
          message: error.response?.data.error || "An error occurred",
        });
      }
    }
  });
</script>

<button
  type="button"
  class="user-button"
  bind:this={buttonEl}
  popovertarget="logout-popover"
  popovertargetaction="toggle"
>
  <div class="user-profile">
    <img src={profile?.avatarUrl} alt="" class="avatar" />
    <div class="user-info">
      <div class="profile-name">
        <span class="user-name">{profile?.name}</span>
        {#if profile?.isVerified}
          <span class="verified-badge">
            <Check size="12" color="white" />
          </span>
        {/if}
      </div>
      <span class="user-handle">@{profile?.username}</span>
    </div>
  </div>
</button>

<div
  popover
  id="logout-popover"
  onbeforetoggle={(e) => {
    const popover = e.target as HTMLDivElement;
    const rect = buttonEl.getBoundingClientRect();
    popover.style.left = `${rect.left + window.scrollX}px`;
    popover.style.top = `${rect.top + window.scrollY - popover.offsetHeight - 68}px`;
  }}
>
  <LogoutButton />
</div>

<style>
  .user-profile {
    display: flex;
    align-items: center;
    padding: 0.75rem;
    border-radius: 9999px;
    margin-top: auto;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .user-button {
    background-color: var(--black);
    border: none;
  }

  .user-profile:hover {
    background-color: rgba(29, 161, 242, 0.1);
  }

  .avatar {
    width: 2.5rem;
    height: 2.5rem;
    border-radius: 50%;
    background-color: #ccc;
    margin-right: 0.75rem;
  }

  .user-info {
    display: flex;
    flex-direction: column;
    align-items: start;
  }

  .user-name {
    font-weight: 700;
    font-size: 0.9rem;
    color: var(--white);
    overflow: hidden;
    text-overflow: ellipsis;
    display: inline-block;
    white-space: nowrap;
  }

  .user-handle {
    color: #536471;
    font-size: 0.9rem;
  }

  @media (max-width: 1280px) {
    .user-profile {
      padding: 0.5rem;
    }

    .user-info {
      display: none;
    }
  }

  @media (max-width: 767px) {
    .user-profile {
      display: none;
    }
  }

  .profile-name {
    display: flex;
    gap: 1rem;
  }

  #logout-popover {
    position: absolute;
    width: 15rem;
    top: 80%;
    left: 4em;
    background: var(--white);
    border: 1px solid #ccc;
    z-index: 10;
    border-radius: 24px;
    overflow: hidden;
    transition: all;
    transition-duration: 200ms;
  }
</style>
