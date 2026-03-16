<script lang="ts">
  type Props = {
    file: File | null;
  };

  let { file = $bindable() }: Props = $props();
  let previewUrl = $state<string | null>(null);

  $effect(() => {
    if (file) {
      const reader = new FileReader();
      reader.onload = () => {
        previewUrl = reader.result as string;
      };
      reader.readAsDataURL(file);
    } else {
      previewUrl = null;
    }
  });
</script>

<div class="upload-wrapper">
  <label class="upload-box">
    {#if previewUrl}
      <img src={previewUrl} alt="Preview" />
    {:else}
      <span class="upload-placeholder">Click to upload</span>
    {/if}
    <input
      type="file"
      accept="image/*"
      class="file-input"
      onchange={(e: Event) => {
        const target = e.target as HTMLInputElement;
        if (target.files) {
          file = target.files?.[0] || null;
        }
      }}
    />
  </label>
</div>

<style>
  .upload-wrapper {
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .upload-box {
    position: relative;
    width: 20em;
    height: 8em;
    border: 2px dashed #ccc;
    border-radius: 8px;
    display: flex;
    justify-content: center;
    align-items: center;
    overflow: hidden;
    cursor: pointer;
    background-color: #fafafa;
  }

  .upload-box:hover {
    border-color: #0070f3;
  }

  .upload-placeholder {
    color: #888;
    font-size: 0.95rem;
    text-align: center;
    padding: 1rem;
  }

  .upload-box img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .file-input {
    display: none;
  }
</style>
