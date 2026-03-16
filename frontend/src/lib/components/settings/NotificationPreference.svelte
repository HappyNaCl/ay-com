<script lang="ts">
  import axios from "axios";
  import Switch from "../ui/switch.svelte";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";
  import { onMount } from "svelte";
  import Button from "../ui/button.svelte";

  let likeNotification = $state<boolean>(false);
  let repostNotification = $state<boolean>(false);
  let followNotification = $state<boolean>(false);
  let communityNotification = $state<boolean>(false);
  let mentionsNotification = $state<boolean>(false);

  const toast = getToastState();

  async function handleSubmit() {
    const preferences = {
      like_notification: likeNotification,
      repost_notification: repostNotification,
      follow_notification: followNotification,
      community_notification: communityNotification,
      mentions_notification: mentionsNotification,
    };

    try {
      const res = await api.put("/notification/user/preference", preferences);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: "Notification preferences updated successfully.",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message:
            error.response?.data?.message ||
            "An error occurred while updating preferences.",
        });
      }
    }
  }

  async function fetchPreferences() {
    try {
      const res = await api.get("/notification/user/preference");
      if (res.status === 200) {
        const data = res.data.data;
        likeNotification = data.like_notification || false;
        repostNotification = data.repost_notification || false;
        followNotification = data.follow_notification || false;
        communityNotification = data.community_notification || false;
        mentionsNotification = data.mentions_notification || false;
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message:
            error.response?.data?.message ||
            "An error occurred while fetching preferences.",
        });
      }
    }
  }

  onMount(() => {
    fetchPreferences();
  });
</script>

<div class="preference-container">
  <div class="settings">
    <span>Like Notifications</span>
    <Switch bind:value={likeNotification} />
  </div>

  <div class="settings">
    <span>Repost Notifications</span>
    <Switch bind:value={repostNotification} />
  </div>

  <div class="settings">
    <span>Follow Notifications</span>
    <Switch bind:value={followNotification} />
  </div>

  <div class="settings">
    <span>Community Notifications</span>
    <Switch bind:value={communityNotification} />
  </div>

  <div class="settings">
    <span>Mentions Notifications</span>
    <Switch bind:value={mentionsNotification} />
  </div>

  <Button onClick={handleSubmit}>Save</Button>
</div>

<style>
  .preference-container {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    padding: 1rem;
    background-color: var(--media-background);
    border-radius: 0.5rem;
  }

  .settings {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1.2rem;
    background-color: var(--dark);
    color: var(--white);
    border-radius: 8px;
    font-size: 1rem;
  }
</style>
