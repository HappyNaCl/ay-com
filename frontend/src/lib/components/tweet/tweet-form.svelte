<script lang="ts">
  import { onMount, onDestroy } from "svelte"; // Added onDestroy
  import {
    Image,
    FileVideo,
    Smile,
    Calendar,
    MapPin,
    ChartColumnBig,
    ChevronDown,
  } from "lucide-svelte";
  import RadioDropdown from "../ui/radio-dropdown.svelte";
  import type { Option } from "../../../interfaces/options";
  import CheckboxDropdown from "../ui/checkbox-dropdown.svelte";
  import { getToastState } from "../../context/toast-state.svelte";
  import axios from "axios";
  import api from "../../utils/axios";
  import type { ThreadData } from "../../../interfaces/thread";
  import type { MediaItem, TweetInput } from "../../../interfaces/inputs";

  let textarea: HTMLTextAreaElement;

  const radius = 10;
  const stroke = 2;
  const normalizedRadius = radius - stroke / 2;
  const circumference = 2 * Math.PI * normalizedRadius;
  const characterLimit = 200;
  const uniqueFileInputId = `image-upload-${crypto.randomUUID()}`;

  const toastState = getToastState();

  function getProgress(): number {
    return Math.min(inputs.text.length / characterLimit, 1);
  }

  function strokeDashOffset(): number {
    return circumference * (1 - getProgress());
  }

  function autoResize(): void {
    if (textarea) {
      textarea.style.height = "auto";
      const currentScrollHeight = textarea.scrollHeight;
      const newHeight = Math.max(52, currentScrollHeight + 2);
      textarea.style.height = `${newHeight}px`;
    }
  }

  function handleInput(e: Event): void {
    const target = e.target as HTMLTextAreaElement;
    inputs.text = target.value;
  }

  $effect(() => {
    if (inputs.text !== undefined && textarea) {
      setTimeout(autoResize, 0);
    }
  });

  async function handleSubmit() {
    if (inputs.text.trim() && !isOverLimit && inputs.categories.length > 0) {
      try {
        const formData = new FormData();
        formData.append("audience", inputs.audience);
        formData.append("content", inputs.text);

        if (inputs.community) {
          formData.append("community", inputs.community);
        }

        if (replyingToThread) {
          formData.append("replyingTo", replyingToThread.id);
        }

        inputs.categories.forEach((category) => {
          formData.append("categories", category);
        });

        inputs.media.forEach((mediaItem) => {
          formData.append("media", mediaItem.file);
        });

        const res = await api.post("/thread", formData, {
          headers: {
            "Content-Type": "multipart/form-data",
          },
        });

        if (res.status === 200) {
          inputs.media.forEach((item) => URL.revokeObjectURL(item.previewUrl));
          inputs.media = [];
          inputs.text = "";
          inputs.categories = [];

          if (textarea) {
            textarea.style.height = "auto";
            setTimeout(autoResize, 0);
          }
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            type: "error",
            message:
              "Failed to post. " +
              (error.response?.data?.error.message || error.message), // Improved error message
          });
        } else {
          toastState.add({
            title: "Error",
            type: "error",
            message: "An unexpected error occurred while posting.",
          });
        }
      }
    }
  }

  onMount(() => {
    let resizeObserver: ResizeObserver | null = null;

    if (textarea) {
      textarea.focus();

      if (inputs.text) {
        setTimeout(autoResize, 0);
      }

      resizeObserver = new ResizeObserver(() => {
        autoResize();
      });
      resizeObserver.observe(textarea);
    }

    fetchCategories();

    return () => {
      if (resizeObserver && textarea) {
        resizeObserver.unobserve(textarea);
      }
      resizeObserver?.disconnect();
    };
  });

  onDestroy(() => {
    inputs.media.forEach((item) => URL.revokeObjectURL(item.previewUrl));
  });

  async function fetchCategories() {
    try {
      const res = await api.get("/thread/category");
      if (res.status === 200 && res.data?.data) {
        categoryOptions.length = 0;
        res.data.data.forEach((category: { id: string; category: string }) => {
          categoryOptions.push({
            id: category.id,
            value: category.category,
          });
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          type: "error",
          message:
            "Failed to fetch categories. " +
            (error.response?.data?.error || error.message),
        });
      } else {
        toastState.add({
          title: "Error",
          type: "error",
          message: "An unexpected error occurred while fetching categories.",
        });
      }
    }
  }

  function handleFileChange(event: Event) {
    const target = event.target as HTMLInputElement;
    if (!target.files) return;

    const files: File[] = Array.from(target.files);
    const remainingSlots = 4 - inputs.media.length;
    const filesToAdd = files.slice(0, remainingSlots);

    const newMediaItems: MediaItem[] = filesToAdd
      .filter(
        (file) =>
          file.type.startsWith("image/") || file.type.startsWith("video/"),
      )
      .map((file) => ({
        file: file,
        previewUrl: URL.createObjectURL(file),
        id: crypto.randomUUID(),
      }));

    inputs.media = [...inputs.media, ...newMediaItems];
    target.value = "";
  }

  function removeMediaItem(idToRemove: string) {
    const itemToRemove = inputs.media.find((item) => item.id === idToRemove);
    if (itemToRemove) {
      URL.revokeObjectURL(itemToRemove.previewUrl); // Revoke the URL to free memory
      inputs.media = inputs.media.filter((item) => item.id !== idToRemove);
    }
  }

  type IconProps = {
    size: number;
    color: string;
  };

  const iconProps: IconProps = {
    size: 20,
    color: "#1DA1F2",
  };

  const toolButtons = [
    { label: "GIF", icon: FileVideo },
    { label: "Poll", icon: ChartColumnBig },
    { label: "Emoji", icon: Smile },
    { label: "Schedule", icon: Calendar },
    { label: "Location", icon: MapPin },
  ];

  const categoryOptions = $state<Option[]>([]);

  const communityOptions: Option[] = [
    { id: "1", value: "Community 1" },
    { id: "2", value: "Community 2" },
    { id: "3", value: "Community 3" },
    { id: "4", value: "Community 4" },
    { id: "5", value: "Community 5" },
  ];

  const inputs = $state<TweetInput>({
    text: "",
    community: null,
    categories: [],
    audience: "everyone",
    media: [],
  });

  let remainingChars = $derived(characterLimit - inputs.text.length);
  let isOverLimit = $derived(remainingChars < 0);
  let isPostButtonDisabled = $derived(
    !inputs.text.trim() || isOverLimit || inputs.categories.length === 0,
  );

  type Props = {
    replyingToThread?: ThreadData | null;
    showReplyThread?: boolean;
  };

  let { replyingToThread = $bindable(), showReplyThread = true }: Props =
    $props();
</script>

<div class="tweet-container">
  {#if replyingToThread && showReplyThread}
    <div class="reply-context">
      <div class="reply-line-container">
        <img
          src={replyingToThread.author.avatar_url}
          alt={replyingToThread.author.name}
          class="reply-avatar"
        />
        <div class="reply-line"></div>
      </div>
      <div class="reply-details">
        <div class="reply-author-info">
          <span class="reply-author-name">{replyingToThread.author.name}</span>
          <span class="reply-author-username"
            >@{replyingToThread.author.username}</span
          >
        </div>
        <p class="reply-content">{replyingToThread.content}</p>
        <p class="replying-to-label">
          Replying to <span class="replying-to-username"
            >@{replyingToThread.author.username}</span
          >
        </p>
      </div>
    </div>
  {/if}
  <div class="tweet-compose">
    <div class="profile-section">
      <!-- Potential profile pic placeholder here -->
      <div class="compose-area">
        <textarea
          bind:this={textarea}
          value={inputs.text}
          oninput={handleInput}
          placeholder={replyingToThread
            ? "Post your reply"
            : "What's happening?"}
          maxlength={characterLimit + 20}
          rows="1"
        ></textarea>

        {#if inputs.text.length > 0 || inputs.media.length > 0}
          <div class="audience-selector-wrapper">
            {#if isOverLimit}
              <span class="char-limit-error">-{Math.abs(remainingChars)}</span>
            {/if}
            <div class="audience-selector">
              <select bind:value={inputs.audience}>
                <option value="everyone">Everyone</option>
                <option value="follower">Accounts You Follow</option>
                <option value="verified">Verified Accounts</option>
              </select>
              <ChevronDown size={16} />
            </div>
          </div>
        {/if}
      </div>
    </div>

    {#if inputs.text.length > 0 || inputs.media.length > 0}
      <div class="divider"></div>
    {/if}

    {#if inputs.media}
      <div class="media-previews">
        {#each inputs.media as mediaItem (mediaItem.id)}
          <div class="preview-item">
            <img
              src={mediaItem.previewUrl}
              alt={`Preview ${mediaItem.file.name}`}
              class="preview-image"
            />
            <button
              type="button"
              class="remove-media-button"
              aria-label="Remove media"
              onclick={() => removeMediaItem(mediaItem.id)}
            >
              ×
            </button>
          </div>
        {/each}
      </div>
    {/if}

    <div class="tweet-actions">
      <div class="tweet-tools">
        <input
          id={uniqueFileInputId}
          type="file"
          accept="image/*,video/*"
          disabled={inputs.media.length >= 4}
          hidden
          multiple
          onchange={handleFileChange}
        />

        <label
          for={uniqueFileInputId}
          class="tool-button"
          aria-label="Media"
          class:disabled={inputs.media.length >= 4}
        >
          <Image {...iconProps} />
        </label>
        {#each toolButtons as button (button.label)}
          <button type="button" class="tool-button" aria-label={button.label}>
            <button.icon {...iconProps} />
          </button>
        {/each}
      </div>

      <div class="right-controls">
        {#if inputs.text.length > 0}
          <div
            class="progress-wrapper"
            title={`${remainingChars} characters remaining`}
          >
            <svg
              height="24"
              width="24"
              viewBox="0 0 24 24"
              class="progress-ring"
            >
              {#if !isOverLimit}
                <circle
                  class="progress-ring-background"
                  stroke="#333"
                  fill="transparent"
                  stroke-width={stroke}
                  r={normalizedRadius}
                  cx="12"
                  cy="12"
                />
              {/if}
              <circle
                class="progress-ring-progress"
                stroke={isOverLimit ? "#ff4d4f" : "#1DA1F2"}
                fill="transparent"
                stroke-width={stroke}
                stroke-dasharray={circumference}
                stroke-dashoffset={isOverLimit ? 0 : strokeDashOffset()}
                r={normalizedRadius}
                cx="12"
                cy="12"
                stroke-linecap="round"
              />
            </svg>
            {#if remainingChars < 20 && !isOverLimit}
              <span class="char-count-low">{remainingChars}</span>
            {/if}
          </div>
        {/if}

        {#if inputs.text.length > 0 || inputs.media.length > 0}
          <div class="v-divider"></div>
        {/if}

        <button
          type="button"
          class="post-button"
          disabled={isPostButtonDisabled}
          onclick={handleSubmit}
        >
          Post
        </button>
      </div>
    </div>
    <div class="tweet-footer">
      <CheckboxDropdown
        label="Categories"
        options={categoryOptions}
        bind:value={inputs.categories}
      />
      <RadioDropdown
        label="Communities"
        options={communityOptions}
        bind:value={inputs.community}
      />
    </div>
  </div>
</div>

<style>
  .tweet-container {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
      Helvetica, Arial, sans-serif;
    width: 100%;
    margin: 0 auto;
    color: var(--light);
  }

  .tweet-compose {
    background-color: var(--black);
    border: 1px solid var(--border-color);
    border-radius: 0 0 16px 16px;
    padding: 0.5rem 1rem;
    box-shadow: 0 0 8px rgba(255, 255, 255, 0.05);
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    height: 100%;
  }

  .profile-section {
    display: flex;
    gap: 12px;
  }

  .compose-area {
    flex-grow: 1;
    width: 100%;
    display: flex;
    flex-direction: column; /* Stack textarea and audience selector */
  }

  textarea {
    width: 100%;
    min-height: 52px;
    border: none;
    font-size: 20px;
    line-height: 1.4; /* Slightly more line height */
    padding: 12px 0 4px 0; /* Reduced bottom padding */
    outline: none;
    resize: none;
    overflow: hidden; /* Handled by autoResize */
    color: var(--light);
    background-color: var(--black);
    font-family: inherit;
    box-sizing: border-box;
    word-wrap: break-word; /* Ensure long words wrap */
    transition: height 0.1s ease-out;
  }

  textarea::placeholder {
    color: var(--placeholder-color);
  }

  .audience-selector-wrapper {
    display: flex;
    justify-content: space-between; /* Align items */
    align-items: center;
    margin-bottom: 8px; /* Space below selector */
  }

  .audience-selector {
    display: inline-flex;
    align-items: center;
    font-size: 13px; /* Smaller font */
    font-weight: 700; /* Bolder */
    color: var(--primary-blue);
    border: 1px solid transparent; /* Make border transparent initially */
    border-radius: 16px;
    padding: 2px 8px 2px 4px; /* Fine-tuned padding */
    height: auto; /* Adjust height automatically */
    cursor: pointer;
    transition:
      background-color 0.2s,
      border-color 0.2s;
    margin-left: auto; /* Push to the right if needed, or remove if always on left */
  }
  .audience-selector:hover {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .audience-selector select {
    border: none;
    background: transparent;
    color: inherit;
    font: inherit;
    padding: 0 4px 0 8px;
    appearance: none;
    outline: none;
    cursor: pointer;
    margin-right: -4px;
  }
  .audience-selector select option {
    background-color: var(--black);
    color: var(--light);
  }

  .divider {
    height: 1px;
    background-color: var(--border-color);
    margin: 8px 0; /* Consistent margin */
  }

  .tweet-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 40px; /* Ensure minimum height */
  }

  .tweet-footer {
    display: flex;
    align-items: center;
    justify-content: start;
    gap: 1rem;
    padding-top: 8px;
    border-top: 1px solid var(--border-color);
    margin-top: 8px;
  }

  .tweet-tools {
    display: flex;
    gap: 0; /* Remove default gap, control with padding/margin */
  }

  .tool-button {
    width: 36px; /* Slightly larger tap target */
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    background: transparent;
    border: none;
    cursor: pointer;
    transition: background-color 0.2s;
    color: var(--primary-blue); /* Ensure icon color is set */
    padding: 0; /* Reset padding */
  }

  .tool-button:hover:not(.disabled) {
    background-color: rgba(29, 155, 240, 0.1); /* Use variable color */
  }

  .tool-button.disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  label.tool-button {
    /* Style label like button */
    color: var(--primary-blue);
  }
  label.tool-button.disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  label.tool-button:hover:not(.disabled) {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .right-controls {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .progress-wrapper {
    position: relative; /* Needed for absolute positioning of char count */
    width: 28px; /* Slightly larger to accommodate count */
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .progress-ring {
    transform: rotate(-90deg);
    overflow: visible; /* Allow stroke to not be clipped */
  }

  .progress-ring-background {
    stroke: var(--progress-background);
  }
  .progress-ring-progress {
    transition:
      stroke-dashoffset 0.2s ease-out,
      stroke 0.2s ease-out;
  }

  .char-count-low {
    position: absolute;
    font-size: 10px;
    font-weight: 500;
    color: var(--placeholder-color); /* Subtle color */
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
  }
  .char-limit-error {
    font-size: 13px;
    font-weight: 500;
    color: var(--error-red);
    margin-right: 8px; /* Space before audience selector */
  }

  .v-divider {
    width: 1px;
    height: 24px; /* Adjust height */
    background-color: var(--border-color);
    margin: 0 4px; /* Adjust spacing */
  }

  .post-button {
    background-color: var(--primary-blue);
    color: white;
    font-weight: bold;
    font-size: 15px;
    border: none;
    border-radius: 24px;
    padding: 0 16px;
    height: 36px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .post-button:hover:not(:disabled) {
    background-color: var(--primary-blue-hover);
  }

  .post-button:disabled {
    background-color: var(--primary-blue-disabled); /* Use darker disabled */
    cursor: not-allowed;
    opacity: 0.6; /* Adjusted opacity */
  }

  /* Media Previews Styles */
  .media-previews {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(80px, 1fr));
    gap: 8px;
    margin-top: 12px;
    padding: 0 4px; /* Align slightly */
    height: 100%;
  }

  .preview-item {
    position: relative;
    width: 100%;
    padding-top: 100%; /* Square aspect ratio */
    border-radius: 12px; /* More rounded corners */
    overflow: hidden;
    background-color: var(--media-background);
  }

  .preview-image {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .remove-media-button {
    position: absolute;
    top: 5px; /* Adjust position */
    right: 5px;
    width: 22px; /* Slightly larger */
    height: 22px;
    border-radius: 50%;
    background-color: var(--media-remove-bg);
    color: white;
    border: none;
    font-size: 16px; /* Larger 'x' */
    font-weight: bold;
    line-height: 20px; /* Adjust line height */
    text-align: center;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    transition: background-color 0.2s;
    backdrop-filter: blur(2px); /* Add subtle blur */
  }

  .remove-media-button:hover {
    background-color: var(--media-remove-hover-bg);
  }

  .reply-context {
    display: flex;
    margin-bottom: 12px;
    padding-left: 12px;
    gap: 12px;
  }
  .reply-line-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    flex-shrink: 0;
  }
  .reply-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
    margin-bottom: 4px;
  }
  .reply-line {
    width: 2px;
    background-color: #ccd6dd;
    flex-grow: 1;
    min-height: 20px;
  }
  .reply-details {
    padding-top: 2px;
    font-size: 0.9rem;
    color: #536471;
    flex-grow: 1;
  }
  .reply-author-info {
    display: flex;
    align-items: center;
    gap: 4px;
    margin-bottom: 2px;
  }
  .reply-author-name {
    font-weight: bold;
    color: var(--light);
  }
  .reply-author-username {
    color: #536471;
  }
  .reply-content {
    margin: 0 0 8px 0;
    color: var(--light);
    white-space: pre-wrap; /* Preserve line breaks */
    word-wrap: break-word;
  }
  .replying-to-label {
    margin: 0;
    font-size: 0.85rem;
  }
  .replying-to-username {
    color: #1da1f2; /* Twitter blue */
  }
</style>
