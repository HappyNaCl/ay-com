<script lang="ts">
  import { Search, X } from "lucide-svelte";

  let {
    placeholder = "Search",
    value = $bindable(),
    debounceMs = 300,
    onSearch,
    onClear,
  } = $props();

  let searchTerm = $state(value);
  let isFocused = $state(false);
  let inputElement = $state<HTMLInputElement>();

  let debounceTimeout: ReturnType<typeof setTimeout>;

  function handleInput(event: Event) {
    const input = event.target as HTMLInputElement;
    searchTerm = input.value;
    clearTimeout(debounceTimeout);
    debounceTimeout = setTimeout(() => {
      if (searchTerm.trim()) {
        onSearch?.(searchTerm.trim());
      }
    }, debounceMs);
  }

  function clearSearchInput() {
    searchTerm = "";
    onClear?.();
    if (inputElement) {
      inputElement.focus();
    }
  }

  function handleSubmit() {
    clearTimeout(debounceTimeout);
    if (searchTerm.trim()) {
      onSearch?.(searchTerm.trim());
    }
  }

  function handleKeyDown(event: KeyboardEvent) {
    if (event.key === "Enter") {
      event.preventDefault();
      handleSubmit();
    }
    if (event.key === "Escape") {
      if (searchTerm) {
        clearSearchInput();
      } else if (inputElement) {
        inputElement.blur();
      }
    }
  }
</script>

<div class="search-bar-container" class:focused={isFocused} role="search">
  <div class="icon-wrapper search-icon">
    <Search size={18} color="var(--placeholder-color)" />
  </div>
  <input
    bind:this={inputElement}
    type="text"
    value={searchTerm}
    {placeholder}
    oninput={handleInput}
    bind:focused={isFocused}
    onkeydown={handleKeyDown}
    aria-label={placeholder || "Search input"}
  />
  {#if searchTerm}
    <button
      type="button"
      class="icon-wrapper clear-button"
      onclick={clearSearchInput}
      aria-label="Clear search"
    >
      <X size={18} color="var(--white)" />
    </button>
  {/if}
</div>

<style>
  .search-bar-container {
    display: flex;
    align-items: center;
    background-color: var(--dark);
    border: 1px solid var(--media-background);
    border-radius: 24px;
    padding: 0 12px;
    transition:
      border-color 0.2s ease-in-out,
      background-color 0.2s ease-in-out;
    position: relative;
    width: 90%;
  }

  .search-bar-container.focused {
    background-color: var(--light);
    border-color: var(--primary-blue);
  }

  .search-bar-container.focused .search-icon :global(svg) {
    color: var(--primary-blue) !important;
  }

  .icon-wrapper {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .search-icon {
    margin-right: 8px;
    padding-top: 2px;
  }

  input[type="text"] {
    flex-grow: 1;
    background-color: transparent;
    border: none;
    outline: none;
    color: var(--black);
    font-size: 15px;
    padding: 10px 0;
    width: 100%;
  }

  input[type="text"]::placeholder {
    color: var(--placeholder-color);
  }

  .clear-button {
    background-color: var(--primary-blue);
    border: none;
    border-radius: 50%;
    width: 24px;
    height: 24px;
    padding: 0;
    margin-left: 8px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s ease-in-out;
  }

  .clear-button:hover {
    background-color: var(--primary-blue-hover);
  }
</style>
