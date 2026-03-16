<!-- src/lib/components/CommunityForm.svelte -->
<script lang="ts">
  import axios from "axios";
  import type { CommunityCategory } from "../../interfaces/category";
  import api from "../utils/axios";
  import { getToastState } from "../context/toast-state.svelte";
  import { onMount } from "svelte";
  import { ArrowLeft, ImageUp, X } from "lucide-svelte";
  import { Link } from "svelte-routing";

  let name = $state("");
  let description = $state("");
  let rules = $state("");
  let category = $state("");

  const toast = getToastState();
  let categories = $state<CommunityCategory[]>([]);

  let formError = $state("");

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    if (!name || !category || !logoFile || !bannerFile || !rules) {
      formError = "Community name and category are required.";
      return;
    }

    const formData = new FormData();
    formData.append("name", name);
    formData.append("description", description);
    formData.append("rules", rules);
    formData.append("category", category);
    formData.append("logo", logoFile);
    formData.append("banner", bannerFile);

    try {
      const res = await api.post("/community-request", formData);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          message: "Community created successfully!",
          type: "success",
        });
      } else {
        toast.add({
          title: "Error",
          message: "Failed to create community.",
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data.error,
          type: "error",
        });
      } else {
        toast.add({
          title: "Error",
          message: "An error occurred while creating the community.",
          type: "error",
        });
      }
      return;
    }

    resetForm();
  }

  function resetForm() {
    name = "";
    description = "";
    rules = "";
    category = "";
    formError = "";
  }

  async function fetchCategory() {
    try {
      const res = await api.get("/community/category");
      if (res.status === 200) {
        categories = res.data.data || [];
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          message: error.response?.data.error,
          type: "error",
        });
      } else {
        toast.add({
          title: "Error",
          message: "An error occured",
          type: "error",
        });
      }
    }
  }

  let logoFile = $state<File | null>(null);
  let bannerFile = $state<File | null>(null);

  const logoPreviewUrl = $derived(
    logoFile ? URL.createObjectURL(logoFile) : "",
  );
  const bannerPreviewUrl = $derived(
    bannerFile ? URL.createObjectURL(bannerFile) : "",
  );

  $effect(() => {
    const url = logoPreviewUrl;
    return () => {
      if (url) URL.revokeObjectURL(url);
    };
  });

  $effect(() => {
    const url = bannerPreviewUrl;
    return () => {
      if (url) URL.revokeObjectURL(url);
    };
  });

  function handleFileSelect(event: Event, type: "logo" | "banner") {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;

    if (type === "logo") {
      logoFile = file;
    } else {
      bannerFile = file;
    }
  }

  onMount(() => {
    fetchCategory();
  });
</script>

<div class="top-part">
  <Link to="/home">
    <ArrowLeft fill="var(--white)" stroke="var(--white)" color="var(--white)" />
  </Link>
  <span>Communities</span>
</div>
<form onsubmit={handleSubmit} class="community-form">
  <header class="form-header">
    <h2>Create a new Community</h2>
  </header>

  <div class="form-group">
    <label for="community-name">Name</label>
    <input
      id="community-name"
      type="text"
      class="form-input"
      placeholder="e.g. Svelte Developers"
      bind:value={name}
      required
    />
  </div>

  <div class="form-group">
    <label for="community-category">Category</label>
    <select
      id="community-category"
      class="form-input"
      bind:value={category}
      required
    >
      <option value="" disabled>Select a category...</option>
      {#each categories as cat (cat.id)}
        <option value={cat.id}>{cat.name}</option>
      {/each}
    </select>
  </div>

  <div class="form-group">
    <label for="community-description">Description</label>
    <textarea
      id="community-description"
      class="form-input"
      rows="4"
      placeholder="What is your community about?"
      bind:value={description}
    ></textarea>
  </div>

  <div class="form-group">
    <span>Logo</span>
    <div class="file-input-wrapper">
      {#if logoPreviewUrl}
        <div class="image-preview-container">
          <img
            src={logoPreviewUrl}
            alt="Logo preview"
            class="image-preview logo"
          />
          <button
            type="button"
            class="remove-image-btn"
            onclick={() => (logoFile = null)}
          >
            <X size={16} />
          </button>
        </div>
      {:else}
        <label for="community-logo" class="file-input-label">
          <ImageUp size={24} />
          <span>Upload Logo</span>
        </label>
        <input
          id="community-logo"
          type="file"
          class="file-input-hidden"
          accept="image/png, image/jpeg, image/webp, image/gif"
          onchange={(e) => handleFileSelect(e, "logo")}
        />
      {/if}
    </div>
  </div>

  <!-- Banner File Input -->
  <div class="form-group">
    <span>Banner</span>
    <div class="file-input-wrapper">
      {#if bannerPreviewUrl}
        <div class="image-preview-container">
          <img
            src={bannerPreviewUrl}
            alt="Banner preview"
            class="image-preview banner"
          />
          <button
            type="button"
            class="remove-image-btn"
            onclick={() => (bannerFile = null)}
          >
            <X size={16} />
          </button>
        </div>
      {:else}
        <label for="community-banner" class="file-input-label">
          <ImageUp size={24} />
          <span>Upload Banner</span>
        </label>
        <input
          id="community-banner"
          type="file"
          class="file-input-hidden"
          accept="image/png, image/jpeg, image/webp"
          onchange={(e) => handleFileSelect(e, "banner")}
        />
      {/if}
    </div>
  </div>
  <div class="form-group">
    <label for="community-rules">Rules</label>
    <textarea
      id="community-rules"
      class="form-input"
      rows="3"
      placeholder="1. Be kind.
2. Stay on topic."
      bind:value={rules}
    ></textarea>
  </div>

  {#if formError}
    <div class="error-message">{formError}</div>
  {/if}

  <div class="form-actions">
    <button type="submit" class="submit-button"> Create </button>
  </div>
</form>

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

  .community-form {
    background-color: var(--dark);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    padding: 1.5rem 2rem;
    max-width: 600px;
    margin: 2rem auto;
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
      Helvetica, Arial, sans-serif;
    align-items: center;
  }

  img {
    max-width: 10rem;
    object-fit: contain;
    aspect-ratio: 1;
  }

  .form-header h2 {
    color: var(--white);
    font-size: 1.5rem;
    font-weight: 800;
    margin: 0;
    text-align: center;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    width: 100%;
  }

  label {
    color: var(--light);
    font-weight: 500;
    font-size: 0.95rem;
  }

  .form-input {
    background-color: var(--dark);
    color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 0.75rem;
    font-size: 1rem;
    transition:
      border-color 0.2s,
      box-shadow 0.2s;
  }

  .form-input:focus {
    outline: none;
    border-color: var(--primary-blue);
    box-shadow: 0 0 0 2px var(--primary-blue-disabled);
  }

  .form-input::placeholder {
    color: var(--placeholder-color);
  }

  textarea.form-input {
    resize: vertical;
    min-height: 80px;
  }

  .error-message {
    color: var(--error-red);
    background-color: rgba(255, 77, 79, 0.1);
    border: 1px solid var(--error-red);
    border-radius: 8px;
    padding: 0.75rem;
    text-align: center;
    font-size: 0.9rem;
  }

  .form-actions {
    margin-top: 0.5rem;
  }

  .submit-button {
    width: 100%;
    background-color: var(--primary-blue);
    color: var(--white);
    border: none;
    border-radius: 9999px;
    padding: 0.85rem;
    font-size: 1rem;
    font-weight: bold;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .submit-button:hover:not(:disabled) {
    background-color: var(--primary-blue-hover);
  }

  .submit-button:disabled {
    background-color: var(--primary-blue-disabled);
    color: var(--placeholder-color);
    cursor: not-allowed;
  }
</style>
