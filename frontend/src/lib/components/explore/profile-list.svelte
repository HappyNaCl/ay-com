<script lang="ts">
  import { Link } from "svelte-routing";
  import type { MiniProfile } from "../../../interfaces/mini-profile";
  import FollowButton from "../ui/follow-button.svelte";

  let { profiles = $bindable() }: { profiles: MiniProfile[] } = $props();
</script>

<div class="follow-suggestions-card">
  <h2 class="title">Who to follow</h2>
  {#if profiles.length > 0}
    <div class="profile-list">
      {#each profiles as profile (profile.username)}
        <Link to={`/profile/${profile.id}`}>
          <div class="profile-item">
            <img
              src={profile.avatarUrl}
              alt={`${profile.name}'s avatar`}
              class="avatar"
              loading="lazy"
            />
            <div class="content-area">
              <div class="info-and-button-row">
                <div class="profile-text-info">
                  <span class="name">{profile.name}</span>
                  <span class="handle">@{profile.username}</span>
                </div>
                <FollowButton id={profile.id} />
              </div>
              {#if profile.bio}
                <p class="bio">{profile.bio}</p>
              {/if}
            </div>
          </div>
        </Link>
      {/each}
    </div>
  {:else}
    <p class="no-suggestions-text">No new people to follow right now.</p>
  {/if}
</div>

<style>
  .follow-suggestions-card {
    font-family:
      system-ui,
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      "Helvetica Neue",
      Arial,
      sans-serif;
    background-color: var(--black);
    color: var(--light);
    padding: 16px;
    border-radius: 16px;
    box-sizing: border-box;
  }

  .title {
    font-size: 20px;
    font-weight: 800;
    color: var(--light);
    margin: 0 0 12px 0;
  }

  .profile-list {
    display: flex;
    flex-direction: column;
  }

  .profile-item {
    display: flex;
    gap: 12px;
    padding: 12px 0;
  }

  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
    background-color: var(--dark);
  }

  .content-area {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .info-and-button-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
  }

  .profile-text-info {
    display: flex;
    flex-direction: column;
    flex-grow: 1;
    min-width: 0;
  }

  .name {
    font-weight: 700;
    font-size: 15px;
    color: var(--light);
    line-height: 1.3;
  }

  .handle {
    font-size: 15px;
    color: var(--placeholder-color);
    line-height: 1.3;
  }

  .bio {
    font-size: 15px;
    color: var(--light);
    margin-top: 4px;
    line-height: 1.333;
    word-wrap: break-word;
    white-space: pre-wrap;
  }

  .no-suggestions-text {
    color: var(--placeholder-color);
    font-size: 15px;
    padding: 12px 0;
    text-align: center;
  }
</style>
