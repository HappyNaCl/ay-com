<script lang="ts">
  import { ChevronDown } from "lucide-svelte";
  import type { Option } from "../../../interfaces/options";

  type Props = {
    label: string;
    options: Option[];
    value: string | null;
  };

  let showMenu = $state(false);

  let { label, options, value = $bindable() }: Props = $props();

  function handleClick(option: string) {
    value = value === option ? null : option;
  }
</script>

<div class="category-dropdown">
  <button
    type="button"
    class="dropdown-toggle"
    onclick={() => (showMenu = !showMenu)}
  >
    {label}
    <ChevronDown class="caret" />
  </button>

  {#if showMenu}
    <div class="dropdown-menu">
      {#each options as option (option.id)}
        <label class="dropdown-item">
          <input
            type="radio"
            bind:group={value}
            value={option.id}
            checked={option.id === value}
            onclick={() => handleClick(option.id)}
            readonly
          />
          {option.value}
        </label>
      {/each}
    </div>
  {/if}
</div>

<style>
  .category-dropdown {
    position: relative;
    display: inline-block;
    margin-bottom: 12px;
  }

  .dropdown-toggle {
    display: inline-flex;
    align-items: center;
    font-size: 14px;
    font-weight: bold;
    color: #1da1f2;
    border: 1px solid #1da1f2;
    border-radius: 9999px;
    padding: 0 12px;
    height: 32px;
    background-color: var(--black);
    cursor: pointer;
  }

  .dropdown-menu {
    position: absolute;
    top: 36px;
    left: 0;
    z-index: 10;
    background-color: var(--black);
    border: 1px solid #ccc;
    border-radius: 8px;
    padding: 8px;
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
    min-width: 2em;
    overflow-y: scroll;
    height: 6rem;
  }

  .dropdown-item {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
    font-size: 14px;
    color: var(--white);
  }

  .dropdown-item:last-child {
    margin-bottom: 0;
  }

  ::-webkit-scrollbar {
    width: 6px;
    height: 6px;
  }

  ::-webkit-scrollbar-track {
    background: var(--dark);
  }

  ::-webkit-scrollbar-thumb {
    background-color: var(--white);
    border-radius: 3px;
  }
</style>
