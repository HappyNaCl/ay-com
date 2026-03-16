<script lang="ts">
  import axios from "axios";
  import debounce from "../../utils/debounce";
  import api from "../../utils/axios";
  import { onMount } from "svelte";
  import { Search, Trash2 } from "lucide-svelte";
  import { getToastState } from "../../context/toast-state.svelte";
  import type { MiniProfile } from "../../../interfaces/mini-profile";
  import { navigate, useLocation } from "svelte-routing";

  const toast = getToastState();

  let searchedProfiles = $state<MiniProfile[]>([]);
  let searchHistory = $state<string[]>([]);
  let searchFocus = $state(false);

  const location = useLocation();
  let query = $derived(new URLSearchParams($location.search).get("query"));
  let searchValue = $derived(query || "");

  onMount(() => {
    const storedHistory = localStorage.getItem("searchHistory");
    if (storedHistory) {
      searchHistory = JSON.parse(storedHistory);
    }
  });

  const clearHistory = (eventListener: Event) => {
    eventListener.preventDefault();
    localStorage.removeItem("searchHistory");
    searchHistory = [];
  };

  const handleSearchInput = async (event: KeyboardEvent) => {
    if (event.key === "Enter" && searchValue.trim() !== "") {
      searchedProfiles = [];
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
    } else {
      if (searchValue.trim() === "") {
        searchedProfiles = [];
        return;
      }
      try {
        const res = await api.get(`/profile/search?query=${searchValue}`);
        if (res.status === 200) {
          searchedProfiles = res.data.data;
        } else {
          toast.add({
            title: "Error",
            message: "Failed to fetch profiles",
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
  };

  const debouncedSearchInput = debounce(handleSearchInput, 500);
</script>

<div class="top-part">
  <div class="search-container">
    <div class="search-input">
      <Search size={18} class="search-icon" />
      <input
        type="text"
        placeholder="Search"
        bind:focused={searchFocus}
        bind:value={searchValue}
        onkeydown={debouncedSearchInput}
      />
      {#if searchValue || searchHistory.length > 0}
        <button
          type="button"
          onclick={clearHistory}
          class="trash-icon"
          title="Clear search history"
        >
          <Trash2 size={18} />
        </button>
      {/if}
    </div>
    {#if searchFocus && (searchHistory.length > 0 || searchedProfiles.length > 0)}
      <div class="search-history">
        {#if searchedProfiles.length > 0}
          <div class="search-results-title">Search Results</div>
          {#each searchedProfiles as user (user.username)}
            <div class="user-item" role="button" tabindex="0">
              <div class="user-avatar">
                <img
                  src={user.avatarUrl}
                  alt={`${user.username}'s avatar`}
                  class="avatar"
                />
              </div>
              <div class="user-info">
                <div class="user-name">{user.name}</div>
                <div class="user-handle">@{user.username}</div>
              </div>
            </div>
          {/each}
        {/if}

        {#if searchHistory.length > 0 && searchedProfiles.length > 0}
          <div class="search-separator"></div>
        {/if}

        {#if searchHistory.length > 0}
          {#if searchedProfiles.length === 0}
            <div class="search-results-title">Recent Searches</div>
          {/if}
          {#each searchHistory as item (item)}
            <div
              class="history-item"
              onclick={() => {
                searchValue = item;
                debouncedSearchInput(
                  new KeyboardEvent("keydown", { key: "Enter" }),
                );
                searchFocus = false;
              }}
              onkeypress={(e) => {
                if (e.key === "Enter" || e.key === " ") {
                  searchValue = item;
                  debouncedSearchInput(
                    new KeyboardEvent("keydown", { key: "Enter" }),
                  );
                  searchFocus = false;
                }
              }}
              tabindex="0"
              role="button"
            >
              {item}
            </div>
          {/each}
        {/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .trash-icon:hover {
    background-color: rgba(29, 161, 242, 0.1);
    color: var(--primary-blue);
  }

  .user-item {
    display: flex;
    align-items: center;
    padding: 0.6rem 1rem;
    cursor: pointer;
    transition: background-color 0.2s ease-in-out;
  }

  .user-item:hover,
  .user-item:focus-visible {
    background-color: var(--black-hover);
    outline: none;
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    min-width: 40px;
    border-radius: 50%;
    background-color: var(--dark);
    margin-right: 0.75rem;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .avatar {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-info {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    overflow: hidden;
  }

  .user-name {
    font-weight: 600;
    font-size: 0.9375rem; /* 15px */
    color: var(--light);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-handle {
    color: var(--secondary-text);
    font-size: 0.875rem; /* 14px */
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .search-container {
    width: 100%;
    position: relative; /* Added for absolute positioning of search-history */
  }

  .search-input {
    position: relative;
    display: flex;
    align-items: center;
    background-color: var(--dark);
    border-radius: 100px;
    padding: 0.75rem 1rem;
    width: 100%;
    box-sizing: border-box;
  }

  .search-input input {
    background: transparent;
    border: none;
    outline: none;
    width: 100%;
    font-size: 1rem;
    color: var(--light);
  }

  .search-input input::placeholder {
    color: var(--placeholder-color);
  }

  .search-history {
    background-color: var(--black);
    border-radius: 8px;
    margin-top: 0.5rem;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
    position: absolute;
    width: 100%;
    z-index: 100;
    border: 1px solid var(--border-color);
    overflow-y: auto;
    max-height: 300px;
  }

  .search-results-title {
    padding: 0.6rem 1rem 0.4rem 1rem;
    font-size: 0.8rem;
    font-weight: 600;
    color: var(--placeholder-color);
    text-transform: uppercase;
    letter-spacing: 0.02em;
    background-color: var(--black);
    margin-top: 0;
    border-top: none;
  }

  .search-separator {
    height: 1px;
    background-color: var(--border-color);
    margin: 0.25rem 0;
  }

  .history-item {
    padding: 0.75rem 1rem;
    cursor: pointer;
    transition: background-color 0.2s;
    color: var(--light);
    font-size: 0.9375rem;
  }

  .history-item:hover,
  .history-item:focus {
    background-color: var(--black-hover);
    outline: none;
  }

  .trash-icon {
    color: var(--placeholder-color);
    background-color: transparent;
    border: none;
    border-radius: 50%;
    padding: 0.2rem;
    margin-left: 0.5rem;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .top-part {
    display: flex;
    flex-direction: row;
    justify-content: start;
    align-items: center;
    padding: 12px 16px;
    font-size: 1.25rem;
    font-weight: 600;
    color: var(--white);
    gap: 1.5rem;
    border-bottom: 1px solid var(--border-color, #333);
    position: sticky;
    top: 0;
    background-color: var(--black, #000);
    z-index: 10;
  }
</style>
