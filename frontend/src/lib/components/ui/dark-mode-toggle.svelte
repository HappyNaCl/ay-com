<script lang="ts">
  import { Moon, Sun } from "lucide-svelte";
  import { getThemeState } from "../../context/theme-state.svelte";

  const themeState = getThemeState();
  function toggle() {
    themeState.toggleTheme();
    window.document.body.classList.toggle("dark");
  }
</script>

<button type="button" onclick={toggle}>
  {#if themeState.isDarkTheme}
    <Sun class="sun" size={24} color="currentColor" />
  {:else}
    <Moon class="moon" size={24} color="currentColor" />
  {/if}
</button>

<style>
  button {
    position: fixed;
    bottom: 1rem;
    left: 1rem;
    background-color: var(--black);
    border: none;
    color: var(--white);
    padding: 0.5rem;
    border-radius: 25px;
    transition: all;
    display: flex;
    justify-content: center;
    align-items: center;
    cursor: pointer;
    z-index: 1000;
  }

  @media (max-width: 767px) {
    button {
      bottom: 5rem;
      left: 1.5rem;
    }
  }
</style>
