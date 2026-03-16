<script lang="ts">
  import { Twitter, UploadCloud, FileText, X } from "lucide-svelte";
  import { getToastState } from "../context/toast-state.svelte";
  import axios from "axios";
  import api from "../utils/axios";

  let identityNumber = $state("");
  let reason = $state("");
  let file = $state<File | null>(null);
  let filePreviewUrl = $state("");
  let isDragging = $state(false);

  const errors = $state({
    identityNumber: "",
    reason: "",
  });

  const isFormValid = $derived(
    identityNumber.trim() !== "" &&
      reason.trim() !== "" &&
      file !== null &&
      !errors.identityNumber &&
      !errors.reason,
  );

  const toast = getToastState();

  $effect(() => {
    if (identityNumber.length > 0 && identityNumber.trim().length < 8) {
      errors.identityNumber = "Identity Number must be at least 8 characters.";
    } else {
      errors.identityNumber = "";
    }
  });

  $effect(() => {
    if (reason.length < 0) {
      errors.reason = "Reason must be at least 25 characters long.";
    } else {
      errors.reason = "";
    }
  });

  $effect(() => {
    if (file) {
      filePreviewUrl = URL.createObjectURL(file);
    }
    return () => {
      if (filePreviewUrl) {
        URL.revokeObjectURL(filePreviewUrl);
        filePreviewUrl = "";
      }
    };
  });

  function handleFileSelect(event: Event) {
    const target = event.target as HTMLInputElement;
    const files = target.files;
    if (files && files.length > 0) {
      file = files[0];
    }
  }

  function handleDrop(event: DragEvent) {
    event.preventDefault();
    isDragging = false;
    const files = event.dataTransfer?.files;
    if (files && files.length > 0 && files[0].type.startsWith("image/")) {
      file = files[0];
    }
  }

  function removeFile() {
    file = null;
  }

  async function handleSubmit() {
    if (!isFormValid) return;

    if (!file) {
      toast.add({
        title: "File Required",
        type: "error",
        message: "Please upload a supporting document.",
        duration: 3000,
      });
      return;
    }

    if (!identityNumber) {
      errors.identityNumber = "Please fill in all required fields.";
      return;
    }

    if (!reason) {
      errors.reason = "Please fill in all required fields.";
      return;
    }

    if (identityNumber.trim().length < 10) {
      errors.identityNumber = "Identity Number must be at least 10 characters.";
      return;
    }

    const formData = new FormData();
    formData.append("nationalCard", identityNumber);
    formData.append("reason", reason);
    formData.append("photo", file);

    try {
      const res = await api.post("/premium", formData);
      if (res.status === 200) {
        toast.add({
          title: "Application Submitted",
          type: "success",
          message: "Your application for premium access has been submitted.",
        });

        reason = "";
        identityNumber = "";
        file = null;
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message:
            error.response?.data?.error ||
            "An error occurred while submitting your application.",
          duration: 3000,
        });
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: "An unexpected error occurred.",
          duration: 3000,
        });
      }
    }
  }
</script>

<main>
  <div class="signup-container">
    <header>
      <Twitter class="logo" size={40} strokeWidth={1.5} />
      <h1>Apply for Premium</h1>
      <p>Complete the form below to request access to premium features.</p>
      <ol><li>Gain Blue Checkmark</li></ol>
    </header>

    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleSubmit();
      }}
    >
      <div class="form-group">
        <label for="identity-number">Identity Number</label>
        <input
          id="identity-number"
          type="text"
          placeholder="e.g., XXXXX-XXXXX"
          bind:value={identityNumber}
          class:invalid={errors.identityNumber}
        />
        {#if errors.identityNumber}
          <span class="error-message">{errors.identityNumber}</span>
        {/if}
      </div>

      <div class="form-group">
        <label for="reason">Why do you want premium?</label>
        <textarea
          id="reason"
          rows="4"
          placeholder="Explain why you should receive premium access..."
          bind:value={reason}
          class:invalid={errors.reason}
        ></textarea>
        {#if errors.reason}
          <span class="error-message">{errors.reason}</span>
        {/if}
      </div>

      <div class="form-group">
        <span>Upload Supporting Document</span>
        {#if !file}
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <!-- svelte-ignore a11y_click_events_have_key_events -->
          <div
            class="file-drop-area"
            class:dragging={isDragging}
            ondragover={(e) => e.preventDefault()}
            ondragenter={(e) => {
              e.preventDefault();
              isDragging = true;
            }}
            ondragleave={(e) => {
              e.preventDefault();
              isDragging = false;
            }}
            ondrop={handleDrop}
            onclick={() => document.getElementById("file-input")?.click()}
          >
            <input
              type="file"
              id="file-input"
              hidden
              accept="image/*,application/pdf"
              onchange={handleFileSelect}
            />
            <UploadCloud class="upload-icon" size={48} />
            <span><strong>Choose a file</strong> or drag it here.</span>
          </div>
        {:else}
          <div class="file-preview">
            {#if file.type.startsWith("image/")}
              <img src={filePreviewUrl} alt="File preview" />
            {:else}
              <div class="file-placeholder">
                <FileText size={48} />
                <span>{file.name}</span>
              </div>
            {/if}
            <button type="button" class="remove-file-btn" onclick={removeFile}>
              <X size={20} color="white" />
            </button>
          </div>
        {/if}
      </div>

      <button type="submit" class="submit-btn" disabled={!isFormValid}>
        Submit Application
      </button>
    </form>
  </div>
</main>

<style>
  main {
    display: flex;
    justify-content: center;
    align-items: center;
    padding: 2rem;
    box-sizing: border-box;
  }

  .signup-container {
    background-color: var(--dark);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    width: 100%;
    padding: 2rem 3rem;
    box-sizing: border-box;
  }

  .signup-container > form {
    display: flex;
    flex-direction: column;
    align-items: center;
    width: 100%;
  }

  header {
    text-align: center;
    margin-bottom: 2rem;
  }

  h1 {
    font-size: 2rem;
    font-weight: 800;
    margin: 0 0 0.5rem 0;
    color: var(--light);
  }

  header p {
    color: var(--placeholder-color);
    font-size: 1rem;
    margin: 0;
  }

  .form-group {
    width: 100%;
    margin-bottom: 1.5rem;
  }

  label {
    display: block;
    font-weight: 600;
    margin-bottom: 0.5rem;
    color: var(--light);
  }

  input,
  textarea {
    width: 100%;
    background-color: transparent;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 0.8rem 1rem;
    color: var(--white);
    font-size: 1rem;
    font-family: inherit;
    transition:
      border-color 0.2s ease,
      box-shadow 0.2s ease;
    box-sizing: border-box;
  }

  input::placeholder,
  textarea::placeholder {
    color: var(--placeholder-color);
  }

  input:focus,
  textarea:focus {
    outline: none;
    border-color: var(--primary-blue);
    box-shadow: 0 0 0 1px var(--primary-blue);
  }

  input.invalid,
  textarea.invalid {
    border-color: var(--error-red);
  }

  input.invalid:focus,
  textarea.invalid:focus {
    box-shadow: 0 0 0 1px var(--error-red);
  }

  textarea {
    resize: vertical;
    min-height: 80px;
  }

  .error-message {
    color: var(--error-red);
    font-size: 0.875rem;
    margin-top: 0.5rem;
    display: block;
  }

  .file-drop-area {
    border: 2px dashed var(--border-color);
    border-radius: 12px;
    padding: 2rem;
    text-align: center;
    cursor: pointer;
    transition:
      border-color 0.3s ease,
      background-color 0.3s ease;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
  }

  .file-drop-area:hover,
  .file-drop-area.dragging {
    background-color: var(--media-background);
    border-color: var(--primary-blue-hover);
  }

  .file-preview {
    position: relative;
    border-radius: 12px;
    overflow: hidden;
    border: 1px solid var(--border-color);
    background-color: var(--media-background);
  }

  .file-preview img {
    display: block;
    width: 100%;
    max-height: 400px;
    object-fit: contain;
  }

  .file-placeholder {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 1rem;
    padding: 2rem;
    min-height: 150px;
    color: var(--placeholder-color);
  }

  .file-placeholder span {
    color: var(--light);
    font-weight: 500;
  }

  .remove-file-btn {
    position: absolute;
    top: 10px;
    right: 10px;
    background-color: var(--media-remove-bg);
    border: none;
    border-radius: 50%;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color 0.2s ease;
    color: var(--white);
  }

  .remove-file-btn:hover {
    background-color: var(--media-remove-hover-bg);
  }

  .submit-btn {
    width: 100%;
    padding: 1rem;
    border: none;
    border-radius: 9999px;
    background-color: var(--primary-blue);
    color: var(--white);
    font-size: 1.1rem;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s ease;
    margin-top: 1rem;
  }

  .submit-btn:hover:not(:disabled) {
    background-color: var(--primary-blue-hover);
  }

  .submit-btn:disabled {
    background-color: var(--primary-blue-disabled);
    color: var(--placeholder-color);
    cursor: not-allowed;
  }
</style>
