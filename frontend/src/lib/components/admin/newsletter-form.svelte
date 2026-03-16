<script>
  import { Send } from "lucide-svelte";
  import { getToastState } from "../../context/toast-state.svelte";
  import axios from "axios";
  import api from "../../utils/axios";

  const toast = getToastState();

  let content = $state("");
  let wordCount = $derived(
    content.trim() ? content.trim().split(/\s+/).length : 0,
  );
  let characterCount = $derived(content.length);
  let isFormInvalid = $derived(!content.trim());

  async function publish() {
    if (isFormInvalid) {
      toast.add({
        title: "Error",
        type: "error",
        message: "You can't send a empty newsletter",
      });
      return;
    }

    try {
      const formData = new FormData();
      formData.append("message", content);
      const res = await api.post("/newsletter", formData);
      if (res.status === 200) {
        toast.add({
          title: "Success",
          type: "success",
          message: "Newsletter sent successfully!",
        });
        content = "";
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: "Failed to send the newsletter.",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          title: "Error",
          type: "error",
          message:
            error.response?.data?.error ||
            "An error occurred while sending the newsletter.",
        });
      } else {
        toast.add({
          title: "Error",
          type: "error",
          message: "An unexpected error occurred.",
        });
      }
    }
  }
</script>

<div class="newsletter-editor">
  <form
    onsubmit={(e) => {
      e.preventDefault();
      publish();
    }}
    class="editor-form"
  >
    <div class="editor-instructions">
      <p>Write your newsletter below. The content will be sent as is.</p>
    </div>

    <div class="textarea-wrapper">
      <textarea
        bind:value={content}
        placeholder="Start writing your amazing newsletter here..."
        class="editor-textarea"
        rows="15"
      ></textarea>
    </div>

    <div class="editor-footer">
      <div class="stats">
        <span>{wordCount} {wordCount === 1 ? "word" : "words"}</span>
        <span>•</span>
        <span
          >{characterCount}
          {characterCount === 1 ? "character" : "characters"}</span
        >
      </div>
      <button type="submit" class="publish-button" disabled={isFormInvalid}>
        <Send size={16} />
        <span>Publish</span>
      </button>
    </div>
  </form>
</div>

<style>
  :host {
    --dark: #323232;
    --white: #fefefa;
    --black: #000;
    --light: #f5f8fa;
    --border-color: #2f3336;
    --placeholder-color: #71767b;
    --primary-blue: #1d9bf0;
    --primary-blue-hover: #1a8cd8;
    --primary-blue-disabled: #0e4d77;
    --error-red: #ff4d4f;
    --black-hover: rgba(200, 200, 200, 0.1);
  }

  .newsletter-editor {
    background-color: var(--black);
    color: var(--white);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    max-width: 700px;
    margin: 2rem auto;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
      Helvetica, Arial, sans-serif;
    overflow: hidden;
  }

  .editor-form {
    display: flex;
    flex-direction: column;
  }

  .editor-instructions,
  .textarea-wrapper,
  .editor-footer {
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .textarea-wrapper {
    border-bottom: none;
  }

  .editor-instructions {
    font-size: 0.9rem;
    color: var(--placeholder-color);
  }

  .editor-instructions p {
    margin: 0;
  }

  .editor-textarea {
    width: 100%;
    background-color: transparent;
    color: var(--white);
    border: none;
    resize: vertical;
    font-size: 1rem;
    line-height: 1.6;
    min-height: 250px;
  }

  .editor-textarea:focus {
    outline: none;
  }

  .editor-textarea::placeholder {
    color: var(--placeholder-color);
  }

  .editor-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-top: 1px solid var(--border-color);
    border-bottom: none; /* Footer is the last item */
    padding-top: 10px;
    padding-bottom: 10px;
  }

  .stats {
    font-size: 0.875rem;
    color: var(--placeholder-color);
    display: flex;
    gap: 8px;
  }

  .publish-button {
    background-color: var(--primary-blue);
    color: var(--white);
    border: none;
    padding: 8px 16px;
    border-radius: 9999px;
    font-weight: bold;
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 8px;
    transition: background-color 0.2s ease;
  }

  .publish-button:hover {
    background-color: var(--primary-blue-hover);
  }

  .publish-button:disabled {
    background-color: var(--primary-blue-disabled);
    color: var(--placeholder-color);
    cursor: not-allowed;
  }
</style>
