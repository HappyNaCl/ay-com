import { writable } from "svelte/store";

export interface CurrentUser {
  id: string;
  username: string;
  email: string;
  role: string;
}

export interface AuthState {
  accessToken: string | null;
  user: CurrentUser | null;
}

export const AUTH_STATE = Symbol("authState");

function createAuthStore() {
  const { subscribe, set, update } = writable<AuthState>({
    accessToken: null,
    user: null,
  });

  function login(accessToken: string, user: CurrentUser) {
    set({ accessToken, user });
  }

  function logout() {
    set({ accessToken: null, user: null });
  }

  function setAccessToken(token: string | null) {
    update((state) => ({
      ...state,
      accessToken: token,
    }));
  }

  function isLoggedIn() {
    let loggedIn = false;
    subscribe((state) => {
      loggedIn = state.accessToken !== null && state.user !== null;
    })();
    return loggedIn;
  }

  function getUserId() {
    let userId = null;
    subscribe((state) => {
      userId = state.user ? state.user.id : null;
    })();
    return userId;
  }

  function getUsername() {
    let username = null;
    subscribe((state) => {
      username = state.user ? state.user.username : null;
    })();
    return username;
  }

  function getRole() {
    let role = null;
    subscribe((state) => {
      role = state.user ? state.user.role : null;
    })();
    return role;
  }

  return {
    subscribe,
    login,
    logout,
    update,
    setAccessToken,
    isLoggedIn,
    getUserId,
    getUsername,
    getRole,
  };
}

export const authStore = createAuthStore();
