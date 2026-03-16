import { onMount } from "svelte";
import { navigate } from "svelte-routing";
import { authStore } from "../stores/authStore";

export function isAuth() {
  const { isLoggedIn } = authStore;

  onMount(() => {
    if (!isLoggedIn()) {
      navigate("/auth/login");
      return;
    }
  });
}

export function isUnauth() {
  const { isLoggedIn } = authStore;

  onMount(() => {
    if (isLoggedIn()) {
      navigate("/home");
      return;
    }
  });
}

export function isAdmin() {
  const { isLoggedIn, getRole } = authStore;
  onMount(() => {
    if (!isLoggedIn() || getRole() !== "admin") {
      navigate("/home");
      return;
    }
  });
}
