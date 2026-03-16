<script module lang="ts">
  declare module "axios" {
    export interface AxiosRequestConfig {
      _retry?: boolean;
    }
  }
</script>

<script lang="ts">
  import { onDestroy } from "svelte";
  import api from "../../utils/axios";
  import type { InternalAxiosRequestConfig } from "axios";
  import { authStore } from "../../stores/authStore";
  import { get } from "svelte/store";
  import { getToastState } from "../../context/toast-state.svelte";

  let isLoading = $state(true);

  let requestInterceptor = api.interceptors.request.use((config) => config);
  let responseInterceptor = api.interceptors.response.use((res) => res);

  const unsubscribe = authStore.subscribe((state) => {
    api.interceptors.request.eject(requestInterceptor);
    api.interceptors.response.eject(responseInterceptor);

    responseInterceptor = api.interceptors.response.use(
      (response) => response,
      async (error) => {
        const originalRequest = error.config;
        if (
          error.response?.status === 401 &&
          error.response?.data?.error === "unauthorized" &&
          !originalRequest._retry
        ) {
          try {
            originalRequest._retry = true;
            const res = await api.get("/auth/refresh", {
              withCredentials: true,
            });
            authStore.setAccessToken(res.data.accessToken);
            return api(originalRequest);
          } catch {
            authStore.logout();
          }
        }

        return Promise.reject(error);
      },
    );

    requestInterceptor = api.interceptors.request.use(
      (config: InternalAxiosRequestConfig) => {
        config.headers.Authorization =
          !config._retry && state.accessToken
            ? `Bearer ${state.accessToken}`
            : config.headers.Authorization;

        return config;
      },
    );
  });

  const toast = getToastState();

  async function initAuth() {
    try {
      if (!get(authStore).accessToken) {
        try {
          const refreshRes = await api.get("/auth/refresh", {
            withCredentials: true,
          });
          authStore.setAccessToken(refreshRes.data.accessToken);
        } catch {
          toast.add({
            title: "Error",
            message: "Failed to refresh authentication token.",
            type: "error",
          });
        }
      }

      try {
        const meRes = await api.get("/auth/me", {
          withCredentials: true,
        });
        const current = get(authStore);
        authStore.login(current.accessToken!, meRes.data);
      } catch {
        authStore.logout();
      }
    } finally {
      isLoading = false;
    }
  }

  $effect(() => {
    initAuth();
  });

  onDestroy(() => {
    unsubscribe();
    api.interceptors.request.eject(requestInterceptor);
    api.interceptors.response.eject(responseInterceptor);
  });

  let { children } = $props();
</script>

{#if isLoading}
  <main class="container">
    <div class="loader"></div>
  </main>
{:else}
  {@render children()}
{/if}

<style>
  .loader {
    width: 48px;
    height: 48px;
    border: 5px solid #ddd;
    border-top: 5px solid #3498db;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin: auto;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
