<script lang="ts">
  import axios from "axios";
  import Button from "../ui/button.svelte";
  import api from "../../utils/axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import { authStore } from "../../stores/authStore";
  import { navigate } from "svelte-routing";

  const toast = getToastState();
  async function handleClick() {
    try {
      const res = await api.post("/auth/deactivate");
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: "Your account has been deactivated successfully!",
        });
        const logoutRes = await api.post(
          "/auth/logout",
          {},
          { withCredentials: true },
        );
        if (logoutRes.status === 200) {
          authStore.logout();
          navigate("/auth/login");
        } else {
          toast.add({
            title: "Error",
            type: "error",
            message: "Failed to log out after deactivation.",
          });
        }
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: "Failed to deactivate account.",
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

<div class="settings">
  <span>Private Your Account</span>
  <Button onClick={handleClick}>Deactivate</Button>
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
