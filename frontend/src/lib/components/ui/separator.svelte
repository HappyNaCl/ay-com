<script lang="ts">
  export let text: string = ""; // Optional text for the separator
</script>

<div class="separator">
  {#if text}
    <span class="line"></span>
    <span class="text">{text}</span>
    <span class="line"></span>
  {:else}
    <span class="line"></span>
  {/if}
</div>

<style>
  .separator {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    color: #aaa;
    font-size: 1rem;
  }

  .line {
    flex-grow: 1;
    border-bottom: 1px solid #aaa;
    margin: 0 0.5rem;
  }

  .text {
    white-space: nowrap;
    padding: 0 0.5rem;
  }
</style>
