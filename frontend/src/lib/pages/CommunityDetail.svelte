<script lang="ts">
  import axios from "axios";
  import type { Community } from "../../interfaces/community";
  import CommunityProfileCard from "../components/community/community-profile-card.svelte";
  import { getToastState } from "../context/toast-state.svelte";
  import api from "../utils/axios";
  import { onMount } from "svelte";
  import { ArrowLeft } from "lucide-svelte";
  import { Link } from "svelte-routing";

  type Props = {
    id: string;
  };

  const toast = getToastState();

  let { id = $bindable() }: Props = $props();
  let community = $state<Community | null>(null);

  async function fetchCommunity() {
    try {
      const res = await api.get("/community/" + id);
      if (res.status === 200) {
        community = res.data.data;
      } else {
        toast.add({
          title: "Error",
          message: "Failed to fetch community details.",
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data.error || "An unknown error occurred.",
          type: "error",
        });
      } else {
        toast.add({
          title: "Error",
          message: "An unknown error occurred.",
          type: "error",
        });
      }
    }
  }

  onMount(() => {
    fetchCommunity();
  });
</script>

<main>
  <div class="top-part">
    <Link to="/home">
      <ArrowLeft
        fill="var(--white)"
        stroke="var(--white)"
        color="var(--white)"
      />
    </Link>
    <span>Communities</span>
  </div>
  {#if community}
    <CommunityProfileCard {community} />
  {:else}
    <div class="loading">Loading community details...</div>
  {/if}
</main>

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
</style>
