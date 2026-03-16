<script lang="ts">
  import { LogOut } from "lucide-svelte";
  import api from "../../utils/axios";
  import { navigate } from "svelte-routing";
  import { getToastState } from "../../context/toast-state.svelte";
  import axios from "axios";
  import { authStore } from "../../stores/authStore";

  const toastState = getToastState();

  async function onClick() {
    try {
      const res = await api.post("/auth/logout", {}, { withCredentials: true });
      if (res.status === 200) {
        toastState.add({
          title: "Logout",
          type: "success",
          message: "Logged out successfully",
        });
        authStore.logout();
        navigate("/auth/login");
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Logout",
          type: "error",
          message: error.response?.data?.message || "Logout failed",
        });
      }
    }
  }
</script>

<button onclick={onClick} type="button" class="logout-button">
  <LogOut size={24} />
  <span>Log out of account</span>
</button>

<style>
  .logout-button {
    display: flex;
    width: 100%;
    align-items: center;
    gap: 0.5rem;
    padding: 0.8rem 1rem;
    color: var(--black);
    background-color: rgba(0, 100, 166, 0.4);
    height: 100%;
    width: 100%;
    transition: all;
    transition-duration: 200ms;
  }

  .logout-button:hover {
    background-color: rgba(29, 161, 242, 0.4);
    border-radius: 24px;
  }
</style>
