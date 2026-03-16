<script lang="ts">
  import { ArrowLeft } from "lucide-svelte";
  import CommunityList from "../components/community/community-list.svelte";
  import { Link } from "svelte-routing";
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
  <CommunityList />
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
