<script lang="ts">
  import TweetForm from "../components/tweet/tweet-form.svelte";
  import Modal from "../components/ui/modal.svelte";

  let showModal = false;
</script>

<div>
  <button type="button" onclick={() => (showModal = true)}> Open Modal </button>
  <Modal bind:showModal position="top">
    <TweetForm />
  </Modal>
</div>

<style>
</style>
