<script lang="ts">
  import { Search, Settings, Sparkles, Trash2 } from "lucide-svelte";
  import { onMount } from "svelte";
  import type { Tags } from "../../../interfaces/tags";
  import api from "../../utils/axios";
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";
  import type { MiniProfile } from "../../../interfaces/mini-profile";
  import { navigate } from "svelte-routing";

  let searchValue = $state("");
  let searchHistory = $state<string[]>([]);
  let searchFocus = $state(false);
  onMount(() => {
    const storedHistory = localStorage.getItem("searchHistory");
    if (storedHistory) {
      searchHistory = JSON.parse(storedHistory);
    }

    fetchTags();
    fetchSuggestedUsers();
  });

  let tags = $state<Tags[]>([]);
  let suggestedUsers = $state<MiniProfile[]>([]);

  const handleSearchInput = (event: KeyboardEvent) => {
    if (event.key === "Enter") {
      const stored = localStorage.getItem("searchHistory");
      let history = stored ? JSON.parse(stored) : [];

      history = history.filter((item: string) => item !== searchValue.trim());

      history.unshift(searchValue.trim());

      if (history.length > 3) {
        history = history.slice(0, 3);
      }

      localStorage.setItem("searchHistory", JSON.stringify(history));
      searchHistory = history;
      navigate(`/explore/search?query=${searchValue.trim()}`);
      searchValue = "";
    }
  };

  const toast = getToastState();

  async function fetchTags() {
    try {
      const res = await api.get("/tags/top?limit=5");
      if (res.status === 200) {
        tags = res.data.data;
      } else {
        toast.add({
          title: "Error",
          message: "Failed to fetch trending tags",
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data?.message || error.message,
          type: "error",
        });
      }
    }
  }

  async function fetchSuggestedUsers() {
    try {
      const res = await api.get("/user/top-followed?limit=3");
      if (res.status === 200) {
        suggestedUsers = res.data.data;
      } else {
        toast.add({
          title: "Error",
          message: "Failed to fetch suggested users",
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data?.message || error.message,
          type: "error",
        });
      }
    }
  }

  const clearHistory = (eventListener: Event) => {
    eventListener.preventDefault();
    localStorage.removeItem("searchHistory");
    searchHistory = [];
  };
</script>

<div class="right-sidebar">
  <div class="search-container">
    <div class="search-input">
      <Search size={18} class="search-icon" />
      <input
        type="text"
        placeholder="Search"
        bind:focused={searchFocus}
        bind:value={searchValue}
        onkeydown={handleSearchInput}
      />
      <button type="button" onclick={clearHistory} class="trash-icon">
        <Trash2 size={18} />
      </button>
    </div>
    {#if searchFocus && searchHistory.length}
      <div class="search-history">
        {#each searchHistory as item (item)}
          <div class="history-item">{item}</div>
        {/each}
      </div>
    {/if}
  </div>

  <div class="ad-card">
    <div class="title">Subscribe to Premium</div>
    <div class="description">
      Get the best of Twitter with Premium: ad-free browsing, longer posts, edit
      tweets, and more!
    </div>
    <button
      onclick={() => {
        navigate("/premium");
      }}
      type="button"
      class="subscribe-btn">Subscribe Now</button
    >
  </div>

  <div class="trends-container">
    <div class="trends-header">
      <h2>Trends for you</h2>
      <button type="button" class="settings-button">
        <Settings size={18} />
      </button>
    </div>

    <div class="trends-list">
      {#each tags as tag (tag.name)}
        <div class="trend-item">
          <div class="trend-title">#{tag.name}</div>
          <div class="trend-posts">
            {tag.count}
            {tag.count == 1 ? "post" : "posts"}
          </div>
        </div>
      {/each}
    </div>
  </div>

  <div class="suggested-users">
    <div class="suggested-header">
      <h2>Who to follow</h2>
      <button type="button" class="refresh-button">
        <Sparkles size={18} />
      </button>
    </div>

    <div class="users-list">
      {#each suggestedUsers as user (user.username)}
        <div class="user-item">
          <div class="user-avatar">
            <img
              src={user.avatarUrl}
              alt={`${user.username}'s avatar`}
              class="avatar"
            />
          </div>
          <div class="user-info">
            <div class="user-name">{user.name}</div>
            <div class="user-handle">{user.username}</div>
          </div>
        </div>
      {/each}
    </div>

    <button type="button" class="show-more"> Show more </button>
  </div>
</div>

<style>
  .right-sidebar {
    width: 350px;
    max-height: 100vh;
    overflow-y: auto;
    position: sticky;
    top: 0;
    flex-shrink: 0;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    align-self: flex-start;
  }

  ::-webkit-scrollbar {
    display: none;
  }

  .search-container {
    padding: 0.5rem 0;
    position: sticky;
    top: 0;
    background-color: var(--black);
    z-index: 10;
  }

  .search-input {
    position: relative;
    display: flex;
    align-items: center;
    background-color: var(--search-bg);
    border-radius: 9999px;
    padding: 0.75rem 1rem;
  }

  .search-input input {
    background: transparent;
    border: none;
    outline: none;
    width: 100%;
    font-size: 1rem;
    margin-left: 0.5rem;
    color: inherit;
  }

  .avatar {
    width: 2.5rem;
    height: 2.5rem;
    border-radius: 50%;
    background-color: #ccc;
    margin-right: 0.75rem;
  }

  .trends-container,
  .suggested-users {
    background-color: var(--trends-bg);
    border-radius: 1rem;
    margin: 1rem 0;
    height: fit-content;
  }

  .trends-header,
  .suggested-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1rem 0.5rem;
  }

  .trends-header h2,
  .suggested-header h2 {
    font-size: 1.25rem;
    font-weight: 800;
    margin: 0;
  }

  .settings-button,
  .refresh-button {
    background: transparent;
    border: none;
    border-radius: 9999px;
    padding: 0.5rem;
    cursor: pointer;
    color: var(--primary);
    transition: background-color 0.2s;
  }

  .settings-button:hover,
  .refresh-button:hover {
    background-color: var(--button-hover);
  }

  .trend-item,
  .user-item {
    padding: 0.75rem 1rem;
    transition: background-color 0.2s;
    cursor: pointer;
  }

  .trend-item:hover,
  .user-item:hover {
    background-color: rgba(29, 161, 242, 0.1);
  }

  .trend-title {
    font-weight: 700;
    margin: 0.25rem 0;
    font-size: 1rem;
  }

  .trend-posts {
    font-size: 0.8rem;
    color: var(--secondary-text);
  }

  .user-item {
    display: flex;
    align-items: center;
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background-color: #ccc;
    margin-right: 0.75rem;
  }

  .user-info {
    flex-grow: 1;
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

  .show-more {
    width: 100%;
    padding: 1rem;
    text-align: left;
    background: transparent;
    border: none;
    color: var(--primary);
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .show-more:hover {
    background-color: var(--item-hover);
  }

  /* Media queries for responsive behavior */
  @media (max-width: 1280px) {
    .right-sidebar {
      width: 290px;
    }
  }

  @media (max-width: 1080px) {
    .right-sidebar {
      display: none;
    }
  }

  .search-history {
    background-color: var(--black);
    overflow: hidden;
    margin-top: -0.5rem;
    box-shadow: 0 2px 5px rgba(200, 200, 200, 0.1);
    position: absolute;
    width: 80%;
    z-index: 100;
    border: var(--light) 1px solid;
  }

  .history-item {
    padding: 0.75rem 1rem;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .history-item:hover {
    background-color: rgba(29, 161, 242, 0.1);
  }

  .trash-icon {
    color: var(--white);
    background-color: var(--black);
    border: none;
    border-radius: 50%;
    padding: 0.2rem;
  }

  .trash-icon:hover {
    background-color: rgba(29, 161, 242, 0.1);
  }

  .ad-card {
    background: var(--black);
    border-radius: 16px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
    padding: 2rem;
    max-width: 400px;
    text-align: center;
  }

  .title {
    font-size: 1.8rem;
    font-weight: bold;
    margin-bottom: 0.5rem;
  }

  .description {
    font-size: 1rem;
    color: #555;
    margin-bottom: 1.5rem;
  }

  .subscribe-btn {
    background: #1da1f2;
    color: var(--dark);
    padding: 0.75rem 1.5rem;
    border: none;
    border-radius: 999px;
    font-size: 1rem;
    cursor: pointer;
    transition: background 0.3s ease;
  }

  .subscribe-btn:hover {
    background: #1991da;
  }
</style>
