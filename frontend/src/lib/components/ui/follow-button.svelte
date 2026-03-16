<script lang="ts">
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import api from "../../utils/axios";

  type Props = {
    id: string | undefined;
    isFollowing?: boolean;
  };

  let { id, isFollowing = false }: Props = $props();

  let loading = $state<boolean>(false);
  const toast = getToastState();

  async function handleClick() {
    loading = true;
    try {
      if (isFollowing) {
        const response = await api.delete(`/user/${id}/follow`);
        if (response.status === 200) {
          toast.add({
            title: "Success",
            message: response.data.message,
            type: "success",
          });
          isFollowing = false;
        }
      } else {
        const response = await api.post(`/user/${id}/follow`);
        if (response.status === 200) {
          toast.add({
            title: "Success",
            message: response.data.message,
            type: "success",
          });
          isFollowing = true;
        }
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data.error || "An unexpected error occurred",
          type: "error",
        });
      }
    } finally {
      loading = false;
    }
  }
</script>

<button
  type="button"
  class="follow-button"
  disabled={loading}
  onclick={handleClick}
>
  {isFollowing ? "Unfollow" : "Follow"}
</button>

<style>
  .follow-button {
    padding: 8px 16px;
    border-radius: 9999px;
    font-weight: bold;
    font-size: 15px;
    cursor: pointer;
    transition: background-color 0.2s ease;
    border: 1px solid var(--border-color);
    margin-top: 12px;
    height: fit-content;
    background-color: var(--light);
    color: var(--black);
    border-color: transparent;
  }
  .follow-button:hover {
    opacity: 0.9;
  }
</style>
