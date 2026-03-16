<script lang="ts">
  import { Link } from "svelte-routing";
  import type { Community } from "../../../interfaces/community";

  type Props = {
    community: Community;
  };

  let { community }: Props = $props();

  function handleJoinClick(e: MouseEvent) {
    e.stopPropagation();
    alert(`Joining ${community.name}! (ID: ${community.id})`);
  }
</script>

<article class="community-item">
  <Link
    to={`/community/${community.id}`}
    class="community-link"
    style="text-decoration: none; color: var(--white);"
  >
    <div class="banner-container">
      <img
        src={community.bannerUrl}
        alt="{community.name} banner"
        class="banner-img"
      />
    </div>

    <div class="content-wrapper">
      <div class="logo-wrapper">
        <img
          src={community.logoUrl}
          alt="{community.name} logo"
          class="logo-img"
        />
      </div>

      <header class="header">
        <h2 class="name">{community.name}</h2>
        <button type="button" class="join-button" onclick={handleJoinClick}>
          Join
        </button>
      </header>

      <main class="main-content">
        <span class="category">{community.category}</span>
        <p class="description">{community.description}</p>
      </main>
    </div>
  </Link>
</article>

<style>
  .community-item {
    background-color: var(--dark);
    color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    overflow: hidden;
    max-width: 600px;
    margin: 1rem auto;
    font-family:
      "TwitterChirp",
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      Helvetica,
      Arial,
      sans-serif;
    color: var(--white);
    text-decoration: none;
  }

  .community-item:hover {
    background-color: var(--black-hover);
  }

  .banner-container {
    width: 100%;
    height: 140px;
    background-color: var(--media-background);
    position: relative;
  }

  .banner-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .content-wrapper {
    padding: 1rem;
    position: relative;
  }

  .logo-wrapper {
    position: absolute;
    top: -48px;
    left: 1rem;
    z-index: 1;
    border: 4px solid var(--dark);
    border-radius: 9999px;
    background-color: var(--dark);
    width: 96px;
    height: 96px;
  }

  .logo-img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    background-color: var(--media-background);
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-left: 112px; /* leave room for the logo */
  }

  .name {
    font-size: 1.25rem;
    font-weight: 800;
    margin: 0;
    line-height: 1;
  }

  .join-button {
    background-color: var(--white);
    color: var(--black);
    border: 1px solid var(--white);
    border-radius: 9999px;
    padding: 0.5rem 1.25rem;
    font-weight: bold;
    font-size: 0.95rem;
    cursor: pointer;
    transition: background-color 0.2s ease-in-out;
  }

  .join-button:hover {
    background-color: var(--light);
  }

  .main-content {
    margin-left: 112px; /* align with header */
    margin-top: 0.5rem;
  }

  .category {
    font-size: 0.95rem;
    color: var(--placeholder-color);
  }

  .description {
    margin-top: 0.75rem;
    line-height: 1.4;
    font-size: 0.95rem;
    text-align: justify;
  }
</style>
