<script lang="ts">
  import { ShieldCheck, Tags, ScrollText } from "lucide-svelte";

  export interface Community {
    id: string;
    name: string;
    logoUrl: string;
    bannerUrl: string;
    description: string;
    rules: string;
    category: string;
  }

  let { community } = $props<{ community: Community }>();
</script>

<div class="card-container">
  <div class="banner">
    <img src={community.banner_url} alt="" />
  </div>

  <div class="content">
    <div class="header">
      <img src={community.logoUrl} alt="{community.name} Logo" class="logo" />
      <button type="button" class="join-button">Join</button>
    </div>

    <div class="name-container">
      <h1 class="name">{community.name}</h1>
      <ShieldCheck size={20} class="verified-icon" />
    </div>

    <p class="description">{community.description}</p>

    <div class="meta-info">
      <Tags size={16} class="meta-icon" />
      <span>{community.category}</span>
    </div>

    <div class="rules-container">
      <div class="rules-header">
        <ScrollText size={18} />
        <h2>Community Rules</h2>
      </div>
      <p class="rules-text">{community.rules}</p>
    </div>
  </div>
</div>

<style>
  .card-container {
    background: var(--black);
    color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    font-family:
      system-ui,
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      Ubuntu,
      "Helvetica Neue",
      sans-serif;
    overflow: hidden;
  }

  .banner {
    height: 200px;
    background-color: var(--media-background);
    background-size: cover;
    background-position: center;
  }

  .content {
    padding: 12px 16px;
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    height: 44px;
    margin-bottom: 12px;
  }

  .logo {
    width: 88px;
    height: 88px;
    border-radius: 9999px;
    border: 4px solid var(--black);
    margin-top: -56px;
    background-color: var(--dark);
    object-fit: cover;
  }

  .join-button {
    background-color: var(--white);
    color: var(--black);
    border: none;
    padding: 8px 16px;
    border-radius: 9999px;
    font-weight: bold;
    font-size: 15px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .join-button:hover {
    background-color: var(--light);
  }

  .name-container {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .name {
    font-size: 20px;
    font-weight: 800;
    margin: 0;
  }

  .description {
    margin: 8px 0 0 0;
    font-size: 15px;
    line-height: 1.4;
  }

  .meta-info {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 16px;
    color: var(--placeholder-color);
    font-size: 15px;
  }

  .rules-container {
    margin-top: 16px;
    border: 1px solid var(--border-color);
    border-radius: 12px;
    padding: 12px 16px;
  }

  .rules-header {
    display: flex;
    align-items: center;
    gap: 8px;
    font-weight: bold;
    font-size: 15px;
    color: var(--white);
  }

  .rules-header h2 {
    font-size: inherit;
    margin: 0;
  }

  .rules-text {
    margin: 4px 0 0 0;
    color: var(--placeholder-color);
    font-size: 14px;
    line-height: 1.3;
  }
</style>
