<script lang="ts">
  import {
    Bell,
    Shield,
    User,
    CircleSlash,
    Monitor,
    ArrowLeft,
  } from "lucide-svelte";
  import { Link } from "svelte-routing";
  import UserPrivate from "../components/settings/UserPrivate.svelte";
  import YourAccount from "../components/settings/YourAccount.svelte";
  import NotificationPreference from "../components/settings/NotificationPreference.svelte";

  const TABS = [
    { id: "your_account", name: "Your Account", icon: User },
    { id: "security", name: "Security", icon: Shield },
    { id: "display", name: "Display", icon: Monitor },
    { id: "blocked_account", name: "Blocked Account", icon: CircleSlash },
    { id: "notification", name: "Notification Preference", icon: Bell },
  ];

  let activeTab = $state(TABS[0].id);
</script>

<div class="top-part">
  <Link to="/home">
    <ArrowLeft fill="var(--white)" stroke="var(--white)" color="var(--white)" />
  </Link>
  <span>Settings</span>
</div>
<div class="settings-page">
  <aside class="left-bar">
    <nav>
      {#each TABS as tab (tab.id)}
        <button
          type="button"
          class="tab-button"
          class:active={activeTab === tab.id}
          onclick={() => (activeTab = tab.id)}
        >
          <tab.icon size={24} />
          <span>{tab.name}</span>
        </button>
      {/each}
    </nav>
  </aside>

  <main class="content-area">
    <header class="content-header">
      <h1>{TABS.find((tab) => tab.id === activeTab)?.name}</h1>
    </header>
    <div class="content-body">
      {#if activeTab === "your_account"}
        <YourAccount />
      {:else if activeTab === "security"}
        <UserPrivate />
      {:else if activeTab === "display"}
        <p>Display settings placeholder.</p>
      {:else if activeTab === "blocked_account"}
        <p>Blocked Account settings placeholder.</p>
      {:else if activeTab === "notification"}
        <NotificationPreference />
      {/if}
    </div>
  </main>
</div>

<style>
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
    background-color: var(--black);
    z-index: 1000;
  }

  .settings-page {
    display: flex;
    width: 100%;
    height: 100vh;
    background: var(--black);
    color: var(--white);
    font-family:
      system-ui,
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      Ubuntu,
      "Helvetica Neue",
      sans-serif;
  }

  .left-bar {
    width: 300px;
    border-right: 1px solid var(--border-color);
    padding: 12px;
    flex-shrink: 0;
  }

  .left-bar nav {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .tab-button {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 12px;
    border-radius: 9999px;
    background: transparent;
    border: none;
    color: var(--white);
    font-size: 20px;
    font-weight: 500;
    cursor: pointer;
    transition: background-color 0.2s ease-in-out;
    text-align: left;
  }

  .tab-button:hover {
    background-color: var(--black-hover);
  }

  .tab-button.active {
    font-weight: 700;
  }

  .content-area {
    flex-grow: 1;
    border-right: 1px solid var(--border-color);
  }

  .content-header {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .content-header h1 {
    font-size: 20px;
    font-weight: 800;
    margin: 0;
  }

  .content-body {
    padding: 24px 16px;
    color: var(--placeholder-color);
    font-size: 15px;
  }
</style>
