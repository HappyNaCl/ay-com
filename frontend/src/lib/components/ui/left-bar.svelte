<script lang="ts">
  import { getThemeState } from "../../context/theme-state.svelte";
  import DarkLogo from "../../assets/logo/dark.png";
  import LightLogo from "../../assets/logo/light.png";
  import {
    Home,
    Search,
    Bell,
    Mail,
    Star,
    User,
    Feather,
    Bookmark,
    UsersRound,
    Settings,
    ShieldUser,
  } from "lucide-svelte";
  import MiniProfile from "../bars/mini-profile.svelte";
  import Modal from "./modal.svelte";
  import TweetForm from "../tweet/tweet-form.svelte";
  import { navigate } from "svelte-routing";
  import { authStore } from "../../stores/authStore";
  import type { ThreadEvent } from "../../../interfaces/thread-event";
  import { getToastState } from "../../context/toast-state.svelte";

  const themeState = getThemeState();
  let currentLogo = $derived(DarkLogo);

  $effect(() => {
    currentLogo = themeState.isDarkTheme ? LightLogo : DarkLogo;
  });

  const navItems = [
    { name: "Home", icon: Home, id: "home", path: "/home" },
    { name: "Explore", icon: Search, id: "explore", path: "/explore" },
    {
      name: "Notifications",
      icon: Bell,
      id: "notifications",
      path: `/notification/${authStore.getUserId()}`,
    },
    { name: "Messages", icon: Mail, id: "message", path: "/message" },
    { name: "Bookmarks", icon: Bookmark, id: "bookmarks", path: "/bookmark" },
    {
      name: "Communities",
      icon: UsersRound,
      id: "communities",
      path: "/community",
    },
    { name: "Premium", icon: Star, id: "premium", path: "/premium" },
    {
      name: "Profile",
      icon: User,
      id: "profile",
      path: `/profile/${authStore.getUserId()}`,
    },
    { name: "Settings", icon: Settings, id: "settings", path: "/settings" },
  ];

  let showPostModal = $state(false);
  const toast = getToastState();

  let eventSource: EventSource;

  $effect(() => {
    if (authStore.getUserId()) {
      eventSource = new EventSource(
        `http://localhost:8080/sse/notification?id=${authStore.getUserId()}`,
      );
      eventSource.onmessage = (event) => {
        const notif: ThreadEvent = JSON.parse(event.data);

        let message: string;

        switch (notif.type) {
          case "like":
            message = `${notif.username} liked your thread!`;
            break;
          case "repost":
            message = `${notif.username} reposted your thread!`;
            break;
          default:
            message = "something happened";
        }

        if (notif) {
          toast.add({
            title: notif.type,
            message: message,
            type: "notification",
          });
        }
      };
    }
  });
</script>

<div class="left-sidebar">
  <div class="logo-container">
    <img class="logo" src={currentLogo} alt="Logo" />
  </div>

  <nav class="nav-menu">
    {#each navItems as item (item.name)}
      <button
        type="button"
        class="nav-item"
        onclick={() => navigate(item.path)}
        id={item.id}
      >
        <div class="icon-container">
          <item.icon size={24} class="icon" />
        </div>
        <span class="nav-text">{item.name}</span>
      </button>
    {/each}
    {#if authStore.getRole() === "admin"}
      <button type="button" class="nav-item" onclick={() => navigate("/admin")}>
        <div class="icon-container">
          <ShieldUser size={24} class="icon" />
        </div>
        <span class="nav-text">Admin</span>
      </button>
    {/if}
  </nav>

  <button
    type="button"
    class="tweet-button"
    onclick={() => (showPostModal = true)}
  >
    <span class="tweet-button-text">Tweet</span>
    <span class="tweet-button-icon">
      <Feather size={24} class="icon" />
    </span>
  </button>

  <MiniProfile />
</div>

<Modal bind:showModal={showPostModal} onclose={() => (showPostModal = false)}>
  <TweetForm />
</Modal>

<style>
  .left-sidebar {
    display: flex;
    flex-direction: column;
    width: 275px;
    max-height: 100vh;
    overflow-y: auto;
    padding: 0.5rem 1rem;
    box-sizing: border-box;
    position: sticky;
    top: 0;
    flex-shrink: 0;
    align-self: flex-start;
  }

  ::-webkit-scrollbar {
    display: none;
  }

  .logo-container {
    padding: 0.75rem;
    margin-bottom: 0.5rem;
  }

  .logo {
    width: 2rem;
    height: 2rem;
  }

  .nav-menu {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    margin-bottom: 1rem;
  }

  .nav-item {
    display: flex;
    align-items: center;
    padding: 0.5rem 0.75rem;
    border-radius: 9999px;
    cursor: pointer;
    transition: background-color 0.2s;
    background: transparent;
    border: none;
    text-align: left;
    font-size: 1.25rem;
    font-weight: 400;
    color: var(--white);
  }

  .nav-item:hover {
    background-color: rgba(29, 161, 242, 0.1);
  }

  .icon-container {
    margin-right: 1rem;
  }

  .nav-text {
    font-size: 1.25rem;
  }

  .tweet-button {
    background-color: rgb(29, 161, 242);
    color: var(--white);
    border: none;
    border-radius: 9999px;
    padding: 0.75rem 0;
    font-size: 1.125rem;
    font-weight: 700;
    cursor: pointer;
    margin: 0.5rem 0 1rem;
    transition: background-color 0.2s;
    display: flex;
    flex-direction: row;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
  }

  .tweet-button:hover {
    background-color: rgb(26, 145, 218);
  }

  /* Media query for smaller screens */
  @media (max-width: 1280px) {
    .left-sidebar {
      width: 88px;
      align-items: center;
    }

    .nav-text {
      display: none;
    }

    .icon-container {
      margin-right: 0;
    }

    .tweet-button {
      width: 50px;
      height: 50px;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 0;
    }

    .tweet-button-text {
      display: none;
    }

    .tweet-button-icon {
      display: block;
    }
  }

  /* For mobile screens */
  @media (max-width: 767px) {
    .left-sidebar {
      width: 100%;
      height: auto;
      min-height: auto;
      position: fixed;
      bottom: 0;
      left: 0;
      right: 0;
      top: auto;
      border-right: none;
      border-top: 1px solid var(--light);
      padding: 0.5rem;
      flex-direction: row;
      justify-content: space-around;
      z-index: 100;
      background-color: var(--black);
    }

    #bookmarks,
    #communities,
    #premium,
    #profile,
    .logo-container,
    .tweet-button-text {
      display: none;
    }

    .nav-menu {
      flex-direction: row;
      margin-bottom: 0;
      width: 100%;
      justify-content: space-around;
    }

    .nav-item {
      padding: 0.5rem;
    }

    .tweet-button {
      position: fixed;
      right: 1rem;
      bottom: 5rem;
      margin: 0;
      width: 56px;
      height: 56px;
      border-radius: 50%;
      box-shadow: 0 2px 10px rgba(0, 0, 0, 0.3);
    }
  }
</style>
