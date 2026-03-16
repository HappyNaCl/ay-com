<script lang="ts">
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import Switch from "../ui/switch.svelte";
  import api from "../../utils/axios";
  import { onMount } from "svelte";

  const toast = getToastState();
  let isPrivate = $state<boolean>(false);

  async function fetchUserPrivacy() {
    try {
      const res = await api.get("/user/private");
      if (res.status === 200) {
        isPrivate = res.data.data;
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

  async function handleTogglePrivate(checked: boolean) {
    try {
      const res = await api.put("/user/private", { isPrivate: checked });
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: `Your account has been ${checked ? "made private" : "made public"} successfully!`,
        });
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: "Failed to update account privacy.",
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

  onMount(() => {
    fetchUserPrivacy();
  });
</script>

<div class="settings">
  <span>Private Your Account</span>
  <Switch bind:value={isPrivate} onChange={handleTogglePrivate} />
</div>

<style>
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
